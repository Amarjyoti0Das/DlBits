package ytdlp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	maxProbeStdoutBytes = 16 << 20
	progressTemplate    = core.YtDlpProgressPrefix + "%(progress.status)s|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s|%(info.playlist_index)s|%(info.playlist_count)s|%(info.title)s"
	fileTemplate        = "after_move:" + core.YtDlpFilePrefix + "%(filepath)s"
	postProcessStart    = "before_dl:" + core.YtDlpPostProcessPrefix + "ready"
	postProcessMerge    = "post_process:" + core.YtDlpPostProcessPrefix + "done"
)

type runningProc struct {
	cmd    *exec.Cmd
	paused bool
	cancel context.CancelFunc
}

// Engine executes native single-process yt-dlp downloads and format probes.
// All muxing, container selection, subtitles, and metadata embedding are delegated
// directly to yt-dlp (eliminating v1's dual-process parallel.go/merge.go layer).
type Engine struct {
	binPath   string
	aria2Bin  string
	ffmpegBin string
	events    chan engine.Event

	mu     sync.Mutex
	cfg    core.Config
	procs  map[string]*runningProc
	health core.EngineStatus
	wg     sync.WaitGroup
}

// NewEngine creates a native single-process yt-dlp Engine.
func NewEngine(binPath, aria2Bin, ffmpegBin string) *Engine {
	return &Engine{
		binPath:   strings.TrimSpace(binPath),
		aria2Bin:  strings.TrimSpace(aria2Bin),
		ffmpegBin: strings.TrimSpace(ffmpegBin),
		events:    make(chan engine.Event, 256),
		procs:     make(map[string]*runningProc),
	}
}

func (e *Engine) Name() core.Engine           { return core.EngineYtDlp }
func (e *Engine) Events() <-chan engine.Event { return e.events }

func (e *Engine) emit(ev engine.Event) {
	ev.Engine = core.EngineYtDlp
	if ev.Time.IsZero() {
		ev.Time = time.Now().UTC()
	}
	select {
	case e.events <- ev:
	default:
	}
}

func (e *Engine) resolveBin() (string, error) {
	if e.binPath != "" {
		return e.binPath, nil
	}
	if envBin := strings.TrimSpace(os.Getenv("DLBITS_YTDLP_BIN")); envBin != "" {
		return envBin, nil
	}
	return procutil.LookPath("yt-dlp")
}

func (e *Engine) resolveFFmpeg() string {
	if e.ffmpegBin != "" {
		return e.ffmpegBin
	}
	if envBin := strings.TrimSpace(os.Getenv("DLBITS_FFMPEG_BIN")); envBin != "" {
		return envBin
	}
	if p, err := procutil.LookPath("ffmpeg"); err == nil {
		return p
	}
	return ""
}

func (e *Engine) resolveAria2() string {
	if e.aria2Bin != "" {
		return e.aria2Bin
	}
	if envBin := strings.TrimSpace(os.Getenv("DLBITS_ARIA2_BIN")); envBin != "" {
		return envBin
	}
	if p, err := procutil.LookPath("aria2c"); err == nil {
		return p
	}
	return ""
}

// Start probes yt-dlp availability and version.
func (e *Engine) Start(ctx context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
	st := e.probeHealth(ctx)
	e.mu.Lock()
	e.health = st
	e.mu.Unlock()
	e.emit(engine.Event{Kind: engine.EventHealthChanged, Health: &st})
	return nil
}

// ProbeHealth re-checks yt-dlp binary and version dynamically.
func (e *Engine) ProbeHealth(ctx context.Context) core.EngineStatus {
	st := e.probeHealth(ctx)
	e.mu.Lock()
	e.health = st
	e.mu.Unlock()
	return st
}

// ProbeFFmpeg checks whether ffmpeg is currently available.
func (e *Engine) ProbeFFmpeg() core.EngineStatus {
	if p := e.resolveFFmpeg(); p != "" {
		return core.EngineStatus{Available: true, Message: "ready"}
	}
	return core.EngineStatus{Available: false, Message: "ffmpeg not found"}
}

func (e *Engine) probeHealth(ctx context.Context) core.EngineStatus {
	bin, err := e.resolveBin()
	if err != nil {
		return core.EngineStatus{Available: false, Message: "yt-dlp not found"}
	}
	vCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(vCtx, bin, "--version").Output()
	if err != nil {
		return core.EngineStatus{Available: true, Message: "ready"}
	}
	ver := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	return core.EngineStatus{
		Available: true,
		Version:   ver,
		Outdated:  core.IsYtDlpOutdated(ver, time.Now().UTC(), core.YtDlpMaxAgeDays),
		Message:   "ready",
	}
}

// Shutdown pauses all running yt-dlp subprocesses cleanly.
func (e *Engine) Shutdown(_ context.Context) error {
	e.mu.Lock()
	for _, p := range e.procs {
		p.paused = true
		if p.cmd != nil && p.cmd.Process != nil {
			_ = procutil.SignalGroup(p.cmd.Process.Pid, syscall.SIGINT)
		}
		p.cancel()
	}
	e.mu.Unlock()
	e.wg.Wait()
	return nil
}

func (e *Engine) ApplyConfig(_ context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
	return nil
}

func (e *Engine) Health(_ context.Context) core.EngineStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.health
}

// Probe fetches available formats and metadata for a media URL using --dump-single-json.
func (e *Engine) Probe(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	bin, err := e.resolveBin()
	if err != nil {
		return core.ProbeResult{}, err
	}
	pCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(pCtx, bin, "--dump-single-json", "--no-warnings", "--no-playlist", "--", rawURL)
	procutil.ConfigureGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return core.ProbeResult{}, err
	}
	if err := cmd.Start(); err != nil {
		return core.ProbeResult{}, err
	}
	data, err := io.ReadAll(io.LimitReader(stdout, maxProbeStdoutBytes+1))
	waitErr := cmd.Wait()
	if err != nil {
		return core.ProbeResult{}, err
	}
	if len(data) > maxProbeStdoutBytes {
		return core.ProbeResult{}, errors.New("yt-dlp probe output exceeded 16 MiB limit")
	}
	if waitErr != nil {
		return core.ProbeResult{}, waitErr
	}
	return core.ParseYtDlpProbeJSON(data)
}

// BuildArgs constructs the single-process yt-dlp CLI invocation for job.
func (e *Engine) BuildArgs(job core.Job, cfg core.Config) []string {
	args := []string{
		"--newline",
		"--no-colors",
		"--no-quiet",
		"--progress",
		"--continue",
		"--concurrent-fragments", "4",
		"--retries", "5",
		"--fragment-retries", "5",
		"--progress-template", progressTemplate,
		"--print", fileTemplate,
		"--print", postProcessStart,
		"--print", postProcessMerge,
	}
	if dir := strings.TrimSpace(job.Spec.Dir); dir != "" {
		args = append(args, "-P", dir)
	}
	if outName := strings.TrimSpace(job.Spec.OutputName); outName != "" && !job.Spec.Media.Playlist {
		args = append(args, "-o", outName)
	} else {
		args = append(args, "-o", "%(title)s [%(id)s].%(ext)s")
	}
	if job.Spec.Media.Playlist {
		args = append(args, "--yes-playlist")
	} else {
		args = append(args, "--no-playlist")
	}
	if job.Spec.Media.Preset == core.PresetAudio {
		fmtName := core.NormalizeAudioFormat(job.Spec.Media.AudioFormat)
		args = append(args, "-x", "--audio-format", fmtName)
	} else if f := formatSelector(job.Spec.Media); f != "" {
		args = append(args, "-f", f)
	}
	if job.Spec.Media.Subtitles {
		args = append(args, "--write-subs", "--write-auto-subs", "--sub-langs", "en.*")
	}
	if ff := e.resolveFFmpeg(); ff != "" {
		args = append(args, "--ffmpeg-location", ff)
	}
	if job.Spec.Media.UseAria2Downloader {
		if a2 := e.resolveAria2(); a2 != "" {
			args = append(args, "--downloader", a2, "--downloader-args", "aria2c:-x 8 -s 8 -k 1M")
		}
	}
	if lim := strings.TrimSpace(cfg.General.GlobalDownloadLimit); lim != "" && lim != "0" {
		args = append(args, "--limit-rate", lim)
	}
	if proxy := strings.TrimSpace(cfg.General.ProxyURL); proxy != "" {
		args = append(args, "--proxy", proxy)
	}
	if ua := strings.TrimSpace(cfg.General.UserAgent); ua != "" {
		args = append(args, "--user-agent", ua)
	}
	if cookies := strings.TrimSpace(job.Spec.Media.CookiesFile); cookies != "" {
		args = append(args, "--cookies", cookies)
	}
	args = append(args, "--", job.Spec.Source)
	return args
}

func formatSelector(m core.MediaOptions) string {
	switch m.Preset {
	case core.PresetCustom:
		if id := strings.TrimSpace(m.FormatID); id != "" && core.ValidateFormatID(id) == nil {
			return id
		}
		return "bestvideo+bestaudio/best"
	case core.Preset2160p:
		return "bestvideo[height<=2160]+bestaudio/best[height<=2160]/best"
	case core.Preset1440p:
		return "bestvideo[height<=1440]+bestaudio/best[height<=1440]/best"
	case core.Preset1080p:
		return "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best"
	case core.Preset720p:
		return "bestvideo[height<=720]+bestaudio/best[height<=720]/best"
	case core.Preset480p:
		return "bestvideo[height<=480]+bestaudio/best[height<=480]/best"
	case core.Preset360p:
		return "bestvideo[height<=360]+bestaudio/best[height<=360]/best"
	case core.Preset240p:
		return "bestvideo[height<=240]+bestaudio/best[height<=240]/best"
	case core.Preset144p:
		return "bestvideo[height<=144]+bestaudio/best[height<=144]/best"
	default:
		return "bestvideo+bestaudio/best"
	}
}

// Submit launches a single-process yt-dlp download.
func (e *Engine) Submit(ctx context.Context, job core.Job, _ *engine.BandwidthLimiter) (string, error) {
	bin, err := e.resolveBin()
	if err != nil {
		return "", err
	}
	e.mu.Lock()
	cfg := e.cfg
	e.mu.Unlock()

	args := e.BuildArgs(job, cfg)
	pCtx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(pCtx, bin, args...)
	procutil.ConfigureGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return "", err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}

	rp := &runningProc{cmd: cmd, cancel: cancel}
	e.mu.Lock()
	e.procs[job.ID] = rp
	e.mu.Unlock()

	e.emit(engine.Event{Kind: engine.EventStatus, JobID: job.ID, EngineRef: job.ID, Status: core.StatusActive})

	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer cancel()
		defer func() {
			e.mu.Lock()
			if cur, ok := e.procs[job.ID]; ok && cur == rp {
				delete(e.procs, job.ID)
			}
			e.mu.Unlock()
		}()
		e.scanAndWait(job.ID, rp, stdout)
	}()
	return job.ID, nil
}

func (e *Engine) scanAndWait(jobID string, rp *runningProc, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var files []string
	var lastTitle string
	var lastErrLine string

	for scanner.Scan() {
		line := scanner.Text()
		if p, ok := core.ParseYtDlpProgressLine(line); ok {
			if p.Title != "" {
				lastTitle = p.Title
			}
			e.emit(engine.Event{
				Kind:      engine.EventProgress,
				JobID:     jobID,
				EngineRef: jobID,
				Status:    core.StatusActive,
				Title:     lastTitle,
				Progress: &core.JobProgress{
					TotalBytes:     p.TotalBytes,
					CompletedBytes: p.DownloadedBytes,
					DownloadSpeed:  p.Speed,
					ETASeconds:     p.ETASeconds,
					Progress:       p.Progress,
					PlaylistIndex:  p.PlaylistIndex,
					PlaylistCount:  p.PlaylistCount,
					Connections:    1,
				},
			})
			continue
		}
		if fp, ok := core.ParseYtDlpFileLine(line); ok {
			files = append(files, fp)
			e.emit(engine.Event{Kind: engine.EventFiles, JobID: jobID, Files: append([]string(nil), files...)})
			continue
		}
		if merging, ok := core.ParseYtDlpPostProcessLine(line); ok {
			e.emit(engine.Event{
				Kind:     engine.EventProgress,
				JobID:    jobID,
				Status:   core.StatusActive,
				Progress: &core.JobProgress{IsMerging: merging, Progress: 100},
			})
			continue
		}
		if title, ok := core.ParseYtDlpDestinationTitle(line); ok && lastTitle == "" {
			lastTitle = title
			e.emit(engine.Event{Kind: engine.EventMetadata, JobID: jobID, Title: title})
		}
		clean := core.SanitizeText(strings.TrimSpace(line))
		if clean != "" {
			if strings.HasPrefix(clean, "ERROR:") {
				lastErrLine = clean
			}
			e.emit(engine.Event{Kind: engine.EventLog, JobID: jobID, LogLine: clean})
		}
	}

	waitErr := rp.cmd.Wait()
	if waitErr == nil {
		var title string
		if lastTitle != "" {
			title = lastTitle
		} else if len(files) > 0 {
			title = filepath.Base(files[0])
		}
		e.emit(engine.Event{
			Kind:   engine.EventProgress,
			JobID:  jobID,
			Status: core.StatusCompleted,
			Title:  title,
			Files:  files,
			Progress: &core.JobProgress{
				Progress:  100,
				IsMerging: false,
			},
		})
		return
	}

	e.mu.Lock()
	paused := rp.paused
	e.mu.Unlock()
	if paused {
		e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusPaused})
		return
	}
	if errors.Is(waitErr, context.Canceled) {
		e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusCanceled})
		return
	}
	msg := lastErrLine
	if msg == "" {
		msg = fmt.Sprintf("yt-dlp exited: %v", waitErr)
	}
	e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusFailed, Error: core.SanitizeText(msg)})
}

// Pause escalates SIGINT -> SIGTERM to stop yt-dlp while keeping partial files for resume.
func (e *Engine) Pause(_ context.Context, job core.Job) error {
	e.mu.Lock()
	rp, ok := e.procs[job.ID]
	if ok {
		rp.paused = true
	}
	e.mu.Unlock()
	if !ok || rp.cmd == nil || rp.cmd.Process == nil {
		return nil
	}
	return procutil.SignalGroup(rp.cmd.Process.Pid, syscall.SIGINT)
}

// Resume restarts a paused yt-dlp job (yt-dlp uses --continue automatically).
func (e *Engine) Resume(ctx context.Context, job core.Job, limiter *engine.BandwidthLimiter) (string, error) {
	return e.Submit(ctx, job, limiter)
}

// Cancel terminates the running yt-dlp process group.
func (e *Engine) Cancel(_ context.Context, job core.Job) error {
	e.mu.Lock()
	rp, ok := e.procs[job.ID]
	if ok {
		rp.paused = false
	}
	e.mu.Unlock()
	if !ok || rp.cmd == nil || rp.cmd.Process == nil {
		return nil
	}
	_ = procutil.SignalGroup(rp.cmd.Process.Pid, syscall.SIGTERM)
	rp.cancel()
	return nil
}

package ytdlp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	defaultYtDlpBin           = core.YtDlpBinary
	defaultFFmpegBin          = core.FFmpegBinary
	defaultAria2Bin           = core.Aria2Binary
	probeTimeout              = 30 * time.Second
	maxProbeStdoutBytes       = 16 * 1024 * 1024
	maxProbeStderrBytes       = 8 * 1024
	signalGracePeriod         = 2 * time.Second
	scannerInitBufSize        = 64 * 1024
	scannerMaxBufSize         = 1024 * 1024
	outputTemplate            = "%(title)s.%(ext)s"
	playlistOutputTemplate    = "%(playlist_title,playlist)s/%(title)s.%(ext)s"
	videoStreamOutputTemplate = "%(title)s.fvideo.%(ext)s"
	audioStreamOutputTemplate = "%(title)s.faudio.%(ext)s"
	progressTemplate          = "download:" + core.ProgressPrefix + "%(progress.status)s|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s|%(info.playlist_index)s|%(info.n_entries)s|%(info.title)s"
	printFileTemplate         = "after_move:" + core.FilePrefix + "%(filepath)s"
)

type Callbacks struct {
	OnProgress func(core.YtDlpProgress)
	OnSubfiles func([]core.Subfile)
	OnFile     func(path string)
	OnLog      func(line string)
	OnDone     func(err error, paused bool, canceled bool)
}

type Runner struct {
	ytdlpBin  string
	ffmpegBin string
	aria2Bin  string

	verMu     sync.Mutex
	verCache  map[string]string
	jsOnce    sync.Once
	jsRuntime string
}

func (r *Runner) cachedJSRuntime() string {
	r.jsOnce.Do(func() {
		r.jsRuntime = detectJSRuntime()
	})
	return r.jsRuntime
}

func NewRunner(ytdlpBin, ffmpegBin, aria2Bin string) *Runner {
	if strings.TrimSpace(ytdlpBin) == "" {
		ytdlpBin = defaultYtDlpBin
	}
	if strings.TrimSpace(ffmpegBin) == "" {
		ffmpegBin = defaultFFmpegBin
	}
	if strings.TrimSpace(aria2Bin) == "" {
		aria2Bin = defaultAria2Bin
	}
	return &Runner{
		ytdlpBin:  ytdlpBin,
		ffmpegBin: ffmpegBin,
		aria2Bin:  aria2Bin,
	}
}

func (r *Runner) Start(ctx context.Context, job core.Download, cfg core.Config, aria2BinOK bool, cb Callbacks) (*Handle, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	singleTmpl, videoTmpl, audioTmpl := outputTemplates(job.Media)
	if videoFmt, audioFmt, canSplit := splitDualStreamFormats(job.Media); canSplit {
		if ffmpegPath, ffmpegErr := r.resolveFFmpeg(); ffmpegErr == nil {
			return r.startParallelStreams(ctx, job, cfg, aria2BinOK, videoFmt, audioFmt, videoTmpl, audioTmpl, ffmpegPath, cb)
		}
	}
	return r.startSingle(ctx, job, cfg, aria2BinOK, "", singleTmpl, cb)
}

func spawnScannedProcess(execBin string, execArgs []string, cb Callbacks) (*exec.Cmd, *os.File, chan struct{}, error) {
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create output pipe: %w", err)
	}
	cmd := exec.Command(execBin, execArgs...)
	cmd.Stdout = pw
	cmd.Stderr = pw
	procutil.ConfigureGroup(cmd)
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return nil, nil, nil, err
	}
	_ = pw.Close()
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		defer func() {
			_ = pr.Close()
		}()
		scanOutput(pr, cb)
	}()
	return cmd, pr, readerDone, nil
}

func waitScannedProcess(cmd *exec.Cmd, pr *os.File, readerDone chan struct{}) error {
	waitErr := cmd.Wait()
	timer := time.NewTimer(signalGracePeriod)
	defer timer.Stop()
	select {
	case <-readerDone:
	case <-timer.C:
		_ = procutil.SignalGroup(cmd.Process.Pid, syscall.SIGKILL)
		_ = pr.Close()
		<-readerDone
	}
	return waitErr
}

func (r *Runner) startSingle(ctx context.Context, job core.Download, cfg core.Config, aria2BinOK bool, formatOverride string, outputOverride string, cb Callbacks) (*Handle, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	args, err := r.buildArgsWithFormat(job, cfg, aria2BinOK, formatOverride, outputOverride)
	if err != nil {
		return nil, err
	}

	binPath, prefixArgs, err := r.resolveYtDlp()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp binary not found: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var sawAria2Exit22 atomic.Bool
	wrappedCB := cb
	if job.Media.UseAria2Downloader && aria2BinOK {
		wrappedCB.OnLog = func(line string) {
			if isAria2Exit22(line) {
				sawAria2Exit22.Store(true)
			}
			if cb.OnLog != nil {
				cb.OnLog(line)
			}
		}
	}

	execBin := binPath
	execArgs := slices.Concat(prefixArgs, args)
	if len(prefixArgs) == 0 && job.Media.UseAria2Downloader && aria2BinOK {
		if stdbufPath, lookErr := procutil.LookPath("stdbuf"); lookErr == nil {
			execBin = stdbufPath
			execArgs = append([]string{"-oL", binPath}, args...)
		}
	}

	cmd, pr, readerDone, err := spawnScannedProcess(execBin, execArgs, wrappedCB)
	if err != nil {
		return nil, fmt.Errorf("start yt-dlp: %w", err)
	}

	h := &Handle{
		pgid:   cmd.Process.Pid,
		exited: make(chan struct{}),
		done:   make(chan struct{}),
	}

	go func() {
		waitErr := waitScannedProcess(cmd, pr, readerDone)

		h.mu.Lock()
		paused := h.paused
		canceled := h.canceled
		h.mu.Unlock()

		if waitErr != nil && !paused && !canceled && job.Media.UseAria2Downloader && aria2BinOK && sawAria2Exit22.Load() && ctx.Err() == nil {
			waitErr = r.retryWithoutAria2(ctx, h, binPath, prefixArgs, job, cfg, formatOverride, outputOverride, cb, waitErr)
		}

		h.mu.Lock()
		h.finished = true
		h.waitErr = waitErr
		paused = h.paused
		canceled = h.canceled
		h.mu.Unlock()

		close(h.exited)
		if cb.OnDone != nil {
			cb.OnDone(waitErr, paused, canceled)
		}
		close(h.done)
	}()

	if ctx.Done() != nil {
		go func() {
			select {
			case <-ctx.Done():
				h.mu.Lock()
				skip := h.finished || h.paused
				h.mu.Unlock()
				if skip {
					return
				}
				_ = h.Cancel()
			case <-h.exited:
			}
		}()
	}

	return h, nil
}

func (r *Runner) retryWithoutAria2(
	ctx context.Context,
	h *Handle,
	binPath string,
	prefixArgs []string,
	job core.Download,
	cfg core.Config,
	formatOverride string,
	outputOverride string,
	cb Callbacks,
	origErr error,
) error {
	if cb.OnLog != nil {
		cb.OnLog("aria2c exited with code 22; retrying with built-in yt-dlp downloader")
	}
	fallbackJob := job
	fallbackJob.Media.UseAria2Downloader = false
	fbArgs, fbErr := r.buildArgsWithFormat(fallbackJob, cfg, false, formatOverride, outputOverride)
	if fbErr != nil {
		return origErr
	}
	fbExecBin := binPath
	fbExecArgs := slices.Concat(prefixArgs, fbArgs)
	if len(prefixArgs) == 0 {
		if stdbufPath, lookErr := procutil.LookPath("stdbuf"); lookErr == nil {
			fbExecBin = stdbufPath
			fbExecArgs = append([]string{"-oL", binPath}, fbArgs...)
		}
	}
	fbCmd, fbPR, fbReaderDone, startErr := spawnScannedProcess(fbExecBin, fbExecArgs, cb)
	if startErr != nil {
		return origErr
	}

	h.mu.Lock()
	stopped := h.paused || h.canceled || ctx.Err() != nil
	if !stopped {
		h.pgid = fbCmd.Process.Pid
	}
	h.mu.Unlock()

	if stopped {
		_ = procutil.SignalGroup(fbCmd.Process.Pid, syscall.SIGKILL)
		_ = waitScannedProcess(fbCmd, fbPR, fbReaderDone)
		return origErr
	}
	return waitScannedProcess(fbCmd, fbPR, fbReaderDone)
}

func waitWithContextCancel(ctx context.Context, cmd *exec.Cmd) error {
	pgid := cmd.Process.Pid
	waitDone := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			procutil.TerminateGroup(pgid, waitDone, signalGracePeriod, syscall.SIGTERM, syscall.SIGKILL)
		case <-waitDone:
		}
	}()

	waitErr := cmd.Wait()
	close(waitDone)
	<-watcherDone
	return waitErr
}

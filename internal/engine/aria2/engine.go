package aria2

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	shutdownGraceWait  = 2 * time.Second
	activePollInterval = 500 * time.Millisecond
)

type rawStatus struct {
	GID             string    `json:"gid"`
	Status          string    `json:"status"`
	TotalLength     string    `json:"totalLength"`
	CompletedLength string    `json:"completedLength"`
	DownloadSpeed   string    `json:"downloadSpeed"`
	UploadSpeed     string    `json:"uploadSpeed"`
	Connections     string    `json:"connections"`
	NumSeeders      string    `json:"numSeeders"`
	ErrorMessage    string    `json:"errorMessage"`
	Dir             string    `json:"dir"`
	FollowedBy      []string  `json:"followedBy"`
	Files           []rawFile `json:"files"`
	BitTorrent      struct {
		Info struct {
			Name string `json:"name"`
		} `json:"info"`
	} `json:"bittorrent"`
}

type rawFile struct {
	Path            string `json:"path"`
	Length          string `json:"length"`
	CompletedLength string `json:"completedLength"`
}

// Engine implements engine.Engine backed by managed or external aria2c over WebSocket JSON-RPC.
type Engine struct {
	binPath     string
	sessionPath string
	events      chan engine.Event

	mu         sync.Mutex
	cfg        core.Config
	external   bool
	cmd        *exec.Cmd
	confPath   string
	client     *Client
	refToJobID map[string]string
	activeRefs map[string]struct{}
	pollCancel context.CancelFunc
	pollWake   chan struct{}
	health     core.EngineStatus
	started    bool
}

// NewEngine constructs an aria2 Engine. Empty binPath resolves aria2c via DLBITS_ARIA2_BIN or PATH.
func NewEngine(binPath, sessionPath string) *Engine {
	return &Engine{
		binPath:     strings.TrimSpace(binPath),
		sessionPath: strings.TrimSpace(sessionPath),
		events:      make(chan engine.Event, 256),
		refToJobID:  make(map[string]string),
		activeRefs:  make(map[string]struct{}),
		pollWake:    make(chan struct{}, 1),
	}
}

func (e *Engine) Name() core.Engine           { return core.EngineAria2 }
func (e *Engine) Events() <-chan engine.Event { return e.events }

func (e *Engine) resolveBin() (string, error) {
	if e.binPath != "" {
		return e.binPath, nil
	}
	if envBin := strings.TrimSpace(os.Getenv("DLBITS_ARIA2_BIN")); envBin != "" {
		return envBin, nil
	}
	return procutil.LookPath("aria2c")
}

func (e *Engine) emit(ev engine.Event) {
	ev.Engine = core.EngineAria2
	if ev.Time.IsZero() {
		ev.Time = time.Now().UTC()
	}
	select {
	case e.events <- ev:
	default:
	}
}

// Start initializes health and attaches to an external aria2c RPC endpoint if configured.
// Managed aria2c processes are started lazily on first Submit to keep idle resource use at zero.
func (e *Engine) Start(ctx context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	e.started = true
	extURL := strings.TrimSpace(cfg.Aria2.ExternalRPCURL)
	e.external = extURL != ""
	e.mu.Unlock()

	if extURL != "" {
		return e.attachExternal(ctx, extURL, cfg.Aria2.ExternalRPCSecret)
	}
	st := e.probeBinary(ctx)
	e.mu.Lock()
	e.health = st
	e.mu.Unlock()
	e.emit(engine.Event{Kind: engine.EventHealthChanged, Health: &st})
	return nil
}

func (e *Engine) probeBinary(ctx context.Context) core.EngineStatus {
	bin, err := e.resolveBin()
	if err != nil {
		return core.EngineStatus{Available: false, Message: "aria2c not found"}
	}
	vCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(vCtx, bin, "--version").Output()
	if err != nil {
		return core.EngineStatus{Available: true, Message: "ready"}
	}
	first := strings.SplitN(string(out), "\n", 2)[0]
	return core.EngineStatus{Available: true, Version: strings.TrimSpace(first), Message: "ready"}
}

func (e *Engine) attachExternal(ctx context.Context, rpcURL, secret string) error {
	cli := NewClient(rpcURL, secret, e.handleWSNotification)
	var ver struct {
		Version string `json:"version"`
	}
	if err := cli.Call(ctx, "aria2.getVersion", nil, &ver); err != nil {
		st := core.EngineStatus{Available: false, External: true, Message: err.Error()}
		e.mu.Lock()
		e.health = st
		e.mu.Unlock()
		e.emit(engine.Event{Kind: engine.EventHealthChanged, Health: &st})
		return err
	}
	_ = cli.ConnectWS(ctx)
	st := core.EngineStatus{Available: true, External: true, Version: ver.Version, Message: "connected to external aria2"}
	e.mu.Lock()
	e.client = cli
	e.health = st
	e.mu.Unlock()
	e.emit(engine.Event{Kind: engine.EventHealthChanged, Health: &st})
	e.startPoller(ctx)
	return nil
}

func (e *Engine) ensureManagedStarted(ctx context.Context) (*Client, error) {
	e.mu.Lock()
	if e.client != nil {
		cli := e.client
		e.mu.Unlock()
		return cli, nil
	}
	cfg := e.cfg
	e.mu.Unlock()

	bin, err := e.resolveBin()
	if err != nil {
		return nil, err
	}
	secret, err := generateRPCSecret()
	if err != nil {
		return nil, err
	}
	confPath, err := writeStartConf(secret)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		port, pErr := reserveLocalPort()
		if pErr != nil {
			lastErr = pErr
			continue
		}
		args := buildStartArgs(cfg, e.sessionPath, port, confPath)
		cmd := exec.Command(bin, args...)
		procutil.ConfigureGroup(cmd)
		if err := cmd.Start(); err != nil {
			lastErr = err
			continue
		}
		endpoint := fmt.Sprintf("http://127.0.0.1:%d/jsonrpc", port)
		cli := NewClient(endpoint, secret, e.handleWSNotification)
		if err := waitRPCReady(ctx, cli); err != nil {
			_ = procutil.SignalGroup(cmd.Process.Pid, syscall.SIGTERM)
			_ = cmd.Wait()
			lastErr = err
			continue
		}
		_ = cli.ConnectWS(ctx)
		e.mu.Lock()
		e.cmd = cmd
		e.confPath = confPath
		e.client = cli
		e.health = core.EngineStatus{Available: true, Message: "running"}
		e.mu.Unlock()
		e.startPoller(context.Background())
		return cli, nil
	}
	_ = os.Remove(confPath)
	return nil, fmt.Errorf("start managed aria2c: %w", lastErr)
}

func waitRPCReady(ctx context.Context, cli *Client) error {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		pCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		err := cli.Call(pCtx, "aria2.getVersion", nil, nil)
		cancel()
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return errors.New("timed out waiting for aria2c RPC")
}

// Shutdown gracefully stops managed aria2c (2s grace window before SIGTERM/SIGKILL).
// External aria2c daemons are never terminated.
func (e *Engine) Shutdown(ctx context.Context) error {
	e.mu.Lock()
	cancelPoll := e.pollCancel
	e.pollCancel = nil
	cli := e.client
	e.client = nil
	cmd := e.cmd
	e.cmd = nil
	confPath := e.confPath
	e.confPath = ""
	external := e.external
	e.mu.Unlock()

	if cancelPoll != nil {
		cancelPoll()
	}
	if cli != nil {
		if !external && cmd != nil {
			sCtx, cancel := context.WithTimeout(ctx, shutdownGraceWait)
			_ = cli.Call(sCtx, "aria2.saveSession", nil, nil)
			_ = cli.Call(sCtx, "aria2.shutdown", nil, nil)
			cancel()
		}
		cli.Close()
	}
	if cmd != nil && cmd.Process != nil {
		done := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(shutdownGraceWait):
			_ = procutil.SignalGroup(cmd.Process.Pid, syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(500 * time.Millisecond):
				_ = procutil.SignalGroup(cmd.Process.Pid, syscall.SIGKILL)
				<-done
			}
		}
	}
	if confPath != "" {
		_ = os.Remove(confPath)
	}
	return nil
}

// ApplyConfig updates live aria2 global options when running.
func (e *Engine) ApplyConfig(ctx context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	cli := e.client
	external := e.external
	e.mu.Unlock()
	if cli == nil || external {
		return nil
	}
	opts := BuildGlobalOptions(cfg)
	return cli.Call(ctx, "aria2.changeGlobalOption", []any{opts}, nil)
}

// Health returns the cached availability status of aria2.
func (e *Engine) Health(_ context.Context) core.EngineStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.health
}

// Submit submits a URL, magnet, local/remote .torrent, or metalink job to aria2.
func (e *Engine) Submit(ctx context.Context, job core.Job, _ *engine.BandwidthLimiter) (string, error) {
	cli, err := e.ensureManagedStarted(ctx)
	if err != nil {
		return "", err
	}
	opts := map[string]string{}
	if strings.TrimSpace(job.Spec.Dir) != "" {
		opts["dir"] = strings.TrimSpace(job.Spec.Dir)
	}
	if name := strings.TrimSpace(job.Spec.OutputName); name != "" && job.Spec.SourceKind == core.SourceHTTP {
		opts["out"] = name
	}

	var gid string
	switch job.Spec.SourceKind {
	case core.SourceTorrentFile:
		var data []byte
		if strings.HasPrefix(strings.ToLower(job.Spec.Source), "http://") || strings.HasPrefix(strings.ToLower(job.Spec.Source), "https://") {
			data, err = fetchRemoteFile(ctx, job.Spec.Source, 16<<20)
		} else {
			data, err = readBoundedFile(job.Spec.Source, 16<<20)
		}
		if err != nil {
			return "", err
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		err = cli.Call(ctx, "aria2.addTorrent", []any{encoded, []string{}, opts}, &gid)
	case core.SourceMetalinkFile:
		var data []byte
		if strings.HasPrefix(strings.ToLower(job.Spec.Source), "http://") || strings.HasPrefix(strings.ToLower(job.Spec.Source), "https://") {
			data, err = fetchRemoteFile(ctx, job.Spec.Source, 16<<20)
		} else {
			data, err = readBoundedFile(job.Spec.Source, 16<<20)
		}
		if err != nil {
			return "", err
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		var gids []string
		err = cli.Call(ctx, "aria2.addMetalink", []any{encoded, opts}, &gids)
		if err == nil && len(gids) > 0 {
			gid = gids[0]
		}
	default:
		err = cli.Call(ctx, "aria2.addUri", []any{[]string{job.Spec.Source}, opts}, &gid)
	}
	if err != nil {
		return "", err
	}

	e.mu.Lock()
	e.refToJobID[gid] = job.ID
	e.activeRefs[gid] = struct{}{}
	e.mu.Unlock()
	e.wakePoller()
	return gid, nil
}

func fetchRemoteFile(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	cli := &http.Client{Timeout: 15 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("fetch %s: HTTP %d", rawURL, resp.StatusCode)
	}
	data, overflow, err := readBounded(resp.Body, maxBytes)
	if err != nil {
		return nil, err
	}
	if overflow {
		return nil, fmt.Errorf("remote file exceeded %d bytes", maxBytes)
	}
	return data, nil
}

// Pause pauses an aria2 job by its EngineRef GID.
func (e *Engine) Pause(ctx context.Context, job core.Job) error {
	e.mu.Lock()
	cli := e.client
	e.mu.Unlock()
	if cli == nil || job.EngineRef == "" {
		return nil
	}
	return cli.Call(ctx, "aria2.pause", []any{job.EngineRef}, nil)
}

// Resume unpauses an existing GID or resubmits when aria2 no longer tracks the GID.
func (e *Engine) Resume(ctx context.Context, job core.Job, limiter *engine.BandwidthLimiter) (string, error) {
	e.mu.Lock()
	cli := e.client
	e.mu.Unlock()
	if cli == nil || job.EngineRef == "" {
		return e.Submit(ctx, job, limiter)
	}
	err := cli.Call(ctx, "aria2.unpause", []any{job.EngineRef}, nil)
	if errors.Is(err, ErrNotFound) {
		return e.Submit(ctx, job, limiter)
	}
	if err != nil {
		return job.EngineRef, err
	}
	e.mu.Lock()
	e.refToJobID[job.EngineRef] = job.ID
	e.activeRefs[job.EngineRef] = struct{}{}
	e.mu.Unlock()
	e.wakePoller()
	return job.EngineRef, nil
}

// Cancel forcefully removes a job from aria2.
func (e *Engine) Cancel(ctx context.Context, job core.Job) error {
	e.mu.Lock()
	cli := e.client
	delete(e.activeRefs, job.EngineRef)
	e.mu.Unlock()
	if cli == nil || job.EngineRef == "" {
		return nil
	}
	err := cli.Call(ctx, "aria2.forceRemove", []any{job.EngineRef}, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (e *Engine) handleWSNotification(method, gid string) {
	e.mu.Lock()
	jobID := e.refToJobID[gid]
	e.mu.Unlock()
	if gid == "" {
		return
	}
	switch method {
	case "aria2.onDownloadStart":
		e.mu.Lock()
		e.activeRefs[gid] = struct{}{}
		e.mu.Unlock()
		e.wakePoller()
		if jobID != "" {
			e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, EngineRef: gid, Status: core.StatusActive})
		}
	case "aria2.onDownloadPause":
		e.mu.Lock()
		delete(e.activeRefs, gid)
		e.mu.Unlock()
		if jobID != "" {
			e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, EngineRef: gid, Status: core.StatusPaused})
		}
	case "aria2.onDownloadStop":
		e.mu.Lock()
		delete(e.activeRefs, gid)
		e.mu.Unlock()
		if jobID != "" {
			e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, EngineRef: gid, Status: core.StatusCanceled})
		}
	case "aria2.onDownloadComplete", "aria2.onBtDownloadComplete", "aria2.onDownloadError":
		e.wakePoller()
		_ = e.pollOnce(context.Background(), []string{gid})
	}
}

func (e *Engine) startPoller(parent context.Context) {
	e.mu.Lock()
	if e.pollCancel != nil {
		e.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	e.pollCancel = cancel
	e.mu.Unlock()

	go func() {
		ticker := time.NewTicker(activePollInterval)
		defer ticker.Stop()
		for {
			e.mu.Lock()
			refs := make([]string, 0, len(e.activeRefs))
			for ref := range e.activeRefs {
				refs = append(refs, ref)
			}
			e.mu.Unlock()

			// Zero idle polling: only issue system.multicall while active refs exist.
			if len(refs) > 0 {
				_ = e.pollOnce(ctx, refs)
			}
			select {
			case <-ctx.Done():
				return
			case <-e.pollWake:
			case <-ticker.C:
			}
		}
	}()
}

func (e *Engine) wakePoller() {
	select {
	case e.pollWake <- struct{}{}:
	default:
	}
}

func (e *Engine) pollOnce(ctx context.Context, refs []string) error {
	e.mu.Lock()
	cli := e.client
	e.mu.Unlock()
	if cli == nil || len(refs) == 0 {
		return nil
	}
	calls := make([]map[string]any, len(refs))
	for i, ref := range refs {
		calls[i] = map[string]any{
			"methodName": "aria2.tellStatus",
			"params":     []any{ref},
		}
	}
	pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	results, err := cli.Multicall(pCtx, calls)
	if err != nil {
		return err
	}
	for i, raw := range results {
		var wrapper []rawStatus
		if json.Unmarshal(raw, &wrapper) != nil || len(wrapper) == 0 {
			continue
		}
		e.handleStatus(refs[i], wrapper[0])
	}
	return nil
}

func (e *Engine) handleStatus(gid string, rs rawStatus) {
	e.mu.Lock()
	jobID := e.refToJobID[gid]
	e.mu.Unlock()
	if jobID == "" {
		return
	}

	if len(rs.FollowedBy) > 0 {
		newGID := rs.FollowedBy[0]
		e.mu.Lock()
		delete(e.activeRefs, gid)
		e.refToJobID[newGID] = jobID
		e.activeRefs[newGID] = struct{}{}
		e.mu.Unlock()
		e.emit(engine.Event{
			Kind:      engine.EventRefChanged,
			JobID:     jobID,
			EngineRef: gid,
			NewRef:    newGID,
		})
		return
	}

	total := parseInt64(rs.TotalLength)
	completed := parseInt64(rs.CompletedLength)
	dlSpeed := parseInt64(rs.DownloadSpeed)
	ulSpeed := parseInt64(rs.UploadSpeed)
	conns := int(parseInt64(rs.Connections))
	seeders := int(parseInt64(rs.NumSeeders))
	var pct float64
	if total > 0 {
		pct = core.ClampProgress((float64(completed) / float64(total)) * 100.0)
	}
	var eta int64
	if dlSpeed > 0 && total > completed {
		eta = (total - completed) / dlSpeed
	}
	status := mapAria2Status(rs.Status)
	var files []string
	var subfiles []core.Subfile
	for i, f := range rs.Files {
		if f.Path != "" {
			files = append(files, f.Path)
			ft := parseInt64(f.Length)
			fc := parseInt64(f.CompletedLength)
			var fp float64
			if ft > 0 {
				fp = core.ClampProgress((float64(fc) / float64(ft)) * 100.0)
			}
			subfiles = append(subfiles, core.Subfile{
				ID:             strconv.Itoa(i),
				Title:          filepath.Base(f.Path),
				TotalBytes:     ft,
				CompletedBytes: fc,
				Progress:       fp,
				Status:         status,
			})
		}
	}
	title := strings.TrimSpace(rs.BitTorrent.Info.Name)
	if title == "" && len(files) > 0 {
		title = filepath.Base(files[0])
	}
	if status.IsTerminal() || status == core.StatusPaused {
		e.mu.Lock()
		delete(e.activeRefs, gid)
		e.mu.Unlock()
	}
	e.emit(engine.Event{
		Kind:      engine.EventProgress,
		JobID:     jobID,
		EngineRef: gid,
		Status:    status,
		Title:     core.SanitizeText(title),
		Files:     files,
		Error:     core.SanitizeText(rs.ErrorMessage),
		Progress: &core.JobProgress{
			TotalBytes:     total,
			CompletedBytes: completed,
			DownloadSpeed:  dlSpeed,
			UploadSpeed:    ulSpeed,
			ETASeconds:     eta,
			Progress:       pct,
			Connections:    conns,
			Seeders:        seeders,
			Subfiles:       subfiles,
		},
	})
}

func mapAria2Status(raw string) core.Status {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "active":
		return core.StatusActive
	case "waiting":
		return core.StatusQueued
	case "paused":
		return core.StatusPaused
	case "complete":
		return core.StatusCompleted
	case "error":
		return core.StatusFailed
	case "removed":
		return core.StatusCanceled
	default:
		return core.StatusQueued
	}
}

func parseInt64(s string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

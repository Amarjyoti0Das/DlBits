package aria2

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	externalProbeTimeout  = 5 * time.Second
	managedReadyTimeout   = 5 * time.Second
	managedPollInterval   = 100 * time.Millisecond
	managedProbeTimeout   = 500 * time.Millisecond
	managedLaunchAttempts = 3
	shutdownRPCTimeout    = 1 * time.Second
	shutdownGraceWait     = 150 * time.Millisecond
	shutdownTermWait      = 150 * time.Millisecond
	stderrTailLimitBytes  = core.WatcherMaxLineBytes
)

type Daemon struct {
	mu          sync.Mutex
	binaryPath  string
	external    bool
	starting    bool
	detaching   bool
	detachDone  chan struct{}
	startDone   chan struct{}
	startCancel context.CancelFunc
	cmd         *exec.Cmd
	pgid        int
	waitDone    chan struct{}
	client      *Client
	endpoint    string
	secret      string
	version     string
	versionSig  string
}

func NewDaemon(binaryPath string) *Daemon {
	resolved := strings.TrimSpace(binaryPath)
	if resolved == "" {
		if envBin := strings.TrimSpace(os.Getenv("DLBITS_ARIA2_BIN")); envBin != "" {
			if info, err := os.Stat(envBin); err == nil && !info.IsDir() {
				resolved = envBin
			}
		}
	}
	if resolved == "" {
		if found, err := procutil.LookPath(core.Aria2Binary); err == nil {
			resolved = found
		}
	}
	return &Daemon{binaryPath: resolved}
}

func (d *Daemon) IsExternal() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.external
}

func (d *Daemon) Version() string {
	d.mu.Lock()
	bin := d.binaryPath
	cachedVer := d.version
	cachedSig := d.versionSig
	d.mu.Unlock()
	if bin == "" {
		bin = core.Aria2Binary
	}
	resolved, err := procutil.LookPath(bin)
	if err != nil {
		return ""
	}
	sig := ""
	if info, statErr := os.Stat(resolved); statErr == nil {
		sig = fmt.Sprintf("%s:%d:%d", resolved, info.Size(), info.ModTime().UnixNano())
	}
	if cachedVer != "" && sig != "" && sig == cachedSig {
		return cachedVer
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, resolved, "--version").Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	ver := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "aria2 version "))
	if ver == "" {
		return ""
	}
	clean := core.SanitizeText(ver)
	d.mu.Lock()
	d.version = clean
	d.versionSig = sig
	d.mu.Unlock()
	return clean
}

func (d *Daemon) Start(ctx context.Context, cfg core.Config, sessionPath string) (*Client, core.EngineHealth, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	existingClient, existingHealth, startCtx, startCancel, startDone, bin, err := d.beginStart(ctx, cfg)
	if err != nil || existingClient != nil {
		return existingClient, existingHealth, err
	}

	defer func() {
		startCancel()
		d.mu.Lock()
		d.starting = false
		d.startCancel = nil
		if d.startDone == startDone {
			d.startDone = nil
		}
		d.mu.Unlock()
		close(startDone)
	}()

	if extURL := strings.TrimSpace(cfg.ExternalRPCURL); extURL != "" {
		return d.startExternal(startCtx, extURL, cfg.ExternalRPCSecret)
	}
	return d.startManaged(startCtx, bin, cfg, strings.TrimSpace(sessionPath))
}

func (d *Daemon) beginStart(ctx context.Context, cfg core.Config) (*Client, core.EngineHealth, context.Context, context.CancelFunc, chan struct{}, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cmd != nil && d.waitDone != nil && procutil.IsClosed(d.waitDone) {
		d.cmd = nil
		d.pgid = 0
		d.waitDone = nil
		d.client = nil
	}
	if d.starting {
		return nil, core.EngineHealth{Aria2Available: false}, nil, nil, nil, "", errors.New("aria2 daemon already starting")
	}
	if d.detaching {
		return nil, core.EngineHealth{Aria2Available: false}, nil, nil, nil, "", errors.New("aria2 daemon detaching")
	}
	if d.cmd != nil && d.waitDone != nil {
		client := d.client
		ver := d.version
		running := client != nil && d.endpoint != "" && d.secret != ""
		externalRequested := strings.TrimSpace(cfg.ExternalRPCURL) != ""
		if running && !externalRequested {
			if ver == "" {
				ver = "ok"
			}
			return client, core.EngineHealth{Aria2Available: true, Aria2External: false, Aria2Message: ver}, nil, nil, nil, "", nil
		}
		return nil, core.EngineHealth{Aria2Available: false}, nil, nil, nil, "", errors.New("aria2 daemon already running or starting")
	}
	startCtx, startCancel := context.WithCancel(ctx)
	startDone := make(chan struct{})
	d.starting = true
	d.startCancel = startCancel
	d.startDone = startDone
	return nil, core.EngineHealth{}, startCtx, startCancel, startDone, d.binaryPath, nil
}

func (d *Daemon) startManaged(startCtx context.Context, bin string, cfg core.Config, sessionPath string) (*Client, core.EngineHealth, error) {
	if bin == "" {
		bin = core.Aria2Binary
	}
	resolvedBin, err := procutil.LookPath(bin)
	if err != nil {
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  false,
			Aria2Message:   core.Aria2Binary + " binary not found",
		}, nil
	}

	secret, err := generateRPCSecret()
	if err != nil {
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  false,
			Aria2Message:   core.SanitizeText(err.Error()),
		}, err
	}

	var lastErr error
	for attempt := 1; attempt <= managedLaunchAttempts; attempt++ {
		client, ver, retryable, startErr := d.startManagedAttempt(startCtx, resolvedBin, cfg, sessionPath, secret)
		if startErr == nil {
			cleanVer := core.SanitizeText(ver)
			sig := ""
			if info, statErr := os.Stat(resolvedBin); statErr == nil {
				sig = fmt.Sprintf("%s:%d:%d", resolvedBin, info.Size(), info.ModTime().UnixNano())
			}
			d.mu.Lock()
			d.version = cleanVer
			if sig != "" {
				d.versionSig = sig
			}
			d.mu.Unlock()
			return client, core.EngineHealth{
				Aria2Available: true,
				Aria2External:  false,
				Aria2Message:   cleanVer,
			}, nil
		}
		lastErr = startErr
		if !retryable || startCtx.Err() != nil {
			break
		}
	}

	return nil, core.EngineHealth{
		Aria2Available: false,
		Aria2External:  false,
		Aria2Message:   core.SanitizeText(lastErr.Error()),
	}, lastErr
}

func (d *Daemon) startExternal(ctx context.Context, extURL, secret string) (*Client, core.EngineHealth, error) {
	client := NewClient(extURL, secret, nil)
	probeCtx, cancel := context.WithTimeout(ctx, externalProbeTimeout)
	defer cancel()

	ver, err := client.GetVersion(probeCtx)
	if err != nil {
		d.mu.Lock()
		d.external = false
		d.client = nil
		d.mu.Unlock()
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  true,
			Aria2Message:   core.SanitizeText(err.Error()),
		}, err
	}
	if ctx.Err() != nil {
		d.mu.Lock()
		d.external = false
		d.client = nil
		d.mu.Unlock()
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  true,
			Aria2Message:   core.SanitizeText(ctx.Err().Error()),
		}, ctx.Err()
	}

	cleanVer := core.SanitizeText(ver)
	d.mu.Lock()
	d.external = true
	d.client = client
	d.version = cleanVer
	d.versionSig = ""
	d.mu.Unlock()

	return client, core.EngineHealth{
		Aria2Available: true,
		Aria2External:  true,
		Aria2Message:   cleanVer,
	}, nil
}

func (d *Daemon) startManagedAttempt(ctx context.Context, resolvedBin string, cfg core.Config, sessionPath, secret string) (*Client, string, bool, error) {
	if ctx.Err() != nil {
		return nil, "", false, ctx.Err()
	}

	port, err := reserveLocalPort()
	if err != nil {
		return nil, "", false, fmt.Errorf("allocate aria2 rpc port: %w", err)
	}

	confPath, err := writeStartConf(secret)
	if err != nil {
		return nil, "", false, fmt.Errorf("write aria2 config: %w", err)
	}
	defer func() {
		_ = os.Remove(confPath)
	}()

	args := buildStartArgs(cfg, sessionPath, port, confPath)
	cmd := exec.Command(resolvedBin, args...)
	procutil.ConfigureGroup(cmd)
	stderrBuf := procutil.NewTailBuffer(stderrTailLimitBytes)
	cmd.Stdout = io.Discard
	cmd.Stderr = stderrBuf
	cmd.WaitDelay = shutdownTermWait

	if err := cmd.Start(); err != nil {
		return nil, "", false, fmt.Errorf("start aria2c: %w", err)
	}

	pgid := cmd.Process.Pid
	waitDone := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = cmd.Wait()
		close(waitDone)
	}()

	endpoint := fmt.Sprintf("http://127.0.0.1:%d/jsonrpc", port)
	client := NewClient(endpoint, secret, nil)
	ready := false
	defer func() {
		if !ready {
			procutil.TerminateGroup(pgid, waitDone, shutdownTermWait, syscall.SIGTERM, syscall.SIGKILL)
		}
	}()

	ver, retryable, waitReadyErr := waitForAria2Ready(ctx, client, waitDone, &waitErr, stderrBuf, secret)
	if waitReadyErr != nil {
		return nil, "", retryable, waitReadyErr
	}
	d.mu.Lock()
	d.external = false
	d.cmd = cmd
	d.pgid = pgid
	d.waitDone = waitDone
	d.client = client
	d.endpoint = endpoint
	d.secret = secret
	d.mu.Unlock()
	ready = true
	return client, ver, false, nil
}

func waitForAria2Ready(ctx context.Context, client *Client, waitDone <-chan struct{}, waitErr *error, stderrBuf *procutil.TailBuffer, secret string) (string, bool, error) {
	deadline := time.Now().Add(managedReadyTimeout)
	for {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		select {
		case <-waitDone:
			return "", true, formatEarlyExitError(*waitErr, stderrBuf.String(), secret)
		default:
		}
		if time.Now().After(deadline) {
			return "", false, formatReadyTimeoutError(stderrBuf.String(), secret, nil)
		}
		probeTimeout := managedProbeTimeout
		if remaining := time.Until(deadline); remaining > 0 && remaining < probeTimeout {
			probeTimeout = remaining
		}
		probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
		ver, probeErr := client.GetVersion(probeCtx)
		cancel()
		if probeErr == nil {
			if ctx.Err() != nil {
				return "", false, ctx.Err()
			}
			return ver, false, nil
		}
		if time.Now().After(deadline) {
			return "", false, formatReadyTimeoutError(stderrBuf.String(), secret, probeErr)
		}
		timer := time.NewTimer(managedPollInterval)
		select {
		case <-waitDone:
			timer.Stop()
			return "", true, formatEarlyExitError(*waitErr, stderrBuf.String(), secret)
		case <-ctx.Done():
			timer.Stop()
			return "", false, ctx.Err()
		case <-timer.C:
		}
	}
}

func formatReadyTimeoutError(tail, secret string, probeErr error) error {
	clean := redactStderr(tail, secret)
	if clean != "" {
		return fmt.Errorf("aria2c rpc did not become ready: %s", clean)
	}
	if probeErr != nil {
		return fmt.Errorf("aria2c rpc did not become ready: %w", probeErr)
	}
	return errors.New("aria2c rpc did not become ready in time")
}

func redactStderr(tail, secret string) string {
	if tail == "" {
		return ""
	}
	if secret != "" {
		tail = strings.ReplaceAll(tail, secret, "[redacted]")
	}
	return core.SanitizeText(tail)
}

func formatEarlyExitError(exitErr error, tail, secret string) error {
	clean := redactStderr(tail, secret)
	if clean != "" {
		return errors.New(core.SanitizeText(fmt.Sprintf("aria2c exited early (%v): %s", exitErr, clean)))
	}
	return errors.New(core.SanitizeText(fmt.Sprintf("aria2c exited early: %v", exitErr)))
}

func (d *Daemon) Shutdown(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	d.mu.Lock()
	var waitStart <-chan struct{}
	if d.starting {
		if d.startCancel != nil {
			d.startCancel()
		}
		waitStart = d.startDone
	}
	waitDetach := d.detachDone
	d.mu.Unlock()

	if waitStart != nil {
		select {
		case <-waitStart:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if waitDetach != nil {
		select {
		case <-waitDetach:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	d.mu.Lock()
	if d.external {
		d.external = false
		d.client = nil
		d.endpoint = ""
		d.secret = ""
		d.mu.Unlock()
		return nil
	}
	if d.cmd == nil || d.waitDone == nil {
		d.mu.Unlock()
		return nil
	}
	client := d.client
	pgid := d.pgid
	waitDone := d.waitDone
	d.cmd = nil
	d.client = nil
	d.pgid = 0
	d.waitDone = nil
	d.endpoint = ""
	d.secret = ""
	d.mu.Unlock()

	if procutil.IsClosed(waitDone) {
		return nil
	}

	var errs []error
	if client != nil {
		errs = append(errs, saveAndShutdown(ctx, client))
	}

	if procutil.WaitDone(waitDone, shutdownGraceWait) {
		return errors.Join(errs...)
	}

	procutil.TerminateGroup(pgid, waitDone, shutdownTermWait, syscall.SIGTERM, syscall.SIGKILL)
	if !procutil.WaitDone(waitDone, shutdownTermWait) {
		errs = append(errs, errors.New("aria2 daemon did not exit after forced shutdown"))
	}
	return errors.Join(errs...)
}

func saveAndShutdown(ctx context.Context, client *Client) error {
	if client == nil {
		return nil
	}
	saveCtx, saveCancel := context.WithTimeout(ctx, shutdownRPCTimeout)
	saveErr := client.SaveSession(saveCtx)
	saveCancel()

	shutCtx, shutCancel := context.WithTimeout(ctx, shutdownRPCTimeout)
	shutErr := client.ForceShutdown(shutCtx)
	shutCancel()
	return errors.Join(saveErr, shutErr)
}

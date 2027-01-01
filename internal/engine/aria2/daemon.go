package aria2

import (
	"context"
	"errors"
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
	versionProbeTimeout   = 2 * time.Second
	fallbackVersionText   = "ok"
	shutdownRPCTimeout    = 1 * time.Second
	shutdownGraceWait     = 150 * time.Millisecond
	shutdownTermWait      = 150 * time.Millisecond
	stderrTailLimitBytes  = core.DefaultTailLimitBytes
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
		if found, err := procutil.ResolveAria2Bin(core.Aria2Binary); err == nil {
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
	sig := procutil.StatCacheKey(resolved)
	if cachedVer != "" && sig != "" && sig == cachedSig {
		return cachedVer
	}
	ctx, cancel := context.WithTimeout(context.Background(), versionProbeTimeout)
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
				ver = fallbackVersionText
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
	d.clearProcessLocked()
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

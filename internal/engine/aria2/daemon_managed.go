package aria2

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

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
			sig := procutil.StatCacheKey(resolvedBin)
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

func (d *Daemon) startManagedAttempt(ctx context.Context, resolvedBin string, cfg core.Config, sessionPath, secret string) (*Client, string, bool, error) {
	if ctx.Err() != nil {
		return nil, "", false, ctx.Err()
	}

	port, err := reserveLocalPort()
	if err != nil {
		return nil, "", false, fmt.Errorf("allocate aria2 rpc port: %w", err)
	}

	confPath, err := writeStartConf(secret, cfg.ProxyURL)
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

	endpoint := fmt.Sprintf("http://%s:%d/jsonrpc", core.DefaultHost, port)
	client := NewClient(endpoint, secret, nil)
	ready := false
	defer func() {
		if !ready {
			procutil.TerminateGroup(pgid, waitDone, shutdownTermWait, syscall.SIGTERM, syscall.SIGKILL)
		}
	}()

	ver, retryable, waitReadyErr := waitForAria2Ready(ctx, client, waitDone, &waitErr, stderrBuf, secret, strings.TrimSpace(cfg.ProxyURL))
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

func waitForAria2Ready(ctx context.Context, client *Client, waitDone <-chan struct{}, waitErr *error, stderrBuf *procutil.TailBuffer, secret, proxyURL string) (string, bool, error) {
	deadline := time.Now().Add(managedReadyTimeout)
	for {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		select {
		case <-waitDone:
			return "", true, formatEarlyExitError(*waitErr, stderrBuf.String(), secret, proxyURL)
		default:
		}
		if time.Now().After(deadline) {
			return "", false, formatReadyTimeoutError(stderrBuf.String(), secret, proxyURL, nil)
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
			return "", false, formatReadyTimeoutError(stderrBuf.String(), secret, proxyURL, probeErr)
		}
		timer := time.NewTimer(managedPollInterval)
		select {
		case <-waitDone:
			timer.Stop()
			return "", true, formatEarlyExitError(*waitErr, stderrBuf.String(), secret, proxyURL)
		case <-ctx.Done():
			timer.Stop()
			return "", false, ctx.Err()
		case <-timer.C:
		}
	}
}

func formatReadyTimeoutError(tail, secret, proxyURL string, probeErr error) error {
	clean := redactStderr(tail, secret, proxyURL)
	if clean != "" {
		return fmt.Errorf("aria2c rpc did not become ready: %s", clean)
	}
	if probeErr != nil {
		return fmt.Errorf("aria2c rpc did not become ready: %w", probeErr)
	}
	return errors.New("aria2c rpc did not become ready in time")
}

func redactStderr(tail, secret, proxyURL string) string {
	if tail == "" {
		return ""
	}
	if secret != "" {
		tail = strings.ReplaceAll(tail, secret, "[redacted]")
	}
	if proxyURL != "" {
		tail = strings.ReplaceAll(tail, proxyURL, "[redacted]")
	}
	return core.SanitizeText(tail)
}

func formatEarlyExitError(exitErr error, tail, secret, proxyURL string) error {
	clean := redactStderr(tail, secret, proxyURL)
	if clean != "" {
		return errors.New(core.SanitizeText(fmt.Sprintf("aria2c exited early (%v): %s", exitErr, clean)))
	}
	return errors.New(core.SanitizeText(fmt.Sprintf("aria2c exited early: %v", exitErr)))
}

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

const watchMaxConsecutiveFailures = 3

func (d *Daemon) DetachAndWatch() error {
	d.mu.Lock()
	if d.starting || d.detaching {
		d.mu.Unlock()
		return errors.New("aria2 daemon is still starting or detaching")
	}
	if d.external || d.cmd == nil || d.endpoint == "" {
		d.mu.Unlock()
		return nil
	}
	d.detaching = true
	detachDone := make(chan struct{})
	d.detachDone = detachDone
	endpoint := d.endpoint
	secret := d.secret
	d.mu.Unlock()

	clearDetaching := func(clearEndpoint string) {
		d.mu.Lock()
		d.detaching = false
		if d.detachDone == detachDone {
			d.detachDone = nil
		}
		close(detachDone)
		if clearEndpoint != "" && d.endpoint == clearEndpoint {
			d.clearProcessLocked()
		}
		d.mu.Unlock()
	}

	exe, err := os.Executable()
	if err != nil {
		clearDetaching("")
		return err
	}
	cmd := exec.Command(exe, core.Aria2InternalWatchFlag)
	procutil.ConfigureGroup(cmd)
	cmd.Stdout = nil
	cmd.Stderr = nil
	stdin, err := cmd.StdinPipe()
	if err != nil {
		clearDetaching("")
		return err
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		clearDetaching("")
		return err
	}
	if _, err := io.WriteString(stdin, endpoint+"\n"+secret+"\n"); err != nil {
		_ = stdin.Close()
		_ = procutil.SignalGroup(cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		clearDetaching("")
		return err
	}
	_ = stdin.Close()
	_ = cmd.Process.Release()

	clearDetaching(endpoint)
	return nil
}

func (d *Daemon) clearProcessLocked() {
	d.cmd = nil
	d.client = nil
	d.pgid = 0
	d.waitDone = nil
	d.endpoint = ""
	d.secret = ""
}

func WatchUntilIdle(ctx context.Context, endpoint, secret string) error {
	return watchUntilIdleWithInterval(ctx, endpoint, secret, time.Second)
}

func watchUntilIdleWithInterval(ctx context.Context, endpoint, secret string, interval time.Duration) error {
	if strings.TrimSpace(endpoint) == "" {
		return nil
	}
	if !core.IsLoopbackURL(endpoint) {
		return fmt.Errorf("aria2 watcher requires loopback endpoint, got %q", core.SanitizeText(endpoint))
	}
	if ctx == nil {
		ctx = context.Background()
	}
	client := NewClient(endpoint, secret, nil)
	consecutiveFailures := 0
	check := func() (bool, error) {
		statCtx, statCancel := context.WithTimeout(ctx, shutdownRPCTimeout)
		stats, errStat := client.GetGlobalStat(statCtx)
		statCancel()
		if errStat != nil {
			consecutiveFailures++
			if consecutiveFailures >= watchMaxConsecutiveFailures {
				return true, fmt.Errorf("aria2 watcher stopped after %d consecutive poll failures: %w", consecutiveFailures, errStat)
			}
			return false, nil
		}
		consecutiveFailures = 0
		if stats.ActiveCount == 0 && stats.QueuedCount == 0 {
			return true, saveAndShutdown(ctx, client)
		}
		return false, nil
	}

	done, err := check()
	if done {
		return err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			done, err := check()
			if done {
				return err
			}
		}
	}
}

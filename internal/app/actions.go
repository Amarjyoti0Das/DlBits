package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	enginearia2 "github.com/Amarjyoti0Dev/DlBits/internal/engine/aria2"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/builtin"
)

func isAria2GIDNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, enginearia2.ErrNotFound) || errors.Is(err, builtin.ErrNotFound) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "gid") && strings.Contains(msg, "is not found")
}

func (m *Manager) runAria2JobUnlocking(job *core.Download, fn func(ctx context.Context, client Aria2Client, gid string) error) error {
	client := m.a2Client
	avail := m.health.Aria2Available
	ext := m.health.Aria2External
	status := job.Status
	gid := aria2GID(job)
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	mayStart := !ext &&
		(status == core.StatusActive || status == core.StatusQueued || status == core.StatusPaused || status == core.StatusProbing)
	opCtx, activeClient, cancel, err := m.prepareAria2Op(baseCtx, client, avail, mayStart)
	if err != nil {
		return err
	}
	err = fn(opCtx, activeClient, gid)
	cancel()
	if err != nil {
		return err
	}
	m.nudgePoll()
	return nil
}

func (m *Manager) acquireYtActionTarget(id string, onIdle func(job *core.Download) bool) (YtDlpHandle, bool, bool, error) {
	for {
		m.mu.Lock()
		job, err := m.lookupJobLocked(id)
		if err != nil {
			m.mu.Unlock()
			return nil, false, false, err
		}
		if startCh, starting := m.ytState.startingChan(id); starting {
			waitCtx := m.actionContextLocked()
			m.mu.Unlock()
			timer := time.NewTimer(ytActionWaitTimeout)
			select {
			case <-startCh:
				timer.Stop()
			case <-waitCtx.Done():
				timer.Stop()
				return nil, false, false, waitCtx.Err()
			case <-timer.C:
				return nil, false, false, fmt.Errorf("timed out waiting for yt-dlp job %q to start", id)
			}
			continue
		}
		if handle, running := m.ytState.handleFor(id); running {
			m.mu.Unlock()
			return handle, true, false, nil
		}
		mutated := false
		if onIdle != nil {
			mutated = onIdle(job)
		}
		m.mu.Unlock()
		return nil, false, mutated, nil
	}
}

func (m *Manager) Pause(id string) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Engine == core.EngineAria2 {
		err := m.runAria2JobUnlocking(job, func(ctx context.Context, client Aria2Client, gid string) error {
			return client.Pause(ctx, gid)
		})
		if isAria2GIDNotFound(err) {
			m.mu.Lock()
			if cur, ok := m.reg.Get(id); ok {
				cur.Status = core.StatusPaused
				cur.DownloadSpeed = 0
				cur.ETA = 0
				m.clearJobSpeedLocked(id)
				cur.UpdatedAt = time.Now().UTC()
			}
			m.mu.Unlock()
			m.scheduleSave()
			m.notify()
			return nil
		}
		return err
	}
	m.mu.Unlock()

	handle, running, mutated, err := m.acquireYtActionTarget(id, func(job *core.Download) bool {
		if job.Status != core.StatusQueued {
			return false
		}
		job.Status = core.StatusPaused
		job.DownloadSpeed = 0
		job.ETA = 0
		m.clearJobSpeedLocked(id)
		job.UpdatedAt = time.Now().UTC()
		m.ytState.removePending(id)
		return true
	})
	if err != nil {
		return err
	}
	if running {
		pauseErr := handle.Pause()
		_ = handle.Wait()
		return pauseErr
	}
	if mutated {
		m.scheduleSave()
		m.notify()
	}
	return nil
}

func (m *Manager) Resume(id string) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Engine == core.EngineAria2 {
		err := m.runAria2JobUnlocking(job, func(ctx context.Context, client Aria2Client, gid string) error {
			return client.Unpause(ctx, gid)
		})
		if isAria2GIDNotFound(err) {
			m.mu.Lock()
			cur, ok := m.reg.Get(id)
			if !ok {
				m.mu.Unlock()
				return fmt.Errorf("%w: %q", ErrNotFound, id)
			}
			return m.retryAria2Locked(id, cur)
		}
		return err
	}

	if job.Status == core.StatusPaused {
		job.Status = core.StatusQueued
		job.ErrorMessage = ""
		job.UpdatedAt = time.Now().UTC()
		m.ytState.enqueue(id)
		m.mu.Unlock()
		m.scheduleSave()
		m.triggerSchedule()
		m.notify()
		return nil
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Engine == core.EngineAria2 {
		err := m.runAria2JobUnlocking(job, func(ctx context.Context, client Aria2Client, gid string) error {
			return client.ForceRemove(ctx, gid)
		})
		if isAria2GIDNotFound(err) {
			m.mu.Lock()
			if cur, ok := m.reg.Get(id); ok {
				cur.Status = core.StatusCanceled
				cur.DownloadSpeed = 0
				cur.ETA = 0
				m.clearJobSpeedLocked(id)
				cur.UpdatedAt = time.Now().UTC()
			}
			m.mu.Unlock()
			m.scheduleSave()
			m.notify()
			return nil
		}
		return err
	}
	m.mu.Unlock()

	handle, running, mutated, err := m.acquireYtActionTarget(id, func(job *core.Download) bool {
		if job.Status != core.StatusQueued && job.Status != core.StatusPaused {
			return false
		}
		job.Status = core.StatusCanceled
		job.DownloadSpeed = 0
		job.ETA = 0
		m.clearJobSpeedLocked(id)
		job.UpdatedAt = time.Now().UTC()
		m.ytState.removePending(id)
		return true
	})
	if err != nil {
		return err
	}
	if running {
		cancelErr := handle.Cancel()
		_ = handle.Wait()
		return cancelErr
	}
	if mutated {
		m.scheduleSave()
		m.notify()
	}
	return nil
}

func (m *Manager) MovePriority(id string, delta int) error {
	if delta == 0 {
		return nil
	}

	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Status != core.StatusQueued {
		m.mu.Unlock()
		return errors.New("only queued jobs can be reordered")
	}

	if job.Engine == core.EngineAria2 {
		return m.runAria2JobUnlocking(job, func(ctx context.Context, client Aria2Client, gid string) error {
			_, err := client.ChangePosition(ctx, gid, delta, core.PositionCur)
			return err
		})
	}

	targetID, found, movedUp := m.ytState.movePending(id, delta)
	if !found {
		m.mu.Unlock()
		return fmt.Errorf("queued yt-dlp job %q not found in pending queue", id)
	}
	if targetID == id {
		m.mu.Unlock()
		return nil
	}

	m.reg.MoveOrderRelative(id, targetID, movedUp)
	m.mu.Unlock()

	m.scheduleSave()
	m.notify()
	return nil
}

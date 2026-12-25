package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	enginearia2 "github.com/Amarjyoti0Das/DlBits/internal/engine/aria2"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/builtin"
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

func (m *Manager) markJobStoppedLocked(job *core.Download, status core.Status) {
	job.Status = status
	job.DownloadSpeed = 0
	job.ETA = 0
	m.clearJobSpeedLocked(job.ID)
	job.UpdatedAt = time.Now().UTC()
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
			mutated := false
			if cur, ok := m.reg.Get(id); ok {
				if cur.Status == core.StatusActive || cur.Status == core.StatusQueued || cur.Status == core.StatusProbing {
					m.markJobStoppedLocked(cur, core.StatusPaused)
					mutated = true
				}
			}
			m.mu.Unlock()
			if mutated {
				m.scheduleSave()
				m.notify()
			}
			return nil
		}
		return err
	}
	m.mu.Unlock()

	handle, running, mutated, err := m.acquireYtActionTarget(id, func(job *core.Download) bool {
		if job.Status != core.StatusQueued {
			return false
		}
		m.markJobStoppedLocked(job, core.StatusPaused)
		m.ytState.cancelRetryTimer(id)
		m.ytState.resetRetry(id)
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
			mutated := false
			if cur, ok := m.reg.Get(id); ok {
				if cur.Status == core.StatusActive || cur.Status == core.StatusQueued || cur.Status == core.StatusProbing || cur.Status == core.StatusPaused {
					m.markJobStoppedLocked(cur, core.StatusCanceled)
					mutated = true
				}
			}
			m.mu.Unlock()
			if mutated {
				m.scheduleSave()
				m.notify()
			}
			return nil
		}
		return err
	}
	m.mu.Unlock()

	handle, running, mutated, err := m.acquireYtActionTarget(id, func(job *core.Download) bool {
		if job.Status != core.StatusQueued && job.Status != core.StatusPaused {
			return false
		}
		m.markJobStoppedLocked(job, core.StatusCanceled)
		m.ytState.cancelRetryTimer(id)
		m.ytState.resetRetry(id)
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

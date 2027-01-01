package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	enginearia2 "github.com/Amarjyoti0Das/DlBits/internal/engine/aria2"
)

func isAria2GIDNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, enginearia2.ErrNotFound) {
		return true
	}
	return enginearia2.IsGIDNotFoundMessage(err.Error())
}

func (m *Manager) runAria2JobUnlocking(job *core.Download, fn func(ctx context.Context, client Aria2Client, gid string) error) error {
	client := m.aria2Client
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

func (m *Manager) markJobStoppedLocked(job *core.Download, status core.Status) {
	previousStatus := job.Status
	previousError := job.ErrorMessage
	job.Status = status
	job.DownloadSpeed = 0
	job.ETA = 0
	m.logJobStateChangeLocked(job, previousStatus, previousError)
	m.clearJobSpeedLocked(job.ID)
	job.UpdatedAt = time.Now().UTC()
	m.reg.MarkDirty(job.ID)
	if job.ParentID != "" {
		m.refreshGroupLocked(job.ParentID, job.UpdatedAt)
	}
}

func (m *Manager) stopJob(
	id string,
	targetStatus core.Status,
	aria2Action func(ctx context.Context, client Aria2Client, gid string) error,
	aria2FallbackOK func(core.Status) bool,
) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Engine == core.EngineAria2 {
		err := m.runAria2JobUnlocking(job, aria2Action)
		if isAria2GIDNotFound(err) {
			m.mu.Lock()
			mutated := false
			if cur, ok := m.reg.Get(id); ok && aria2FallbackOK(cur.Status) {
				m.markJobStoppedLocked(cur, targetStatus)
				mutated = true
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
	m.markJobStoppedLocked(job, targetStatus)
	m.mu.Unlock()
	m.scheduleSave()
	m.notify()
	return nil
}

func (m *Manager) Pause(id string) error {
	if handled, err := m.actOnSubtasks(id, func(status core.Status) bool {
		return status == core.StatusActive || status == core.StatusQueued || status == core.StatusProbing
	}, m.Pause); handled {
		return err
	}
	return m.stopJob(
		id,
		core.StatusPaused,
		func(ctx context.Context, client Aria2Client, gid string) error {
			return client.Pause(ctx, gid)
		},
		func(s core.Status) bool {
			return s == core.StatusActive || s == core.StatusQueued || s == core.StatusProbing
		},
	)
}

func (m *Manager) Resume(id string) error {
	if handled, err := m.actOnSubtasks(id, func(status core.Status) bool {
		return status == core.StatusPaused || status == core.StatusQueued
	}, m.Resume); handled {
		return err
	}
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
			if m.stopped {
				m.mu.Unlock()
				return errManagerStopped
			}
			cur, ok := m.reg.Get(id)
			if !ok {
				m.mu.Unlock()
				return fmt.Errorf("%w: %q", ErrNotFound, id)
			}
			if cur.Engine != core.EngineAria2 {
				m.mu.Unlock()
				return err
			}
			params, prepErr := m.prepareRetryAria2Locked(id, core.CloneDownload(*cur))
			m.mu.Unlock()
			if prepErr != nil {
				return prepErr
			}
			return m.retryAria2(params)
		}
		return err
	}
	m.mu.Unlock()
	return errors.New("legacy yt-dlp job cannot be resumed; retry to re-resolve via aria2c")
}

func (m *Manager) Cancel(id string) error {
	if handled, err := m.actOnSubtasks(id, func(status core.Status) bool {
		return status == core.StatusActive || status == core.StatusQueued || status == core.StatusProbing || status == core.StatusPaused
	}, m.Cancel); handled {
		mergeCanceled := m.cancelGroupMerges(id)
		if errors.Is(err, errNoEligibleSubtasks) && mergeCanceled {
			return nil
		}
		return err
	}
	return m.stopJob(
		id,
		core.StatusCanceled,
		func(ctx context.Context, client Aria2Client, gid string) error {
			return client.ForceRemove(ctx, gid)
		},
		func(s core.Status) bool {
			return s == core.StatusActive || s == core.StatusQueued || s == core.StatusProbing || s == core.StatusPaused
		},
	)
}

func (m *Manager) MovePriority(id string, delta int) error {
	if delta == 0 {
		return nil
	}
	if handled, err := m.actOnSubtasks(id, func(status core.Status) bool {
		return status == core.StatusQueued
	}, func(childID string) error {
		return m.MovePriority(childID, delta)
	}); handled {
		return err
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
	m.mu.Unlock()
	return errors.New("only aria2c jobs support priority reordering")
}

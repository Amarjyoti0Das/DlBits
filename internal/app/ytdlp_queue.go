package app

import (
	"context"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/ytdlp"
	"time"
)

func (m *Manager) scheduleLoop(ctx context.Context) {
	defer m.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.schedNudge:
			m.dispatchYtDlp()
		}
	}
}

func (m *Manager) dispatchYtDlp() {
	for {
		selectedID, jobCopy, runID, startCh, cfgCopy, aria2BinOK, ytCtx, ok := m.claimNextYtDlp()
		if !ok {
			return
		}

		m.notify()

		cb := m.newYtDlpCallbacks(selectedID, runID)
		handle, err := m.yt.Start(ytCtx, jobCopy, cfgCopy, aria2BinOK, cb)
		if err != nil {
			m.failYtDlpStart(selectedID, runID, startCh, err)
			continue
		}
		m.finishYtDlpStart(selectedID, runID, startCh, handle)
	}
}

func (m *Manager) claimNextYtDlp() (string, core.Download, uint64, chan struct{}, core.Config, bool, context.Context, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped || m.yt == nil || !m.health.YtDlpAvailable {
		return "", core.Download{}, 0, nil, core.Config{}, false, nil, false
	}
	limit := m.cfg.MaxConcurrentDownloads
	if limit < 1 {
		limit = 1
	}
	if m.ytState.activeCount() >= limit {
		return "", core.Download{}, 0, nil, core.Config{}, false, nil, false
	}

	var selectedID string
	var jobCopy core.Download
	for {
		candidate, ok := m.ytState.dequeue()
		if !ok {
			break
		}
		job, exists := m.reg.Get(candidate)
		if !exists || job.Engine != core.EngineYtDlp || job.Status != core.StatusQueued {
			continue
		}
		selectedID = candidate
		job.Status = core.StatusActive
		job.ErrorMessage = ""
		job.UpdatedAt = time.Now().UTC()
		jobCopy = cloneDownload(job)
		break
	}
	if selectedID == "" {
		return "", core.Download{}, 0, nil, core.Config{}, false, nil, false
	}

	runID, startCh := m.ytState.startRun(selectedID)
	return selectedID, jobCopy, runID, startCh, m.cfg, m.aria2BinOK, m.ytCtx, true
}

func (m *Manager) newYtDlpCallbacks(selectedID string, runID uint64) ytdlp.Callbacks {
	return ytdlp.Callbacks{
		OnProgress: func(p core.YtDlpProgress) {
			m.onYtDlpProgress(selectedID, runID, p)
		},
		OnSubfiles: func(subs []core.Subfile) {
			m.onYtDlpSubfiles(selectedID, runID, subs)
		},
		OnFile: func(path string) {
			m.onYtDlpFile(selectedID, runID, path)
		},
		OnLog: func(line string) {
			m.onYtDlpLog(selectedID, runID, line)
		},
		OnDone: func(err error, paused bool, canceled bool) {
			m.onYtDlpDone(selectedID, runID, err, paused, canceled)
		},
	}
}

func (m *Manager) failYtDlpStart(selectedID string, runID uint64, startCh chan struct{}, err error) {
	m.mu.Lock()
	if m.ytState.failStart(selectedID, runID, startCh) {
		if job, exists := m.reg.Get(selectedID); exists {
			job.Status = core.StatusFailed
			job.ErrorMessage = core.SanitizeText(err.Error())
			job.DownloadSpeed = 0
			job.ETA = 0
			job.UpdatedAt = time.Now().UTC()
		}
	}
	m.mu.Unlock()
	m.scheduleSave()
	m.notify()
}

func (m *Manager) finishYtDlpStart(selectedID string, runID uint64, startCh chan struct{}, handle YtDlpHandle) {
	m.mu.Lock()
	shouldPause, shouldCancel := m.ytState.finishStart(selectedID, runID, startCh, m.stopped, handle)
	m.mu.Unlock()

	if shouldPause {
		_ = handle.Pause()
		_ = handle.Wait()
		m.mu.Lock()
		if job, exists := m.reg.Get(selectedID); exists && job.Engine == core.EngineYtDlp {
			if job.Status == core.StatusActive || job.Status == core.StatusProbing {
				job.Status = core.StatusPaused
				job.DownloadSpeed = 0
				job.ETA = 0
				job.UpdatedAt = time.Now().UTC()
			}
		}
		m.mu.Unlock()
	} else if shouldCancel {
		_ = handle.Cancel()
		_ = handle.Wait()
	}
}

func (m *Manager) triggerSchedule() {
	nudge(m.schedNudge)
}

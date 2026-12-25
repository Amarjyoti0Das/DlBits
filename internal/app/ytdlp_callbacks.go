package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

func (m *Manager) onYtDlpProgress(id string, runID uint64, p core.YtDlpProgress) {
	m.mu.Lock()
	job, active := m.activeYtJobLocked(id, runID)
	if !active {
		m.mu.Unlock()
		return
	}
	isNewPlaylistItem := p.PlaylistIndex > 0 && job.PlaylistIndex > 0 && p.PlaylistIndex > job.PlaylistIndex
	if isNewPlaylistItem {
		job.CompletedBytes = p.DownloadedBytes
		job.TotalBytes = p.TotalBytes
		job.Progress = p.Progress
	} else {
		if p.DownloadedBytes > job.CompletedBytes {
			job.CompletedBytes = p.DownloadedBytes
		}
		if p.TotalBytes > 0 && p.TotalBytes >= job.TotalBytes {
			job.TotalBytes = p.TotalBytes
		}
		if p.Progress > job.Progress {
			job.Progress = p.Progress
		}
	}
	now := time.Now().UTC()
	job.DownloadSpeed = m.smoothSpeedLocked(speedDLKey(id), p.Speed, now)
	job.ETA = calcSmoothedETA(core.StatusActive, job.TotalBytes, job.CompletedBytes, job.DownloadSpeed, p.ETA)
	if p.PlaylistIndex > 0 {
		job.PlaylistIndex = p.PlaylistIndex
	}
	if p.PlaylistCount > 0 {
		job.PlaylistCount = p.PlaylistCount
	}
	if strings.TrimSpace(p.Title) != "" {
		job.Title = core.SanitizeText(p.Title)
	}
	job.Status = core.StatusActive
	job.UpdatedAt = now
	saveNeeded := m.lastProgressSave.IsZero() || now.Sub(m.lastProgressSave) >= progressSaveInterval
	if saveNeeded {
		m.lastProgressSave = now
	}
	m.mu.Unlock()

	if saveNeeded {
		m.scheduleSave()
	}
	m.notify()
}

func (m *Manager) onYtDlpSubfiles(id string, runID uint64, subs []core.Subfile) {
	m.mu.Lock()
	job, active := m.activeYtJobLocked(id, runID)
	if !active {
		m.mu.Unlock()
		return
	}
	job.Subfiles = append([]core.Subfile(nil), subs...)
	job.UpdatedAt = time.Now().UTC()
	m.mu.Unlock()

	m.scheduleSave()
	m.notify()
}

func (m *Manager) onYtDlpFile(id string, runID uint64, path string) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return
	}

	fileSize := storage.RegularFileSize(cleaned)

	m.mu.Lock()
	job, active := m.activeYtJobLocked(id, runID)
	if !active {
		m.mu.Unlock()
		return
	}
	for _, existing := range job.Files {
		if existing == cleaned {
			m.mu.Unlock()
			return
		}
	}
	job.Files = append(job.Files, cleaned)
	if fileSize > 0 {
		if len(job.Files) == 1 {
			job.TotalBytes = fileSize
			job.CompletedBytes = fileSize
		} else {
			job.TotalBytes += fileSize
			job.CompletedBytes = job.TotalBytes
		}
	}
	job.UpdatedAt = time.Now().UTC()
	m.mu.Unlock()

	m.scheduleSave()
	m.notify()
}

func (m *Manager) onYtDlpLog(id string, runID uint64, line string) {
	clean := core.SanitizeText(line)
	if clean == "" {
		return
	}

	m.mu.Lock()
	job, active := m.activeYtJobLocked(id, runID)
	if !active {
		m.mu.Unlock()
		return
	}
	job.LogTail = appendCappedLog(job.LogTail, clean)
	if merging, pct, matched := core.ParseYtDlpMergeStatus(clean); matched {
		job.IsMerging = merging
		job.MergeProgress = pct
	}
	m.mu.Unlock()

	m.notify()
}

func (m *Manager) onYtDlpDone(id string, runID uint64, err error, paused bool, canceled bool) {
	m.mu.Lock()
	job, active := m.activeYtJobLocked(id, runID)
	if !active {
		m.mu.Unlock()
		return
	}
	m.ytState.clearRun(id)

	var retryBackoff time.Duration
	job.DownloadSpeed = 0
	job.ETA = 0
	job.IsMerging = false
	job.MergeProgress = nil
	m.clearSpeedLocked(speedDLKey(id))
	job.UpdatedAt = time.Now().UTC()
	switch {
	case canceled:
		m.ytState.resetRetry(id)
		job.Status = core.StatusCanceled
	case paused:
		m.ytState.resetRetry(id)
		job.Status = core.StatusPaused
	case err != nil:
		attempts := m.ytState.retryCount(id)
		if !m.stopped && attempts < maxYtAutoRetries && isTransientYtError(err) {
			nextAttempt := m.ytState.incRetry(id)
			retryBackoff = time.Duration(1<<uint(nextAttempt-1)) * time.Second
			if retryBackoff > 30*time.Second {
				retryBackoff = 30 * time.Second
			}
			job.Status = core.StatusQueued
			job.ErrorMessage = ""
			job.LogTail = appendCappedLog(job.LogTail, fmt.Sprintf("Auto-retrying (%d/%d) in %s: %s", nextAttempt, maxYtAutoRetries, retryBackoff, core.SanitizeText(err.Error())))
		} else {
			m.ytState.resetRetry(id)
			job.Status = core.StatusFailed
			job.ErrorMessage = core.SanitizeText(err.Error())
		}
	default:
		m.ytState.resetRetry(id)
		job.Status = core.StatusCompleted
		job.Progress = 100
		if job.TotalBytes > 0 {
			job.CompletedBytes = job.TotalBytes
		} else if job.CompletedBytes > job.TotalBytes {
			job.TotalBytes = job.CompletedBytes
		}
		job.ErrorMessage = ""
	}
	m.mu.Unlock()

	m.scheduleSave()
	if retryBackoff > 0 {
		m.mu.Lock()
		if m.stopped {
			m.mu.Unlock()
			m.notify()
			return
		}
		if cur, ok := m.reg.Get(id); !ok || cur.Status != core.StatusQueued {
			m.mu.Unlock()
			m.notify()
			return
		}
		var timer *time.Timer
		timer = time.AfterFunc(retryBackoff, func() {
			m.mu.Lock()
			if curTimer, ok := m.ytState.retryTimers[id]; ok && curTimer == timer {
				delete(m.ytState.retryTimers, id)
			}
			if m.stopped {
				m.mu.Unlock()
				return
			}
			if cur, ok := m.reg.Get(id); ok && cur.Status == core.StatusQueued {
				m.ytState.enqueue(id)
				m.mu.Unlock()
				m.triggerSchedule()
				m.notify()
				return
			}
			m.mu.Unlock()
		})
		m.ytState.setRetryTimer(id, timer)
		m.mu.Unlock()
	} else {
		m.triggerSchedule()
	}
	m.notify()
}

func capLogLines(lines []string) []string {
	if len(lines) > maxLogTailLines {
		trimmed := make([]string, maxLogTailLines)
		copy(trimmed, lines[len(lines)-maxLogTailLines:])
		return trimmed
	}
	return lines
}

func appendCappedLog(lines []string, clean string) []string {
	return capLogLines(append(lines, clean))
}

func isTransientYtError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, token := range []string{
		"http error 403",
		"http error 429",
		"http error 5",
		"connection reset",
		"connection refused",
		"connection aborted",
		"timed out",
		"timeout",
		"eof",
		"tls",
		"broken pipe",
		"temporary failure",
		"name resolution",
	} {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}

func sanitizeAndCapLog(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		clean := core.SanitizeText(line)
		if clean != "" {
			out = append(out, clean)
		}
	}
	return capLogLines(out)
}

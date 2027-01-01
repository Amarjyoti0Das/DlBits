package app

import "github.com/Amarjyoti0Das/DlBits/internal/core"

func (m *Manager) appendJobLogLocked(job *core.Download, line string) bool {
	clean := core.SanitizeText(line)
	if job == nil || clean == "" {
		return false
	}
	job.LogTail = core.CapLogTail(append(job.LogTail, clean))
	m.reg.MarkDirty(job.ID)
	m.emitEvent(core.SSEEventSpecJobLog, job.ID, core.LogEventPayload{
		ID:    job.ID,
		Lines: []string{clean},
	})
	return true
}

func (m *Manager) logJobStateChangeLocked(job *core.Download, previousStatus core.Status, previousError string) {
	if job == nil {
		return
	}
	if job.Status != previousStatus && job.Status != "" {
		m.appendJobLogLocked(job, "Status: "+string(job.Status))
	}
	if job.ErrorMessage != previousError && job.ErrorMessage != "" {
		m.appendJobLogLocked(job, "Error: "+job.ErrorMessage)
	}
}

func (m *Manager) appendJobLog(id, line string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.reg.Get(id)
	if !ok || !m.appendJobLogLocked(job, line) {
		return nil
	}
	return append([]string(nil), job.LogTail...)
}

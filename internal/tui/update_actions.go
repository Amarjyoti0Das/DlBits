package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func (m Model) focusQuickURL() (Model, tea.Cmd) {
	m.searchActive = false
	m.searchInput.Blur()
	m.urlActive = true
	m.quickURLInput.Focus()
	return m, nil
}

func (m Model) pasteQuickURL() (tea.Model, tea.Cmd) {
	m, _ = m.focusQuickURL()
	return m, pasteClipboardCmd(pasteTargetQuickURL)
}

func (m Model) openAddModal() (tea.Model, tea.Cmd) {
	m.urlActive = false
	m.quickURLInput.Blur()
	m.blurAllInputs()
	m.initAddForm()
	m.modal = modalAdd
	return m, nil
}

func (m Model) toggleInspector() (tea.Model, tea.Cmd) {
	m.inspectorOpen = !m.inspectorOpen
	m.logScroll = 0
	m.clampSelection()
	return m, nil
}

func (m *Model) scrollInspectorLog(delta int) {
	if !m.inspectorOpen {
		m.logScroll = 0
		return
	}
	dl, ok := m.selectedDownload()
	if !ok || len(dl.LogTail) <= 1 {
		m.logScroll = 0
		return
	}
	m.logScroll = clampInt(m.logScroll+delta, 0, len(dl.LogTail)-1)
}

func (m Model) focusSearch() (tea.Model, tea.Cmd) {
	m.urlActive = false
	m.quickURLInput.Blur()
	m.searchActive = true
	m.searchInput.Focus()
	return m, nil
}

func (m Model) openSettingsModal() (tea.Model, tea.Cmd) {
	m.initSettingsForm()
	m.modal = modalSettings
	return m, nil
}

func (m Model) openHelpModal() (tea.Model, tea.Cmd) {
	m.helpScroll = 0
	m.modal = modalHelp
	return m, nil
}

func (m Model) requestQuit() (tea.Model, tea.Cmd) {
	if m.svc != nil && m.svc.HasActiveJobs() {
		m.modal = modalQuit
		return m, nil
	}
	return m, m.quitCmd()
}

func (m Model) actionTogglePause() (tea.Model, tea.Cmd) {
	dl, ok := m.selectedDownload()
	if !ok || m.svc == nil {
		return m, nil
	}
	if dl.Status == core.StatusPaused {
		id := dl.ID
		return m, actionCmd("Resumed "+shortID(id), func() error {
			return m.svc.Resume(id)
		})
	}
	if dl.Status == core.StatusActive || dl.Status == core.StatusQueued || dl.Status == core.StatusProbing {
		id := dl.ID
		return m, actionCmd("Paused "+shortID(id), func() error {
			return m.svc.Pause(id)
		})
	}
	return m, m.setToast("Pause/Resume unavailable for "+string(dl.Status), toastInfo)
}

func (m Model) actionCancel() (tea.Model, tea.Cmd) {
	dl, ok := m.selectedDownload()
	if !ok || m.svc == nil {
		return m, nil
	}
	id := dl.ID
	return m, actionCmd("Canceled "+shortID(id), func() error {
		return m.svc.Cancel(id)
	})
}

func (m Model) actionRetry() (tea.Model, tea.Cmd) {
	dl, ok := m.selectedDownload()
	if !ok || m.svc == nil {
		return m, nil
	}
	id := dl.ID
	return m, actionCmd("Retried "+shortID(id), func() error {
		return m.svc.Retry(id)
	})
}

func (m Model) actionDelete() (tea.Model, tea.Cmd) {
	dl, ok := m.selectedDownload()
	if !ok {
		return m, nil
	}
	title := core.SanitizeText(dl.Title)
	if title == "" {
		title = core.SanitizeText(dl.Source)
	}
	m.del = deleteModalState{
		id:      dl.ID,
		title:   title,
		allowed: m.svc != nil && m.svc.CanDeleteFiles(dl.ID),
	}
	m.modal = modalDelete
	return m, nil
}

func (m Model) actionClear() (tea.Model, tea.Cmd) {
	if m.svc == nil {
		return m, nil
	}
	done, failed := m.finishedCounts()
	if done+failed == 0 {
		return m, m.setToast("No finished downloads to clear.", toastInfo)
	}
	m.modal = modalClear
	return m, nil
}

func (m Model) actionRetryAllFailed() (tea.Model, tea.Cmd) {
	_, failed := m.finishedCounts()
	if failed == 0 || m.svc == nil {
		if failed == 0 {
			return m, m.setToast("No failed downloads to retry.", toastInfo)
		}
		return m, nil
	}
	return m, countActionCmd("Retried", func() (int, error) {
		return m.svc.RetryAllFailed()
	})
}

func (m Model) actionMovePriority(delta int) (tea.Model, tea.Cmd) {
	dl, ok := m.selectedDownload()
	if !ok || m.svc == nil {
		return m, nil
	}
	id := dl.ID
	label := "Moved priority down"
	if delta < 0 {
		label = "Moved priority up"
	}
	return m, actionCmd(label, func() error {
		return m.svc.MovePriority(id, delta)
	})
}

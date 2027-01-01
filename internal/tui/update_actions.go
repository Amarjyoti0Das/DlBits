package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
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
	if m.modal != modalSettings {
		m.logScroll = 0
		return
	}
	logs := m.globalLogLines()
	if len(logs) <= 1 {
		m.logScroll = 0
		return
	}
	m.logScroll = clampInt(m.logScroll+delta, 0, len(logs)-1)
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
	title := displayTitle(&dl, "")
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

func (m *Model) toggleMultiSelect(id string) {
	if id == "" {
		return
	}
	if m.multiSelected == nil {
		m.multiSelected = make(map[string]bool)
	}
	if m.multiSelected[id] {
		delete(m.multiSelected, id)
	} else {
		m.multiSelected[id] = true
	}
}

func (m *Model) selectAllVisible() {
	items := m.filteredDownloads()
	if len(items) == 0 {
		return
	}
	if m.multiSelected == nil {
		m.multiSelected = make(map[string]bool, len(items))
	}
	for i := range items {
		m.multiSelected[items[i].ID] = true
	}
}

func (m *Model) clearMultiSelected() {
	if len(m.multiSelected) == 0 {
		return
	}
	m.multiSelected = make(map[string]bool)
}

func (m Model) selectedIDList() []string {
	ids := make([]string, 0, len(m.multiSelected))
	for id, ok := range m.multiSelected {
		if ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m Model) actionBatchTogglePause() (tea.Model, tea.Cmd) {
	ids := m.selectedIDList()
	if len(ids) == 0 || m.svc == nil {
		return m, nil
	}
	shouldPause := false
	for _, id := range ids {
		for i := range m.snap.Downloads {
			if m.snap.Downloads[i].ID == id {
				st := m.snap.Downloads[i].Status
				if st == core.StatusActive || st == core.StatusQueued || st == core.StatusProbing {
					shouldPause = true
				}
				break
			}
		}
		if shouldPause {
			break
		}
	}
	m.clearMultiSelected()
	if shouldPause {
		return m, countActionCmd("Paused", func() (int, error) {
			n := 0
			var lastErr error
			for _, id := range ids {
				if err := m.svc.Pause(id); err != nil {
					lastErr = err
				} else {
					n++
				}
			}
			return n, lastErr
		})
	}
	return m, countActionCmd("Resumed", func() (int, error) {
		n := 0
		var lastErr error
		for _, id := range ids {
			if err := m.svc.Resume(id); err != nil {
				lastErr = err
			} else {
				n++
			}
		}
		return n, lastErr
	})
}

func (m Model) actionBatchDelete() (tea.Model, tea.Cmd) {
	ids := m.selectedIDList()
	if len(ids) == 0 || m.svc == nil {
		return m, nil
	}
	m.clearMultiSelected()
	return m, countActionCmd("Removed", func() (int, error) {
		n := 0
		var lastErr error
		for _, id := range ids {
			if err := m.svc.Remove(id, false); err != nil {
				lastErr = err
			} else {
				n++
			}
		}
		return n, lastErr
	})
}

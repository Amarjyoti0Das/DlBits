package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) handleClipboardPaste(msg clipboardPasteMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		return m, m.setToast("Paste failed: "+core.SanitizeText(msg.err.Error()), toastError)
	}
	return m.applyPastedText(msg.target, msg.text)
}

func (m Model) applyPastedText(target pasteTarget, raw string) (tea.Model, tea.Cmd) {
	norm := strings.ReplaceAll(raw, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	trimmed := strings.TrimSpace(norm)
	if trimmed == "" {
		return m, m.setToast("Clipboard is empty (or use Ctrl+Shift+V).", toastInfo)
	}
	isMulti := strings.ContainsRune(trimmed, '\n')
	if target == pasteTargetAddModal {
		if m.modal != modalAdd {
			return m, nil
		}
		m.add.cancelProbe()
		if isMulti {
			m.add.batchInput = trimmed
			m.add.urlInput.SetValue("")
			lines := core.ParseBatchLines(trimmed)
			m.add.inlineMsg = fmt.Sprintf("Batch paste captured (%d entries). Ctrl+U to clear.", len(lines))
			m.add.inlineIsErr = false
			return m, m.setToast(fmt.Sprintf("Pasted %d batch entries.", len(lines)), toastSuccess)
		}
		m.add.batchInput = ""
		sanitized := core.SanitizeText(trimmed)
		m.add.urlInput.SetValue(sanitized)
		m.add.urlInput.CursorEnd()
		m.add.playlist = m.addEffectiveEngine() == core.EngineYtDlp && core.IsPlaylistURL(sanitized)
		m.add.inlineMsg = ""
		m.add.inlineIsErr = false
		return m, tea.Batch(m.setToast("Pasted URL from clipboard.", toastSuccess), m.scheduleAddNameFetch())
	}
	if isMulti {
		m.quickBatchInput = trimmed
		m.quickURLInput.SetValue("")
		lines := core.ParseBatchLines(trimmed)
		return m, m.setToast(fmt.Sprintf("Pasted %d batch entries. Press Enter or [Add].", len(lines)), toastSuccess)
	}
	m.quickBatchInput = ""
	sanitized := core.SanitizeText(trimmed)
	if !core.IsBatchFilePath(sanitized) {
		if _, eng, err := core.ClassifySource(sanitized, core.EngineAuto); err == nil && (eng == core.EngineYtDlp || eng == core.EngineAria2) {
			return m.openAddModalForQuickURL(sanitized, eng)
		}
	}
	m.quickURLInput.SetValue(sanitized)
	m.quickURLInput.CursorEnd()
	return m, m.setToast("Pasted URL from clipboard.", toastSuccess)
}

func (m Model) openAddModalForQuickURL(rawURL string, eng core.Engine) (tea.Model, tea.Cmd) {
	m.quickBatchInput = ""
	m.quickURLInput.SetValue("")
	m.urlActive = false
	m.quickURLInput.Blur()
	m.initAddForm()
	sanitized := core.SanitizeText(rawURL)
	m.add.urlInput.SetValue(sanitized)
	m.add.urlInput.CursorEnd()
	m.add.playlist = eng == core.EngineYtDlp && core.IsPlaylistURL(sanitized)
	if eng == core.EngineYtDlp {
		m.add.focus = addFieldPreset
	} else {
		m.add.focus = addFieldDir
	}
	m.syncAddFocus()
	m.modal = modalAdd
	return m, m.scheduleAddNameFetch()
}

func (m Model) quickRawInput() string {
	if m.quickBatchInput != "" {
		return m.quickBatchInput
	}
	return m.quickURLInput.Value()
}

func (m Model) updateQuickURL(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case keyEsc:
		m.urlActive = false
		m.quickURLInput.Blur()
		return m, nil
	case keyCtrlK:
		m.urlActive = false
		m.quickURLInput.Blur()
		m.initPalette()
		m.modal = modalPalette
		return m, nil
	case keyEnter:
		return m.submitQuickURL()
	case keyCtrlV:
		return m, pasteClipboardCmd(pasteTargetQuickURL)
	case keyCtrlU:
		m.quickBatchInput = ""
		m.quickURLInput.SetValue("")
		return m, nil
	case "backspace":
		if m.quickBatchInput != "" {
			m.quickBatchInput = ""
			return m, nil
		}
	}
	if msg.Paste {
		return m.applyPastedText(pasteTargetQuickURL, string(msg.Runes))
	}
	if len(msg.Runes) > 0 && m.quickBatchInput != "" {
		m.quickBatchInput = ""
	}
	var cmd tea.Cmd
	m.quickURLInput, cmd = m.quickURLInput.Update(msg)
	return m, cmd
}

func (m Model) submitQuickURL() (tea.Model, tea.Cmd) {
	raw := strings.TrimSpace(m.quickRawInput())
	if raw == "" {
		return m, m.setToast("URL or file path cannot be empty.", toastError)
	}
	lines := core.ParseBatchLines(m.quickRawInput())
	if len(lines) == 1 && !core.IsBatchFilePath(lines[0]) {
		_, eng, err := core.ClassifySource(lines[0], core.EngineAuto)
		if err == nil && (eng == core.EngineYtDlp || eng == core.EngineAria2) {
			return m.openAddModalForQuickURL(lines[0], eng)
		}
	}
	cfg := m.snap.Config
	req := core.AddRequest{
		Input:                 m.quickRawInput(),
		Dir:                   strings.TrimSpace(cfg.DownloadDir),
		Engine:                core.EngineAuto,
		Media:                 core.MediaOptionsFromConfig(cfg),
		UseAria2DownloaderSet: true,
		SubtitlesSet:          true,
	}
	m.quickBatchInput = ""
	m.quickURLInput.SetValue("")
	m.urlActive = false
	m.quickURLInput.Blur()
	m.add.submitGen++
	return m, addCmd(m.svc, req, m.add.submitGen)
}

func (m Model) finishSearch(clear bool) (tea.Model, tea.Cmd) {
	if clear {
		m.searchInput.SetValue("")
	}
	m.searchInput.Blur()
	m.searchActive = false
	m.selected = 0
	m.tableOffset = 0
	m.clampSelection()
	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc:
		return m.finishSearch(true)
	case keyEnter:
		return m.finishSearch(false)
	case keyCtrlK:
		m.searchActive = false
		m.searchInput.Blur()
		m.initPalette()
		m.modal = modalPalette
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.selected = 0
	m.tableOffset = 0
	m.clampSelection()
	return m, cmd
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) handleAsyncMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case subEventMsg:
		m.refreshSnapshot()
		var cmds []tea.Cmd
		if m.subCh != nil {
			cmds = append(cmds, waitForSubCmd(m.subCh))
		}
		if cmd := m.ensureSpinnerCmd(); cmd != nil {
			cmds = append(cmds, cmd)
		}
		if m.snap.Health.YtDlpUpdateAvailable && !m.ytDlpUpdateNotified {
			m.ytDlpUpdateNotified = true
			ver := strings.TrimSpace(core.SanitizeText(m.snap.Health.YtDlpLatestVersion))
			msgText := "yt-dlp update available (Command Palette: " + core.LabelUpdateYtDlp + ")"
			if ver != "" {
				msgText = "yt-dlp " + ver + " available (Command Palette: " + core.LabelUpdateYtDlp + ")"
			}
			cmds = append(cmds, m.setToast(msgText, toastInfo))
		}
		return m, tea.Batch(cmds...)

	case spinnerTickMsg:
		if msg.gen != m.spinnerGen {
			return m, nil
		}
		if m.hasSpinnerWork() {
			m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
			m.spinnerActive = true
			return m, spinnerTickCmd(m.spinnerGen)
		}
		m.spinnerActive = false
		return m, nil

	case toastClearMsg:
		if msg.seq == m.toast.seq {
			m.toast.text = ""
		}
		return m, nil

	case addNameProbeMsg:
		return m.startAddNameProbe(msg.gen, msg.url)

	case addResultMsg:
		return m.handleAddResult(msg)

	case actionResultMsg:
		m.refreshSnapshot()
		if msg.err != nil {
			return m, tea.Batch(m.setToast(msg.label+": "+msg.err.Error(), toastError), m.ensureSpinnerCmd())
		}
		return m, tea.Batch(m.setToast(msg.label, toastSuccess), m.ensureSpinnerCmd())

	case probeResultMsg:
		return m.handleProbeResult(msg)

	case addMetaProbeResultMsg:
		return m.handleMetaProbeResult(msg)

	case settingsResultMsg:
		return m.handleSettingsResult(msg)

	case themeSaveMsg:
		if msg.err != nil {
			m.refreshSnapshot()
			if m.modal != modalSettings {
				m.applyTheme(m.snap.Config.Theme)
			}
			return m, m.setToast("Theme save failed: "+core.SanitizeText(msg.err.Error()), toastError)
		}
		m.refreshSnapshot()
		return m, nil

	case ytDlpUpdateResultMsg:
		m.refreshSnapshot()
		if msg.err != nil {
			txt := core.SanitizeText(msg.res.Message)
			if txt == "" {
				txt = core.SanitizeText(msg.err.Error())
			}
			return m, m.setToast(txt, toastError)
		}
		if msg.res.Updated {
			m.ytDlpUpdateNotified = false
			return m, m.setToast(core.SanitizeText(msg.res.Message), toastSuccess)
		}
		return m, m.setToast(core.SanitizeText(msg.res.Message), toastInfo)
	}
	return m, nil
}

func (m Model) handleAddResult(msg addResultMsg) (tea.Model, tea.Cmd) {
	m.refreshSnapshot()
	isCurrent := msg.gen == m.add.submitGen
	if isCurrent {
		m.add.submitting = false
	}
	if msg.err != nil {
		if len(msg.added) > 0 {
			if isCurrent && m.modal == modalAdd {
				m.modal = modalNone
				m.blurAllInputs()
			}
			txt := fmt.Sprintf("Added %d, error: %s", len(msg.added), core.SanitizeText(msg.err.Error()))
			return m, tea.Batch(m.setToast(txt, toastError), m.ensureSpinnerCmd())
		}
		txt := core.SanitizeText(msg.err.Error())
		if isCurrent && m.modal == modalAdd {
			m.add.inlineMsg = txt
			m.add.inlineIsErr = true
		}
		return m, m.setToast(txt, toastError)
	}
	if isCurrent && m.modal == modalAdd {
		m.modal = modalNone
		m.blurAllInputs()
	}
	txt := fmt.Sprintf("Added %d download(s).", len(msg.added))
	return m, tea.Batch(m.setToast(txt, toastSuccess), m.ensureSpinnerCmd())
}

func (m Model) handleMetaProbeResult(msg addMetaProbeResultMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.add.probeGen || m.modal != modalAdd {
		return m, nil
	}
	m.add.cancelProbe()
	if msg.err != nil {
		m.add.inlineMsg = "Could not fetch file details"
		m.add.inlineIsErr = false
		return m, nil
	}
	if m.addRenameEligible() && !m.add.nameEdited && strings.TrimSpace(msg.fileName) != "" {
		if clean := core.SanitizeFileName(msg.fileName); clean != "" {
			m.add.nameInput.SetValue(clean)
			m.add.nameInput.CursorEnd()
		}
	}
	m.add.directMeta = &core.DirectMetadata{
		FileName: strings.TrimSpace(msg.fileName),
		Size:     msg.size,
	}
	if msg.summary != "" {
		m.add.inlineMsg = core.SanitizeText(msg.summary)
		m.add.inlineIsErr = false
	} else {
		m.add.inlineMsg = ""
	}
	return m, nil
}

func (m Model) handleProbeResult(msg probeResultMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.add.probeGen || m.modal != modalAdd {
		return m, nil
	}
	m.add.cancelProbe()
	if m.add.playlist {
		m.add.inlineMsg = ""
		m.add.inlineIsErr = false
		return m, nil
	}
	if msg.err == nil && !m.add.nameEdited && m.addProbeNameEligible() {
		if suggested := core.FileNameFromProbe(msg.result); suggested != "" {
			m.add.nameInput.SetValue(suggested)
			m.add.nameInput.CursorEnd()
		}
	}
	if msg.err == nil {
		cp := msg.result
		m.add.probe = &cp
		m.add.bestRes = bestPresetResolution(msg.result.Formats)
		if !presetInSlice(availablePresetsForProbe(m.add.probe), m.add.preset) {
			m.add.preset = core.PresetBest
			m.add.formatID = ""
		}
	}
	if msg.intent == probeIntentName {
		m.add.inlineMsg = ""
		m.add.inlineIsErr = false
		return m, nil
	}
	if msg.err != nil {
		m.add.inlineMsg = "Probe failed: " + core.SanitizeText(msg.err.Error())
		m.add.inlineIsErr = true
		return m, nil
	}
	if len(msg.result.Formats) == 0 {
		m.add.inlineMsg = "No formats returned for URL."
		m.add.inlineIsErr = true
		return m, nil
	}
	m.formats.probe = msg.result
	m.formats.cursor = 0
	m.formats.offset = 0
	m.add.inlineMsg = ""
	m.add.inlineIsErr = false
	m.modal = modalFormatPicker
	return m, nil
}

func (m Model) handleSettingsResult(msg settingsResultMsg) (tea.Model, tea.Cmd) {
	isCurrent := msg.gen == m.settings.saveGen
	if isCurrent {
		m.settings.saving = false
	}
	if msg.err != nil {
		errText := core.SanitizeText(msg.err.Error())
		if isCurrent && m.modal == modalSettings {
			m.settings.inlineErr = errText
			return m, nil
		}
		return m, m.setToast("Settings failed: "+errText, toastError)
	}
	m.refreshSnapshot()
	if isCurrent || m.modal != modalSettings {
		m.applyTheme(msg.cfg.Theme)
	}
	if isCurrent && m.modal == modalSettings {
		m.modal = modalNone
		m.blurAllInputs()
	}
	return m, m.setToast("Settings saved.", toastSuccess)
}

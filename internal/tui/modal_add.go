package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	addURLPlaceholder  = "URL, magnet, .torrent, .meta4, or .txt"
	addDirPlaceholder  = "/path/to/downloads"
	addNamePlaceholder = "auto-detected file name"
)

type addFormState struct {
	focus       int
	urlInput    textinput.Model
	dirInput    textinput.Model
	nameInput   textinput.Model
	nameEdited  bool
	batchInput  string
	engine      core.Engine
	preset      core.MediaPreset
	bestRes     string
	formatID    string
	playlist    bool
	probe       *core.ProbeResult
	directMeta  *core.DirectMetadata
	submitting  bool
	submitGen   uint64
	probing     bool
	probeIntent probeIntent
	probeGen    uint64
	probeCancel context.CancelFunc
	inlineMsg   string
	inlineIsErr bool
}

func (a *addFormState) cancelProbe() {
	if a.probeCancel != nil {
		a.probeCancel()
		a.probeCancel = nil
	}
	a.probing = false
	a.inlineMsg = ""
	a.inlineIsErr = false
	a.probeGen++
}

func (m *Model) initAddForm() {
	m.add.cancelProbe()
	cfg := m.snap.Config
	inputW := m.modalInputWidth()
	nextProbeGen := m.add.probeGen
	nextSubmitGen := m.add.submitGen + 1
	m.add = addFormState{
		focus:     addFieldURL,
		urlInput:  newTextInput(addURLPlaceholder, inputW, m.styles),
		dirInput:  newTextInput(addDirPlaceholder, inputW, m.styles),
		nameInput: newTextInput(addNamePlaceholder, inputW, m.styles),
		engine:    core.EngineAuto,
		preset:    core.PresetBest,
		submitGen: nextSubmitGen,
		probeGen:  nextProbeGen,
	}
	m.add.dirInput.SetValue(core.SanitizeText(cfg.DownloadDir))
	m.syncAddFocus()
}

func (m *Model) syncAddFocus() {
	m.add.urlInput.Blur()
	m.add.dirInput.Blur()
	m.add.nameInput.Blur()
	switch m.add.focus {
	case addFieldURL:
		m.add.urlInput.Focus()
	case addFieldDir:
		m.add.dirInput.Focus()
	case addFieldName:
		m.add.nameInput.Focus()
	}
}

func (m *Model) addRawInput() string {
	if m.add.batchInput != "" {
		return m.add.batchInput
	}
	return m.add.urlInput.Value()
}

func (m *Model) addEffectiveEngine() core.Engine {
	if m.add.engine == core.EngineYtDlp {
		return core.EngineYtDlp
	}
	if m.add.engine == core.EngineAria2 {
		return core.EngineAria2
	}
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) == 1 {
		if core.IsBatchFilePath(lines[0]) {
			return core.EngineAria2
		}
		_, eng, err := core.ClassifySource(lines[0], core.EngineAuto)
		if err == nil {
			return eng
		}
	}
	return core.EngineAuto
}

func (m *Model) addVisibleFields() []int {
	fields := []int{addFieldURL, addFieldDir}
	if m.addRenameEligible() {
		fields = append(fields, addFieldName)
	}
	if m.addEffectiveEngine() == core.EngineYtDlp {
		fields = append(fields, addFieldPreset)
		if m.add.preset == core.PresetCustom && !m.add.playlist {
			fields = append(fields, addFieldFetchFormats)
		}
	}
	return fields
}

func (m Model) updateAddModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case keyEsc:
		m.modal = modalNone
		m.add.cancelProbe()
		m.blurAllInputs()
		return m, nil
	case keyCtrlS:
		return m.submitAdd()
	case keyCtrlF:
		return m.triggerProbe()
	case keyTab, keyDown:
		m.moveAddFocus(1)
		return m, nil
	case keyShiftTab, keyUp:
		m.moveAddFocus(-1)
		return m, nil
	case keyEnter:
		if m.add.focus == addFieldFetchFormats {
			return m.triggerProbe()
		}
		return m.submitAdd()
	}

	isTextField := m.add.focus == addFieldURL || m.add.focus == addFieldDir || m.add.focus == addFieldName
	if !isTextField {
		switch key {
		case "f":
			return m.triggerProbe()
		case keyLeft:
			return m.cycleAddField(-1)
		case keyRight, keySpace:
			return m.cycleAddField(1)
		}
		return m, nil
	}

	if m.add.focus == addFieldURL {
		if key == keyCtrlV {
			return m, pasteClipboardCmd(pasteTargetAddModal)
		}
		if msg.Paste {
			return m.applyPastedText(pasteTargetAddModal, string(msg.Runes))
		}
		if key == keyCtrlU || key == "backspace" {
			if m.add.batchInput != "" {
				m.add.batchInput = ""
				m.add.nameEdited = false
				m.add.inlineMsg = ""
				m.add.inlineIsErr = false
				return m, m.scheduleAddNameFetch()
			}
		}
		if len(msg.Runes) > 0 && m.add.batchInput != "" {
			m.add.batchInput = ""
			m.add.inlineMsg = ""
			m.add.inlineIsErr = false
		}
		prevURL := m.add.urlInput.Value()
		var cmd tea.Cmd
		m.add.urlInput, cmd = m.add.urlInput.Update(msg)
		if m.add.urlInput.Value() != prevURL {
			m.add.inlineMsg = ""
			m.add.inlineIsErr = false
			m.add.playlist = m.addEffectiveEngine() == core.EngineYtDlp && core.IsPlaylistURL(m.add.urlInput.Value())
			nameCmd := m.scheduleAddNameFetch()
			if nameCmd != nil {
				cmd = tea.Batch(cmd, nameCmd)
			}
		}
		return m, cmd
	}

	if m.add.focus == addFieldName {
		prev := m.add.nameInput.Value()
		var inputCmd tea.Cmd
		m.add.nameInput, inputCmd = m.add.nameInput.Update(msg)
		if m.add.nameInput.Value() != prev {
			m.add.nameEdited = true
			m.add.cancelProbe()
		}
		return m, inputCmd
	}

	var cmd tea.Cmd
	m.add.dirInput, cmd = m.add.dirInput.Update(msg)
	return m, cmd
}

func (m *Model) moveAddFocus(delta int) {
	fields := m.addVisibleFields()
	if len(fields) == 0 {
		return
	}
	pos := 0
	for i, f := range fields {
		if f == m.add.focus {
			pos = i
			break
		}
	}
	pos = (pos + delta + len(fields)) % len(fields)
	m.add.focus = fields[pos]
	m.syncAddFocus()
}

func availablePresetsForProbe(probe *core.ProbeResult) []core.MediaPreset {
	if probe == nil || len(probe.Formats) == 0 {
		return presetCycle
	}
	heights := make(map[int]struct{})
	hasAudio := false
	for _, f := range probe.Formats {
		hasVideo := f.VCodec != "" && !strings.EqualFold(f.VCodec, "none")
		if hasVideo && f.Height > 0 {
			heights[f.Height] = struct{}{}
		}
		if f.ACodec != "" && !strings.EqualFold(f.ACodec, "none") {
			hasAudio = true
		}
	}
	tiers := []struct {
		height int
		preset core.MediaPreset
	}{
		{2160, core.Preset2160p},
		{1440, core.Preset1440p},
		{1080, core.Preset1080p},
		{720, core.Preset720p},
		{480, core.Preset480p},
		{360, core.Preset360p},
		{240, core.Preset240p},
		{144, core.Preset144p},
	}
	out := make([]core.MediaPreset, 0, len(tiers)+3)
	out = append(out, core.PresetBest)
	for _, t := range tiers {
		if _, ok := heights[t.height]; ok {
			out = append(out, t.preset)
		}
	}
	if hasAudio {
		out = append(out, core.PresetAudio)
	}
	out = append(out, core.PresetCustom)
	return out
}

func presetInSlice(list []core.MediaPreset, target core.MediaPreset) bool {
	for _, p := range list {
		if p == target {
			return true
		}
	}
	return false
}

func (m Model) cycleAddField(delta int) (tea.Model, tea.Cmd) {
	switch m.add.focus {
	case addFieldPreset:
		m.add.preset = cycleSlice(availablePresetsForProbe(m.add.probe), m.add.preset, delta)
		if m.add.preset != core.PresetCustom {
			m.add.formatID = ""
		}
	case addFieldFetchFormats:
		return m.triggerProbe()
	}
	return m, nil
}

func (m Model) submitAdd() (tea.Model, tea.Cmd) {
	if m.add.submitting {
		return m, nil
	}
	rawInput := strings.TrimSpace(m.addRawInput())
	if rawInput == "" {
		m.add.inlineMsg = "URL or file path cannot be empty."
		m.add.inlineIsErr = true
		return m, nil
	}
	formatID := ""
	if m.add.preset == core.PresetCustom {
		formatID = strings.TrimSpace(m.add.formatID)
	}
	if m.addEffectiveEngine() == core.EngineYtDlp && m.add.preset == core.PresetCustom && formatID == "" {
		if m.add.playlist {
			m.add.inlineMsg = "Custom format is unavailable in Playlist mode; choose a quality preset."
		} else {
			m.add.inlineMsg = "Select a format (press f) or choose another quality."
		}
		m.add.inlineIsErr = true
		return m, nil
	}

	m.add.cancelProbe()
	m.add.submitting = true
	m.add.submitGen++

	cfg := m.snap.Config
	outputName := ""
	if m.addRenameEligible() {
		outputName = core.SanitizeFileName(m.add.nameInput.Value())
	}
	media := core.MediaOptionsFromConfig(cfg)
	media.Preset = m.add.preset
	media.FormatID = formatID
	media.Playlist = m.addEffectiveEngine() == core.EngineYtDlp && (m.add.playlist || core.IsPlaylistURL(rawInput))
	media.OutputName = outputName
	req := core.AddRequest{
		Input:                 m.addRawInput(),
		Dir:                   strings.TrimSpace(m.add.dirInput.Value()),
		Engine:                m.add.engine,
		Media:                 media,
		UseAria2DownloaderSet: true,
		SubtitlesSet:          true,
	}
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) == 1 && !core.IsBatchFilePath(lines[0]) {
		eng := m.addEffectiveEngine()
		if eng == core.EngineYtDlp && !media.Playlist && m.add.probe != nil {
			resolved := core.ResolvePresetQuality(*m.add.probe, m.add.preset, formatID, cfg.YtDlpAudioFormat)
			if outputName != "" {
				req.Title = outputName
			} else if strings.TrimSpace(m.add.probe.Title) != "" {
				req.Title = core.SanitizeText(m.add.probe.Title)
			}
			req.TotalBytes = resolved.TotalBytes
			req.Format = resolved.Label
		} else if eng == core.EngineAria2 && m.add.directMeta != nil {
			if outputName != "" {
				req.Title = outputName
			} else if strings.TrimSpace(m.add.directMeta.FileName) != "" {
				req.Title = core.SanitizeText(m.add.directMeta.FileName)
			}
			req.TotalBytes = m.add.directMeta.Size
		}
	}
	m.add.inlineMsg = "Submitting..."
	m.add.inlineIsErr = false
	return m, addCmd(m.svc, req, m.add.submitGen)
}

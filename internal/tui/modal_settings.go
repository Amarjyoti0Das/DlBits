package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type settingsGroup int

const (
	settingsGroupGeneral settingsGroup = iota
	settingsGroupYtDlp
	settingsGroupAdvanced
)

func settingsGroupLabel(group settingsGroup) string {
	switch group {
	case settingsGroupGeneral:
		return "General"
	case settingsGroupYtDlp:
		return core.YtDlpBinary
	case settingsGroupAdvanced:
		return "Advanced"
	default:
		return ""
	}
}

type settingsFieldSpec struct {
	label            string
	placeholder      string
	configField      string
	isToggle         bool
	advanced         bool
	group            settingsGroup
	externalReadOnly bool
}

var settingsFieldSpecs = [settingsFieldCount]settingsFieldSpec{
	setFieldDownloadDir:       {label: core.LabelSaveFolder, placeholder: "/path/to/downloads", configField: core.ConfigFieldDownloadDir, group: settingsGroupGeneral},
	setFieldMaxConcurrent:     {label: core.LabelParallelDownloads, placeholder: fmt.Sprintf("1-%d", core.MaxConcurrentDownloadsLimit), configField: core.ConfigFieldMaxConcurrentDownloads, group: settingsGroupGeneral},
	setFieldTheme:             {label: "Theme", configField: core.ConfigFieldTheme, isToggle: true, group: settingsGroupGeneral},
	setFieldYtDlpUseAria2:     {label: core.LabelUseAria2ForYtDlp, configField: core.ConfigFieldYtDlpUseAria2, isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpAudioFormat:  {label: core.LabelAudioFormat, configField: core.ConfigFieldYtDlpAudioFormat, isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpVideoFormat:  {label: core.LabelVideoFormat, configField: core.ConfigFieldYtDlpVideoFormat, isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpSubtitles:    {label: core.LabelSubtitles, configField: core.ConfigFieldYtDlpSubtitles, isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpCookies:      {label: core.LabelCookiesFile, placeholder: "/path/to/cookies.txt", configField: core.ConfigFieldYtDlpCookiesFile, group: settingsGroupYtDlp},
	setFieldAdvanced:          {label: "Advanced options", isToggle: true, group: settingsGroupAdvanced},
	setFieldAria2Split:        {label: core.LabelSplitsPerDownload, placeholder: fmt.Sprintf("1-%d", core.MaxAria2SplitLimit), configField: core.ConfigFieldAria2Split, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldAria2MaxConn:      {label: core.LabelConnectionsPerServer, placeholder: fmt.Sprintf("1-%d", core.MaxAria2ConnPerServerLimit), configField: core.ConfigFieldAria2MaxConnPerServer, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldGlobalDL:          {label: core.LabelDownloadSpeedLimit, placeholder: "0, 500K, 10M", configField: core.ConfigFieldGlobalDownloadLimit, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldGlobalUL:          {label: core.LabelUploadSpeedLimit, placeholder: "0, 500K, 5M", configField: core.ConfigFieldGlobalUploadLimit, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldUserAgent:         {label: core.LabelUserAgent, placeholder: "optional", configField: core.ConfigFieldUserAgent, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldProxyURL:          {label: core.LabelProxyURL, placeholder: "http://" + core.DefaultHost, configField: core.ConfigFieldProxyURL, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldExternalRPCURL:    {label: core.LabelExternalRPCURL, placeholder: core.DefaultExternalRPCURL, configField: core.ConfigFieldExternalRPCURL, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldExternalRPCSecret: {label: core.LabelExternalRPCSecret, placeholder: "optional", configField: core.ConfigFieldExternalRPCSecret, advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
}

type settingsFormState struct {
	focus        int
	offset       int
	inputs       [settingsFieldCount]textinput.Model
	useAria2     bool
	audioFormat  string
	videoFormat  string
	subtitles    bool
	theme        string
	showAdvanced bool
	saving       bool
	saveGen      uint64
	inlineErr    string
}

func (m *Model) initSettingsForm() {
	cfg := m.snap.Config
	inputW := m.settingsInputWidth()
	initialValues := [settingsFieldCount]string{
		setFieldDownloadDir:       core.SanitizeText(cfg.DownloadDir),
		setFieldMaxConcurrent:     strconv.Itoa(cfg.MaxConcurrentDownloads),
		setFieldAria2Split:        strconv.Itoa(cfg.Aria2Split),
		setFieldAria2MaxConn:      strconv.Itoa(cfg.Aria2MaxConnPerServer),
		setFieldGlobalDL:          core.SanitizeText(cfg.GlobalDownloadLimit),
		setFieldGlobalUL:          core.SanitizeText(cfg.GlobalUploadLimit),
		setFieldUserAgent:         core.SanitizeText(cfg.UserAgent),
		setFieldProxyURL:          core.SanitizeText(cfg.ProxyURL),
		setFieldExternalRPCURL:    core.SanitizeText(cfg.ExternalRPCURL),
		setFieldExternalRPCSecret: cfg.ExternalRPCSecret,
		setFieldYtDlpCookies:      core.SanitizeText(cfg.YtDlpCookiesFile),
	}

	var inputs [settingsFieldCount]textinput.Model
	for i, spec := range settingsFieldSpecs {
		if spec.isToggle {
			continue
		}
		ti := newTextInput(spec.placeholder, inputW, m.styles)
		if i == setFieldExternalRPCSecret {
			ti.EchoMode = textinput.EchoPassword
		}
		ti.SetValue(initialValues[i])
		inputs[i] = ti
	}

	nextSaveGen := m.settings.saveGen + 1
	m.settings = settingsFormState{
		focus:        setFieldDownloadDir,
		offset:       0,
		inputs:       inputs,
		useAria2:     cfg.YtDlpUseAria2,
		audioFormat:  core.NormalizeAudioFormat(cfg.YtDlpAudioFormat),
		videoFormat:  core.NormalizeVideoFormat(cfg.YtDlpVideoFormat),
		subtitles:    cfg.YtDlpSubtitles,
		theme:        core.NormalizeTheme(cfg.Theme),
		showAdvanced: false,
		saveGen:      nextSaveGen,
	}
	m.syncSettingsFocus()
	m.clampSettingsOffset()
}

func (m Model) settingsFieldVisible(i int) bool {
	if i < 0 || i >= settingsFieldCount {
		return false
	}
	return !settingsFieldSpecs[i].advanced || m.settings.showAdvanced
}

func (m Model) settingsFieldExternalReadOnly(i int) bool {
	return m.snap.Health.Aria2External && settingsFieldSpecs[i].externalReadOnly
}

func (m Model) settingsFieldEditable(i int) bool {
	return m.settingsFieldVisible(i) && !m.settingsFieldExternalReadOnly(i)
}

func (m Model) settingsDisplayedFieldIndices() []int {
	indices := make([]int, 0, settingsFieldCount)
	for i := 0; i < settingsFieldCount; i++ {
		if m.settingsFieldVisible(i) {
			indices = append(indices, i)
		}
	}
	return indices
}

func (m Model) settingsFocusIsToggle() bool {
	return m.settings.focus >= 0 && m.settings.focus < settingsFieldCount && settingsFieldSpecs[m.settings.focus].isToggle
}

func (m Model) settingsEditableFieldIndices() []int {
	indices := make([]int, 0, settingsFieldCount)
	for _, i := range m.settingsDisplayedFieldIndices() {
		if m.settingsFieldEditable(i) {
			indices = append(indices, i)
		}
	}
	return indices
}

func (m *Model) setSettingsFocus(idx int) {
	m.settings.focus = idx
	m.clampSettingsOffset()
	m.syncSettingsFocus()
}

func (m *Model) syncSettingsFocus() {
	for i, spec := range settingsFieldSpecs {
		if spec.isToggle {
			continue
		}
		m.settings.inputs[i].Blur()
	}
	visible := m.settingsEditableFieldIndices()
	if len(visible) == 0 {
		return
	}
	found := false
	for _, idx := range visible {
		if idx == m.settings.focus {
			found = true
			break
		}
	}
	if !found {
		m.settings.focus = visible[0]
	}
	if m.settingsFocusIsToggle() {
		return
	}
	if m.settings.focus >= 0 && m.settings.focus < settingsFieldCount {
		m.settings.inputs[m.settings.focus].Focus()
	}
}

func (m *Model) clampSettingsOffset() {
	fields := m.settingsDisplayedFieldIndices()
	if len(fields) == 0 {
		m.settings.offset = 0
		return
	}
	focusRow := 0
	for i, idx := range fields {
		if idx == m.settings.focus {
			focusRow = i
			break
		}
	}
	offset, _ := m.settingsFitFor(m.height, focusRow, m.settings.offset)
	m.settings.offset = offset
	m.settings.focus = fields[focusRow]
}

func (m Model) updateSettingsModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case keyEsc:
		m.applyTheme(m.snap.Config.Theme)
		m.modal = modalNone
		m.blurAllInputs()
		return m, nil
	case keyCtrlS, keyEnter:
		return m.submitSettings()
	case keyTab, keyDown:
		m.moveSettingsFocus(1)
		return m, nil
	case keyShiftTab, keyUp:
		m.moveSettingsFocus(-1)
		return m, nil
	case keyVimTop, keyVimEnd:
		if m.settingsFocusIsToggle() {
			if key == keyVimTop {
				m.jumpSettingsFocus(0)
			} else {
				m.jumpSettingsFocus(len(m.settingsEditableFieldIndices()) - 1)
			}
			return m, nil
		}
	case keyPgUp, keyPgDown:
		delta := m.settingsVisibleRows()
		if key == keyPgUp {
			delta = -delta
		}
		m.stepSettingsFocus(delta)
		return m, nil
	case keyVimDown, keyVimUp:
		if m.settingsFocusIsToggle() {
			if key == keyVimDown {
				m.moveSettingsFocus(1)
			} else {
				m.moveSettingsFocus(-1)
			}
			return m, nil
		}
	}

	if m.settingsFocusIsToggle() {
		switch key {
		case keyLeft:
			m.stepSettingsToggle(m.settings.focus, -1)
		case keyRight, keySpace:
			m.stepSettingsToggle(m.settings.focus, 1)
		}
		return m, nil
	}
	if m.settings.focus >= 0 && m.settings.focus < settingsFieldCount {
		var cmd tea.Cmd
		m.settings.inputs[m.settings.focus], cmd = m.settings.inputs[m.settings.focus].Update(msg)
		m.settings.inlineErr = ""
		return m, cmd
	}
	return m, nil
}

func (m *Model) settingsFocusPos(visible []int) int {
	for i, idx := range visible {
		if idx == m.settings.focus {
			return i
		}
	}
	return 0
}

func (m *Model) setSettingsFocusPos(visible []int, pos int) {
	if len(visible) == 0 {
		return
	}
	m.setSettingsFocus(visible[clampInt(pos, 0, len(visible)-1)])
}

func (m *Model) moveSettingsFocus(delta int) {
	visible := m.settingsEditableFieldIndices()
	if len(visible) == 0 {
		return
	}
	pos := (m.settingsFocusPos(visible) + delta + len(visible)) % len(visible)
	m.setSettingsFocusPos(visible, pos)
}

func (m *Model) stepSettingsFocus(delta int) {
	visible := m.settingsEditableFieldIndices()
	if len(visible) == 0 {
		return
	}
	m.setSettingsFocusPos(visible, m.settingsFocusPos(visible)+delta)
}

func (m *Model) jumpSettingsFocus(pos int) {
	m.setSettingsFocusPos(m.settingsEditableFieldIndices(), pos)
}

func (m *Model) stepSettingsToggle(field int, dir int) {
	m.settings.inlineErr = ""
	switch field {
	case setFieldYtDlpUseAria2:
		m.settings.useAria2 = !m.settings.useAria2
	case setFieldYtDlpAudioFormat:
		m.settings.audioFormat = cycleSlice(core.AudioFormats, m.settings.audioFormat, dir)
	case setFieldYtDlpVideoFormat:
		m.settings.videoFormat = cycleSlice(core.VideoFormats, m.settings.videoFormat, dir)
	case setFieldYtDlpSubtitles:
		m.settings.subtitles = !m.settings.subtitles
	case setFieldTheme:
		m.settings.theme = cycleSlice(core.ThemeNames(), m.settings.theme, dir)
		m.applyTheme(m.settings.theme)
	case setFieldAdvanced:
		m.settings.showAdvanced = !m.settings.showAdvanced
		m.clampSettingsOffset()
		m.syncSettingsFocus()
	}
}

func (m Model) clickSettings(x, y, left, top, boxW, boxH int) (tea.Model, tea.Cmd) {
	if x < left+1 || x >= left+boxW-1 || y < top+1 || y >= top+boxH-1 {
		return m, nil
	}
	vp := m.settingsViewport(m.height)
	if field, ok := vp.fieldAt[y-top-modalFrameHeaderRows]; ok && m.settingsFieldEditable(field) {
		m.settings.focus = field
		m.clampSettingsOffset()
		m.syncSettingsFocus()
		if settingsFieldSpecs[field].isToggle {
			m.stepSettingsToggle(field, 1)
		}
	}
	return m, nil
}

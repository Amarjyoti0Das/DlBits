package tui

import (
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
	isToggle         bool
	advanced         bool
	group            settingsGroup
	externalReadOnly bool
}

var settingsFieldSpecs = [settingsFieldCount]settingsFieldSpec{
	setFieldDownloadDir:       {label: "Save folder", placeholder: "/path/to/downloads", group: settingsGroupGeneral},
	setFieldMaxConcurrent:     {label: "Parallel downloads", placeholder: "1-32", group: settingsGroupGeneral},
	setFieldTheme:             {label: "Theme", isToggle: true, group: settingsGroupGeneral},
	setFieldYtDlpUseAria2:     {label: "yt-dlp uses aria2c", isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpAudioFormat:  {label: "Audio format", isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpSubtitles:    {label: "Subtitles", isToggle: true, group: settingsGroupYtDlp},
	setFieldYtDlpCookies:      {label: "Cookies file", placeholder: "/path/to/cookies.txt", group: settingsGroupYtDlp},
	setFieldAdvanced:          {label: "Advanced options", isToggle: true, group: settingsGroupAdvanced},
	setFieldAria2Split:        {label: "Split per download", placeholder: "1-64", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldAria2MaxConn:      {label: "Connections/server", placeholder: "1-16", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldGlobalDL:          {label: "Download speed limit", placeholder: "0, 500K, 10M", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldGlobalUL:          {label: "Upload speed limit", placeholder: "0, 500K, 5M", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldUserAgent:         {label: "User-Agent", placeholder: "optional", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldProxyURL:          {label: "Proxy URL", placeholder: "http://127.0.0.1", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldExternalRPCURL:    {label: "External RPC URL", placeholder: "http://127.0.0.1:6800/jsonrpc", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
	setFieldExternalRPCSecret: {label: "External RPC secret", placeholder: "optional", advanced: true, group: settingsGroupAdvanced, externalReadOnly: true},
}

type settingsFormState struct {
	focus        int
	offset       int
	inputs       map[int]textinput.Model
	useAria2     bool
	audioFormat  string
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
	initialValues := map[int]string{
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

	inputs := make(map[int]textinput.Model, len(initialValues))
	for i, spec := range settingsFieldSpecs {
		if spec.isToggle {
			continue
		}
		ti := newTextInput(spec.placeholder, inputW, m.styles)
		if i == setFieldExternalRPCSecret {
			ti.EchoMode = textinput.EchoPassword
		}
		if val, ok := initialValues[i]; ok {
			ti.SetValue(val)
		}
		inputs[i] = ti
	}

	nextSaveGen := m.settings.saveGen + 1
	m.settings = settingsFormState{
		focus:        setFieldDownloadDir,
		offset:       0,
		inputs:       inputs,
		useAria2:     cfg.YtDlpUseAria2,
		audioFormat:  core.NormalizeAudioFormat(cfg.YtDlpAudioFormat),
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
	order := []int{
		setFieldDownloadDir,
		setFieldMaxConcurrent,
		setFieldTheme,
		setFieldYtDlpUseAria2,
		setFieldYtDlpAudioFormat,
		setFieldYtDlpSubtitles,
		setFieldYtDlpCookies,
		setFieldAdvanced,
		setFieldAria2Split,
		setFieldAria2MaxConn,
		setFieldGlobalDL,
		setFieldGlobalUL,
		setFieldUserAgent,
		setFieldProxyURL,
		setFieldExternalRPCURL,
		setFieldExternalRPCSecret,
	}
	indices := make([]int, 0, len(order))
	for _, i := range order {
		if m.settingsFieldVisible(i) {
			indices = append(indices, i)
		}
	}
	return indices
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

func (m *Model) syncSettingsFocus() {
	for i, ti := range m.settings.inputs {
		ti.Blur()
		m.settings.inputs[i] = ti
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
	if m.settings.focus < 0 || m.settings.focus >= settingsFieldCount || settingsFieldSpecs[m.settings.focus].isToggle {
		return
	}
	if ti, ok := m.settings.inputs[m.settings.focus]; ok {
		ti.Focus()
		m.settings.inputs[m.settings.focus] = ti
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
	case "esc":
		m.applyTheme(m.snap.Config.Theme)
		m.modal = modalNone
		m.blurAllInputs()
		return m, nil
	case "ctrl+s", "enter":
		return m.submitSettings()
	case "tab", "down":
		m.moveSettingsFocus(1)
		return m, nil
	case "shift+tab", "up":
		m.moveSettingsFocus(-1)
		return m, nil
	case "g", "G":
		if m.settings.focus >= 0 && m.settings.focus < settingsFieldCount && settingsFieldSpecs[m.settings.focus].isToggle {
			if key == "g" {
				m.jumpSettingsFocus(0)
			} else {
				m.jumpSettingsFocus(len(m.settingsEditableFieldIndices()) - 1)
			}
			return m, nil
		}
	case "pgup", "pgdown":
		delta := m.settingsVisibleRows()
		if key == "pgup" {
			delta = -delta
		}
		m.stepSettingsFocus(delta)
		return m, nil
	case "j", "k":
		if m.settings.focus >= 0 && m.settings.focus < settingsFieldCount && settingsFieldSpecs[m.settings.focus].isToggle {
			if key == "j" {
				m.moveSettingsFocus(1)
			} else {
				m.moveSettingsFocus(-1)
			}
			return m, nil
		}
	}

	if m.settings.focus >= 0 && m.settings.focus < settingsFieldCount && settingsFieldSpecs[m.settings.focus].isToggle {
		if key == "left" || key == "right" || key == " " {
			m.settings.inlineErr = ""
		}
	}

	switch m.settings.focus {
	case setFieldYtDlpUseAria2:
		if key == "left" || key == "right" || key == " " {
			m.settings.useAria2 = !m.settings.useAria2
		}
		return m, nil
	case setFieldYtDlpAudioFormat:
		switch key {
		case "left":
			m.settings.audioFormat = cycleSlice(core.AudioFormats, m.settings.audioFormat, -1)
		case "right", " ":
			m.settings.audioFormat = cycleSlice(core.AudioFormats, m.settings.audioFormat, 1)
		}
		return m, nil
	case setFieldYtDlpSubtitles:
		if key == "left" || key == "right" || key == " " {
			m.settings.subtitles = !m.settings.subtitles
		}
		return m, nil
	case setFieldTheme:
		switch key {
		case "left":
			m.settings.theme = cycleSlice(core.ThemeNames(), m.settings.theme, -1)
			m.applyTheme(m.settings.theme)
		case "right", " ":
			m.settings.theme = cycleSlice(core.ThemeNames(), m.settings.theme, 1)
			m.applyTheme(m.settings.theme)
		}
		return m, nil
	case setFieldAdvanced:
		if key == "left" || key == "right" || key == " " {
			m.settings.showAdvanced = !m.settings.showAdvanced
			m.clampSettingsOffset()
			m.syncSettingsFocus()
		}
		return m, nil
	default:
		if ti, ok := m.settings.inputs[m.settings.focus]; ok {
			var cmd tea.Cmd
			ti, cmd = ti.Update(msg)
			m.settings.inputs[m.settings.focus] = ti
			m.settings.inlineErr = ""
			return m, cmd
		}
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
	m.settings.focus = visible[clampInt(pos, 0, len(visible)-1)]
	m.clampSettingsOffset()
	m.syncSettingsFocus()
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

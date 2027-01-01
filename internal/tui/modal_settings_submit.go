package tui

import (
	"errors"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Model) focusSettingsError(err error) {
	var cfgErr *core.ConfigValidationError
	if !errors.As(err, &cfgErr) {
		return
	}
	field := -1
	for i, spec := range settingsFieldSpecs {
		if spec.configField != "" && spec.configField == cfgErr.Field {
			field = i
			break
		}
	}
	if field < 0 || m.settingsFieldExternalReadOnly(field) {
		return
	}
	if settingsFieldSpecs[field].advanced {
		m.settings.showAdvanced = true
	}
	if !m.settingsFieldEditable(field) {
		return
	}
	m.settings.focus = field
	m.clampSettingsOffset()
	m.syncSettingsFocus()
}

func (m Model) settingsValue(field int) string {
	if field >= 0 && field < settingsFieldCount && !settingsFieldSpecs[field].isToggle {
		return m.settings.inputs[field].Value()
	}
	return ""
}

func (m *Model) settingsParseIntField(field int) (int, bool) {
	val, err := strconv.Atoi(strings.TrimSpace(m.settingsValue(field)))
	if err == nil {
		return val, true
	}
	m.settings.inlineErr = settingsFieldSpecs[field].label + " must be an integer."
	if settingsFieldSpecs[field].advanced {
		m.settings.showAdvanced = true
	}
	m.settings.focus = field
	m.clampSettingsOffset()
	m.syncSettingsFocus()
	return 0, false
}

func (m Model) submitSettings() (tea.Model, tea.Cmd) {
	if m.settings.saving {
		return m, nil
	}
	maxConc, ok := m.settingsParseIntField(setFieldMaxConcurrent)
	if !ok {
		return m, nil
	}
	split := m.snap.Config.Aria2Split
	maxConn := m.snap.Config.Aria2MaxConnPerServer
	if !m.settingsFieldExternalReadOnly(setFieldAria2Split) {
		var ok bool
		split, ok = m.settingsParseIntField(setFieldAria2Split)
		if !ok {
			return m, nil
		}
		maxConn, ok = m.settingsParseIntField(setFieldAria2MaxConn)
		if !ok {
			return m, nil
		}
	}

	cfg := m.snap.Config
	cfg.DownloadDir = strings.TrimSpace(m.settingsValue(setFieldDownloadDir))
	cfg.MaxConcurrentDownloads = maxConc
	cfg.YtDlpUseAria2 = m.settings.useAria2
	cfg.YtDlpAudioFormat = m.settings.audioFormat
	cfg.YtDlpVideoFormat = m.settings.videoFormat
	cfg.YtDlpSubtitles = m.settings.subtitles
	cfg.YtDlpCookiesFile = strings.TrimSpace(m.settingsValue(setFieldYtDlpCookies))
	cfg.Theme = core.NormalizeTheme(m.settings.theme)
	if !m.settingsFieldExternalReadOnly(setFieldAria2Split) {
		cfg.Aria2Split = split
		cfg.Aria2MaxConnPerServer = maxConn
		cfg.GlobalDownloadLimit = strings.TrimSpace(m.settingsValue(setFieldGlobalDL))
		cfg.GlobalUploadLimit = strings.TrimSpace(m.settingsValue(setFieldGlobalUL))
		cfg.UserAgent = strings.TrimSpace(m.settingsValue(setFieldUserAgent))
		cfg.ProxyURL = strings.TrimSpace(m.settingsValue(setFieldProxyURL))
		cfg.ExternalRPCURL = strings.TrimSpace(m.settingsValue(setFieldExternalRPCURL))
		cfg.ExternalRPCSecret = m.settingsValue(setFieldExternalRPCSecret)
	}
	if err := core.ValidateConfig(cfg); err != nil {
		m.settings.inlineErr = core.SanitizeText(err.Error())
		m.focusSettingsError(err)
		return m, nil
	}
	m.settings.saving = true
	m.settings.saveGen++
	m.settings.inlineErr = ""
	return m, updateConfigCmd(m.svc, cfg, m.settings.saveGen)
}

package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestSettingsLiveThemePreviewAndRevertOnEsc(t *testing.T) {
	cfg := core.DefaultConfig("/tmp")
	cfg.Theme = "tokyo"
	svc := newFakeService(app.Snapshot{Config: cfg})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	m.initSettingsForm()
	m.modal = modalSettings
	m.settings.focus = setFieldTheme
	m.syncSettingsFocus()

	initialTheme := m.themeName
	if initialTheme != "tokyo" {
		t.Fatalf("expected initial theme tokyo, got %q", initialTheme)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = next.(Model)
	if m.themeName == initialTheme {
		t.Fatalf("expected live theme preview to change theme from %q", initialTheme)
	}
	if m.themeName != m.settings.theme {
		t.Fatalf("expected model theme %q to match settings theme %q", m.themeName, m.settings.theme)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.modal != modalNone {
		t.Fatalf("expected settings modal to close on Esc")
	}
	if m.themeName != initialTheme {
		t.Fatalf("expected Esc to revert theme to %q, got %q", initialTheme, m.themeName)
	}
}

func TestSettingsThemeSwatchAndToggleJK(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 28
	m.urlActive = false
	m.quickURLInput.Blur()

	m, _ = sendKey(m, "s")
	if m.modal != modalSettings {
		t.Fatalf("expected settings modal open")
	}
	m.settings.focus = setFieldTheme
	m.clampSettingsOffset()
	m.syncSettingsFocus()

	plain := sgrEscapeRe.ReplaceAllString(m.renderSettingsModal(m.height), "")
	if !strings.Contains(plain, "● ● ● ●") {
		t.Fatalf("expected theme swatch in settings modal:\n%s", plain)
	}

	m, _ = sendKey(m, "k")
	if m.settings.focus != setFieldMaxConcurrent {
		t.Fatalf("expected k on toggle field to move focus to parallel downloads (%d), got %d", setFieldMaxConcurrent, m.settings.focus)
	}
	m.settings.focus = setFieldYtDlpUseAria2
	m.syncSettingsFocus()
	m, _ = sendKey(m, "j")
	if m.settings.focus != setFieldYtDlpAudioFormat {
		t.Fatalf("expected j on toggle field to move focus to audio format (%d), got %d", setFieldYtDlpAudioFormat, m.settings.focus)
	}
}

func TestSettingsGroupedLayoutAndShortTerminalFit(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings
	m.settings.showAdvanced = true
	m.syncSettingsFocus()
	m.clampSettingsOffset()

	plain := sgrEscapeRe.ReplaceAllString(m.renderSettingsModal(m.height), "")
	for _, want := range []string{"General", "yt-dlp", "Advanced", "Download speed limit:", "Theme:", "● ● ● ●"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("expected grouped settings modal to contain %q:\n%s", want, plain)
		}
	}
	for _, line := range strings.Split(plain, "\n") {
		if lipgloss.Width(line) > m.modalBoxWidth() {
			t.Fatalf("settings line exceeds modal width %d: %q", m.modalBoxWidth(), line)
		}
	}

	m.height = 13
	m.settings.inlineErr = "Split per download must be an integer."
	m.settings.focus = setFieldAdvanced
	m.clampSettingsOffset()
	m.syncSettingsFocus()
	box := m.renderSettingsModal(m.height)
	if lipgloss.Height(box) > m.height {
		t.Fatalf("settings modal height %d exceeds terminal height %d", lipgloss.Height(box), m.height)
	}
	shortPlain := sgrEscapeRe.ReplaceAllString(box, "")
	if !strings.Contains(shortPlain, "Error: Split per download") || !strings.Contains(shortPlain, "Advanced options") {
		t.Fatalf("expected inline error and focused field to remain visible on short terminal:\n%s", shortPlain)
	}
	for _, line := range strings.Split(shortPlain, "\n") {
		if lipgloss.Width(line) > m.modalBoxWidth() {
			t.Fatalf("short settings line exceeds modal width %d: %q", m.modalBoxWidth(), line)
		}
	}
}

func TestSettingsInvalidFieldFocusAndAutoExpand(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings

	setInput := func(field int, val string) {
		ti := m.settings.inputs[field]
		ti.SetValue(val)
		m.settings.inputs[field] = ti
	}

	setInput(setFieldMaxConcurrent, "abc")
	m, cmd := sendKey(m, "ctrl+s")
	if cmd != nil || m.settings.focus != setFieldMaxConcurrent || !strings.Contains(m.settings.inlineErr, "Parallel downloads") {
		t.Fatalf("expected invalid parallel downloads to keep focus there, got focus=%d err=%q cmd=%v", m.settings.focus, m.settings.inlineErr, cmd)
	}
	setInput(setFieldMaxConcurrent, "3")
	setInput(setFieldAria2Split, "bad")
	m.settings.showAdvanced = false
	m, cmd = sendKey(m, "ctrl+s")
	if cmd != nil || !m.settings.showAdvanced || m.settings.focus != setFieldAria2Split {
		t.Fatalf("expected invalid advanced field to expand Advanced and focus it, got showAdvanced=%v focus=%d cmd=%v", m.settings.showAdvanced, m.settings.focus, cmd)
	}
	setInput(setFieldAria2Split, "8")
	setInput(setFieldDownloadDir, "")
	m, cmd = sendKey(m, "ctrl+s")
	if cmd != nil || m.settings.focus != setFieldDownloadDir || !strings.Contains(m.settings.inlineErr, "download directory") {
		t.Fatalf("expected validation error to focus download directory, got focus=%d err=%q cmd=%v", m.settings.focus, m.settings.inlineErr, cmd)
	}
}

func TestSettingsExternalReadOnlyFieldsPreserved(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	cfg.ExternalRPCURL = "http://127.0.0.1:6800/jsonrpc"
	cfg.Aria2Split = 6
	cfg.GlobalUploadLimit = "1M"
	svc := newFakeService(app.Snapshot{Config: cfg, Health: core.EngineHealth{Aria2External: true}})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings
	m.settings.showAdvanced = true
	m.syncSettingsFocus()
	m.clampSettingsOffset()

	plain := sgrEscapeRe.ReplaceAllString(m.renderSettingsModal(m.height), "")
	if !strings.Contains(plain, "External aria2 @ 127.0.0.1:6800") || !strings.Contains(plain, "[read-only]") {
		t.Fatalf("expected external RPC banner and read-only fields:\n%s", plain)
	}
	for _, idx := range m.settingsEditableFieldIndices() {
		if settingsFieldSpecs[idx].externalReadOnly {
			t.Fatalf("read-only field %d should not be focusable", idx)
		}
	}

	ti := m.settings.inputs[setFieldGlobalUL]
	ti.SetValue("bad")
	m.settings.inputs[setFieldGlobalUL] = ti
	_, cmd := sendKey(m, "ctrl+s")
	if cmd == nil {
		t.Fatal("expected settings save to be submitted")
	}
	runCmd(t, m, cmd)
	if len(svc.updatedCfgs) != 1 {
		t.Fatalf("expected one UpdateConfig call, got %d", len(svc.updatedCfgs))
	}
	if svc.updatedCfgs[0].Aria2Split != 6 || svc.updatedCfgs[0].GlobalUploadLimit != "1M" {
		t.Fatalf("expected external global options to be preserved, got split=%d upload=%q", svc.updatedCfgs[0].Aria2Split, svc.updatedCfgs[0].GlobalUploadLimit)
	}
}

func TestSettingsPageAndJumpKeys(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 14
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings
	page := m.settingsVisibleRows()
	if page >= len(m.settingsEditableFieldIndices()) {
		t.Fatalf("expected scrollable settings list, got page=%d", page)
	}

	m, _ = sendKey(m, "pgdown")
	if m.settings.focus != m.settingsEditableFieldIndices()[page] {
		t.Fatalf("expected pgdown to advance by %d editable fields, got %d", page, m.settings.focus)
	}
	m, _ = sendKey(m, "G")
	if m.settings.focus != setFieldAdvanced {
		t.Fatalf("expected G to jump to last editable field, got %d", m.settings.focus)
	}
	m, _ = sendKey(m, "g")
	if m.settings.focus != setFieldDownloadDir {
		t.Fatalf("expected g to jump to first editable field, got %d", m.settings.focus)
	}
	m.settings.focus = setFieldTheme
	m.syncSettingsFocus()
	m, _ = sendKey(m, "G")
	if m.settings.focus != setFieldAdvanced {
		t.Fatalf("expected G on toggle field to jump to last editable field, got %d", m.settings.focus)
	}
	page = m.settingsVisibleRows()
	m, _ = sendKey(m, "pgup")
	want := m.settingsEditableFieldIndices()[len(m.settingsEditableFieldIndices())-1-page]
	if m.settings.focus != want {
		t.Fatalf("expected pgup to step back by %d editable fields, got %d want %d", page, m.settings.focus, want)
	}
}

func TestSettingsFocusErrorMapsExtendedFields(t *testing.T) {
	cases := []struct {
		err      error
		want     int
		advanced bool
	}{
		{err: &core.ConfigValidationError{Field: "user_agent", Message: "user agent cannot contain control characters"}, want: setFieldUserAgent, advanced: true},
		{err: &core.ConfigValidationError{Field: "proxy_url", Message: "proxy URL must include scheme and host"}, want: setFieldProxyURL, advanced: true},
		{err: &core.ConfigValidationError{Field: "external_rpc_url", Message: "external RPC URL must include a host"}, want: setFieldExternalRPCURL, advanced: true},
		{err: &core.ConfigValidationError{Field: "yt_dlp_cookies_file", Message: "yt-dlp cookies file cannot contain control characters"}, want: setFieldYtDlpCookies, advanced: false},
	}
	for _, tc := range cases {
		svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
		m := NewModel(svc)
		m.width = 100
		m.height = 30
		m.openSettingsModal()
		m.focusSettingsError(tc.err)
		if m.settings.focus != tc.want {
			t.Fatalf("err=%q: focus=%d, want %d", tc.err.Error(), m.settings.focus, tc.want)
		}
		if tc.advanced && !m.settings.showAdvanced {
			t.Fatalf("err=%q: expected advanced section expanded", tc.err.Error())
		}
	}
}

func TestSettingsTextInputAllowsGKeys(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings
	m.settings.focus = setFieldDownloadDir
	m.syncSettingsFocus()

	m, _ = sendKey(m, "g")
	m, _ = sendKey(m, "G")
	if m.settings.focus != setFieldDownloadDir {
		t.Fatalf("expected focus to stay on download dir text input, got %d", m.settings.focus)
	}
	got := m.settings.inputs[setFieldDownloadDir].Value()
	if !strings.HasSuffix(got, "gG") {
		t.Fatalf("expected typed gG in download dir input, got %q", got)
	}
}

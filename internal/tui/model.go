package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func NewModel(svc app.Service) Model {
	var snap app.Snapshot
	var subCh <-chan struct{}
	if svc != nil {
		snap = svc.Snapshot()
		subCh = svc.Subscribe()
	}

	themeName := core.NormalizeTheme(snap.Config.Theme)
	styles := stylesForTheme(themeName)
	m := Model{
		svc:           svc,
		subCh:         subCh,
		snap:          snap,
		themeName:     themeName,
		styles:        styles,
		width:         defaultWidth,
		height:        defaultHeight,
		tab:           tabAll,
		collapsed:     make(map[string]bool),
		quickURLInput: newTextInput(quickURLPlaceholder, 40, styles),
		searchInput:   newTextInput("Search title, URL, ID, engine", 40, styles),
	}
	m.initAddForm()
	m.initSettingsForm()
	m.applyTheme(themeName)
	m.resizeInputs()
	if len(snap.Downloads) == 0 {
		m.urlActive = true
		m.quickURLInput.Focus()
	}
	m.spinnerActive = m.hasSpinnerWork()
	if svc != nil {
		if warn := startupHealthWarning(&snap.Health); warn != "" {
			m.toast.seq++
			m.toast.text = warn
			m.toast.kind = toastError
		}
	}
	return m
}

func (m Model) WithInitialToast(msg string) Model {
	clean := strings.TrimSpace(core.SanitizeText(msg))
	if clean == "" {
		return m
	}
	m.toast.seq++
	if existing := strings.TrimSpace(m.toast.text); existing != "" {
		m.toast.text = existing + " | " + clean
	} else {
		m.toast.text = clean
	}
	m.toast.kind = toastError
	return m
}

func startupHealthWarning(h *core.EngineHealth) string {
	var parts []string
	if msg := strings.TrimSpace(core.SanitizeText(h.HistoryWarning)); msg != "" {
		parts = append(parts, msg)
	}
	if !h.Aria2Available {
		if msg := strings.TrimSpace(core.SanitizeText(h.Aria2Message)); msg != "" {
			parts = append(parts, "aria2: "+msg)
		} else {
			parts = append(parts, "aria2 unavailable")
		}
	}
	if !h.YtDlpAvailable {
		if msg := strings.TrimSpace(core.SanitizeText(h.YtDlpMessage)); msg != "" {
			parts = append(parts, "yt-dlp: "+msg)
		} else {
			parts = append(parts, "yt-dlp unavailable")
		}
	}
	if !h.FFmpegAvailable {
		if msg := strings.TrimSpace(core.SanitizeText(h.FFmpegMessage)); msg != "" {
			parts = append(parts, "ffmpeg: "+msg)
		} else {
			parts = append(parts, "ffmpeg unavailable")
		}
	}
	return strings.Join(parts, " | ")
}

func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.subCh != nil {
		cmds = append(cmds, waitForSubCmd(m.subCh))
	}
	if m.spinnerActive {
		cmds = append(cmds, spinnerTickCmd(m.spinnerGen))
	}
	if m.toast.text != "" {
		seq := m.toast.seq
		cmds = append(cmds, tea.Tick(toastDuration, func(time.Time) tea.Msg {
			return toastClearMsg{seq: seq}
		}))
	}
	return tea.Batch(cmds...)
}

func (m *Model) hasSpinnerWork() bool {
	if m.add.probing {
		return true
	}
	for i := range m.snap.Downloads {
		st := m.snap.Downloads[i].Status
		if st == core.StatusActive || st == core.StatusProbing {
			return true
		}
	}
	return false
}

func (m *Model) quitCmd() tea.Cmd {
	m.add.cancelProbe()
	if m.svc != nil && m.subCh != nil {
		m.svc.Unsubscribe(m.subCh)
		m.subCh = nil
	}
	return tea.Quit
}

func (m *Model) ensureSpinnerCmd() tea.Cmd {
	if m.hasSpinnerWork() && !m.spinnerActive {
		m.spinnerActive = true
		m.spinnerGen++
		return spinnerTickCmd(m.spinnerGen)
	}
	return nil
}

func (m *Model) setToast(text string, kind toastKind) tea.Cmd {
	clean := strings.TrimSpace(core.SanitizeText(text))
	if clean == "" {
		m.toast.text = ""
		return nil
	}
	m.toast.seq++
	m.toast.text = clean
	m.toast.kind = kind
	seq := m.toast.seq
	return tea.Tick(toastDuration, func(time.Time) tea.Msg {
		return toastClearMsg{seq: seq}
	})
}

func (m *Model) clearToast() {
	m.toast.text = ""
}

func (m *Model) refreshSnapshot() {
	if m.svc != nil {
		m.snap = m.svc.Snapshot()
	}
	m.clampSelection()
}

func (m *Model) blurDashboardInputs() {
	m.urlActive = false
	m.quickURLInput.Blur()
	m.searchActive = false
	m.searchInput.Blur()
}

func (m *Model) applyTheme(name string) {
	normTheme := core.NormalizeTheme(name)
	m.themeName = normTheme
	m.styles = stylesForTheme(normTheme)
	applyThemeToInput(&m.quickURLInput, m.styles)
	applyThemeToInput(&m.searchInput, m.styles)
	applyThemeToInput(&m.palette.input, m.styles)
	applyThemeToInput(&m.add.urlInput, m.styles)
	applyThemeToInput(&m.add.dirInput, m.styles)
	applyThemeToInput(&m.add.nameInput, m.styles)
	for i, ti := range m.settings.inputs {
		applyThemeToInput(&ti, m.styles)
		m.settings.inputs[i] = ti
	}
}

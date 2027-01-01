package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type styleSet struct {
	footerBar         lipgloss.Style
	footerKeyCap      lipgloss.Style
	footerKeyDesc     lipgloss.Style
	footerMuted       lipgloss.Style
	footerSpeedDown   lipgloss.Style
	footerSpeedUp     lipgloss.Style
	sidebarHeader     lipgloss.Style
	accentBar         lipgloss.Style
	paneBox           lipgloss.Style
	paneBoxFocused    lipgloss.Style
	inspectorBox      lipgloss.Style
	promptBox         lipgloss.Style
	promptBoxFocused  lipgloss.Style
	modalBox          lipgloss.Style
	modalTitleBar     lipgloss.Style
	modalSection      lipgloss.Style
	title             lipgloss.Style
	spinner           lipgloss.Style
	muted             lipgloss.Style
	ok                lipgloss.Style
	warn              lipgloss.Style
	err               lipgloss.Style
	danger            lipgloss.Style
	divider           lipgloss.Style
	kvLabel           lipgloss.Style
	kvValue           lipgloss.Style
	speedDownload     lipgloss.Style
	speedUpload       lipgloss.Style
	badgeWarn         lipgloss.Style
	badgeErr          lipgloss.Style
	statusActive      lipgloss.Style
	statusQueued      lipgloss.Style
	statusPaused      lipgloss.Style
	statusDone        lipgloss.Style
	statusFailed      lipgloss.Style
	statusCanceled    lipgloss.Style
	engineAria2       lipgloss.Style
	engineYtDlp       lipgloss.Style
	barActive         lipgloss.Style
	barPaused         lipgloss.Style
	barDone           lipgloss.Style
	barFailed         lipgloss.Style
	barMuted          lipgloss.Style
	statusPillActive  lipgloss.Style
	statusPillPaused  lipgloss.Style
	statusPillDone    lipgloss.Style
	statusPillFailed  lipgloss.Style
	statusPillMuted   lipgloss.Style
	scrollThumb       lipgloss.Style
	scrollTrack       lipgloss.Style
	activeTab         lipgloss.Style
	inactiveTab       lipgloss.Style
	hoverTab          lipgloss.Style
	tableHeader       lipgloss.Style
	tableHeaderActive lipgloss.Style
	tableHeaderHover  lipgloss.Style
	selectedRow       lipgloss.Style
	menuSelected      lipgloss.Style
	rowSelectedBg     lipgloss.Style
	rowHoverBg        lipgloss.Style
	selectedBar       lipgloss.Style
	chipMuted         lipgloss.Style
	chipPrimary       lipgloss.Style
	chipDanger        lipgloss.Style
	chipHover         lipgloss.Style
	chipDangerHover   lipgloss.Style
	quickBtnIdle      lipgloss.Style
	quickBtnFocused   lipgloss.Style
	quickBtnReady     lipgloss.Style
	keyCap            lipgloss.Style
	keyDesc           lipgloss.Style
	fieldLabel        lipgloss.Style
	fieldActive       lipgloss.Style
	toastInfo         lipgloss.Style
	toastSuccess      lipgloss.Style
	toastError        lipgloss.Style
	errorBanner       lipgloss.Style
	inputPrompt       lipgloss.Style
	inputText         lipgloss.Style
	inputPlaceholder  lipgloss.Style
	inputCursor       lipgloss.Style
}

func stylesForTheme(name string) styleSet {
	p := paletteFor(name)
	border := lipgloss.RoundedBorder()
	const (
		modalPadX = 2
		inspPadX  = 1
	)
	return styleSet{
		footerBar: lipgloss.NewStyle().
			Foreground(p.Muted).
			Background(p.Elevated),
		footerKeyCap: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text).
			Background(p.Elevated),
		footerKeyDesc: lipgloss.NewStyle().
			Foreground(p.Muted).
			Background(p.Elevated),
		footerMuted: lipgloss.NewStyle().
			Foreground(p.Muted).
			Background(p.Elevated),
		footerSpeedDown: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Success).
			Background(p.Elevated),
		footerSpeedUp: lipgloss.NewStyle().
			Foreground(p.Warning).
			Background(p.Elevated),
		sidebarHeader: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Muted),
		accentBar: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Primary),
		paneBox: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Border),
		paneBoxFocused: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Primary),
		inspectorBox: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Border).
			Padding(0, inspPadX),
		promptBox: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Border).
			Padding(0, 1),
		promptBoxFocused: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Primary).
			Padding(0, 1),
		modalBox: lipgloss.NewStyle().
			Border(border).
			BorderForeground(p.Primary).
			Padding(0, modalPadX),
		modalTitleBar: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Primary),
		modalSection: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Secondary),
		title:             lipgloss.NewStyle().Bold(true).Foreground(p.Text),
		spinner:           lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		muted:             lipgloss.NewStyle().Foreground(p.Muted),
		ok:                lipgloss.NewStyle().Foreground(p.Success),
		warn:              lipgloss.NewStyle().Foreground(p.Warning),
		err:               lipgloss.NewStyle().Foreground(p.Danger),
		danger:            lipgloss.NewStyle().Bold(true).Foreground(p.Danger),
		divider:           lipgloss.NewStyle().Foreground(p.Border),
		kvLabel:           lipgloss.NewStyle().Foreground(p.Muted),
		kvValue:           lipgloss.NewStyle().Foreground(p.Text),
		speedDownload:     lipgloss.NewStyle().Bold(true).Foreground(p.Success),
		speedUpload:       lipgloss.NewStyle().Foreground(p.Warning),
		badgeWarn:         lipgloss.NewStyle().Foreground(p.Warning),
		badgeErr:          lipgloss.NewStyle().Foreground(p.Danger),
		statusActive:      lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		statusQueued:      lipgloss.NewStyle().Foreground(p.Muted),
		statusPaused:      lipgloss.NewStyle().Foreground(p.Amber),
		statusDone:        lipgloss.NewStyle().Foreground(p.Success),
		statusFailed:      lipgloss.NewStyle().Bold(true).Foreground(p.Danger),
		statusCanceled:    lipgloss.NewStyle().Foreground(p.Muted),
		engineAria2:       lipgloss.NewStyle().Foreground(p.Blue),
		engineYtDlp:       lipgloss.NewStyle().Foreground(p.Secondary),
		barActive:         lipgloss.NewStyle().Foreground(p.Primary),
		barPaused:         lipgloss.NewStyle().Foreground(p.Amber),
		barDone:           lipgloss.NewStyle().Foreground(p.Success),
		barFailed:         lipgloss.NewStyle().Foreground(p.Danger),
		barMuted:          lipgloss.NewStyle().Foreground(p.Border),
		statusPillActive:  lipgloss.NewStyle().Bold(true).Foreground(p.PillFg).Background(p.Primary),
		statusPillPaused:  lipgloss.NewStyle().Bold(true).Foreground(p.Amber).Background(p.Elevated),
		statusPillDone:    lipgloss.NewStyle().Bold(true).Foreground(p.Success).Background(p.Elevated),
		statusPillFailed:  lipgloss.NewStyle().Bold(true).Foreground(p.Danger).Background(p.Elevated),
		statusPillMuted:   lipgloss.NewStyle().Foreground(p.Muted).Background(p.Elevated),
		scrollThumb:       lipgloss.NewStyle().Foreground(p.Primary),
		scrollTrack:       lipgloss.NewStyle().Foreground(p.Border),
		activeTab:         lipgloss.NewStyle().Bold(true).Foreground(p.PillFg).Background(p.PillBg).Padding(0, 1),
		inactiveTab:       lipgloss.NewStyle().Foreground(p.Muted).Padding(0, 1),
		hoverTab:          lipgloss.NewStyle().Bold(true).Foreground(p.Text).Background(p.Elevated).Padding(0, 1),
		tableHeader:       lipgloss.NewStyle().Bold(true).Foreground(p.Muted),
		tableHeaderActive: lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		tableHeaderHover:  lipgloss.NewStyle().Bold(true).Foreground(p.Text).Underline(true),
		selectedRow:       lipgloss.NewStyle().Bold(true).Foreground(p.Text),
		menuSelected:      lipgloss.NewStyle().Bold(true).Foreground(p.Text).Background(p.SurfaceHigh),
		rowSelectedBg:     lipgloss.NewStyle().Background(p.SurfaceHigh),
		rowHoverBg:        lipgloss.NewStyle().Background(p.Elevated),
		selectedBar:       lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		chipMuted:         lipgloss.NewStyle().Foreground(p.Muted).Background(p.Elevated),
		chipPrimary:       lipgloss.NewStyle().Bold(true).Foreground(p.Primary).Background(p.SurfaceHigh),
		chipDanger:        lipgloss.NewStyle().Bold(true).Foreground(p.Danger).Background(p.Elevated),
		chipHover:         lipgloss.NewStyle().Bold(true).Foreground(p.PillFg).Background(p.Primary),
		chipDangerHover:   lipgloss.NewStyle().Bold(true).Foreground(p.PillFg).Background(p.Danger),
		quickBtnIdle:      lipgloss.NewStyle().Bold(true).Foreground(p.Text).Background(p.Elevated).Padding(0, 1),
		quickBtnFocused:   lipgloss.NewStyle().Bold(true).Foreground(p.Primary).Background(p.SurfaceHigh).Padding(0, 1),
		quickBtnReady:     lipgloss.NewStyle().Bold(true).Foreground(p.PillFg).Background(p.Primary).Padding(0, 1),
		keyCap:            lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		keyDesc:           lipgloss.NewStyle().Foreground(p.Muted),
		fieldLabel:        lipgloss.NewStyle().Foreground(p.Text),
		fieldActive:       lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		toastInfo:         lipgloss.NewStyle().Foreground(p.Primary).Background(p.Elevated),
		toastSuccess:      lipgloss.NewStyle().Foreground(p.Success).Background(p.Elevated),
		toastError:        lipgloss.NewStyle().Bold(true).Foreground(p.Danger).Background(p.Elevated),
		errorBanner:       lipgloss.NewStyle().Bold(true).Foreground(p.Danger).Background(p.Elevated),
		inputPrompt:       lipgloss.NewStyle().Bold(true).Foreground(p.Primary),
		inputText:         lipgloss.NewStyle().Foreground(p.Text),
		inputPlaceholder:  lipgloss.NewStyle().Foreground(p.Muted),
		inputCursor:       lipgloss.NewStyle().Foreground(p.PillFg).Background(p.Primary),
	}
}

func applyThemeToInput(ti *textinput.Model, th styleSet) {
	ti.PromptStyle = th.inputPrompt
	ti.TextStyle = th.inputText
	ti.PlaceholderStyle = th.inputPlaceholder
	ti.Cursor.Style = th.inputCursor
}

func (m Model) styleStatusStyle(status core.Status) lipgloss.Style {
	switch status {
	case core.StatusActive, core.StatusProbing:
		return m.styles.statusActive
	case core.StatusQueued:
		return m.styles.statusQueued
	case core.StatusPaused:
		return m.styles.statusPaused
	case core.StatusCompleted:
		return m.styles.statusDone
	case core.StatusFailed:
		return m.styles.statusFailed
	case core.StatusCanceled:
		return m.styles.statusCanceled
	default:
		return lipgloss.NewStyle()
	}
}

func (m Model) styleStatusBadge(status core.Status, text string) string {
	return m.styleStatusStyle(status).Render(text)
}

func (m Model) renderStatusPill(status core.Status, text string) string {
	switch status {
	case core.StatusActive, core.StatusProbing:
		return m.styles.statusPillActive.Render(text)
	case core.StatusPaused:
		return m.styles.statusPillPaused.Render(text)
	case core.StatusCompleted:
		return m.styles.statusPillDone.Render(text)
	case core.StatusFailed:
		return m.styles.statusPillFailed.Render(text)
	default:
		return m.styles.statusPillMuted.Render(text)
	}
}

func (m Model) styleEngineStyle(eng core.Engine) lipgloss.Style {
	switch eng {
	case core.EngineAria2:
		return m.styles.engineAria2
	case core.EngineYtDlp:
		return m.styles.engineYtDlp
	default:
		return m.styles.muted
	}
}

func (m Model) styleEngineTag(eng core.Engine, text string) string {
	if eng == core.EngineAria2 || eng == core.EngineYtDlp {
		return m.styleEngineStyle(eng).Render(text)
	}
	return text
}

func (m Model) styleProgressStyle(status core.Status) lipgloss.Style {
	switch status {
	case core.StatusActive, core.StatusProbing:
		return m.styles.barActive
	case core.StatusPaused:
		return m.styles.barPaused
	case core.StatusCompleted:
		return m.styles.barDone
	case core.StatusFailed:
		return m.styles.barFailed
	default:
		return m.styles.barMuted
	}
}

func newTextInput(placeholder string, width int, th styleSet) textinput.Model {
	if width < 8 {
		width = 8
	}
	ti := textinput.New()
	ti.Prompt = "\u276f "
	ti.CharLimit = 2048
	ti.Width = width
	ti.Placeholder = truncateDisplay(placeholder, width)
	applyThemeToInput(&ti, th)
	return ti
}

func setInputWidth(ti *textinput.Model, width int, placeholder string) {
	if width < 8 {
		width = 8
	}
	ti.Width = width
	ti.Placeholder = truncateDisplay(placeholder, width)
}

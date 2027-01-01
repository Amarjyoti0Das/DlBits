package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

var spinnerFrames = []string{"\u280b", "\u2819", "\u2839", "\u2838", "\u283c", "\u2834", "\u2826", "\u2827", "\u2807", "\u280f"}

type Palette struct {
	Primary     lipgloss.TerminalColor
	Secondary   lipgloss.TerminalColor
	Success     lipgloss.TerminalColor
	Warning     lipgloss.TerminalColor
	Danger      lipgloss.TerminalColor
	Text        lipgloss.TerminalColor
	Muted       lipgloss.TerminalColor
	Border      lipgloss.TerminalColor
	Elevated    lipgloss.TerminalColor
	SurfaceHigh lipgloss.TerminalColor
	PillBg      lipgloss.TerminalColor
	PillFg      lipgloss.TerminalColor
	Amber       lipgloss.TerminalColor
	Blue        lipgloss.TerminalColor
}

func terminalColorFromPair(pair core.ThemeColorPair) lipgloss.TerminalColor {
	if pair.Light == "" && pair.Dark == "" {
		return lipgloss.NoColor{}
	}
	if pair.Light == pair.Dark {
		return lipgloss.Color(pair.Dark)
	}
	return lipgloss.AdaptiveColor{Light: pair.Light, Dark: pair.Dark}
}

func paletteFor(name string) Palette {
	raw := core.ThemeFor(name)
	surfaceHigh := raw.SurfaceHigh
	if surfaceHigh.Light == "" && surfaceHigh.Dark == "" {
		surfaceHigh = raw.Elevated
	}
	return Palette{
		Primary:     terminalColorFromPair(raw.Primary),
		Secondary:   terminalColorFromPair(raw.Secondary),
		Success:     terminalColorFromPair(raw.Success),
		Warning:     terminalColorFromPair(raw.Warning),
		Danger:      terminalColorFromPair(raw.Danger),
		Text:        terminalColorFromPair(raw.Text),
		Muted:       terminalColorFromPair(raw.Muted),
		Border:      terminalColorFromPair(raw.Border),
		Elevated:    terminalColorFromPair(raw.Elevated),
		SurfaceHigh: terminalColorFromPair(surfaceHigh),
		PillBg:      terminalColorFromPair(raw.PillBg),
		PillFg:      terminalColorFromPair(raw.PillFg),
		Amber:       terminalColorFromPair(raw.Amber),
		Blue:        terminalColorFromPair(raw.Blue),
	}
}

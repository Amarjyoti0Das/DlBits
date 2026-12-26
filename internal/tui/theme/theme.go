// Package theme maps core.ThemePalette definitions into Lip Gloss styles.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// Styles holds the derived Lip Gloss styles for the active theme.
type Styles struct {
	Name        string
	Primary     color.Color
	Success     color.Color
	Warning     color.Color
	Danger      color.Color
	Muted       color.Color
	Text        color.Color
	Border      color.Color
	Header      lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	RowSelected lipgloss.Style
	RowNormal   lipgloss.Style
	StatusBar   lipgloss.Style
	ModalBox    lipgloss.Style
	Badge       lipgloss.Style
}

// For builds a Styles bundle for the named theme from core.ThemeFor.
func For(name string) Styles {
	norm := core.NormalizeTheme(name)
	p := core.ThemeFor(norm)
	pick := func(pair core.ThemeColorPair) color.Color {
		hex := pair.Dark
		if hex == "" {
			hex = pair.Light
		}
		if hex == "" {
			return lipgloss.NoColor{}
		}
		return lipgloss.Color(hex)
	}
	primary := pick(p.Primary)
	success := pick(p.Success)
	warning := pick(p.Warning)
	danger := pick(p.Danger)
	muted := pick(p.Muted)
	text := pick(p.Text)
	border := pick(p.Border)
	elevated := pick(p.Elevated)

	return Styles{
		Name:        norm,
		Primary:     primary,
		Success:     success,
		Warning:     warning,
		Danger:      danger,
		Muted:       muted,
		Text:        text,
		Border:      border,
		Header:      lipgloss.NewStyle().Bold(true).Foreground(primary),
		TabActive:   lipgloss.NewStyle().Bold(true).Foreground(primary).Underline(true),
		TabInactive: lipgloss.NewStyle().Foreground(muted),
		RowSelected: lipgloss.NewStyle().Bold(true).Background(elevated).Foreground(text),
		RowNormal:   lipgloss.NewStyle().Foreground(text),
		StatusBar:   lipgloss.NewStyle().Foreground(muted),
		ModalBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primary).
			Padding(1, 2),
		Badge: lipgloss.NewStyle().Bold(true).Foreground(warning),
	}
}

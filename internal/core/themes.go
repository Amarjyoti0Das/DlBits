package core

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"
)

//go:embed themes.json
var themesJSON []byte

type ThemeColorPair struct {
	Light string `json:"light"`
	Dark  string `json:"dark"`
}

type ThemePalette struct {
	Primary     ThemeColorPair `json:"primary"`
	Secondary   ThemeColorPair `json:"secondary"`
	Success     ThemeColorPair `json:"success"`
	Warning     ThemeColorPair `json:"warning"`
	Danger      ThemeColorPair `json:"danger"`
	Text        ThemeColorPair `json:"text"`
	Muted       ThemeColorPair `json:"muted"`
	Border      ThemeColorPair `json:"border"`
	Surface     ThemeColorPair `json:"surface,omitempty"`
	Elevated    ThemeColorPair `json:"elevated"`
	SurfaceHigh ThemeColorPair `json:"surface_high,omitempty"`
	PillBg      ThemeColorPair `json:"pill_bg"`
	PillFg      ThemeColorPair `json:"pill_fg"`
	Amber       ThemeColorPair `json:"amber"`
	Blue        ThemeColorPair `json:"blue"`
}

type ThemeRegistry struct {
	Order    []string                `json:"order"`
	Palettes map[string]ThemePalette `json:"palettes"`
}

var (
	themesOnce     sync.Once
	loadedThemes   ThemeRegistry
	validThemeName map[string]struct{}
)

func loadThemes() {
	themesOnce.Do(func() {
		if err := json.Unmarshal(themesJSON, &loadedThemes); err != nil {
			panic("invalid embedded themes.json: " + err.Error())
		}
		validThemeName = toStringSet(loadedThemes.Order)
		if _, ok := loadedThemes.Palettes[ThemeAuto]; !ok {
			panic("invalid embedded themes.json: missing auto palette")
		}
	})
}

func Themes() ThemeRegistry {
	loadThemes()
	return ThemeRegistry{
		Order:    slices.Clone(loadedThemes.Order),
		Palettes: maps.Clone(loadedThemes.Palettes),
	}
}

func ThemeNames() []string {
	loadThemes()
	return slices.Clone(loadedThemes.Order)
}

func NormalizeTheme(name string) string {
	loadThemes()
	norm := strings.ToLower(strings.TrimSpace(name))
	if _, ok := validThemeName[norm]; ok {
		return norm
	}
	return ThemeAuto
}

func ThemeFor(name string) ThemePalette {
	loadThemes()
	norm := NormalizeTheme(name)
	if palette, ok := loadedThemes.Palettes[norm]; ok {
		return palette
	}
	if palette, ok := loadedThemes.Palettes[ThemeAuto]; ok {
		return palette
	}
	return ThemePalette{}
}

func isValidTheme(name string) bool {
	loadThemes()
	_, ok := validThemeName[name]
	return ok
}

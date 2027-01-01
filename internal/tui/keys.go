package tui

const (
	keyEsc      = "esc"
	keyEnter    = "enter"
	keySpace    = " "
	keyTab      = "tab"
	keyShiftTab = "shift+tab"
	keyUp       = "up"
	keyDown     = "down"
	keyLeft     = "left"
	keyRight    = "right"
	keyHome     = "home"
	keyEnd      = "end"
	keyPgUp     = "pgup"
	keyPgDown   = "pgdown"
	keyDelete   = "delete"
	keyComma    = ","
	keyCtrlA    = "ctrl+a"
	keyCtrlB    = "ctrl+b"
	keyCtrlC    = "ctrl+c"
	keyCtrlF    = "ctrl+f"
	keyCtrlK    = "ctrl+k"
	keyCtrlL    = "ctrl+l"
	keyCtrlN    = "ctrl+n"
	keyCtrlS    = "ctrl+s"
	keyCtrlU    = "ctrl+u"
	keyCtrlV    = "ctrl+v"
	keyVimUp    = "k"
	keyVimDown  = "j"
	keyVimLeft  = "h"
	keyVimRight = "l"
	keyVimTop   = "g"
	keyVimEnd   = "G"
	keyQuit     = "q"
	keyHelp     = "?"
	keyYes      = "y"
	keyNo       = "n"
)

type keyBindingSection string

const (
	keySectionNav       keyBindingSection = "Navigation"
	keySectionDownloads keyBindingSection = "Downloads"
	keySectionWorkspace keyBindingSection = "Workspace"
)

type keyBindingSpec struct {
	section   keyBindingSection
	paletteID string
	display   string
	desc      string
}

var tuiKeyBindings = []keyBindingSpec{
	{section: keySectionNav, display: "j/k or Up/Down", desc: "Move selection"},
	{section: keySectionNav, display: "g/G or Home/End", desc: "Jump to top / bottom"},
	{section: keySectionNav, display: "1 - 5", desc: "Switch tab (All/Running/Pending/Completed/Failed)"},
	{section: keySectionNav, display: "h/l or \u2190/\u2192", desc: "Cycle tabs previous / next"},
	{section: keySectionNav, paletteID: "sort", display: "o / O", desc: "Cycle sort column / reverse sort order"},
	{section: keySectionNav, paletteID: "engine_filter", display: "f", desc: "Cycle engine filter (All / aria2c / yt-dlp)"},
	{section: keySectionNav, paletteID: "search", display: "/ / Ctrl+F", desc: "Search filter (Enter keeps, Esc clears)"},
	{section: keySectionDownloads, paletteID: "url", display: "Ctrl+L", desc: "Focus bottom URL bar"},
	{section: keySectionDownloads, paletteID: "paste", display: "Ctrl+V", desc: "Paste URL from clipboard"},
	{section: keySectionDownloads, paletteID: "add", display: "n / Ctrl+N", desc: "Add download modal (Ctrl+S: submit, f: formats)"},
	{section: keySectionDownloads, display: "Space / Ctrl+A", desc: "Toggle select / select all visible"},
	{section: keySectionDownloads, paletteID: "pause", display: "p", desc: "Pause / resume (single or selected)"},
	{section: keySectionDownloads, paletteID: "cancel", display: "c", desc: "Cancel selected"},
	{section: keySectionDownloads, paletteID: "retry", display: "r / R", desc: "Retry selected / retry all failed"},
	{section: keySectionDownloads, paletteID: "delete", display: "d / Del / D", desc: "Delete (single or batch) / clear finished"},
	{section: keySectionDownloads, paletteID: "prio_up", display: "K / J", desc: "Move priority up / down"},
	{section: keySectionWorkspace, paletteID: "inspector", display: "i / Enter", desc: "Toggle detail / activity inspector"},
	{section: keySectionWorkspace, display: "[", desc: "Focus nav rail / queue pane"},
	{section: keySectionWorkspace, paletteID: "density", display: "V", desc: "Toggle Dense (1-line) / Pro (2-line) rows"},
	{section: keySectionWorkspace, display: "Tab / Shift+Tab", desc: "Cycle inspector tabs (Overview/Files/Activity)"},
	{section: keySectionWorkspace, display: "PgUp / PgDown", desc: "Scroll inspector log (or page table)"},
	{section: keySectionWorkspace, paletteID: "theme", display: "t", desc: "Cycle color theme"},
	{section: keySectionWorkspace, paletteID: "settings", display: ", / Ctrl+,", desc: "Settings modal"},
	{section: keySectionWorkspace, display: "Ctrl+K", desc: "Toggle command palette"},
	{section: keySectionWorkspace, paletteID: "help", display: "? / q / Ctrl+C", desc: "Shortcuts / quit (confirms if active)"},
}

func keyBindingShortcut(paletteID, fallback string) string {
	for _, b := range tuiKeyBindings {
		if b.paletteID == paletteID {
			return b.display
		}
	}
	return fallback
}

package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type paletteCommand struct {
	id       string
	label    string
	shortcut string
	keywords string
}

type paletteState struct {
	input  textinput.Model
	cursor int
	offset int
}

var paletteCommands = []paletteCommand{
	{id: "url", label: "Focus URL bar", shortcut: "u", keywords: "quick input enter link"},
	{id: "paste", label: "Paste URL from clipboard", shortcut: "v", keywords: "clipboard paste link magnet"},
	{id: "add", label: "Add download", shortcut: "a", keywords: "new url magnet torrent batch"},
	{id: "inspector", label: "Toggle inspector sidebar", shortcut: "i", keywords: "info details logs pane"},
	{id: "search", label: "Search downloads", shortcut: "/", keywords: "filter find query"},
	{id: "sort", label: "Cycle sort order", shortcut: "o", keywords: "sort order title progress speed size"},
	{id: "sort_dir", label: "Reverse sort direction", shortcut: "O", keywords: "sort reverse asc desc"},
	{id: "settings", label: "Open settings", shortcut: "s", keywords: "config preferences rpc"},
	{id: "theme", label: "Cycle color theme", shortcut: "t", keywords: "theme color palette"},
	{id: "pause", label: "Pause or resume selected", shortcut: "p", keywords: "toggle stop start"},
	{id: "cancel", label: "Cancel selected download", shortcut: "c", keywords: "stop abort"},
	{id: "retry", label: "Retry selected download", shortcut: "r", keywords: "restart rerun"},
	{id: "retry_all", label: "Retry all failed downloads", shortcut: "R", keywords: "restart rerun bulk failed"},
	{id: "delete", label: "Delete selected download", shortcut: "x", keywords: "remove trash"},
	{id: "clear", label: "Clear finished downloads", shortcut: "X", keywords: "clean remove completed failed bulk"},
	{id: "prio_up", label: "Move priority up", shortcut: "K", keywords: "queue higher"},
	{id: "prio_down", label: "Move priority down", shortcut: "J", keywords: "queue lower"},
	{id: "tab_all", label: "Tab: All Tasks", shortcut: "1", keywords: "view list all downloads"},
	{id: "tab_active", label: "Tab: Running", shortcut: "2", keywords: "view active running downloads"},
	{id: "tab_queued", label: "Tab: Pending", shortcut: "3", keywords: "view queued paused waiting pending"},
	{id: "tab_done", label: "Tab: Completed", shortcut: "4", keywords: "view finished done completed"},
	{id: "tab_failed", label: "Tab: Failed", shortcut: "5", keywords: "view error canceled failed"},
	{id: "help", label: "Show keybindings help", shortcut: "?", keywords: "shortcuts keys"},
	{id: "quit", label: "Quit DlBits", shortcut: "q", keywords: "exit close"},
}

func (m *Model) initPalette() {
	w := max(16, min(68, m.modalBoxWidth())-8)
	m.palette.input = newTextInput("Type a command...", w, m.styles)
	m.palette.input.Focus()
	m.palette.cursor = 0
	m.palette.offset = 0
}

func (m *Model) paletteVisibleRows() int {
	return max(4, min(12, m.height-10))
}

func paletteCommandKeywords(c paletteCommand) string {
	if c.id == "theme" {
		return c.keywords + " " + strings.Join(core.ThemeNames(), " ")
	}
	return c.keywords
}

func (m *Model) filteredPaletteCommands() []paletteCommand {
	query := strings.ToLower(strings.TrimSpace(m.palette.input.Value()))
	if query == "" {
		return paletteCommands
	}
	out := make([]paletteCommand, 0, len(paletteCommands))
	for _, c := range paletteCommands {
		if strings.Contains(strings.ToLower(c.label), query) ||
			strings.Contains(strings.ToLower(c.shortcut), query) ||
			strings.Contains(strings.ToLower(paletteCommandKeywords(c)), query) {
			out = append(out, c)
		}
	}
	return out
}

func (m *Model) movePaletteCursor(delta int) {
	m.palette.cursor, m.palette.offset = moveViewportCursor(
		m.palette.cursor,
		m.palette.offset,
		len(m.filteredPaletteCommands()),
		m.paletteVisibleRows(),
		delta,
	)
}

func (m *Model) clampPaletteOffset() {
	m.movePaletteCursor(0)
}

func (m Model) updatePaletteModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cmds := m.filteredPaletteCommands()
	total := len(cmds)
	switch msg.String() {
	case "esc":
		m.modal = modalNone
		m.palette.input.Blur()
		return m, nil
	case "up", "ctrl+k", "shift+tab":
		m.movePaletteCursor(-1)
		return m, nil
	case "down", "ctrl+j", "tab":
		m.movePaletteCursor(1)
		return m, nil
	case "enter":
		if total == 0 {
			m.modal = modalNone
			m.palette.input.Blur()
			return m, nil
		}
		idx := clampInt(m.palette.cursor, 0, total-1)
		id := cmds[idx].id
		m.modal = modalNone
		m.palette.input.Blur()
		return m.executePaletteCommand(id)
	}

	var cmd tea.Cmd
	m.palette.input, cmd = m.palette.input.Update(msg)
	m.palette.cursor = 0
	m.palette.offset = 0
	return m, cmd
}

func (m Model) executePaletteCommand(id string) (tea.Model, tea.Cmd) {
	switch id {
	case "url":
		return m.focusQuickURL()
	case "paste":
		return m.pasteQuickURL()
	case "add":
		return m.openAddModal()
	case "inspector":
		return m.toggleInspector()
	case "search":
		return m.focusSearch()
	case "sort":
		m.cycleNextSort()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case "sort_dir":
		m.toggleSortDir()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case "settings":
		return m.openSettingsModal()
	case "theme":
		return m, m.cycleThemeCmd()
	case "pause":
		return m.actionTogglePause()
	case "cancel":
		return m.actionCancel()
	case "retry":
		return m.actionRetry()
	case "retry_all":
		return m.actionRetryAllFailed()
	case "delete":
		return m.actionDelete()
	case "clear":
		return m.actionClear()
	case "prio_up":
		return m.actionMovePriority(-1)
	case "prio_down":
		return m.actionMovePriority(1)
	case "tab_all":
		m.switchTab(tabAll)
		return m, nil
	case "tab_active":
		m.switchTab(tabActive)
		return m, nil
	case "tab_queued":
		m.switchTab(tabQueued)
		return m, nil
	case "tab_done":
		m.switchTab(tabDone)
		return m, nil
	case "tab_failed":
		m.switchTab(tabFailed)
		return m, nil
	case "help":
		return m.openHelpModal()
	case "quit":
		return m.requestQuit()
	}
	return m, nil
}

func (m Model) renderPaletteModal(h int) string {
	boxW := min(68, m.modalBoxWidth())
	innerW := max(1, boxW-6)
	cmds := m.filteredPaletteCommands()
	total := len(cmds)
	visible := m.paletteVisibleRows()
	cur := 0
	off := 0
	end := 0
	if total > 0 {
		cur = clampInt(m.palette.cursor, 0, total-1)
		off = clampInt(m.palette.offset, 0, max(0, total-visible))
		end = min(total, off+visible)
	}

	title := "Command Palette"
	meta := ""
	if total > visible {
		meta = fmt.Sprintf("(%d-%d/%d)", off+1, end, total)
	}

	body := make([]string, 0, visible+2)
	body = append(body, m.palette.input.View())
	body = append(body, m.styles.divider.Render(horizontalRule(innerW)))

	if total == 0 {
		body = append(body, m.styles.muted.Render(truncateDisplay("  No matching commands.", innerW)))
	} else {
		for i := off; i < end; i++ {
			c := cmds[i]
			cursor := "  "
			if i == cur {
				cursor = "❯ "
			}
			keyHint := core.SanitizeText(c.shortcut)
			labelMax := max(4, innerW-lipgloss.Width(cursor)-lipgloss.Width(keyHint)-2)
			label := truncateDisplay(c.label, labelMax)
			gap := max(1, innerW-lipgloss.Width(cursor)-lipgloss.Width(label)-lipgloss.Width(keyHint))
			plain := cursor + label + strings.Repeat(" ", gap) + keyHint
			if i == cur {
				body = append(body, m.styles.menuSelected.Render(padRightASCII(plain, innerW)))
			} else {
				body = append(body, cursor+label+strings.Repeat(" ", gap)+m.styles.keyCap.Render(keyHint))
			}
		}
	}

	return m.renderModalFrame(title, meta, body, [][2]string{{"↑/↓", "move"}, {"Enter", "run"}, {"Esc", "close"}}, boxW, h)
}

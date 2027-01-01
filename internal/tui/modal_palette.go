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
	{id: "url", label: "Focus URL bar", shortcut: keyBindingShortcut("url", "Ctrl+L"), keywords: "quick input enter link paste omnibox"},
	{id: "paste", label: "Paste URL from clipboard", shortcut: keyBindingShortcut("paste", "Ctrl+V"), keywords: "clipboard paste link magnet"},
	{id: "add", label: "Add download", shortcut: keyBindingShortcut("add", "n / Ctrl+N"), keywords: "new url magnet torrent batch"},
	{id: "inspector", label: "Toggle inspector sidebar", shortcut: keyBindingShortcut("inspector", "i / Enter"), keywords: "info details logs activity pane"},
	{id: "search", label: "Search downloads", shortcut: keyBindingShortcut("search", "/ / Ctrl+F"), keywords: "filter find query"},
	{id: "density", label: "Toggle row density (Pro / Dense)", shortcut: keyBindingShortcut("density", "V"), keywords: "layout compact dense pro two line"},
	{id: "engine_filter", label: "Cycle engine filter", shortcut: keyBindingShortcut("engine_filter", "f"), keywords: "engine aria2c yt-dlp filter"},
	{id: "sort", label: "Cycle sort order", shortcut: "o", keywords: "sort order title progress speed size"},
	{id: "sort_dir", label: "Reverse sort direction", shortcut: "O", keywords: "sort reverse asc desc"},
	{id: "settings", label: "Open settings", shortcut: keyBindingShortcut("settings", ", / Ctrl+,"), keywords: "config preferences rpc"},
	{id: "update_ytdlp", label: core.LabelUpdateYtDlp, shortcut: "", keywords: "yt-dlp update upgrade media engine"},
	{id: "theme", label: "Cycle color theme", shortcut: keyBindingShortcut("theme", "t"), keywords: "theme color palette"},
	{id: "pause", label: "Pause or resume selected", shortcut: keyBindingShortcut("pause", "p"), keywords: "toggle stop start"},
	{id: "cancel", label: "Cancel selected download", shortcut: keyBindingShortcut("cancel", "c"), keywords: "stop abort"},
	{id: "retry", label: "Retry selected download", shortcut: "r", keywords: "restart rerun"},
	{id: "retry_all", label: "Retry all failed downloads", shortcut: "R", keywords: "restart rerun bulk failed"},
	{id: "delete", label: "Delete selected download", shortcut: "d / Del", keywords: "remove trash"},
	{id: "clear", label: "Clear finished downloads", shortcut: "D", keywords: "clean remove completed failed bulk"},
	{id: "prio_up", label: "Move priority up", shortcut: "K", keywords: "queue higher"},
	{id: "prio_down", label: "Move priority down", shortcut: "J", keywords: "queue lower"},
	{id: "tab_all", label: "Tab: " + core.LabelTabAll, shortcut: "1", keywords: "view list all downloads"},
	{id: "tab_active", label: "Tab: " + core.LabelTabRunning, shortcut: "2", keywords: "view active running downloads"},
	{id: "tab_queued", label: "Tab: " + core.LabelTabPending, shortcut: "3", keywords: "view queued paused waiting pending"},
	{id: "tab_done", label: "Tab: " + core.LabelTabCompleted, shortcut: "4", keywords: "view finished done completed"},
	{id: "tab_failed", label: "Tab: " + core.LabelTabFailed, shortcut: "5", keywords: "view error canceled failed"},
	{id: "help", label: "Show keybindings help", shortcut: "?", keywords: "shortcuts keys"},
	{id: "quit", label: "Quit " + core.AppName, shortcut: keyQuit, keywords: "exit close"},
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
	out := make([]paletteCommand, 0, len(paletteCommands)+8)
	for _, c := range paletteCommands {
		if query == "" ||
			strings.Contains(strings.ToLower(c.label), query) ||
			strings.Contains(strings.ToLower(c.shortcut), query) ||
			strings.Contains(strings.ToLower(paletteCommandKeywords(c)), query) {
			out = append(out, c)
		}
	}
	if query != "" {
		for i := range m.snap.Downloads {
			dl := &m.snap.Downloads[i]
			title := displayTitle(dl, dl.Source)
			sid := core.ShortID(dl.ID)
			if strings.Contains(strings.ToLower(title), query) ||
				strings.Contains(strings.ToLower(dl.Source), query) ||
				strings.Contains(strings.ToLower(sid), query) {
				out = append(out, paletteCommand{
					id:       "jump:" + dl.ID,
					label:    "Jump: " + truncateDisplay(title, 44),
					shortcut: "#" + sid,
					keywords: "download jump open inspect",
				})
				if len(out) >= len(paletteCommands)+8 {
					break
				}
			}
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
	case keyEsc, keyCtrlK:
		m.modal = modalNone
		m.palette.input.Blur()
		return m, nil
	case keyUp, keyShiftTab:
		m.movePaletteCursor(-1)
		return m, nil
	case keyDown, keyTab:
		m.movePaletteCursor(1)
		return m, nil
	case keyEnter:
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
	if strings.HasPrefix(id, "jump:") {
		targetID := strings.TrimPrefix(id, "jump:")
		m.tab = tabAll
		m.engineFilter = ""
		m.searchInput.SetValue("")
		items := m.filteredDownloads()
		for i := range items {
			if items[i].ID == targetID {
				m.selected = i
				m.inspectorOpen = true
				m.clampSelection()
				return m, nil
			}
		}
		return m, nil
	}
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
	case "density":
		m.denseRows = !m.denseRows
		m.clampSelection()
		mode := "Pro (2-line)"
		if m.denseRows {
			mode = "Dense (1-line)"
		}
		return m, m.setToast("Row layout: "+mode, toastInfo)
	case "engine_filter":
		m.cycleEngineFilter()
		label := "All"
		if m.engineFilter != "" {
			label = m.engineFilter
		}
		return m, m.setToast("Engine filter: "+label, toastInfo)
	case "sort":
		m.cycleNextSort()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case "sort_dir":
		m.toggleSortDir()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case "settings":
		return m.openSettingsModal()
	case "update_ytdlp":
		return m, tea.Batch(m.setToast("Updating yt-dlp...", toastInfo), updateYtDlpCmd(m.svc))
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
	innerW := m.modalInnerWidth(boxW)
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
				cursor = "\u276f "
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

	return m.renderModalFrame(title, meta, body, [][2]string{{"\u2191/\u2193", "move"}, {"Enter", "run"}, {"Esc", "close"}}, boxW, h)
}

func (m Model) clickPalette(y, top int) (tea.Model, tea.Cmd) {
	cmds := m.filteredPaletteCommands()
	row := y - top - (modalFrameHeaderRows + 2)
	if row >= 0 && len(cmds) > 0 {
		visible := m.paletteVisibleRows()
		off := clampInt(m.palette.offset, 0, max(0, len(cmds)-visible))
		idx := off + row
		if row < visible && idx < len(cmds) {
			m.palette.cursor = idx
			return m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
	}
	return m, nil
}

package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

type deleteModalState struct {
	id      string
	title   string
	allowed bool
}

func (m Model) updateDeleteModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "n", "N":
		m.modal = modalNone
		return m, nil
	case "1":
		id := m.del.id
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, actionCmd("Removed "+shortID(id), func() error {
			return m.svc.Remove(id, false)
		})
	case "2":
		if !m.del.allowed {
			return m, nil
		}
		id := m.del.id
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, actionCmd("Removed files for "+shortID(id), func() error {
			return m.svc.Remove(id, true)
		})
	}
	return m, nil
}

func (m Model) renderDeleteModal() string {
	boxW := min(74, m.modalBoxWidth())
	innerW := max(20, boxW-6)
	body := []string{
		truncateDisplay("Target: "+core.SanitizeText(m.del.title), innerW),
		"",
		m.styles.keyCap.Render("[1]") + " " + truncateDisplay("Remove from list only", max(1, innerW-4)),
	}
	if m.del.allowed {
		body = append(body, m.styles.danger.Render("[2] "+truncateDisplay("Remove and delete downloaded files", max(1, innerW-4))))
	} else {
		body = append(body, m.styles.muted.Render(truncateDisplay("[2] Delete files disabled (non-loopback external daemon)", innerW)))
	}
	return m.renderModalFrame("Delete Download", "", body, [][2]string{{"1", "list only"}, {"2", "delete files"}, {"Esc", "cancel"}}, boxW, 0)
}

func (m Model) finishedCounts() (done, failed int) {
	for i := range m.snap.Downloads {
		switch m.snap.Downloads[i].Status {
		case core.StatusCompleted:
			done++
		case core.StatusFailed, core.StatusCanceled:
			failed++
		}
	}
	return done, failed
}

func (m Model) updateClearModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	done, failed := m.finishedCounts()
	switch msg.String() {
	case "esc", "n", "N":
		m.modal = modalNone
		return m, nil
	case "1":
		if done == 0 {
			return m, nil
		}
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, countActionCmd("Cleared", func() (int, error) {
			return m.svc.ClearByStatus(core.StatusCompleted)
		})
	case "2":
		if failed == 0 {
			return m, nil
		}
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, countActionCmd("Cleared", func() (int, error) {
			return m.svc.ClearByStatus(core.StatusFailed, core.StatusCanceled)
		})
	case "3":
		if done+failed == 0 {
			return m, nil
		}
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, countActionCmd("Cleared", func() (int, error) {
			return m.svc.ClearByStatus(core.StatusCompleted, core.StatusFailed, core.StatusCanceled)
		})
	}
	return m, nil
}

func (m Model) renderClearModal() string {
	done, failed := m.finishedCounts()
	total := done + failed
	boxW := min(74, m.modalBoxWidth())
	innerW := max(20, boxW-6)

	opt := func(key, text string, enabled bool) string {
		if !enabled {
			return m.styles.muted.Render(truncateDisplay(key+" "+text, innerW))
		}
		return m.styles.keyCap.Render(key) + " " + truncateDisplay(text, max(1, innerW-len(key)-1))
	}

	body := []string{
		truncateDisplay("Removes entries from the list only (files on disk are kept).", innerW),
		"",
		opt("[1]", fmt.Sprintf("Clear completed (%d)", done), done > 0),
		opt("[2]", fmt.Sprintf("Clear failed / canceled (%d)", failed), failed > 0),
		opt("[3]", fmt.Sprintf("Clear all finished (%d)", total), total > 0),
	}
	return m.renderModalFrame("Clear Finished Downloads", "", body, [][2]string{{"1-3", "clear"}, {"Esc", "cancel"}}, boxW, 0)
}

func (m Model) updateQuitModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		return m, m.quitCmd()
	case "n", "N", "esc":
		m.modal = modalNone
		return m, nil
	}
	return m, nil
}

func (m Model) renderQuitModal() string {
	boxW := min(72, m.modalBoxWidth())
	innerW := max(20, boxW-6)
	body := []string{
		truncateDisplay("Active downloads are running. Quit (aria2 continues in background)?", innerW),
	}
	return m.renderModalFrame("Confirm Quit", "", body, [][2]string{{"y", "yes"}, {"n/Esc", "no"}}, boxW, 0)
}

func (m Model) helpModalBodyLines(innerW int) []string {
	row := func(key, desc string) string {
		k := padRightASCII(key, 17)
		return m.styles.keyCap.Render(k) + m.styles.keyDesc.Render(truncateDisplay(desc, max(1, innerW-17)))
	}
	return []string{
		m.styles.modalSection.Render("Navigation"),
		row("j/k or Up/Down", "Move selection"),
		row("g / G", "Jump to top / bottom"),
		row("1 - 5", "Switch tab (All Tasks/Running/Pending/Completed/Failed)"),
		row("h/l or ←/→", "Cycle tabs previous / next"),
		row("o / O", "Cycle sort column / reverse sort order"),
		row("/", "Search filter (Enter keeps, Esc clears)"),
		m.styles.modalSection.Render("Downloads"),
		row("u / v / Ctrl+V", "Focus URL bar / paste from clipboard"),
		row("a", "Add download modal (Ctrl+S: submit, f: formats)"),
		row("Space", "Expand / collapse torrent subfiles"),
		row("p / c / r", "Pause-resume / cancel / retry selected"),
		row("x / X / R", "Delete / clear finished / retry all failed"),
		row("K / J", "Move priority up / down"),
		m.styles.modalSection.Render("Interface"),
		row("i or Enter", "Toggle detail / log inspector"),
		row("[ / ] or PgU/PgD", "Scroll inspector log (or page table)"),
		row("t", "Cycle color theme"),
		row("s", "Settings modal"),
		row("m / :", "Open command palette"),
		row("? / q / Ctrl+C", "Help / quit (confirms if active)"),
	}
}

func (m Model) helpModalVisibleRows(h int) int {
	return max(2, h-8)
}

func (m *Model) scrollHelp(delta int) {
	bodyLen := len(m.helpModalBodyLines(20))
	visible := m.helpModalVisibleRows(m.height)
	maxOff := max(0, bodyLen-visible)
	m.helpScroll = clampInt(m.helpScroll+delta, 0, maxOff)
}

func (m Model) updateHelpModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	bodyLen := len(m.helpModalBodyLines(20))
	visible := m.helpModalVisibleRows(m.height)
	maxOff := max(0, bodyLen-visible)
	switch msg.String() {
	case "esc", "?", "q":
		m.modal = modalNone
		m.helpScroll = 0
		return m, nil
	case "j", "down":
		m.helpScroll = clampInt(m.helpScroll+1, 0, maxOff)
		return m, nil
	case "k", "up":
		m.helpScroll = clampInt(m.helpScroll-1, 0, maxOff)
		return m, nil
	case "pgdown":
		m.helpScroll = clampInt(m.helpScroll+max(1, visible-1), 0, maxOff)
		return m, nil
	case "pgup":
		m.helpScroll = clampInt(m.helpScroll-max(1, visible-1), 0, maxOff)
		return m, nil
	case "g", "home":
		m.helpScroll = 0
		return m, nil
	case "G", "end":
		m.helpScroll = maxOff
		return m, nil
	}
	return m, nil
}

func (m Model) renderHelpModal(h int) string {
	boxW := min(76, m.modalBoxWidth())
	innerW := max(20, boxW-6)
	body := m.helpModalBodyLines(innerW)
	total := len(body)
	visible := m.helpModalVisibleRows(h)
	maxOff := max(0, total-visible)
	off := clampInt(m.helpScroll, 0, maxOff)
	end := min(total, off+visible)

	meta := ""
	hints := [][2]string{{"Esc/?/q", "close help"}}
	if total > visible {
		meta = fmt.Sprintf("(%d-%d/%d)", off+1, end, total)
		hints = [][2]string{{"j/k", "scroll"}, {"Esc/?/q", "close help"}}
	}

	return m.renderModalFrame("Keybindings", meta, body[off:end], hints, boxW, 0)
}

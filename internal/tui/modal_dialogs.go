package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type deleteModalState struct {
	id      string
	title   string
	allowed bool
}

func (m Model) updateDeleteModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc, keyNo, "N":
		m.modal = modalNone
		return m, nil
	case "d":
		id := m.del.id
		m.modal = modalNone
		if m.svc == nil {
			return m, nil
		}
		return m, actionCmd("Removed "+shortID(id), func() error {
			return m.svc.Remove(id, false)
		})
	case "D":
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
	innerW := max(20, m.modalInnerWidth(boxW))
	body := []string{
		truncateDisplay("Target: "+core.SanitizeText(m.del.title), innerW),
		"",
		m.styles.keyCap.Render("d") + "  " + truncateDisplay("Remove from list only", max(1, innerW-3)),
	}
	if m.del.allowed {
		body = append(body, m.styles.danger.Render("D")+"  "+m.styles.danger.Render(truncateDisplay("Remove and delete downloaded files", max(1, innerW-3))))
	} else {
		body = append(body, m.styles.muted.Render(truncateDisplay("D  Delete files disabled (non-loopback external daemon)", innerW)))
	}
	return m.renderModalFrame("Delete Download", "", body, [][2]string{{"d", "list only"}, {"D", "delete files"}, {"Esc", "cancel"}}, boxW, 0)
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
	case keyEsc, keyNo, "N":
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
	innerW := max(20, m.modalInnerWidth(boxW))

	opt := func(key, text string, enabled bool) string {
		if !enabled {
			return m.styles.muted.Render(truncateDisplay(key+" "+text, innerW))
		}
		return m.styles.keyCap.Render(key) + " " + truncateDisplay(text, max(1, innerW-len(key)-1))
	}

	body := []string{
		truncateDisplay("Removes entries from the list only (files on disk are kept).", innerW),
		"",
		opt("1", fmt.Sprintf("Clear completed (%d)", done), done > 0),
		opt("2", fmt.Sprintf("Clear failed / canceled (%d)", failed), failed > 0),
		opt("3", fmt.Sprintf("Clear all finished (%d)", total), total > 0),
	}
	return m.renderModalFrame("Clear Finished Downloads", "", body, [][2]string{{"1-3", "clear"}, {"Esc", "cancel"}}, boxW, 0)
}

func (m Model) updateQuitModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyYes, "Y":
		return m, m.quitCmd()
	case keyNo, "N", keyEsc:
		m.modal = modalNone
		return m, nil
	}
	return m, nil
}

func (m Model) renderQuitModal() string {
	boxW := min(72, m.modalBoxWidth())
	innerW := max(20, m.modalInnerWidth(boxW))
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
	sections := []keyBindingSection{keySectionNav, keySectionDownloads, keySectionWorkspace}
	lines := make([]string, 0, len(tuiKeyBindings)+len(sections))
	for _, sec := range sections {
		lines = append(lines, m.styles.modalSection.Render(string(sec)))
		for _, b := range tuiKeyBindings {
			if b.section != sec {
				continue
			}
			desc := b.desc
			if b.display == "1 - 5" {
				desc = "Switch tab (" + strings.Join([]string{core.LabelTabAll, core.LabelTabRunning, core.LabelTabPending, core.LabelTabCompleted, core.LabelTabFailed}, "/") + ")"
			}
			lines = append(lines, row(b.display, desc))
		}
	}
	return lines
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
	visible := m.helpModalVisibleRows(m.height)
	switch msg.String() {
	case keyEsc, keyHelp, keyQuit:
		m.modal = modalNone
		m.helpScroll = 0
		return m, nil
	case keyVimDown, keyDown:
		m.scrollHelp(1)
		return m, nil
	case keyVimUp, keyUp:
		m.scrollHelp(-1)
		return m, nil
	case keyPgDown:
		m.scrollHelp(max(1, visible-1))
		return m, nil
	case keyPgUp:
		m.scrollHelp(-max(1, visible-1))
		return m, nil
	case keyVimTop, keyHome:
		m.helpScroll = 0
		return m, nil
	case keyVimEnd, keyEnd:
		maxOff := max(0, len(m.helpModalBodyLines(20))-visible)
		m.helpScroll = maxOff
		return m, nil
	}
	return m, nil
}

func (m Model) renderHelpModal(h int) string {
	boxW := min(76, m.modalBoxWidth())
	innerW := max(20, m.modalInnerWidth(boxW))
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

	return m.renderModalFrame(core.LabelShortcuts, meta, body[off:end], hints, boxW, 0)
}

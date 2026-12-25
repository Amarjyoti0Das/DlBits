package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type actionButton struct {
	id     string
	label  string
	danger bool
	accent bool
	start  int
	end    int
}

func (m Model) quickURLBarLayout(w int) (inputW, addStart, addEnd int) {
	pad := 4
	if m.compactPrompt() {
		pad = 2
	}
	innerW := max(8, w-pad)
	showAdd := w >= 32
	addStart, addEnd = -1, -1
	reserved := 0
	contentRight := w - (pad / 2)
	if showAdd {
		addW := lipgloss.Width(quickAddBtn) + 2
		addEnd = contentRight
		addStart = addEnd - addW
		reserved += addW + 2
	}
	inputW = max(4, innerW-reserved)
	return inputW, addStart, addEnd
}

func (m Model) renderQuickURLBar(w int) string {
	inputW, addStart, _ := m.quickURLBarLayout(w)
	var fieldContent string
	if m.quickBatchInput != "" {
		count := len(core.ParseBatchLines(m.quickBatchInput))
		batchLabel := fmt.Sprintf("❯ batch: %d entries (Enter add, Ctrl+U clear)", count)
		fieldContent = m.styles.warn.Render(truncateDisplay(batchLabel, inputW))
	} else {
		fieldContent = m.quickURLInput.View()
	}
	field := lipgloss.NewStyle().Width(inputW).MaxWidth(inputW).Render(fieldContent)
	content := field
	if addStart >= 0 {
		addStyle := m.styles.quickBtnIdle
		if m.hover.kind == hoverQuickAdd {
			addStyle = m.styles.quickBtnHover
		} else if strings.TrimSpace(m.quickRawInput()) != "" {
			addStyle = m.styles.quickBtnReady
		} else if m.urlActive {
			addStyle = m.styles.quickBtnFocused
		}
		content += "  " + addStyle.Render(quickAddBtn)
	}
	if m.compactPrompt() {
		return " " + content + " "
	}
	boxStyle := m.styles.promptBox
	if m.urlActive {
		boxStyle = m.styles.promptBoxFocused
	}
	return boxStyle.Width(max(10, w-2)).Render(content)
}

func (m Model) topBarStatus() (plain, styled string) {
	statusPlain, statusStyled := m.engineStatusText()
	speedPlain, speedStyled := m.renderTopStatus()
	return statusPlain + "  " + speedPlain, statusStyled + "  " + speedStyled
}

func (m Model) tabActionButtonsLayout(w int) (left string, buttons []actionButton, counter string, showButtons bool, styled bool) {
	segs, isStyled := m.tabSegments(w)
	if !isStyled {
		return truncateDisplay(" "+strings.Join(segs, " "), w), nil, "", false, false
	}
	parts := make([]string, 0, len(dashboardTabDefs))
	for i, d := range dashboardTabDefs {
		if d.id == m.tab {
			parts = append(parts, m.styles.activeTab.Render(segs[i]))
		} else if m.hover.kind == hoverTab && m.hover.tab == d.id {
			parts = append(parts, m.styles.hoverTab.Render(segs[i]))
		} else {
			parts = append(parts, m.styles.inactiveTab.Render(segs[i]))
		}
	}
	left = " " + strings.Join(parts, " ")
	leftW := lipgloss.Width(left)

	done, failed := m.finishedCounts()
	var rawBtns []actionButton
	if failed > 0 {
		rawBtns = append(rawBtns, actionButton{id: "retry_all", label: "[R Retry Failed]", accent: true})
	}
	if done+failed > 0 {
		rawBtns = append(rawBtns, actionButton{id: "clear", label: "[X Clear]", danger: true})
	}

	shown := len(m.filteredDownloads())
	if shown > 0 {
		sel := clampInt(m.selected, 0, shown-1) + 1
		counter = fmt.Sprintf("%d/%d", sel, shown)
	}

	statusPlain, _ := m.topBarStatus()
	statusW := lipgloss.Width(statusPlain)
	rightReserved := 0
	if leftW+2+statusW+1 <= w {
		rightReserved = statusW
	}

	if len(rawBtns) > 0 {
		btnsW := 0
		for i, b := range rawBtns {
			if i > 0 {
				btnsW++
			}
			btnsW += lipgloss.Width(b.label)
		}
		trailingW := 0
		if rightReserved > 0 && leftW+2+btnsW+2+rightReserved+1 <= w {
			trailingW = 2 + rightReserved
		}
		if leftW+2+btnsW+trailingW+1 <= w {
			showButtons = true
			startX := w - 1 - trailingW - btnsW
			if counter != "" {
				counterW := lipgloss.Width(counter)
				if leftW+2+btnsW+2+counterW+trailingW+1 <= w {
					startX = w - 1 - trailingW - counterW - 2 - btnsW
				} else {
					counter = ""
				}
			}
			x := startX
			buttons = make([]actionButton, len(rawBtns))
			for i, b := range rawBtns {
				bw := lipgloss.Width(b.label)
				b.start = x
				b.end = x + bw
				buttons[i] = b
				x = b.end + 1
			}
		}
	}
	if !showButtons && counter != "" {
		trailingW := 0
		if rightReserved > 0 && leftW+2+lipgloss.Width(counter)+2+rightReserved+1 <= w {
			trailingW = 2 + rightReserved
		}
		if leftW+2+lipgloss.Width(counter)+trailingW+1 > w {
			counter = ""
		}
	}
	return left, buttons, counter, showButtons, true
}

func (m Model) tabActionHitTest(w, x int) (string, bool) {
	_, buttons, _, showButtons, styled := m.tabActionButtonsLayout(w)
	if !styled || !showButtons {
		return "", false
	}
	return hitActionButton(buttons, x)
}

func (m Model) pausedCount() int {
	n := 0
	for i := range m.snap.Downloads {
		if m.snap.Downloads[i].Status == core.StatusPaused {
			n++
		}
	}
	return n
}

func (m Model) actionBarStatusText() (plain, styled string) {
	if n := m.pausedCount(); n > 0 {
		part := fmt.Sprintf("paused: %d", n)
		return part, m.styles.warn.Render(part)
	}
	return "", ""
}

func (m Model) quickActionButtonsLayout(w int) ([]actionButton, int, bool) {
	if m.isSplitInspector(w) {
		return nil, 0, false
	}
	dl, ok := m.selectedDownload()
	if !ok {
		return nil, 0, false
	}
	raw := inspectorActionButtons(&dl)
	gap := inspectorActionGap(w)
	btnsW := 0
	for i, b := range raw {
		if i > 0 {
			btnsW += gap
		}
		btnsW += lipgloss.Width(b.label)
	}
	if btnsW+2 > w {
		return nil, 0, false
	}
	buttons := make([]actionButton, len(raw))
	x := w - 1 - btnsW
	for i, b := range raw {
		bw := lipgloss.Width(b.label)
		b.start = x
		b.end = x + bw
		buttons[i] = b
		x = b.end + gap
	}
	return buttons, gap, true
}

func (m Model) quickActionHitTest(w, x int) (string, bool) {
	buttons, _, ok := m.quickActionButtonsLayout(w)
	if !ok {
		return "", false
	}
	return hitActionButton(buttons, x)
}

func (m Model) hasActionBar(w int) bool {
	if plain, _ := m.actionBarStatusText(); plain != "" {
		return true
	}
	_, _, ok := m.quickActionButtonsLayout(w)
	return ok
}

func (m Model) renderActionBar(w int) string {
	buttons, gap, showButtons := m.quickActionButtonsLayout(w)
	rightParts := make([]string, 0, len(buttons))
	rightW := 0
	if showButtons {
		for i, b := range buttons {
			if i > 0 {
				rightW += gap
			}
			bw := lipgloss.Width(b.label)
			rightW += bw
			hovered := m.hover.kind == hoverQuickAction && m.hover.action == b.id
			rightParts = append(rightParts, m.renderActionChip(b, hovered))
		}
	}
	right := strings.Join(rightParts, strings.Repeat(" ", gap))
	plain, styled := m.actionBarStatusText()
	leftAvail := max(0, w-rightW-3)
	if lipgloss.Width(plain) > leftAvail {
		if leftAvail <= 2 {
			plain, styled = "", ""
		} else {
			plain = truncateDisplay(plain, leftAvail)
			styled = m.styles.muted.Render(plain)
		}
	}
	left := " " + styled
	pad := max(0, w-1-lipgloss.Width(plain)-rightW)
	return left + strings.Repeat(" ", pad) + right
}

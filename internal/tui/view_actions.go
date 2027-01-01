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
	brandW := 0
	if w >= 72 {
		brandW = lipgloss.Width(core.AppName) + 1
	}
	addW := lipgloss.Width(quickAddBtn) + 2
	addEnd = w - 1
	addStart = addEnd - addW
	badgeW := 0
	if badgeLabel, _ := m.omniboxModeBadge(); badgeLabel != "" && w >= 64 {
		badgeW = lipgloss.Width(" "+badgeLabel+" ") + 1
	}
	avail := max(12, w-brandW-2)
	inputW = max(8, avail-addW-badgeW-2)
	return inputW, addStart, addEnd
}

func (m Model) renderQuickURLBar(w int) string {
	return m.renderTopOmniboxBar(w)
}

func (m Model) topBarStatus() (plain, styled string) {
	statusPlain, statusStyled := m.engineStatusText()
	speedPlain, speedStyled := m.renderTopStatus()
	return statusPlain + "  " + speedPlain, statusStyled + "  " + speedStyled
}

type tabBarLayout struct {
	left         string
	buttons      []actionButton
	counter      string
	showButtons  bool
	showStatus   bool
	statusStyled string
	styled       bool
}

func buttonsWidth(btns []actionButton, gap int) int {
	w := 0
	for i, b := range btns {
		if i > 0 {
			w += gap
		}
		w += lipgloss.Width(b.label)
	}
	return w
}

func placeButtons(btns []actionButton, startX, gap, maxW int) []actionButton {
	x := startX
	placed := make([]actionButton, 0, len(btns))
	for _, b := range btns {
		bw := lipgloss.Width(b.label)
		if maxW > 0 && len(placed) > 0 && x+gap+bw > maxW {
			break
		}
		if len(placed) > 0 {
			x += gap
		}
		b.start = x
		b.end = x + bw
		placed = append(placed, b)
		x = b.end
	}
	return placed
}

func (m Model) tabActionButtonsLayout(w int) tabBarLayout {
	return m.tabActionButtonsLayoutWithCount(w, len(m.filteredDownloads()))
}

func (m Model) tabActionButtonsLayoutWithCount(w, shown int) tabBarLayout {
	segs, isStyled := m.tabSegments(w)
	if !isStyled {
		return tabBarLayout{left: truncateDisplay(" "+strings.Join(segs, " "), w)}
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
	left := " " + strings.Join(parts, " ")
	leftW := lipgloss.Width(left)

	done, failed := m.finishedCounts()
	var rawBtns []actionButton
	if failed > 0 {
		rawBtns = append(rawBtns, actionButton{id: "retry_all", label: " " + core.LabelRetryFailed + " ", accent: true})
	}
	if done+failed > 0 {
		rawBtns = append(rawBtns, actionButton{id: "clear", label: " " + core.LabelClear + " ", danger: true})
	}

	var counter string
	if shown > 0 {
		sel := clampInt(m.selected, 0, shown-1) + 1
		counter = fmt.Sprintf("%d/%d", sel, shown)
	}

	var buttons []actionButton
	showButtons := false
	if len(rawBtns) > 0 {
		btnsW := buttonsWidth(rawBtns, 1)
		if leftW+2+btnsW+1 <= w {
			showButtons = true
			startX := w - 1 - btnsW
			if counter != "" {
				counterW := lipgloss.Width(counter)
				if leftW+2+btnsW+2+counterW+1 <= w {
					startX = w - 1 - counterW - 2 - btnsW
				} else {
					counter = ""
				}
			}
			buttons = placeButtons(rawBtns, startX, 1, 0)
		}
	}
	if !showButtons && counter != "" {
		if leftW+2+lipgloss.Width(counter)+1 > w {
			counter = ""
		}
	}
	return tabBarLayout{
		left:        left,
		buttons:     buttons,
		counter:     counter,
		showButtons: showButtons,
		showStatus:  false,
		styled:      true,
	}
}

func (m Model) tabActionHitTestWithItems(w, x int, items []core.Download) (string, bool) {
	layout := m.tabActionButtonsLayoutWithCount(w, len(items))
	if !layout.styled || !layout.showButtons {
		return "", false
	}
	return hitActionButton(layout.buttons, x)
}

func (m Model) hasActiveFilters() bool {
	return m.tab != tabAll ||
		strings.TrimSpace(m.engineFilter) != "" ||
		strings.TrimSpace(m.searchInput.Value()) != ""
}

func (m Model) queueToolbarButtons(w int) []actionButton {
	densityLabel := " Compact "
	if !m.denseRows {
		densityLabel = " 2-line "
	}
	inspLabel := " Details "
	if m.inspectorOpen {
		inspLabel = " Details \u25cf "
	}
	sortLabel := " " + m.sortLabel() + " "
	var raw []actionButton
	done, failed := m.finishedCounts()
	if failed > 0 {
		raw = append(raw, actionButton{id: "retry_all", label: " " + core.LabelRetryFailed + " ", accent: true})
	}
	if done+failed > 0 {
		raw = append(raw, actionButton{id: "clear", label: " " + core.LabelClear + " ", danger: true})
	}
	raw = append(raw,
		actionButton{id: "sort", label: sortLabel},
		actionButton{id: "density", label: densityLabel},
		actionButton{id: "inspector", label: inspLabel},
	)
	btnsW := buttonsWidth(raw, 1)
	return placeButtons(raw, max(1, w-1-btnsW), 1, 0)
}

func (m Model) toolbarHitTest(w, x int) hoverTarget {
	btns := m.queueToolbarButtons(w)
	if id, ok := hitActionButton(btns, x); ok {
		switch id {
		case "retry_all", "clear":
			return hoverTarget{kind: hoverTabAction, action: id}
		case "sort":
			return hoverTarget{kind: hoverToolbarSort}
		case "density":
			return hoverTarget{kind: hoverToolbarDensity}
		case "inspector":
			return hoverTarget{kind: hoverToolbarInspector}
		}
	}
	if m.hasActiveFilters() && x >= 1 && x < 18 {
		return hoverTarget{kind: hoverToolbarClearFilter}
	}
	return hoverTarget{}
}

func (m Model) renderQueueToolbar(w, shown int) string {
	var leftParts []string
	total := len(m.snap.Downloads)
	countLabel := fmt.Sprintf("%d shown", shown)
	if total != shown {
		countLabel = fmt.Sprintf("%d/%d shown", shown, total)
	}
	leftParts = append(leftParts, m.styles.muted.Render(countLabel))
	if m.tab != tabAll {
		for _, d := range dashboardTabDefs {
			if d.id == m.tab {
				leftParts = append(leftParts, m.styles.chipPrimary.Render(d.label))
				break
			}
		}
	}
	if eng := strings.TrimSpace(m.engineFilter); eng != "" {
		leftParts = append(leftParts, m.styles.chipPrimary.Render(eng))
	}
	if q := strings.TrimSpace(m.searchInput.Value()); q != "" {
		leftParts = append(leftParts, m.styles.chipPrimary.Render("\""+truncateDisplay(q, 18)+"\""))
	}
	if m.hasActiveFilters() {
		clearStyle := m.styles.chipMuted
		if m.hover.kind == hoverToolbarClearFilter {
			clearStyle = m.styles.chipHover
		}
		leftParts = append(leftParts, clearStyle.Render(core.LabelClearFilters))
	}
	left := " " + strings.Join(leftParts, " ")

	btns := m.queueToolbarButtons(w)
	rightParts := make([]string, 0, len(btns))
	for _, b := range btns {
		hovered := (b.id == "sort" && m.hover.kind == hoverToolbarSort) ||
			(b.id == "density" && m.hover.kind == hoverToolbarDensity) ||
			(b.id == "inspector" && m.hover.kind == hoverToolbarInspector) ||
			((b.id == "retry_all" || b.id == "clear") && m.hover.kind == hoverTabAction && m.hover.action == b.id)
		rightParts = append(rightParts, m.renderActionChip(b, hovered))
	}
	right := strings.Join(rightParts, " ")
	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	if leftW+1+rightW+1 <= w {
		return left + strings.Repeat(" ", w-leftW-rightW-1) + right + " "
	}
	return truncateDisplay(left, w)
}

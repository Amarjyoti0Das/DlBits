package tui

import (
	"sort"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func defaultSortDesc(col sortColumn) bool {
	switch col {
	case sortProgress, sortSpeed, sortSize:
		return true
	default:
		return false
	}
}

func (m *Model) resetTableSelection() {
	m.selected = 0
	m.tableOffset = 0
	m.clampSelection()
}

func (m *Model) setSort(col sortColumn) {
	if m.sortCol == col {
		m.sortDesc = !m.sortDesc
		return
	}
	m.sortCol = col
	m.sortDesc = defaultSortDesc(col)
}

func (m *Model) cycleNextSort() {
	order := []sortColumn{sortAdded, sortTitle, sortProgress, sortSpeed, sortSize}
	next := sortAdded
	for i, c := range order {
		if c == m.sortCol {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.sortCol = next
	m.sortDesc = defaultSortDesc(next)
	m.resetTableSelection()
}

func (m *Model) toggleSortDir() {
	m.sortDesc = !m.sortDesc
	m.resetTableSelection()
}

func (m Model) sortLabel() string {
	dir := "asc"
	if m.sortDesc {
		dir = "desc"
	}
	switch m.sortCol {
	case sortTitle:
		return "title (" + dir + ")"
	case sortProgress:
		return "progress (" + dir + ")"
	case sortSpeed:
		return "speed (" + dir + ")"
	case sortSize:
		return "size (" + dir + ")"
	default:
		if m.sortDesc {
			return "added (newest)"
		}
		return "added (default)"
	}
}

func (m *Model) filteredDownloads() []core.Download {
	query := strings.ToLower(strings.TrimSpace(m.searchInput.Value()))
	engFilter := strings.ToLower(strings.TrimSpace(m.engineFilter))
	out := make([]core.Download, 0, len(m.snap.Downloads))
	for i := range m.snap.Downloads {
		dl := m.snap.Downloads[i]
		if !matchesTab(dl.Status, m.tab) {
			continue
		}
		if engFilter != "" && strings.ToLower(string(dl.Engine)) != engFilter {
			continue
		}
		if query != "" && !matchesSearch(&dl, query) {
			continue
		}
		out = append(out, dl)
	}
	if m.sortCol == sortAdded && !m.sortDesc {
		return out
	}
	if m.sortCol == sortAdded && m.sortDesc {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		var cmp int
		switch m.sortCol {
		case sortTitle:
			at := strings.ToLower(core.SanitizeText(a.Title))
			if at == "" {
				at = strings.ToLower(core.SanitizeText(a.Source))
			}
			bt := strings.ToLower(core.SanitizeText(b.Title))
			if bt == "" {
				bt = strings.ToLower(core.SanitizeText(b.Source))
			}
			cmp = strings.Compare(at, bt)
		case sortProgress:
			ap, bp := core.ClampProgress(a.Progress), core.ClampProgress(b.Progress)
			switch {
			case ap < bp:
				cmp = -1
			case ap > bp:
				cmp = 1
			}
		case sortSpeed:
			switch {
			case a.DownloadSpeed < b.DownloadSpeed:
				cmp = -1
			case a.DownloadSpeed > b.DownloadSpeed:
				cmp = 1
			}
		case sortSize:
			as := max(a.TotalBytes, a.CompletedBytes)
			bs := max(b.TotalBytes, b.CompletedBytes)
			switch {
			case as < bs:
				cmp = -1
			case as > bs:
				cmp = 1
			}
		}
		if m.sortDesc {
			return cmp > 0
		}
		return cmp < 0
	})
	return out
}

func matchesTab(st core.Status, tab tabID) bool {
	switch tab {
	case tabActive:
		return st == core.StatusActive || st == core.StatusProbing
	case tabQueued:
		return st == core.StatusQueued || st == core.StatusPaused
	case tabDone:
		return st == core.StatusCompleted
	case tabFailed:
		return st == core.StatusFailed || st == core.StatusCanceled
	default:
		return true
	}
}

func matchesSearch(dl *core.Download, query string) bool {
	if strings.Contains(strings.ToLower(dl.Title), query) {
		return true
	}
	if strings.Contains(strings.ToLower(dl.Source), query) {
		return true
	}
	if strings.Contains(strings.ToLower(dl.ID), query) {
		return true
	}
	if strings.Contains(strings.ToLower(string(dl.Status)), query) {
		return true
	}
	if strings.Contains(strings.ToLower(dl.Category), query) {
		return true
	}
	return strings.Contains(strings.ToLower(string(dl.Engine)), query)
}

func (m *Model) selectedDownload() (core.Download, bool) {
	return m.selectedDownloadFrom(m.filteredDownloads())
}

func (m *Model) selectedDownloadFrom(items []core.Download) (core.Download, bool) {
	if len(items) == 0 {
		return core.Download{}, false
	}
	idx := clampInt(m.selected, 0, len(items)-1)
	return items[idx], true
}

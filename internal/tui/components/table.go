// Package components provides modular, memoized Charm TUI views.
package components

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/layout"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/theme"
)

// Tab identifies one of the canonical download filter tabs.
type Tab int

const (
	TabAll Tab = iota
	TabRunning
	TabPending
	TabCompleted
	TabFailed
)

var tabLabels = []string{"All", "Running", "Pending", "Completed", "Failed"}

// SortColumn defines the field used to order visible download rows.
type SortColumn int

const (
	SortAdded SortColumn = iota
	SortTitle
	SortProgress
	SortSpeed
	SortSize
)

// MatchesTab reports whether job belongs under tab.
func MatchesTab(job core.Job, tab Tab) bool {
	switch tab {
	case TabRunning:
		return job.Status == core.StatusActive || job.Status == core.StatusProbing
	case TabPending:
		return job.Status == core.StatusQueued || job.Status == core.StatusPaused
	case TabCompleted:
		return job.Status == core.StatusCompleted
	case TabFailed:
		return job.Status == core.StatusFailed || job.Status == core.StatusCanceled
	default:
		return true
	}
}

// JobCache memoizes filtered and sorted job lists by (rev, tab, query, sortCol, sortDesc).
type JobCache struct {
	rev      uint64
	tab      Tab
	query    string
	sortCol  SortColumn
	sortDesc bool
	items    []core.Job
}

// Filter returns a cached or freshly computed slice of jobs matching tab/query/sort.
func (c *JobCache) Filter(jobs []core.Job, rev uint64, tab Tab, query string, sortCol SortColumn, sortDesc bool) []core.Job {
	q := strings.ToLower(strings.TrimSpace(query))
	if c.items != nil && c.rev == rev && c.tab == tab && c.query == q && c.sortCol == sortCol && c.sortDesc == sortDesc {
		return c.items
	}
	var out []core.Job
	for _, j := range jobs {
		if !MatchesTab(j, tab) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(j.Title + " " + j.Spec.Source + " " + j.ID + " " + string(j.Spec.Engine))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool {
		less := false
		switch sortCol {
		case SortTitle:
			less = strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
		case SortProgress:
			less = out[i].Progress.Progress < out[j].Progress.Progress
		case SortSpeed:
			less = out[i].Progress.DownloadSpeed < out[j].Progress.DownloadSpeed
		case SortSize:
			less = out[i].Progress.TotalBytes < out[j].Progress.TotalBytes
		default:
			if out[i].Priority != out[j].Priority {
				less = out[i].Priority > out[j].Priority
			} else {
				less = out[i].AddedAt.Before(out[j].AddedAt)
			}
		}
		if sortDesc {
			return !less
		}
		return less
	})
	c.rev = rev
	c.tab = tab
	c.query = q
	c.sortCol = sortCol
	c.sortDesc = sortDesc
	c.items = out
	return out
}

// RenderTabBar renders the canonical tab bar using server-provided TabCounts and records hit rects.
func RenderTabBar(counts core.TabCounts, active Tab, rowY int, hm *layout.HitMap, s theme.Styles) string {
	vals := []int{counts.All, counts.Running, counts.Pending, counts.Completed, counts.Failed}
	var b strings.Builder
	col := 1
	for i, label := range tabLabels {
		text := fmt.Sprintf("%s (%d)", label, vals[i])
		if Tab(i) == active {
			b.WriteString(s.TabActive.Render(text))
		} else {
			b.WriteString(s.TabInactive.Render(text))
		}
		hm.Register(fmt.Sprintf("tab:%d", i), layout.Rect{X: col, Y: rowY, W: len(text), H: 1})
		col += len(text) + 2
		if i < len(tabLabels)-1 {
			b.WriteString("  ")
		}
	}
	return b.String()
}

// RenderTable renders visible download rows and records per-row hit rects in hm.
func RenderTable(items []core.Job, selected, startRow, maxRows, width int, hm *layout.HitMap, s theme.Styles) string {
	if len(items) == 0 {
		return s.StatusBar.Render("No downloads in this view. Press 'a' to add a URL.")
	}
	if maxRows < 1 {
		maxRows = 1
	}
	offset := 0
	if selected >= maxRows {
		offset = selected - maxRows + 1
	}
	var lines []string
	for i := offset; i < len(items) && len(lines) < maxRows; i++ {
		j := items[i]
		title := j.Title
		if title == "" {
			title = core.ShortID(j.ID)
		}
		maxTitle := width - 44
		if maxTitle < 12 {
			maxTitle = 12
		}
		if len(title) > maxTitle {
			title = title[:maxTitle-1] + "…"
		}
		line := fmt.Sprintf("%-10s %-7s %5.1f%% %10s %6s  %s",
			j.Status,
			j.Spec.Engine,
			j.Progress.Progress,
			core.FormatSpeed(j.Progress.DownloadSpeed),
			core.FormatETA(j.Progress.ETASeconds),
			title,
		)
		rowY := startRow + len(lines)
		hm.Register(fmt.Sprintf("row:%d", i), layout.Rect{X: 0, Y: rowY, W: width, H: 1})
		if i == selected {
			lines = append(lines, s.RowSelected.Render(line))
		} else {
			lines = append(lines, s.RowNormal.Render(line))
		}
	}
	return strings.Join(lines, "\n")
}

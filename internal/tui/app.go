// Package tui implements the componentized Charm terminal UI backed
// asynchronously by internal/client Delta SSE.
package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/Amarjyoti0Das/DlBits/internal/api/gen"
	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/client"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/components"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/layout"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/modals"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/theme"
)

type deltaMsg app.DeltaEvent
type errMsg struct{ err error }
type logsMsg struct {
	jobID string
	logs  []core.LogEntry
}
type toastMsg string

// AppModel is the thin top-level Bubble Tea model connected to the daemon via Delta SSE.
type AppModel struct {
	cli      *client.Client
	ctx      context.Context
	cancel   context.CancelFunc
	eventsCh chan app.DeltaEvent

	width         int
	height        int
	snap          core.Snapshot
	rev           uint64
	tab           components.Tab
	query         string
	sortCol       components.SortColumn
	sortDesc      bool
	selected      int
	showInspector bool
	logs          map[string][]core.LogEntry
	toast         string
	themeName     string
	styles        theme.Styles
	cache         components.JobCache
	hitMap        layout.HitMap
	modals        modals.Stack
}

// Run launches the Charm TUI attached to cli.
func Run(ctx context.Context, cli *client.Client) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	m := NewModel(runCtx, cli)
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}

// NewModel builds an AppModel bound to cli.
func NewModel(ctx context.Context, cli *client.Client) *AppModel {
	runCtx, cancel := context.WithCancel(ctx)
	themeName := core.ThemeAuto
	return &AppModel{
		cli:       cli,
		ctx:       runCtx,
		cancel:    cancel,
		eventsCh:  make(chan app.DeltaEvent, 128),
		width:     100,
		height:    30,
		logs:      make(map[string][]core.LogEntry),
		themeName: themeName,
		styles:    theme.For(themeName),
	}
}

func (m *AppModel) Init() tea.Cmd {
	if m.cli == nil {
		return nil
	}
	go func() {
		var lastSeq uint64
		_ = m.cli.StreamEvents(m.ctx, lastSeq, func(ev app.DeltaEvent) {
			if ev.Seq > lastSeq {
				lastSeq = ev.Seq
			}
			select {
			case m.eventsCh <- ev:
			case <-m.ctx.Done():
			}
		})
	}()
	return m.waitNextEvent()
}

func (m *AppModel) waitNextEvent() tea.Cmd {
	return func() tea.Msg {
		select {
		case <-m.ctx.Done():
			return nil
		case ev := <-m.eventsCh:
			return deltaMsg(ev)
		}
	}
}

func (m *AppModel) applyDelta(ev app.DeltaEvent) {
	if ev.Seq > m.snap.Seq {
		m.snap.Seq = ev.Seq
	}
	switch ev.Kind {
	case app.DeltaSnapshot:
		if ev.Snapshot != nil {
			m.snap = *ev.Snapshot
			if ev.Snapshot.Config.General.Theme != "" {
				m.themeName = core.NormalizeTheme(ev.Snapshot.Config.General.Theme)
				m.styles = theme.For(m.themeName)
			}
			m.rev++
		}
	case app.DeltaJobAdded:
		if ev.Job != nil {
			m.snap.Jobs = append(m.snap.Jobs, *ev.Job)
			m.rev++
		}
	case app.DeltaJobUpdated:
		if ev.Job != nil {
			found := false
			for i := range m.snap.Jobs {
				if m.snap.Jobs[i].ID == ev.Job.ID {
					m.snap.Jobs[i] = *ev.Job
					found = true
					break
				}
			}
			if !found {
				m.snap.Jobs = append(m.snap.Jobs, *ev.Job)
			}
			m.rev++
		}
	case app.DeltaJobRemoved:
		for i := range m.snap.Jobs {
			if m.snap.Jobs[i].ID == ev.JobID {
				m.snap.Jobs = append(m.snap.Jobs[:i], m.snap.Jobs[i+1:]...)
				break
			}
		}
		delete(m.logs, ev.JobID)
		m.rev++
	case app.DeltaJobLog:
		if ev.Log != nil {
			m.logs[ev.JobID] = append(m.logs[ev.JobID], *ev.Log)
			if len(m.logs[ev.JobID]) > 100 {
				m.logs[ev.JobID] = m.logs[ev.JobID][len(m.logs[ev.JobID])-100:]
			}
		}
	case app.DeltaStatsUpdated:
		if ev.Stats != nil {
			m.snap.Stats = *ev.Stats
		}
	case app.DeltaHealthUpdated:
		if ev.Health != nil {
			m.snap.Health = *ev.Health
		}
	case app.DeltaConfigUpdated:
		if ev.Config != nil {
			m.snap.Config = *ev.Config
			if ev.Config.General.Theme != "" {
				m.themeName = core.NormalizeTheme(ev.Config.General.Theme)
				m.styles = theme.For(m.themeName)
			}
		}
	}
	m.clampSelection()
}

func (m *AppModel) visibleJobs() []core.Job {
	return m.cache.Filter(m.snap.Jobs, m.rev, m.tab, m.query, m.sortCol, m.sortDesc)
}

func (m *AppModel) clampSelection() {
	items := m.visibleJobs()
	if len(items) == 0 {
		m.selected = 0
		return
	}
	if m.selected >= len(items) {
		m.selected = len(items) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m *AppModel) selectedJob() (core.Job, bool) {
	items := m.visibleJobs()
	if m.selected < 0 || m.selected >= len(items) {
		return core.Job{}, false
	}
	return items[m.selected], true
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch ev := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = ev.Width
		m.height = ev.Height
		return m, nil
	case deltaMsg:
		m.applyDelta(app.DeltaEvent(ev))
		cmd := m.waitNextEvent()
		return m, cmd
	case logsMsg:
		m.logs[ev.jobID] = ev.logs
		return m, nil
	case errMsg:
		m.toast = ev.err.Error()
		return m, nil
	case toastMsg:
		m.toast = string(ev)
		return m, nil
	}

	if !m.modals.Empty() {
		top := m.modals.Pop()
		next, res, cmd := top.Update(msg)
		if !res.Close && next != nil {
			m.modals.Push(next)
		}
		if res.ConfirmID == "quit" {
			m.cancel()
			return m, tea.Quit
		}
		if res.SubmitURL != "" && m.cli != nil {
			url := res.SubmitURL
			return m, tea.Batch(cmd, func() tea.Msg {
				if _, err := m.cli.Add(m.ctx, gen.AddJobsRequest{Input: url}); err != nil {
					return errMsg{err: err}
				}
				return toastMsg("Added: " + url)
			})
		}
		return m, cmd
	}

	switch ev := msg.(type) {
	case tea.MouseClickMsg:
		mouse := ev.Mouse()
		if id, ok := m.hitMap.HitTest(mouse.X, mouse.Y); ok {
			if strings.HasPrefix(id, "tab:") {
				if idx, err := strconv.Atoi(strings.TrimPrefix(id, "tab:")); err == nil {
					m.tab = components.Tab(idx)
					m.selected = 0
				}
			} else if strings.HasPrefix(id, "row:") {
				if idx, err := strconv.Atoi(strings.TrimPrefix(id, "row:")); err == nil {
					m.selected = idx
				}
			}
		}
		return m, nil
	case tea.KeyPressMsg:
		switch ev.String() {
		case "ctrl+c":
			m.cancel()
			return m, tea.Quit
		case "q":
			if m.snap.Stats.ActiveCount > 0 {
				m.modals.Push(&modals.ConfirmQuitModal{})
				return m, nil
			}
			m.cancel()
			return m, tea.Quit
		case "a":
			m.modals.Push(modals.NewAddModal())
			return m, nil
		case "?":
			m.modals.Push(&modals.HelpModal{})
			return m, nil
		case "j", "down":
			m.selected++
			m.clampSelection()
		case "k", "up":
			m.selected--
			m.clampSelection()
		case "1", "2", "3", "4", "5":
			m.tab = components.Tab(ev.String()[0] - '1')
			m.selected = 0
		case "o":
			m.sortCol = (m.sortCol + 1) % 5
		case "O":
			m.sortDesc = !m.sortDesc
		case "i", "enter":
			m.showInspector = !m.showInspector
			if m.showInspector && m.cli != nil {
				if j, ok := m.selectedJob(); ok {
					return m, func() tea.Msg {
						logs, err := m.cli.Logs(m.ctx, j.ID, 0)
						if err != nil {
							return nil
						}
						return logsMsg{jobID: j.ID, logs: logs}
					}
				}
			}
		case "t":
			names := core.ThemeNames()
			nextIdx := 0
			for i, n := range names {
				if n == m.themeName {
					nextIdx = (i + 1) % len(names)
					break
				}
			}
			nextTheme := names[nextIdx]
			m.themeName = nextTheme
			m.styles = theme.For(nextTheme)
			if m.cli != nil {
				return m, func() tea.Msg {
					_, _ = m.cli.PatchConfig(m.ctx, core.ConfigPatch{Theme: &nextTheme})
					return toastMsg("Theme: " + nextTheme)
				}
			}
		case "p":
			cmd := m.runJobAction(func(j core.Job) error {
				if j.Status == core.StatusPaused {
					return m.cli.Resume(m.ctx, j.ID)
				}
				return m.cli.Pause(m.ctx, j.ID)
			})
			return m, cmd
		case "c":
			cmd := m.runJobAction(func(j core.Job) error {
				return m.cli.Cancel(m.ctx, j.ID)
			})
			return m, cmd
		case "r":
			cmd := m.runJobAction(func(j core.Job) error {
				return m.cli.Retry(m.ctx, j.ID)
			})
			return m, cmd
		case "x":
			cmd := m.runJobAction(func(j core.Job) error {
				return m.cli.Delete(m.ctx, j.ID, false)
			})
			return m, cmd
		}
	}
	return m, nil
}

func (m *AppModel) runJobAction(fn func(core.Job) error) tea.Cmd {
	if m.cli == nil {
		return nil
	}
	j, ok := m.selectedJob()
	if !ok {
		return nil
	}
	return func() tea.Msg {
		if err := fn(j); err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *AppModel) View() tea.View {
	m.hitMap.Reset()

	header := m.styles.Header.Render(fmt.Sprintf(
		"DlBits   DL %s   UL %s   Active %d",
		core.FormatSpeed(m.snap.Stats.DownloadSpeed),
		core.FormatSpeed(m.snap.Stats.UploadSpeed),
		m.snap.Stats.ActiveCount,
	))
	tabs := components.RenderTabBar(m.snap.Stats.Tabs, m.tab, 2, &m.hitMap, m.styles)
	items := m.visibleJobs()

	tableHeight := m.height - 7
	if m.showInspector {
		tableHeight -= 7
	}
	if tableHeight < 4 {
		tableHeight = 4
	}
	table := components.RenderTable(items, m.selected, 4, tableHeight, m.width, &m.hitMap, m.styles)

	parts := []string{header, "", tabs, "", table}
	if m.showInspector {
		parts = append(parts, "", m.renderInspector())
	}
	footer := "a: add  p: pause/resume  c: cancel  r: retry  x: delete  i: inspector  t: theme  ?: help  q: quit"
	if m.toast != "" {
		footer = m.toast + "  |  " + footer
	}
	parts = append(parts, "", m.styles.StatusBar.Render(footer))

	content := strings.Join(parts, "\n")
	if !m.modals.Empty() {
		content = m.modals.Top().View(m.styles, m.width)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "DlBits"
	return v
}

func (m *AppModel) renderInspector() string {
	j, ok := m.selectedJob()
	if !ok {
		return m.styles.StatusBar.Render("No job selected.")
	}
	var b strings.Builder
	b.WriteString(m.styles.Header.Render("Inspector: " + j.Title))
	fmt.Fprintf(&b, "\nID: %s  Engine: %s  Dir: %s", j.ID, j.Spec.Engine, j.Spec.Dir)
	if j.ErrorMessage != "" {
		b.WriteString("\nError: " + j.ErrorMessage)
	}
	entries := m.logs[j.ID]
	start := 0
	if len(entries) > 4 {
		start = len(entries) - 4
	}
	for _, e := range entries[start:] {
		b.WriteString("\n  " + e.Line)
	}
	return b.String()
}

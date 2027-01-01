package tui

import (
	"context"
	"regexp"
	"sync"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

var sgrEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

type fakeService struct {
	mu             sync.Mutex
	snap           app.Snapshot
	subCh          chan struct{}
	unsubscribed   bool
	hasActive      bool
	canDelete      map[string]bool
	addedReqs      []core.AddRequest
	probeURLs      []string
	probeResult    core.ProbeResult
	probeErr       error
	pausedIDs      []string
	resumedIDs     []string
	canceledIDs    []string
	retriedIDs     []string
	removedCalls   []removeCall
	clearedBatches [][]core.Status
	retryAllCalls  int
	priorityOps    []priorityCall
	updatedCfgs    []core.Config
	updateErr      error
	addErr         error
}

type removeCall struct {
	id          string
	deleteFiles bool
}

type priorityCall struct {
	id    string
	delta int
}

func newFakeService(snap app.Snapshot) *fakeService {
	return &fakeService{
		snap:      snap,
		subCh:     make(chan struct{}, 4),
		canDelete: make(map[string]bool),
	}
}

func (f *fakeService) HasDownload(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.snap.Downloads {
		if f.snap.Downloads[i].ID == id {
			return true
		}
	}
	return false
}

func (f *fakeService) GetDownload(id string) (core.Download, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.snap.Downloads {
		if f.snap.Downloads[i].ID == id {
			return core.CloneDownload(f.snap.Downloads[i]), true
		}
	}
	return core.Download{}, false
}

func (f *fakeService) Snapshot() app.Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.snap
	out.Downloads = append([]core.Download(nil), f.snap.Downloads...)
	return out
}

func (f *fakeService) Subscribe() <-chan struct{} {
	return f.subCh
}

func (f *fakeService) Unsubscribe(<-chan struct{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.unsubscribed {
		f.unsubscribed = true
		close(f.subCh)
	}
}

func (f *fakeService) Add(req core.AddRequest) ([]core.Download, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.addedReqs = append(f.addedReqs, req)
	if f.addErr != nil {
		return nil, f.addErr
	}
	dl := core.Download{
		ID:     "added-1",
		Source: req.Input,
		Engine: req.Engine,
		Title:  "Added Item",
		Dir:    req.Dir,
		Status: core.StatusQueued,
		Media:  req.Media,
	}
	f.snap.Downloads = append(f.snap.Downloads, dl)
	return []core.Download{dl}, nil
}

func (f *fakeService) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.probeURLs = append(f.probeURLs, rawURL)
	if f.probeErr != nil {
		return core.ProbeResult{}, f.probeErr
	}
	return f.probeResult, nil
}

func (f *fakeService) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	return core.DirectMetadata{}, nil
}

func (f *fakeService) RefreshHealth() {}

func (f *fakeService) UpdateYtDlp(ctx context.Context) (core.APIYtDlpUpdateResponse, error) {
	return core.APIYtDlpUpdateResponse{Updated: false, Message: "yt-dlp is already up to date"}, nil
}

func (f *fakeService) Pause(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pausedIDs = append(f.pausedIDs, id)
	return nil
}

func (f *fakeService) Resume(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resumedIDs = append(f.resumedIDs, id)
	return nil
}

func (f *fakeService) Cancel(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.canceledIDs = append(f.canceledIDs, id)
	return nil
}

func (f *fakeService) Retry(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.retriedIDs = append(f.retriedIDs, id)
	return nil
}

func (f *fakeService) Remove(id string, deleteFiles bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removedCalls = append(f.removedCalls, removeCall{id: id, deleteFiles: deleteFiles})
	return nil
}

func (f *fakeService) ClearByStatus(statuses ...core.Status) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := append([]core.Status(nil), statuses...)
	f.clearedBatches = append(f.clearedBatches, cp)
	count := 0
	for _, dl := range f.snap.Downloads {
		for _, st := range statuses {
			if dl.Status == st {
				count++
				break
			}
		}
	}
	return count, nil
}

func (f *fakeService) RetryAllFailed() (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.retryAllCalls++
	count := 0
	for _, dl := range f.snap.Downloads {
		if dl.Status == core.StatusFailed || dl.Status == core.StatusCanceled {
			count++
		}
	}
	return count, nil
}

func (f *fakeService) MovePriority(id string, delta int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.priorityOps = append(f.priorityOps, priorityCall{id: id, delta: delta})
	return nil
}

func (f *fakeService) UpdateConfig(cfg core.Config) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.updateErr != nil {
		return f.updateErr
	}
	f.updatedCfgs = append(f.updatedCfgs, cfg)
	f.snap.Config = cfg
	return nil
}

func (f *fakeService) HasActiveJobs() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hasActive
}

func (f *fakeService) CanDeleteFiles(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	allowed, ok := f.canDelete[id]
	return ok && allowed
}

func (f *fakeService) CanDeleteFilesBatch(ids []string) map[string]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		if allowed, ok := f.canDelete[id]; ok && allowed {
			out[id] = true
		}
	}
	return out
}

func sendMouse(m Model, x, y int, btn tea.MouseButton) Model {
	next, _ := m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: btn})
	return next.(Model)
}

func assertStrictASCII(t *testing.T, label string, view string) {
	t.Helper()
	stripped := sgrEscapeRe.ReplaceAllString(view, "")
	if !utf8.ValidString(stripped) {
		t.Fatalf("%s: invalid UTF-8 in view:\n%q", label, stripped)
	}
	for i, r := range stripped {
		if r == '\u2014' {
			t.Fatalf("%s: em dash at offset %d in view:\n%q", label, i, stripped)
		}
		if r != '\t' && r != '\n' && (r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)) {
			t.Fatalf("%s: control rune U+%04X at offset %d in view:\n%q", label, r, i, stripped)
		}
	}
}

func sendKey(m Model, k string) (Model, tea.Cmd) {
	var msg tea.KeyMsg
	switch k {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "space":
		msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	case "ctrl+c":
		msg = tea.KeyMsg{Type: tea.KeyCtrlC}
	case "ctrl+k":
		msg = tea.KeyMsg{Type: tea.KeyCtrlK}
	case "ctrl+l":
		msg = tea.KeyMsg{Type: tea.KeyCtrlL}
	case "ctrl+n":
		msg = tea.KeyMsg{Type: tea.KeyCtrlN}
	case "ctrl+s":
		msg = tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+f":
		msg = tea.KeyMsg{Type: tea.KeyCtrlF}
	case "ctrl+u":
		msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+v":
		msg = tea.KeyMsg{Type: tea.KeyCtrlV}
	case "delete":
		msg = tea.KeyMsg{Type: tea.KeyDelete}
	case "pgup":
		msg = tea.KeyMsg{Type: tea.KeyPgUp}
	case "pgdown":
		msg = tea.KeyMsg{Type: tea.KeyPgDown}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func typeText(m Model, s string) Model {
	for _, r := range s {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	return m
}

func runCmd(t *testing.T, m Model, cmd tea.Cmd) (Model, tea.Cmd) {
	t.Helper()
	if cmd == nil {
		return m, nil
	}
	msg := cmd()
	if msg == nil {
		return m, nil
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		var last tea.Cmd
		for _, sub := range batch {
			if sub == nil {
				continue
			}
			m, last = runCmd(t, m, sub)
		}
		return m, last
	}
	next, nextCmd := m.Update(msg)
	return next.(Model), nextCmd
}

func (m Model) renderTable(w int) string {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(max(1, m.width), max(1, m.height), len(items) > 0)
	return m.renderTableWithItems(w, l.tableBodyRows, l.tableHeaderRows, items)
}

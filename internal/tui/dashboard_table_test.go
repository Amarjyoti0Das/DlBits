package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestBracketedPasteFromNormalMode(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	m.urlActive = false
	m.quickURLInput.Blur()

	next, cmd := m.Update(tea.KeyMsg{
		Type:  tea.KeyRunes,
		Runes: []rune("https://example.com/file.zip\n"),
		Paste: true,
	})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected bracketed URL paste in normal mode to open modalAdd, got %v", m.modal)
	}
	if m.add.urlInput.Value() != "https://example.com/file.zip" {
		t.Fatalf("expected pasted URL in add modal input, got %q", m.add.urlInput.Value())
	}
	if cmd == nil {
		t.Fatalf("expected bracketed URL paste to schedule auto-fetch")
	}

	m.modal = modalNone
	m.urlActive = false
	m.quickURLInput.Blur()
	next, _ = m.Update(tea.KeyMsg{
		Type:  tea.KeyRunes,
		Runes: []rune("https://example.com/a.zip\r\nhttps://example.com/b.zip\n"),
		Paste: true,
	})
	m = next.(Model)
	if !m.urlActive {
		t.Fatalf("expected multi-line bracketed paste in normal mode to focus URL input")
	}
	wantBatch := "https://example.com/a.zip\nhttps://example.com/b.zip"
	if m.quickBatchInput != wantBatch {
		t.Fatalf("expected quickBatchInput %q, got %q", wantBatch, m.quickBatchInput)
	}
}

func TestIsEmptyClipboardErr(t *testing.T) {
	emptyErrs := []string{
		"Error: target STRING not available",
		"Error: target UTF8_STRING not available",
		"Nothing is copied",
	}
	for _, msg := range emptyErrs {
		if !isEmptyClipboardErr(errors.New(msg)) {
			t.Fatalf("expected empty clipboard error for %q", msg)
		}
	}
	if isEmptyClipboardErr(errors.New("Can't open display")) {
		t.Fatalf("expected non-empty error for display failure")
	}
}

func TestSubfileIndicatorBadgeAndSpaceSelect(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/downloads"),
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true},
		Downloads: []core.Download{
			{
				ID:             "ytdlp-tree-1",
				Title:          "Sample Video",
				Source:         "https://www.youtube.com/watch?v=tree1",
				Engine:         core.EngineYtDlp,
				Status:         core.StatusActive,
				TotalBytes:     3000,
				CompletedBytes: 1500,
				Progress:       50,
				Subfiles: []core.Subfile{
					{ID: "video", Title: "Video stream", Kind: "video", TotalBytes: 2000, CompletedBytes: 1000, Progress: 50, Status: core.StatusActive},
					{ID: "audio", Title: "Audio stream", Kind: "audio", TotalBytes: 1000, CompletedBytes: 500, Progress: 50, Status: core.StatusActive},
				},
			},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	plain := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(plain, "[2 streams]") {
		t.Fatalf("expected subtle [2 streams] indicator in table view:\n%s", plain)
	}
	for _, unwanted := range []string{"\u251c\u2500", "\u2514\u2500", "Video stream", "Audio stream"} {
		if strings.Contains(plain, unwanted) {
			t.Fatalf("did not expect inline subfile %q in table view:\n%s", unwanted, plain)
		}
	}

	m, _ = sendKey(m, " ")
	if !m.multiSelected["ytdlp-tree-1"] {
		t.Fatalf("expected Space to toggle multi-selection on multi-subfile row")
	}

	m.inspectorOpen = true
	m.inspectorTab = inspectorTabFiles
	insp := sgrEscapeRe.ReplaceAllString(m.View(), "")
	for _, want := range []string{"Video stream", "Audio stream"} {
		if !strings.Contains(insp, want) {
			t.Fatalf("expected %q in inspector Files tab:\n%s", want, insp)
		}
	}
}

func TestUIPrioritizationHierarchy(t *testing.T) {
	emptySvc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
	})
	emptyModel := NewModel(emptySvc)
	if !emptyModel.urlActive || !emptyModel.quickURLInput.Focused() {
		t.Fatalf("expected URL bar focused when queue is empty")
	}
	if !emptyModel.compactPrompt() {
		t.Fatalf("expected single-line omnibox prompt when queue is empty")
	}

	origReader := clipboardReader
	t.Cleanup(func() {
		clipboardReader = origReader
	})
	clipboardReader = func(context.Context) (string, error) {
		return "https://example.com/compact.zip\n", nil
	}

	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Stats:  core.GlobalStats{ActiveCount: 1, DownloadSpeed: 1024 * 1024},
		Downloads: []core.Download{
			{
				ID:             "dl-fail",
				Title:          "Broken Video",
				Source:         "https://example.com/fail",
				Dir:            "/dl",
				Engine:         core.EngineYtDlp,
				Status:         core.StatusFailed,
				ErrorMessage:   "HTTP 403 Forbidden",
				TotalBytes:     1000,
				CompletedBytes: 0,
				Media:          core.MediaOptions{Preset: core.Preset1080p},
			},
			{
				ID:     "dl-pause",
				Title:  "Paused ISO",
				Source: "https://example.com/iso",
				Engine: core.EngineAria2,
				Status: core.StatusPaused,
			},
			{
				ID:     "dl-queue",
				Title:  "Queued Archive",
				Source: "https://example.com/zip",
				Engine: core.EngineAria2,
				Status: core.StatusQueued,
			},
			{
				ID:            "dl-active",
				Title:         "Active Movie",
				Source:        "https://example.com/movie",
				Engine:        core.EngineAria2,
				Status:        core.StatusActive,
				DownloadSpeed: 1024 * 1024,
				ETA:           15,
			},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.resizeInputs()

	if m.urlActive || m.quickURLInput.Focused() {
		t.Fatalf("expected queue navigation focused when downloads exist")
	}
	if !m.compactPrompt() {
		t.Fatalf("expected compact prompt when unfocused with existing downloads")
	}

	m.inspectorOpen = true
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	assertStrictASCII(t, "prioritized dashboard view", view)

	if g := m.dashboardLayout(); g.showTabsBar {
		tabsLine := strings.Split(view, "\n")[g.tabsRow]
		if !strings.Contains(tabsLine, "Failed (1)") {
			t.Fatalf("expected failed count in tabs bar, got %q", tabsLine)
		}
	} else if !strings.Contains(view, "Failed") {
		t.Fatalf("expected Failed nav item in sidebar:\n%s", view)
	}
	if !strings.Contains(view, "HTTP 403") {
		t.Fatalf("expected inline failure reason in table:\n%s", view)
	}
	if !strings.Contains(view, "Paused") || !strings.Contains(view, "Queued") {
		t.Fatalf("expected Paused/Queued context labels in table:\n%s", view)
	}

	errIdx := strings.Index(view, "\u2717 HTTP 403 Forbidden")
	srcIdx := strings.Index(view, "Source")
	if errIdx < 0 || srcIdx < 0 || errIdx > srcIdx {
		t.Fatalf("expected Error row before Source row in inspector (err=%d, src=%d):\n%s", errIdx, srcIdx, view)
	}
	for _, noise := range []string{"DL 0 B/s", "Conn 0", "Seed 0", "Peer 0", "playlist=off", "subs=off", "aria2=off", "format=-", "audio=-"} {
		if strings.Contains(view, noise) {
			t.Fatalf("expected zero-value inspector noise %q to be omitted:\n%s", noise, view)
		}
	}

	if m.promptRowCount() != 1 {
		t.Fatalf("expected always-visible single-line omnibox prompt, got %d rows", m.promptRowCount())
	}

	m, _ = sendKey(m, "ctrl+l")
	if !m.urlActive {
		t.Fatalf("expected pressing u to open and focus contextual URL bar")
	}
	if m.promptRowCount() != 1 {
		t.Fatalf("expected single-line omnibox prompt when focused, got %d", m.promptRowCount())
	}
	_, addStart, _ := m.quickURLBarLayout(m.width)
	if addStart < 0 {
		t.Fatalf("expected + Add button layout to be visible")
	}
}

func TestPausedProgressBarUsesPausedStyle(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.Config{Theme: "tokyo"}})
	m := NewModel(svc)
	if got := m.styleProgressStyle(core.StatusPaused).GetForeground(); got != m.styles.barPaused.GetForeground() {
		t.Fatalf("expected paused progress bar foreground %v, got %v", m.styles.barPaused.GetForeground(), got)
	}
	if got := m.styleProgressStyle(core.StatusPaused).GetForeground(); got == m.styles.barMuted.GetForeground() {
		t.Fatalf("expected paused progress bar style to differ from muted track style")
	}
}

func TestQuickURLQuitWhenEmpty(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/tmp")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	if !m.urlActive {
		t.Fatalf("expected quick URL bar focused when download list is empty")
	}

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = next.(Model)
	if cmd != nil {
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Fatalf("did not expect q on empty quick URL bar to quit")
		}
	}
	if got := m.quickURLInput.Value(); got != "q" {
		t.Fatalf("expected q to be typed into empty quick URL bar, got %q", got)
	}

	m2 := NewModel(svc)
	m2.width = 100
	m2.height = 30
	m2.resizeInputs()
	m2.quickURLInput.SetValue("https://example.com/?")
	next, cmd2 := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m2 = next.(Model)
	if cmd2 != nil {
		if _, ok := cmd2().(tea.QuitMsg); ok {
			t.Fatalf("did not expect q to quit when quick URL bar has text")
		}
	}
	if got := m2.quickURLInput.Value(); got != "https://example.com/?q" {
		t.Fatalf("expected q to be typed into input, got %q", got)
	}
}

func TestExpandedSubfilesTableBoundAndClampSelection(t *testing.T) {
	dls := []core.Download{
		{
			ID:     "d1",
			Title:  "Batch One",
			Status: core.StatusActive,
			Subfiles: []core.Subfile{
				{Title: "s1", Status: core.StatusActive, Progress: 50},
				{Title: "s2", Status: core.StatusActive, Progress: 60},
				{Title: "s3", Status: core.StatusActive, Progress: 70},
				{Title: "s4", Status: core.StatusActive, Progress: 80},
			},
		},
		{ID: "d2", Title: "Second File", Status: core.StatusQueued},
		{ID: "d3", Title: "Third File", Status: core.StatusQueued},
	}
	svc := newFakeService(app.Snapshot{
		Config:    core.DefaultConfig("/tmp"),
		Downloads: dls,
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 14
	m.resizeInputs()

	rows := m.tableBodyHeight()
	hdrRows := m.tableHeaderRows()
	frameRows := 0
	if m.hasFramedPanes() {
		frameRows = 2
	}
	rendered := strings.Split(m.renderTable(m.width), "\n")
	if len(rendered) != rows+hdrRows+frameRows {
		t.Fatalf("expected renderTable to output exactly %d lines, got %d", rows+hdrRows+frameRows, len(rendered))
	}

	m.selected = 2
	m.clampSelection()
	if m.selected != 2 {
		t.Fatalf("expected selected to stay at 2, got %d", m.selected)
	}
}

func TestQuitUnsubscribesAndUnblocksSubCmd(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/tmp"),
		Downloads: []core.Download{
			{ID: "dl-1", Title: "file.zip", Status: core.StatusCompleted},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	subCmd := waitForSubCmd(m.subCh)
	done := make(chan tea.Msg, 1)
	go func() {
		done <- subCmd()
	}()

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected quit cmd on q")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg on q")
	}
	if m.subCh != nil {
		t.Fatalf("expected model subCh cleared on quit")
	}
	svc.mu.Lock()
	unsub := svc.unsubscribed
	svc.mu.Unlock()
	if !unsub {
		t.Fatalf("expected Unsubscribe to be called on quit")
	}

	select {
	case msg := <-done:
		if msg != nil {
			t.Fatalf("expected waitForSubCmd to return nil after unsubscribe, got %T", msg)
		}
	case <-time.After(time.Second):
		t.Fatalf("waitForSubCmd remained blocked after quit")
	}
}

func TestIndeterminateBarWidth(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	for _, w := range []int{1, 4, 8, 12, 14} {
		for frame := 0; frame < 10; frame++ {
			for _, sel := range []bool{false, true} {
				bar := m.renderIndeterminateBar(w, frame, sel)
				plain := sgrEscapeRe.ReplaceAllString(bar, "")
				if got := lipgloss.Width(plain); got != w {
					t.Fatalf("width=%d frame=%d sel=%v: expected display width %d, got %d (%q)", w, frame, sel, w, got, plain)
				}
			}
		}
	}
}

func TestProgressBarHalfCellPrecision(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	for _, w := range []int{1, 4, 8, 12, 20} {
		for _, pct := range []float64{-5, 0, 1, 25, 50, 75, 99, 100, 120} {
			for _, sel := range []bool{false, true} {
				bar := m.renderProgressBar(core.StatusActive, pct, w, sel)
				plain := sgrEscapeRe.ReplaceAllString(bar, "")
				if got := lipgloss.Width(plain); got != w {
					t.Fatalf("width=%d pct=%.1f sel=%v: expected width %d, got %d (%q)", w, pct, sel, w, got, plain)
				}
				if pct <= 0 && plain != strings.Repeat("\u2500", w) {
					t.Fatalf("width=%d pct=%.1f: expected empty track, got %q", w, pct, plain)
				}
				if pct >= 100 && plain != strings.Repeat("\u2501", w) {
					t.Fatalf("width=%d pct=%.1f: expected full bar, got %q", w, pct, plain)
				}
				if pct == 1 && !strings.ContainsAny(plain, "\u2501\u2578") {
					t.Fatalf("width=%d pct=1: expected visible fill, got %q", w, plain)
				}
				if pct == 99 && plain == strings.Repeat("\u2501", w) {
					t.Fatalf("width=%d pct=99: expected incomplete bar, got %q", w, plain)
				}
			}
		}
	}
}

func TestIndeterminateBarActiveAtZero(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.spinnerIdx = 2
	col := tableColLayout{barW: 12}

	for _, status := range []core.Status{core.StatusProbing, core.StatusActive} {
		got := sgrEscapeRe.ReplaceAllString(m.tableProgressBarCell(status, 0, col.barW, false, false, true), "")
		want := sgrEscapeRe.ReplaceAllString(m.renderIndeterminateBar(col.barW, m.spinnerIdx, false), "")
		if got != want {
			t.Fatalf("status=%s: expected indeterminate bar %q, got %q", status, want, got)
		}
	}

	subGot := sgrEscapeRe.ReplaceAllString(m.tableProgressBarCell(core.StatusActive, 0, col.barW, false, false, false), "")
	subWant := sgrEscapeRe.ReplaceAllString(m.renderProgressBar(core.StatusActive, 0, col.barW, false), "")
	if subGot != subWant {
		t.Fatalf("allowIndeterminate=false: expected determinate empty bar %q, got %q", subWant, subGot)
	}
}

func TestHeaderSortAndActivePaneFocus(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	cfg.Theme = "tokyo"
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Stats: core.GlobalStats{
			ActiveCount:   1,
			QueuedCount:   1,
			DownloadSpeed: 1024 * 1024,
			UploadSpeed:   128 * 1024,
		},
		Health: core.EngineHealth{
			Aria2Available:  true,
			YtDlpAvailable:  true,
			FFmpegAvailable: true,
		},
		Downloads: []core.Download{
			{ID: "d1", Title: "Charlie", Status: core.StatusActive, Progress: 25, DownloadSpeed: 500, TotalBytes: 100},
			{ID: "d2", Title: "Alpha", Status: core.StatusQueued, Progress: 80, DownloadSpeed: 100, TotalBytes: 500},
			{ID: "d3", Title: "Bravo", Status: core.StatusCompleted, Progress: 100, DownloadSpeed: 0, TotalBytes: 300},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.resizeInputs()

	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	topLines := strings.Split(view, "\n")
	if !strings.Contains(topLines[0], "DlBits") || !strings.Contains(topLines[0], "+ Add") {
		t.Fatalf("expected top omnibox bar to contain brand and + Add, got %q", topLines[0])
	}
	if m.dashboardLayout().actionRow != -1 {
		t.Fatalf("expected no standalone action bar, got %d", m.dashboardLayout().actionRow)
	}
	if !strings.Contains(topLines[len(topLines)-1], "1.0 MiB/s") {
		t.Fatalf("expected consolidated footer telemetry bar to contain speed meter, got %q", topLines[len(topLines)-1])
	}

	m.width = 140
	m.resizeInputs()
	wideLines := strings.Split(sgrEscapeRe.ReplaceAllString(m.View(), ""), "\n")
	if !strings.Contains(wideLines[len(wideLines)-1], "1.0 MiB/s") {
		t.Fatalf("expected wide footer telemetry bar to contain speed meter, got %q", wideLines[len(wideLines)-1])
	}
	if m.dashboardLayout().actionRow != -1 {
		t.Fatalf("expected single top bar at width 140, got actionRow=%d", m.dashboardLayout().actionRow)
	}
	m.width = 120
	m.resizeInputs()

	m, _ = sendKey(m, "o")
	if m.sortCol != sortTitle || m.sortDesc {
		t.Fatalf("expected 'o' to sort by title asc, got col=%v desc=%v", m.sortCol, m.sortDesc)
	}
	items := m.filteredDownloads()
	if items[0].Title != "Alpha" || items[1].Title != "Bravo" || items[2].Title != "Charlie" {
		t.Fatalf("unexpected title asc order: %s, %s, %s", items[0].Title, items[1].Title, items[2].Title)
	}

	m, _ = sendKey(m, "O")
	if !m.sortDesc {
		t.Fatalf("expected 'O' to reverse sort direction")
	}
	items = m.filteredDownloads()
	if items[0].Title != "Charlie" || items[2].Title != "Alpha" {
		t.Fatalf("unexpected title desc order: %s, %s, %s", items[0].Title, items[1].Title, items[2].Title)
	}

	g := m.dashboardLayout()
	innerW := g.tableW - 2
	col := m.tableColumnLayout(innerW, len(items), m.tableBodyHeight())
	speedClickX := g.tableStartX + 1 + col.speedStart + 1
	next, _ := m.Update(tea.MouseMsg{X: speedClickX, Y: g.tableHeaderRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if m.sortCol != sortSpeed || !m.sortDesc {
		t.Fatalf("expected clicking SPEED header to sort speed desc, got col=%v desc=%v", m.sortCol, m.sortDesc)
	}
	items = m.filteredDownloads()
	if items[0].ID != "d1" {
		t.Fatalf("expected fastest download d1 first, got %s", items[0].ID)
	}

	next, _ = m.Update(tea.MouseMsg{X: speedClickX, Y: g.tableHeaderRow, Action: tea.MouseActionMotion})
	m = next.(Model)
	if m.hover.kind != hoverTableHeader || m.hover.sortCol != sortSpeed {
		t.Fatalf("expected hoverTableHeader sortSpeed, got %+v", m.hover)
	}

	tableFocused := m.renderTable(m.width)
	m, _ = sendKey(m, "ctrl+l")
	tableBlurred := m.renderTable(m.width)
	if tableFocused == tableBlurred {
		t.Fatalf("expected table border style to change when Quick URL bar gains focus")
	}

	for _, sz := range [][2]int{{40, 10}, {50, 12}, {70, 20}, {100, 30}, {140, 40}} {
		m.width = sz[0]
		m.height = sz[1]
		m.resizeInputs()
		out := sgrEscapeRe.ReplaceAllString(m.View(), "")
		if lines := strings.Split(out, "\n"); len(lines) > sz[1] {
			t.Fatalf("size %dx%d: rendered %d lines exceeding height", sz[0], sz[1], len(lines))
		}
	}
}

func TestWelcomeNoteDependencyCheck(t *testing.T) {
	healthy := core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true}
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl"), Health: healthy})
	m := NewModel(svc)
	m.width = 100
	m.height = 24
	m.resizeInputs()

	lines := strings.Split(sgrEscapeRe.ReplaceAllString(m.View(), ""), "\n")
	header := lines[0] + "\n" + lines[1]
	if strings.Contains(header, "aria2") || strings.Contains(header, "yt-dlp") || strings.Contains(header, "ffmpeg") {
		t.Fatalf("expected dependency check out of top bar, got %q", header)
	}
	plain := sgrEscapeRe.ReplaceAllString(m.renderEmptyTable(90, 10, nil), "")
	if !strings.Contains(plain, "\u25cf aria2c  \u25cf yt-dlp  \u25cf ffmpeg") {
		t.Fatalf("expected active dependency check in welcome note, got:\n%s", plain)
	}
	spaced := strings.Split(plain, "\n")
	for i, line := range spaced {
		wantContent := i == 2 || i == 3 || i == 5 || i == 6
		if wantContent && strings.TrimSpace(line) == "" {
			t.Fatalf("expected content on line %d in welcome note", i)
		}
		if !wantContent && strings.TrimSpace(line) != "" {
			t.Fatalf("expected blank padding line %d in welcome note, got %q", i, line)
		}
	}
	compact := strings.Split(sgrEscapeRe.ReplaceAllString(m.renderEmptyTable(90, 4, nil), ""), "\n")
	if len(compact) != 4 {
		t.Fatalf("expected 4 compact welcome lines, got %d", len(compact))
	}
	for i, line := range compact {
		if strings.TrimSpace(line) == "" {
			t.Fatalf("expected compact welcome line %d to stay visible", i)
		}
	}

	svc.mu.Lock()
	svc.snap.Health = core.EngineHealth{Aria2Available: true, Aria2External: true, YtDlpAvailable: false, FFmpegAvailable: true}
	svc.mu.Unlock()
	m.snap = svc.Snapshot()
	plain = sgrEscapeRe.ReplaceAllString(m.renderEmptyTable(90, 10, nil), "")
	if !strings.Contains(plain, "\u25d0 aria2c  \u25cb yt-dlp  \u25cf ffmpeg") {
		t.Fatalf("expected degraded dependency check in welcome note, got:\n%s", plain)
	}
}

func TestStartupStatusTextAndContextCell(t *testing.T) {
	cases := []struct {
		name string
		dl   core.Download
		want string
	}{
		{
			name: "magnet probing",
			dl:   core.Download{Status: core.StatusProbing, SourceKind: core.SourceMagnet},
			want: "Fetching metadata...",
		},
		{
			name: "other probing",
			dl:   core.Download{Status: core.StatusProbing, SourceKind: core.SourceMediaURL},
			want: "Preparing...",
		},
		{
			name: "torrent active finding peers",
			dl:   core.Download{Status: core.StatusActive, SourceKind: core.SourceTorrentFile},
			want: "Finding peers...",
		},
		{
			name: "http active connecting",
			dl:   core.Download{Status: core.StatusActive, SourceKind: core.SourceHTTP},
			want: "Connecting...",
		},
		{
			name: "active merging",
			dl:   core.Download{Status: core.StatusActive, Engine: core.EngineYtDlp, IsMerging: true},
			want: "",
		},
		{
			name: "active with progress already started",
			dl:   core.Download{Status: core.StatusActive, SourceKind: core.SourceHTTP, CompletedBytes: 512},
			want: "",
		},
	}

	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := startupStatusText(&tc.dl); got != tc.want {
				t.Fatalf("startupStatusText() = %q, want %q", got, tc.want)
			}
			cell, _ := m.rowContextCell(&tc.dl, 20)
			if tc.dl.IsMerging {
				if !strings.Contains(cell, "Merging") {
					t.Fatalf("rowContextCell() = %q, expected to contain Merging", cell)
				}
				return
			}
			if tc.want != "" && !strings.Contains(cell, tc.want) {
				t.Fatalf("rowContextCell() = %q, expected to contain %q", cell, tc.want)
			}
			if tc.want == "" && strings.TrimSpace(cell) != "" {
				t.Fatalf("rowContextCell() = %q, expected blank", cell)
			}
		})
	}
}

func TestFormatBadgeWithVersion(t *testing.T) {
	cases := []struct {
		prefix string
		name   string
		msg    string
		want   string
	}{
		{"\u25cf", "aria2c", "1.37.0", "\u25cf aria2c 1.37.0"},
		{"\u25d0", "aria2c", "1.36.0", "\u25d0 aria2c 1.36.0"},
		{"\u25cf", "yt-dlp", "2026.12.12", "\u25cf yt-dlp 2026.12.12"},
		{"\u25cf", "ffmpeg", "7.1.6-0+deb13u1", "\u25cf ffmpeg 7.1.6-0+deb13u1"},
		{"\u25cf", "ffmpeg", "n7.1.1", "\u25cf ffmpeg n7.1.1"},
		{"\u25cf", "ffmpeg", "N-117000-g1234567", "\u25cf ffmpeg N-117000-g1234567"},
		{"\u25cf", "aria2c", "v1.37.0", "\u25cf aria2c v1.37.0"},
		{"\u25cf", "yt-dlp", "ok", "\u25cf yt-dlp"},
		{"\u25cf", "aria2c", "idle", "\u25cf aria2c"},
		{"\u25cf", "aria2c", "running", "\u25cf aria2c"},
		{"\u25cf", "aria2c", "built-in HTTP engine", "\u25cf aria2c"},
		{"\u25cf", "ffmpeg", "not found", "\u25cf ffmpeg"},
		{"\u25cf", "ffmpeg", "", "\u25cf ffmpeg"},
	}

	for _, tc := range cases {
		if got := formatBadgeWithVersion(tc.prefix, tc.name, tc.msg); got != tc.want {
			t.Fatalf("formatBadgeWithVersion(%q, %q, %q) = %q, want %q", tc.prefix, tc.name, tc.msg, got, tc.want)
		}
	}
}

func TestBestPresetResolution(t *testing.T) {
	cases := []struct {
		name    string
		formats []core.MediaFormat
		want    string
	}{
		{name: "empty", formats: nil, want: ""},
		{
			name: "audio only",
			formats: []core.MediaFormat{
				{FormatID: "140", VCodec: "none", ACodec: "mp4a", Height: 0},
			},
			want: "",
		},
		{
			name: "caps at 2160p",
			formats: []core.MediaFormat{
				{FormatID: "313", VCodec: "vp9", Height: 2160},
				{FormatID: "402", VCodec: "av01", Height: 4320},
				{FormatID: "137", VCodec: "avc1", Height: 1080},
			},
			want: "2160p",
		},
		{
			name: "falls back above 2160p when no capped video exists",
			formats: []core.MediaFormat{
				{FormatID: "402", VCodec: "av01", Height: 4320},
			},
			want: "4320p",
		},
		{
			name: "picks highest below cap",
			formats: []core.MediaFormat{
				{FormatID: "22", VCodec: "avc1", Height: 720},
				{FormatID: "137", VCodec: "avc1", Height: 1080},
			},
			want: "1080p",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := bestPresetResolution(tc.formats); got != tc.want {
				t.Fatalf("bestPresetResolution() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExpandedSubfilesKeepSelectedDownloadVisible(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/downloads"),
		Downloads: []core.Download{
			{
				ID:     "torrent-1",
				Title:  "BigTorrent",
				Engine: core.EngineAria2,
				Status: core.StatusActive,
				Subfiles: []core.Subfile{
					{ID: "f1", Title: "part1.bin", Status: core.StatusActive},
					{ID: "f2", Title: "part2.bin", Status: core.StatusActive},
					{ID: "f3", Title: "part3.bin", Status: core.StatusActive},
					{ID: "f4", Title: "part4.bin", Status: core.StatusActive},
					{ID: "f5", Title: "part5.bin", Status: core.StatusActive},
					{ID: "f6", Title: "part6.bin", Status: core.StatusActive},
					{ID: "f7", Title: "part7.bin", Status: core.StatusActive},
					{ID: "f8", Title: "part8.bin", Status: core.StatusActive},
				},
			},
			{
				ID:     "dl-2",
				Title:  "SecondTargetFile",
				Engine: core.EngineAria2,
				Status: core.StatusQueued,
			},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 18
	m.urlActive = false
	m.quickURLInput.Blur()
	m.selected = 1
	m.clampSelection()

	plain := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(plain, "SecondTargetFile") {
		t.Fatalf("expected selected download to remain visible:\n%s", plain)
	}
	if !strings.Contains(plain, "[8 files]") {
		t.Fatalf("expected [8 files] badge on multi-subfile row:\n%s", plain)
	}
}

package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestModelViewStrictASCII(t *testing.T) {
	tainted := "Title \u2014 \U0001f680 \u4e2d\u6587 \x1b[31mred\x1b[0m"
	snap := app.Snapshot{
		Downloads: []core.Download{
			{
				ID:             "job-1",
				Source:         "https://youtube.com/watch?v=abc\u2014\U0001f680",
				SourceKind:     core.SourceMediaURL,
				Engine:         core.EngineYtDlp,
				Title:          tainted,
				Dir:            "/tmp/\u4e2d\u6587",
				Files:          []string{"/tmp/file\u2014\U0001f680.mp4"},
				TotalBytes:     1024 * 1024 * 10,
				CompletedBytes: 1024 * 1024 * 5,
				DownloadSpeed:  1024 * 512,
				ETA:            10 * time.Second,
				Connections:    4,
				Progress:       50.0,
				PlaylistIndex:  2,
				PlaylistCount:  5,
				Status:         core.StatusActive,
				ErrorMessage:   "warn \u2014 \x1b[31mboom\x1b[0m \U0001f680",
				Media: core.MediaOptions{
					Preset:      core.Preset1080p,
					AudioFormat: "mp3",
				},
				LogTail: []string{
					"log \u2014 \u4e2d\u6587 \x1b[33mansi\x1b[0m",
				},
			},
		},
		Stats: core.GlobalStats{
			DownloadSpeed: 1024 * 512,
			ActiveCount:   1,
		},
		Health: core.EngineHealth{
			Aria2Available:  true,
			Aria2Message:    "ok \u2014 \U0001f680",
			YtDlpAvailable:  true,
			YtDlpMessage:    "ok \u4e2d\u6587",
			FFmpegAvailable: true,
			FFmpegMessage:   "ok \x1b[32mgreen\x1b[0m",
		},
		Config: core.DefaultConfig("/tmp/dl"),
	}
	svc := newFakeService(snap)
	svc.hasActive = true
	svc.probeResult = core.ProbeResult{
		Title:      "Probe \u2014 \U0001f680 \u4e2d\u6587",
		WebpageURL: "https://youtube.com/watch?v=abc\u2014test",
		Formats: []core.MediaFormat{
			{
				FormatID:   "137",
				Ext:        "mp4",
				Resolution: "1920x1080",
				FPS:        30,
				Filesize:   1024 * 1024 * 50,
				VCodec:     "avc1",
				ACodec:     "none",
				FormatNote: "HD \u2014 \U0001f680 \x1b[31mhot\x1b[0m",
			},
		},
	}

	m := NewModel(svc).WithInitialToast("Toast \u2014 \U0001f680 \u4e2d\u6587 \x1b[31merr\x1b[0m")
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	dash := m.View()
	assertStrictASCII(t, "dashboard", dash)
	dashPlain := sgrEscapeRe.ReplaceAllString(dash, "")
	if !strings.Contains(dashPlain, "[2/5]") {
		t.Fatalf("expected playlist prefix [2/5] in dashboard view:\n%s", dashPlain)
	}
	if !strings.Contains(dashPlain, "\u4e2d\u6587") {
		t.Fatalf("expected UTF-8 title preserved in dashboard view:\n%s", dashPlain)
	}
	if !strings.Contains(dashPlain, " 10s ") {
		t.Fatalf("expected intact 10s ETA value at 100x30:\n%s", dashPlain)
	}
	for _, badge := range []string{"\u25cf aria2", "\u25cf yt-dlp", "\u25cf ffmpeg"} {
		if strings.Contains(dashPlain, badge) {
			t.Fatalf("expected engine badge %q to stay out of header bar:\n%s", badge, dashPlain)
		}
	}

	m, _ = sendKey(m, "i")
	assertStrictASCII(t, "inspector", m.View())
	m, _ = sendKey(m, "i")

	m, _ = sendKey(m, "n")
	m = typeText(m, "https://youtube.com/watch?v=abc")
	assertStrictASCII(t, "add modal", m.View())

	var cmd tea.Cmd
	m, cmd = sendKey(m, "ctrl+f")
	m, _ = runCmd(t, m, cmd)
	assertStrictASCII(t, "format picker modal", m.View())
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, ",")
	assertStrictASCII(t, "settings modal", m.View())
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "d")
	assertStrictASCII(t, "delete modal", m.View())
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "?")
	assertStrictASCII(t, "help modal", m.View())
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "q")
	assertStrictASCII(t, "quit modal", m.View())
}

func TestModelNavigationFilteringAndActions(t *testing.T) {
	snap := app.Snapshot{
		Downloads: []core.Download{
			{ID: "d1", Title: "Alpha ISO", Source: "https://example.com/a.iso", Engine: core.EngineAria2, Status: core.StatusActive},
			{ID: "d2", Title: "Beta Archive", Source: "https://example.com/b.zip", Engine: core.EngineAria2, Status: core.StatusPaused},
			{ID: "d3", Title: "Gamma Done", Source: "https://example.com/c.tar", Engine: core.EngineAria2, Status: core.StatusCompleted},
			{ID: "d4", Title: "Delta Video", Source: "https://youtube.com/watch?v=4", Engine: core.EngineYtDlp, Status: core.StatusFailed, ErrorMessage: "network error"},
			{ID: "d5", Title: "Epsilon Queued", Source: "https://example.com/e.bin", Engine: core.EngineAria2, Status: core.StatusQueued},
		},
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/dl"),
	}
	svc := newFakeService(snap)
	svc.canDelete["d1"] = true
	svc.canDelete["d2"] = false

	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "j")
	m, _ = sendKey(m, "j")
	if m.selected != 2 {
		t.Fatalf("expected selected=2 after two j presses, got %d", m.selected)
	}
	m, _ = sendKey(m, "g")
	if m.selected != 0 {
		t.Fatalf("expected selected=0 after g, got %d", m.selected)
	}
	m, _ = sendKey(m, "G")
	if m.selected != 4 {
		t.Fatalf("expected selected=4 after G, got %d", m.selected)
	}
	m, _ = sendKey(m, "k")
	if m.selected != 3 {
		t.Fatalf("expected selected=3 after k, got %d", m.selected)
	}

	m, _ = sendKey(m, "5")
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "Delta Video") || strings.Contains(view, "Alpha ISO") {
		t.Fatalf("expected Failed tab to show only Delta Video:\n%s", view)
	}
	var cmd tea.Cmd
	m, cmd = sendKey(m, "r")
	m, _ = runCmd(t, m, cmd)
	if len(svc.retriedIDs) != 1 || svc.retriedIDs[0] != "d4" {
		t.Fatalf("expected retry d4, got %v", svc.retriedIDs)
	}

	m, _ = sendKey(m, "1")
	m, _ = sendKey(m, "/")
	m = typeText(m, "beta")
	m, _ = sendKey(m, "enter")
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "Beta Archive") || strings.Contains(view, "Alpha ISO") {
		t.Fatalf("expected search filter 'beta' to show only Beta Archive:\n%s", view)
	}
	m, cmd = sendKey(m, "p")
	m, _ = runCmd(t, m, cmd)
	if len(svc.resumedIDs) != 1 || svc.resumedIDs[0] != "d2" {
		t.Fatalf("expected resume d2, got %v", svc.resumedIDs)
	}

	m, _ = sendKey(m, "d")
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "non-loopback external daemon") {
		t.Fatalf("expected delete disabled note when CanDeleteFiles is false:\n%s", view)
	}
	m, cmd = sendKey(m, "D")
	m, _ = runCmd(t, m, cmd)
	if len(svc.removedCalls) != 0 {
		t.Fatalf("expected key D to be ignored when CanDeleteFiles is false, got %v", svc.removedCalls)
	}
	m, cmd = sendKey(m, "d")
	m, _ = runCmd(t, m, cmd)
	if len(svc.removedCalls) != 1 || svc.removedCalls[0] != (removeCall{id: "d2", deleteFiles: false}) {
		t.Fatalf("expected remove d2 deleteFiles=false, got %v", svc.removedCalls)
	}

	m, _ = sendKey(m, "/")
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "2")
	m, cmd = sendKey(m, "p")
	m, _ = runCmd(t, m, cmd)
	if len(svc.pausedIDs) != 1 || svc.pausedIDs[0] != "d1" {
		t.Fatalf("expected pause d1, got %v", svc.pausedIDs)
	}
	m, cmd = sendKey(m, "c")
	m, _ = runCmd(t, m, cmd)
	if len(svc.canceledIDs) != 1 || svc.canceledIDs[0] != "d1" {
		t.Fatalf("expected cancel d1, got %v", svc.canceledIDs)
	}
	m, cmd = sendKey(m, "K")
	m, _ = runCmd(t, m, cmd)
	m, cmd = sendKey(m, "J")
	m, _ = runCmd(t, m, cmd)
	if len(svc.priorityOps) != 2 || svc.priorityOps[0] != (priorityCall{id: "d1", delta: -1}) || svc.priorityOps[1] != (priorityCall{id: "d1", delta: 1}) {
		t.Fatalf("expected priority ops -1/+1 on d1, got %v", svc.priorityOps)
	}
	m, _ = sendKey(m, "d")
	m, cmd = sendKey(m, "D")
	m, _ = runCmd(t, m, cmd)
	if len(svc.removedCalls) != 2 || svc.removedCalls[1] != (removeCall{id: "d1", deleteFiles: true}) {
		t.Fatalf("expected remove d1 deleteFiles=true, got %v", svc.removedCalls)
	}

	m, _ = sendKey(m, "enter")
	if !m.inspectorOpen {
		t.Fatal("expected enter to open inspector")
	}
	m, _ = sendKey(m, "i")
	if m.inspectorOpen {
		t.Fatal("expected i to close inspector")
	}

	svc.hasActive = false
	_, cmd = sendKey(m, "q")
	if cmd == nil {
		t.Fatal("expected tea.Quit cmd when idle")
	}
	if _, isQuit := cmd().(tea.QuitMsg); !isQuit {
		t.Fatalf("expected tea.QuitMsg when idle, got %T", cmd())
	}

	svc.hasActive = true
	m, cmd = sendKey(m, "q")
	if cmd != nil {
		if _, isQuit := cmd().(tea.QuitMsg); isQuit {
			t.Fatal("expected Quit confirm modal instead of immediate quit when active")
		}
	}
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "Active downloads are running") {
		t.Fatalf("expected quit confirm modal text:\n%s", view)
	}
	m, cmd = sendKey(m, "n")
	if cmd != nil || m.modal != modalNone {
		t.Fatal("expected n to cancel quit modal")
	}
	m, _ = sendKey(m, "q")
	_, cmd = sendKey(m, "y")
	if cmd == nil {
		t.Fatal("expected tea.Quit cmd after confirming y")
	}
	if _, isQuit := cmd().(tea.QuitMsg); !isQuit {
		t.Fatalf("expected tea.QuitMsg after y, got %T", cmd())
	}
}

func TestModelNarrowViewportAndDegradedMode(t *testing.T) {
	snap := app.Snapshot{
		Downloads: []core.Download{
			{
				ID:            "long-1",
				Title:         "A very long download filename that exceeds eighty columns easily when combined with status and speed",
				Source:        "https://example.com/very/long/path/to/archive.tar.gz",
				Engine:        core.EngineAria2,
				Status:        core.StatusActive,
				Progress:      42.5,
				DownloadSpeed: 1023 * 1024,
				ETA:           95 * time.Second,
				LogTail:       []string{"line-1", "line-2"},
			},
		},
		Health: core.EngineHealth{
			Aria2Available:  false,
			Aria2Message:    "aria2c not found",
			YtDlpAvailable:  false,
			YtDlpMessage:    "yt-dlp not found",
			FFmpegAvailable: false,
			FFmpegMessage:   "ffmpeg not found",
		},
		Config: core.DefaultConfig("/tmp/dl"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	view := m.View()
	assertStrictASCII(t, "80x24 degraded dashboard", view)
	plain := sgrEscapeRe.ReplaceAllString(view, "")
	for _, badge := range []string{"\u25cb aria2", "\u25cb yt-dlp", "\u25cb ffmpeg"} {
		if strings.Contains(plain, badge) {
			t.Fatalf("expected badge %s to stay out of header bar in degraded view:\n%s", badge, plain)
		}
	}
	if !strings.Contains(plain, " 1m35s ") {
		t.Fatalf("expected intact 1m35s ETA value at 80x24:\n%s", plain)
	}
	if !strings.Contains(plain, "1023.0 KiB/s") {
		t.Fatalf("expected intact 1023.0 KiB/s speed at 80x24:\n%s", plain)
	}
	if !strings.Contains(plain, "? help") || !strings.Contains(plain, "Ctrl+K cmds") {
		t.Fatalf("expected ? help and Ctrl+K cmds visible in 80x24 footer:\n%s", plain)
	}
	lines := strings.Split(plain, "\n")
	if len(lines) > 24 {
		t.Fatalf("expected at most 24 lines at 80x24, got %d:\n%s", len(lines), plain)
	}
	for idx, line := range lines {
		if w := lipgloss.Width(line); w > 80 {
			t.Fatalf("line %d exceeds width 80 (width=%d): %q", idx+1, w, line)
		}
	}

	m, _ = sendKey(m, "i")
	assertStrictASCII(t, "80x24 inspector", m.View())
	for k := 0; k < 5; k++ {
		m, _ = sendKey(m, "[")
	}
	if m.logScroll != 0 {
		t.Fatalf("expected logScroll to stay 0 when logs moved to settings, got %d", m.logScroll)
	}
	m, _ = sendKey(m, "i")

	m, _ = sendKey(m, "n")
	assertStrictASCII(t, "80x24 add modal", m.View())
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, ",")
	assertStrictASCII(t, "80x24 settings modal", m.View())
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "?")
	assertStrictASCII(t, "80x24 help modal", m.View())
}

func TestModelStartupWarningsAndInitialToastCombine(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{
			HistoryWarning:  "history load failed: bad json \u2014 \x1b[31mcorrupt\x1b[0m",
			Aria2Available:  false,
			Aria2Message:    "aria2c missing",
			YtDlpAvailable:  false,
			YtDlpMessage:    "yt-dlp missing",
			FFmpegAvailable: false,
			FFmpegMessage:   "ffmpeg missing",
		},
		Config: core.DefaultConfig("/tmp/dl"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 30})
	m = next.(Model)

	if m.toast.kind != toastError {
		t.Fatalf("expected toastError for startup warnings, got %v", m.toast.kind)
	}
	view := m.View()
	assertStrictASCII(t, "startup warning view", view)
	plain := sgrEscapeRe.ReplaceAllString(view, "")
	for _, want := range []string{
		"\u2717 ",
		"history load failed: bad json",
		"aria2: aria2c missing",
		"yt-dlp: yt-dlp missing",
		"ffmpeg: ffmpeg missing",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("expected startup warning %q in view:\n%s", want, plain)
		}
	}

	expectedPrefix := m.toast.text
	m = m.WithInitialToast("config warning \u2014 fallback")
	if m.toast.kind != toastError {
		t.Fatalf("expected toastError after WithInitialToast, got %v", m.toast.kind)
	}
	if m.toast.text != expectedPrefix+" | config warning - fallback" {
		t.Fatalf("unexpected combined toast text: %q (prefix=%q)", m.toast.text, expectedPrefix)
	}

	combinedView := m.View()
	assertStrictASCII(t, "combined startup toast view", combinedView)
	combinedPlain := sgrEscapeRe.ReplaceAllString(combinedView, "")
	for _, want := range []string{
		"history load failed: bad json",
		"aria2: aria2c missing",
		"yt-dlp: yt-dlp missing",
		"ffmpeg: ffmpeg missing",
		" | config warning - fallback",
	} {
		if !strings.Contains(combinedPlain, want) {
			t.Fatalf("expected combined warning %q in view:\n%s", want, combinedPlain)
		}
	}
}

func TestSplitInspectorLayout(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "job-1", Title: "Alpha", Status: core.StatusActive, Engine: core.EngineAria2, LogTail: []string{"started", "downloading"}},
		},
	})
	m := NewModel(svc)
	m.inspectorOpen = true

	m.width = 130
	m.height = 30
	wideView := m.View()
	assertStrictASCII(t, "split inspector wide view", wideView)
	widePlain := sgrEscapeRe.ReplaceAllString(wideView, "")
	if !strings.Contains(widePlain, "Details") {
		t.Fatalf("expected Details sidebar header on wide terminal:\n%s", widePlain)
	}
	lines := strings.Split(widePlain, "\n")
	if len(lines) > 30 {
		t.Fatalf("expected wide view <= 30 lines, got %d", len(lines))
	}

	m.width = 90
	m.height = 30
	narrowView := m.View()
	assertStrictASCII(t, "stacked inspector narrow view", narrowView)
	narrowPlain := sgrEscapeRe.ReplaceAllString(narrowView, "")
	if !strings.Contains(narrowPlain, "Details") {
		t.Fatalf("expected Details header in stacked inspector on narrow terminal:\n%s", narrowPlain)
	}
	if m.dashboardLayout().split {
		t.Fatalf("expected stacked (non-split) inspector on narrow terminal")
	}
	if m.dashboardLayout().actionBar {
		t.Fatalf("expected duplicate standalone action bar suppressed when stacked inspector is open")
	}
	if !strings.Contains(narrowPlain, "Speed") || strings.Contains(narrowPlain, "Size      --") {
		t.Fatalf("expected Speed row and hidden empty Size row in stacked inspector:\n%s", narrowPlain)
	}
}

func TestQuickURLBarKeyboardAndSubmit(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	if !m.urlActive || !m.quickURLInput.Focused() {
		t.Fatalf("expected NewModel to focus URL prompt by default")
	}

	view := m.View()
	assertStrictASCII(t, "quick url bar view", view)
	plain := sgrEscapeRe.ReplaceAllString(view, "")
	lines := strings.Split(plain, "\n")
	promptInputRow := m.dashboardLayout().promptInputRow
	if len(lines) <= promptInputRow {
		t.Fatalf("expected at least %d lines in dashboard view, got %d", promptInputRow+1, len(lines))
	}
	urlLine := lines[promptInputRow]
	if !strings.Contains(urlLine, "\u276f ") || !strings.Contains(urlLine, "+ Add") || strings.Contains(urlLine, "  Paste  ") || strings.Contains(urlLine, "Paste  + Add") {
		t.Fatalf("expected bottom prompt box with \u276f and + Add (without Paste button) on row %d, got %q", promptInputRow, urlLine)
	}

	m, _ = sendKey(m, "esc")
	if m.urlActive {
		t.Fatalf("expected Esc to unfocus Quick URL bar")
	}
	m, _ = sendKey(m, "ctrl+l")
	if !m.urlActive {
		t.Fatalf("expected 'u' to focus Quick URL bar")
	}
	for _, r := range "https://example.com/file.zip" {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected add modal for single URL, got %v", m.modal)
	}
	_ = cmd
	if m.add.urlInput.Value() != "https://example.com/file.zip" {
		t.Fatalf("expected prefilled add modal URL, got %q", m.add.urlInput.Value())
	}
	if m.add.focus != addFieldDir {
		t.Fatalf("expected aria2 quick add to focus save dir, got %d", m.add.focus)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected Enter in add popup to emit add command")
	}
	msg := cmd()
	next, _ = m.Update(msg)
	m = next.(Model)

	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.addedReqs) != 1 {
		t.Fatalf("expected 1 add request, got %d", len(svc.addedReqs))
	}
	req := svc.addedReqs[0]
	if req.Input != "https://example.com/file.zip" || req.Dir != "/dl" || req.Engine != core.EngineAuto {
		t.Fatalf("unexpected add request: %+v", req)
	}
}

func TestResponsiveScreenSizes(t *testing.T) {
	sizes := []struct {
		w int
		h int
	}{
		{36, 12},
		{60, 18},
		{80, 24},
		{100, 30},
		{140, 40},
		{200, 50},
	}
	snap := app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{
				ID:             "dl-1",
				Title:          "\u65e5\u672c\u8a9e\u306e\u3068\u3066\u3082\u9577\u3044\u30d5\u30a1\u30a4\u30eb\u540d\u3068\u8aac\u660e_Ubuntu_24.04.2_LTS.iso",
				Source:         "https://example.com/file.iso",
				Engine:         core.EngineAria2,
				Status:         core.StatusActive,
				Progress:       64.0,
				CompletedBytes: 640 * 1024 * 1024,
				TotalBytes:     1024 * 1024 * 1024,
				DownloadSpeed:  12 * 1024 * 1024,
				ETA:            30 * time.Second,
				LogTail:        []string{"connecting", "downloading"},
			},
		},
		Stats: core.GlobalStats{DownloadSpeed: 12 * 1024 * 1024, ActiveCount: 1},
	}
	svc := newFakeService(snap)

	for _, sz := range sizes {
		m := NewModel(svc)
		next, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = next.(Model)

		for _, openInsp := range []bool{false, true} {
			m.inspectorOpen = openInsp
			view := m.View()
			assertStrictASCII(t, "responsive", view)
			plain := sgrEscapeRe.ReplaceAllString(view, "")
			lines := strings.Split(plain, "\n")
			if len(lines) > sz.h {
				t.Fatalf("%dx%d (inspector=%v): got %d lines > height %d:\n%s", sz.w, sz.h, openInsp, len(lines), sz.h, plain)
			}
			for i, line := range lines {
				if lw := lipgloss.Width(line); lw > sz.w {
					t.Fatalf("%dx%d (inspector=%v): line %d width %d > %d: %q", sz.w, sz.h, openInsp, i+1, lw, sz.w, line)
				}
			}
		}
	}
}

func TestSparklineMultiSelectInspectorTabsAndOverlay(t *testing.T) {
	if got := renderSparkline([]int64{0, 50, 100}, 6); lipgloss.Width(got) != 6 {
		t.Fatalf("expected sparkline width 6, got %d (%q)", lipgloss.Width(got), got)
	}
	if got := renderSparkline(nil, 6); got != "" {
		t.Fatalf("expected empty sparkline for nil input, got %q", got)
	}

	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "job-1", Title: "Alpha", Status: core.StatusActive, Engine: core.EngineAria2, Files: []string{"/dl/alpha.bin"}, LogTail: []string{"line1", "line2"}},
			{ID: "job-2", Title: "Beta", Status: core.StatusPaused, Engine: core.EngineYtDlp},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	m, _ = sendKey(m, " ")
	if !m.multiSelected["job-1"] {
		t.Fatalf("expected space to toggle selection on job-1")
	}
	if view := sgrEscapeRe.ReplaceAllString(m.View(), ""); !strings.Contains(view, "1 selected") {
		t.Fatalf("expected batch action bar showing 1 selected:\n%s", view)
	}
	m, _ = sendKey(m, keyCtrlA)
	if len(m.multiSelected) != 2 {
		t.Fatalf("expected ctrl+a to select 2 items, got %d", len(m.multiSelected))
	}
	m, cmd := sendKey(m, "p")
	m, _ = runCmd(t, m, cmd)
	if len(m.multiSelected) != 0 {
		t.Fatalf("expected batch pause to clear selection")
	}
	m, _ = sendKey(m, keyCtrlA)
	m, _ = sendKey(m, keyEsc)
	if len(m.multiSelected) != 0 {
		t.Fatalf("expected esc to clear multi-selection")
	}

	m.inspectorOpen = true
	m, _ = sendKey(m, keyTab)
	if m.inspectorTab != inspectorTabFiles {
		t.Fatalf("expected tab to switch to Files (%d), got %d", inspectorTabFiles, m.inspectorTab)
	}
	if view := sgrEscapeRe.ReplaceAllString(m.View(), ""); !strings.Contains(view, "alpha.bin") {
		t.Fatalf("expected Files tab to show alpha.bin:\n%s", view)
	}
	m, _ = sendKey(m, keyTab)
	if m.inspectorTab != inspectorTabActivity {
		t.Fatalf("expected tab to switch to Activity (%d), got %d", inspectorTabActivity, m.inspectorTab)
	}
	m, _ = sendKey(m, keyTab)
	if m.inspectorTab != inspectorTabOverview {
		t.Fatalf("expected tab to wrap back to Overview (%d), got %d", inspectorTabOverview, m.inspectorTab)
	}
	m, _ = sendKey(m, keyShiftTab)
	if m.inspectorTab != inspectorTabActivity {
		t.Fatalf("expected shift+tab to go back to Activity (%d), got %d", inspectorTabActivity, m.inspectorTab)
	}

	m.modal = modalHelp
	overlay := m.View()
	lines := strings.Split(overlay, "\n")
	if len(lines) != m.height {
		t.Fatalf("expected overlay height %d, got %d", m.height, len(lines))
	}
}

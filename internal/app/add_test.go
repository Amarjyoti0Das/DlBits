package app_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestManagerAddSingleAndBatchFile(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
			Aria2Message:   "managed 1.37.0",
		},
	}).start(t)
	tmpDir := f.dir
	mgr := f.mgr
	cfg := f.cfg

	torrentPath := filepath.Join(tmpDir, "linux.torrent")
	if err := os.WriteFile(torrentPath, []byte("d4:infod6:lengthi1024e4:name9:linux.isoee"), 0o600); err != nil {
		t.Fatalf("write torrent file: %v", err)
	}
	metalinkPath := filepath.Join(tmpDir, "archive.meta4")
	batchPath := filepath.Join(tmpDir, "batch.txt")
	batchContent := "# mixed downloads\nhttps://example.com/file.zip\nhttps://www.youtube.com/watch?v=abc123\n"
	if err := os.WriteFile(batchPath, []byte(batchContent), 0o600); err != nil {
		t.Fatalf("write batch file: %v", err)
	}

	httpAdded, err := mgr.Add(core.AddRequest{Input: "https://example.com/direct.iso"})
	if err != nil {
		t.Fatalf("Add HTTP failed: %v", err)
	}
	if len(httpAdded) != 1 || httpAdded[0].Engine != core.EngineAria2 || httpAdded[0].ExternalOnly {
		t.Fatalf("unexpected HTTP add result: %+v", httpAdded)
	}

	ytAdded, err := mgr.Add(core.AddRequest{Input: "https://youtu.be/xyz789"})
	if err != nil {
		t.Fatalf("Add YouTube failed: %v", err)
	}
	if len(ytAdded) != 1 || ytAdded[0].Engine != core.EngineYtDlp {
		t.Fatalf("unexpected yt-dlp add result: %+v", ytAdded)
	}
	if ytAdded[0].Media.AudioFormat != cfg.YtDlpAudioFormat {
		t.Fatalf("expected default audio format %q, got %q", cfg.YtDlpAudioFormat, ytAdded[0].Media.AudioFormat)
	}

	torAdded, err := mgr.Add(core.AddRequest{Input: torrentPath})
	if err != nil {
		t.Fatalf("Add torrent failed: %v", err)
	}
	if len(torAdded) != 1 || torAdded[0].SourceKind != core.SourceTorrentFile || torAdded[0].Engine != core.EngineAria2 {
		t.Fatalf("unexpected torrent add result: %+v", torAdded)
	}

	metaAdded, err := mgr.Add(core.AddRequest{Input: metalinkPath})
	if err != nil {
		t.Fatalf("Add metalink failed: %v", err)
	}
	if len(metaAdded) != 1 || metaAdded[0].SourceKind != core.SourceMetalinkFile || metaAdded[0].Engine != core.EngineAria2 {
		t.Fatalf("unexpected metalink add result: %+v", metaAdded)
	}

	batchAdded, err := mgr.Add(core.AddRequest{Input: batchPath})
	if err != nil {
		t.Fatalf("Add batch file failed: %v", err)
	}
	if len(batchAdded) != 2 {
		t.Fatalf("expected 2 batch items, got %d: %+v", len(batchAdded), batchAdded)
	}
	if batchAdded[0].Engine != core.EngineAria2 || batchAdded[1].Engine != core.EngineYtDlp {
		t.Fatalf("unexpected batch engines: %+v", batchAdded)
	}

	a2Client.mu.Lock()
	if len(a2Client.addedURIs) != 2 || len(a2Client.addedTorrents) != 1 || len(a2Client.addedMetalinks) != 1 {
		a2Client.mu.Unlock()
		t.Fatalf("unexpected aria2 calls: uris=%v torrents=%v metalinks=%v", a2Client.addedURIs, a2Client.addedTorrents, a2Client.addedMetalinks)
	}
	a2Client.mu.Unlock()

	snap := mgr.Snapshot()
	if len(snap.Downloads) != 6 {
		t.Fatalf("expected 6 downloads in snapshot, got %d", len(snap.Downloads))
	}
}

func TestManagerYtDlpFileUpdatesCombinedSize(t *testing.T) {
	dir := t.TempDir()
	mergedPath := filepath.Join(dir, "merged.webm")
	if err := os.WriteFile(mergedPath, make([]byte, 4096), 0o600); err != nil {
		t.Fatalf("write merged file: %v", err)
	}

	f := newTestManager(t, testManagerConfig{}).start(t)
	mgr := f.mgr
	ytBackend := f.ytBackend

	added, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=merged1"})
	if err != nil {
		t.Fatalf("add yt: %v", err)
	}
	ytID := added[0].ID

	waitForCondition(t, 2*time.Second, func() bool {
		_, ok := ytBackend.handleFor(ytID)
		return ok
	}, "yt job started")

	h, _ := ytBackend.handleFor(ytID)
	h.cb.OnProgress(core.YtDlpProgress{
		Status:          "finished",
		DownloadedBytes: 1024,
		TotalBytes:      1024,
		Progress:        100,
	})
	h.cb.OnFile(mergedPath)
	h.finish(nil, false, false)

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), ytID)
		return ok && d.Status == core.StatusCompleted
	}, "yt job completed")

	got, ok := findDownload(mgr.Snapshot(), ytID)
	if !ok {
		t.Fatalf("expected yt job in snapshot")
	}
	if got.TotalBytes != 4096 || got.CompletedBytes != 4096 {
		t.Fatalf("expected combined size 4096/4096, got %d/%d", got.CompletedBytes, got.TotalBytes)
	}
}

func TestManagerAddOutputName(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{a2Client: a2Client}).start(t)
	tmpDir := f.dir
	mgr := f.mgr

	ariaAdded, err := mgr.Add(core.AddRequest{
		Input: "https://example.com/flower.mp4",
		Media: core.MediaOptions{OutputName: "My Flower.mp4"},
	})
	if err != nil || len(ariaAdded) != 1 {
		t.Fatalf("Add aria2 failed: %v, %+v", err, ariaAdded)
	}
	a2Client.mu.Lock()
	outs := append([]string(nil), a2Client.addedOuts...)
	a2Client.mu.Unlock()
	if len(outs) != 1 || outs[0] != "My Flower.mp4" {
		t.Fatalf("expected aria2 out option My Flower.mp4, got %v", outs)
	}

	ytAdded, err := mgr.Add(core.AddRequest{
		Input: "https://youtube.com/watch?v=abc",
		Media: core.MediaOptions{OutputName: "../evil%(title)s.mp4"},
	})
	if err != nil || len(ytAdded) != 1 {
		t.Fatalf("Add yt-dlp failed: %v, %+v", err, ytAdded)
	}
	if got := ytAdded[0].Media.OutputName; got != "evil_(title)s.mp4" {
		t.Fatalf("expected sanitized output name, got %q", got)
	}

	batchPath := filepath.Join(tmpDir, "batch.txt")
	if err := os.WriteFile(batchPath, []byte("https://example.com/a.bin\nhttps://example.com/b.bin\n"), 0o600); err != nil {
		t.Fatalf("write batch: %v", err)
	}
	batchAdded, err := mgr.Add(core.AddRequest{
		Input: batchPath,
		Media: core.MediaOptions{OutputName: "ignored.bin"},
	})
	if err != nil || len(batchAdded) != 2 {
		t.Fatalf("Add batch failed: %v, %+v", err, batchAdded)
	}
	a2Client.mu.Lock()
	outs = append([]string(nil), a2Client.addedOuts...)
	a2Client.mu.Unlock()
	if len(outs) != 3 || outs[1] != "" || outs[2] != "" {
		t.Fatalf("expected no out option for batch entries, got %v", outs)
	}
}

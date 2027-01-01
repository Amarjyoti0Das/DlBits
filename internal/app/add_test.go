package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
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
	if len(httpAdded[0].LogTail) != 1 || httpAdded[0].LogTail[0] != "Download added" {
		t.Fatalf("expected initial download log entry, got %v", httpAdded[0].LogTail)
	}

	ytAdded, err := mgr.Add(core.AddRequest{Input: "https://youtu.be/xyz789"})
	if err != nil {
		t.Fatalf("Add YouTube failed: %v", err)
	}
	if len(ytAdded) != 1 || ytAdded[0].Engine != core.EngineAria2 {
		t.Fatalf("unexpected resolved media add result: %+v", ytAdded)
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
	if batchAdded[0].Engine != core.EngineAria2 || batchAdded[1].Engine != core.EngineAria2 {
		t.Fatalf("unexpected batch engines: %+v", batchAdded)
	}

	a2Client.mu.Lock()
	if len(a2Client.addedURIs) != 4 || len(a2Client.addedTorrents) != 1 || len(a2Client.addedMetalinks) != 1 {
		a2Client.mu.Unlock()
		t.Fatalf("unexpected aria2 calls: uris=%v torrents=%v metalinks=%v", a2Client.addedURIs, a2Client.addedTorrents, a2Client.addedMetalinks)
	}
	a2Client.mu.Unlock()

	snap := mgr.Snapshot()
	if len(snap.Downloads) != 6 {
		t.Fatalf("expected 6 downloads in snapshot, got %d", len(snap.Downloads))
	}
	for _, download := range snap.Downloads {
		if len(download.LogTail) == 0 {
			t.Fatalf("expected an initial log entry for %q", download.ID)
		}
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
	if len(outs) != 4 || outs[2] != "" || outs[3] != "" {
		t.Fatalf("expected no out option for batch entries, got %v", outs)
	}
}

func TestManagerAddPreProbedMetadata(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{a2Client: a2Client}).start(t)
	mgr := f.mgr

	ytAdded, err := mgr.Add(core.AddRequest{
		Input:      "https://youtube.com/watch?v=preprobed1",
		Title:      "My Preprobed Video",
		TotalBytes: 42_000_000,
		Format:     "1080p \u00b7 MP4",
	})
	if err != nil || len(ytAdded) != 1 {
		t.Fatalf("Add yt-dlp failed: %v, %+v", err, ytAdded)
	}

	if ytAdded[0].Title != "My Preprobed Video" || ytAdded[0].TotalBytes != 42_000_000 || ytAdded[0].Format != "1080p \u00b7 MP4" {
		t.Fatalf("expected pre-probed yt-dlp metadata, got title=%q total=%d format=%q", ytAdded[0].Title, ytAdded[0].TotalBytes, ytAdded[0].Format)
	}

	ariaAdded, err := mgr.Add(core.AddRequest{
		Input:      "https://example.com/archive.iso",
		Title:      "ubuntu.iso",
		TotalBytes: 1_500_000_000,
		Format:     "ISO",
	})
	if err != nil || len(ariaAdded) != 1 {
		t.Fatalf("Add aria2 failed: %v, %+v", err, ariaAdded)
	}
	if ariaAdded[0].Title != "ubuntu.iso" || ariaAdded[0].TotalBytes != 1_500_000_000 || ariaAdded[0].Format != "ISO" {
		t.Fatalf("expected pre-probed aria2 metadata, got title=%q total=%d format=%q", ariaAdded[0].Title, ariaAdded[0].TotalBytes, ariaAdded[0].Format)
	}

	batchPath := filepath.Join(f.dir, "preprobe_batch.txt")
	if err := os.WriteFile(batchPath, []byte("https://example.com/1.bin\nhttps://example.com/2.bin\n"), 0o600); err != nil {
		t.Fatalf("write batch: %v", err)
	}
	batchAdded, err := mgr.Add(core.AddRequest{
		Input:      batchPath,
		Title:      "Ignored",
		TotalBytes: 999,
		Format:     "BIN",
	})
	if err != nil || len(batchAdded) != 2 {
		t.Fatalf("Add batch failed: %v, %+v", err, batchAdded)
	}
	for _, dl := range batchAdded {
		if dl.TotalBytes != 0 || dl.Format != "" || dl.Title == "Ignored" {
			t.Fatalf("expected pre-probed fields to be ignored for batch add, got %+v", dl)
		}
	}
}

func TestManagerAddPlaylistCreatesParentWithSubtasks(t *testing.T) {
	a2Client := &fakeAria2Client{}
	ytBackend := newFakeYtBackend()
	ytBackend.playlistRes = core.PlaylistProbeResult{
		Title: "Collection",
		Entries: []core.PlaylistEntry{
			{Index: 1, ID: "first", Title: "First", URL: "first", ExtractorKey: "Youtube"},
			{Index: 2, ID: "second", Title: "Second", URL: "https://video.example/watch/second"},
			{Index: 3, ID: "bad", Title: "Bad entry", URL: "bad"},
		},
	}
	f := newTestManager(t, testManagerConfig{
		a2Client:  a2Client,
		ytBackend: ytBackend,
	}).start(t)

	added, err := f.mgr.Add(core.AddRequest{
		Input:  "https://video.example/playlist/collection",
		Engine: core.EngineYtDlp,
	})
	if err == nil {
		t.Fatal("expected invalid playlist entry to return a partial-add error")
	}
	if len(added) != 1 || len(added[0].Subfiles) != 3 || added[0].Title != "Collection" {
		t.Fatalf("expected one playlist parent with three subtasks, got %+v", added)
	}
	if len(f.mgr.Snapshot().Downloads) != 1 {
		t.Fatalf("expected only the parent task in the snapshot, got %+v", f.mgr.Snapshot().Downloads)
	}
	a2Client.mu.Lock()
	addedURIs := append([]string(nil), a2Client.addedURIs...)
	a2Client.mu.Unlock()
	if len(addedURIs) != 2 || addedURIs[0] != "https://www.youtube.com/watch?v=first" {
		t.Fatalf("expected flat YouTube entry IDs to resolve to webpage URLs, got %v", addedURIs)
	}
	failedSubtasks := 0
	for _, sub := range added[0].Subfiles {
		child, ok := f.mgr.GetDownload(sub.ID)
		if !ok || child.ParentID != added[0].ID {
			t.Fatalf("expected subtask %q to belong to parent %q, got %+v", sub.ID, added[0].ID, child)
		}
		if sub.Status == core.StatusFailed {
			failedSubtasks++
		}
	}
	if failedSubtasks != 1 {
		t.Fatalf("expected invalid playlist entry as a failed subtask, got %+v", added[0].Subfiles)
	}
	if err := f.mgr.Pause(added[0].ID); err != nil {
		t.Fatalf("pause playlist parent: %v", err)
	}
	a2Client.mu.Lock()
	paused := append([]string(nil), a2Client.pausedGIDs...)
	a2Client.mu.Unlock()
	if len(paused) != 2 {
		t.Fatalf("expected parent pause to pause both subtasks, got %v", paused)
	}
}

func TestManagerAddYtDlpMergeCreatesOneTaskWithStreamSubtasks(t *testing.T) {
	a2Client := &fakeAria2Client{}
	ytBackend := newFakeYtBackend()
	ytBackend.resolveRes = ytdlp.ResolvedMedia{
		Title:      "Merged video",
		NeedsMerge: true,
		Video: &ytdlp.ResolvedStream{
			URL: "https://video.example/video", Filename: "video.fvideo.mp4", Filesize: 80, FormatID: "video", Protocol: "https",
		},
		Audio: &ytdlp.ResolvedStream{
			URL: "https://video.example/audio", Filename: "video.faudio.m4a", Filesize: 20, FormatID: "audio", Protocol: "https",
		},
	}
	f := newTestManager(t, testManagerConfig{a2Client: a2Client, ytBackend: ytBackend}).start(t)

	added, err := f.mgr.Add(core.AddRequest{
		Input:  "https://youtube.com/watch?v=merged",
		Engine: core.EngineYtDlp,
	})
	if err != nil {
		t.Fatalf("add merged media: %v", err)
	}
	if len(added) != 1 || len(added[0].Subfiles) != 2 || added[0].TotalBytes != 100 {
		t.Fatalf("expected one merged task with two stream subtasks, got %+v", added)
	}
	if len(f.mgr.Snapshot().Downloads) != 1 {
		t.Fatalf("expected one top-level merged task, got %+v", f.mgr.Snapshot().Downloads)
	}
}

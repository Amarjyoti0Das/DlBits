package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestManagerAddRemoteAndLocalTorrent(t *testing.T) {
	singleTorrent := []byte("d4:infod6:lengthi2048e4:name10:distro.isoee")
	multiTorrent := []byte("d4:infod5:filesld6:lengthi100e4:pathl5:a.txteed6:lengthi200e4:pathl5:b.txteee4:name6:Bundleee")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/single.torrent":
			_, _ = w.Write(singleTorrent)
		case "/multi.torrent":
			_, _ = w.Write(multiTorrent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
			Aria2Message:   "managed 1.37.0",
		},
	}).start(t)

	singleAdded, err := f.mgr.Add(core.AddRequest{Input: srv.URL + "/single.torrent"})
	if err != nil {
		t.Fatalf("Add remote single torrent: %v", err)
	}
	if len(singleAdded) != 1 {
		t.Fatalf("expected 1 added download, got %d", len(singleAdded))
	}
	wantSingleDir := filepath.Join(f.cfg.DownloadDir, "distro")
	if singleAdded[0].Dir != wantSingleDir {
		t.Fatalf("expected single torrent dir %q, got %q", wantSingleDir, singleAdded[0].Dir)
	}
	if singleAdded[0].Title != "distro.iso" || singleAdded[0].TotalBytes != 2048 {
		t.Fatalf("unexpected single torrent metadata: %+v", singleAdded[0])
	}
	if singleAdded[0].SourceKind != core.SourceTorrentFile {
		t.Fatalf("expected source kind torrent, got %q", singleAdded[0].SourceKind)
	}

	multiAdded, err := f.mgr.Add(core.AddRequest{Input: srv.URL + "/multi.torrent"})
	if err != nil {
		t.Fatalf("Add remote multi torrent: %v", err)
	}
	wantMultiDir := filepath.Join(f.cfg.DownloadDir, "Bundle")
	if multiAdded[0].Dir != wantMultiDir {
		t.Fatalf("expected multi torrent dir %q, got %q", wantMultiDir, multiAdded[0].Dir)
	}
	if multiAdded[0].Title != "Bundle" || len(multiAdded[0].Subfiles) != 2 || multiAdded[0].TotalBytes != 300 {
		t.Fatalf("unexpected multi torrent metadata: %+v", multiAdded[0])
	}
	a2Client.mu.Lock()
	multiOpts := a2Client.addedTorrentOpts[1]
	a2Client.mu.Unlock()
	if multiOpts["dir"] != wantMultiDir {
		t.Fatalf("expected multi torrent opt dir %q, got %q", wantMultiDir, multiOpts["dir"])
	}
	if multiOpts["index-out"] != "1=a.txt\n2=b.txt" {
		t.Fatalf("expected multi torrent index-out %q, got %q", "1=a.txt\n2=b.txt", multiOpts["index-out"])
	}

	localPath := filepath.Join(f.dir, "local.torrent")
	if err := os.WriteFile(localPath, singleTorrent, 0o600); err != nil {
		t.Fatalf("write local torrent: %v", err)
	}
	localAdded, err := f.mgr.Add(core.AddRequest{Input: localPath})
	if err != nil {
		t.Fatalf("Add local torrent: %v", err)
	}
	if localAdded[0].Dir != wantSingleDir || localAdded[0].Title != "distro.iso" {
		t.Fatalf("unexpected local torrent result: %+v", localAdded[0])
	}

	a2Client.mu.Lock()
	uriCount := len(a2Client.addedURIs)
	torCount := len(a2Client.addedTorrents)
	a2Client.mu.Unlock()
	if uriCount != 0 {
		t.Fatalf("expected remote .torrent URLs not to be passed to AddURI, got %d URIs", uriCount)
	}
	if torCount != 3 {
		t.Fatalf("expected 3 AddTorrentData calls, got %d", torCount)
	}
}

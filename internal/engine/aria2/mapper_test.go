package aria2

import (
	"math"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestMapAria2MultiFileSubfiles(t *testing.T) {
	item := aria2Status{
		GID:             "gid-multi",
		Status:          "active",
		Dir:             "/downloads",
		TotalLength:     "3000",
		CompletedLength: "1500",
		InfoHash:        "deadbeef",
		Files: []aria2File{
			{Path: "/downloads/pack/video.mp4", Length: "2000", CompletedLength: "500", Selected: "true"},
			{Path: "/downloads/pack/audio.opus", Length: "1000", CompletedLength: "1000", Selected: "true"},
			{Path: "/downloads/pack/skip.txt", Length: "500", CompletedLength: "0", Selected: "false"},
			{Path: "/downloads/..hidden.bin", Length: "100", CompletedLength: "50", Selected: "true"},
		},
	}
	dl := mapAria2Download(item)
	if len(dl.Subfiles) != 3 {
		t.Fatalf("expected 3 selected subfiles, got %d: %+v", len(dl.Subfiles), dl.Subfiles)
	}
	if dl.Subfiles[0].Title != "pack/video.mp4" || dl.Subfiles[0].Status != core.StatusActive || dl.Subfiles[0].Progress != 25 {
		t.Fatalf("unexpected subfile[0]: %+v", dl.Subfiles[0])
	}
	if dl.Subfiles[1].Title != "pack/audio.opus" || dl.Subfiles[1].Status != core.StatusCompleted || dl.Subfiles[1].Progress != 100 {
		t.Fatalf("unexpected subfile[1]: %+v", dl.Subfiles[1])
	}
	if dl.Subfiles[2].Title != "..hidden.bin" {
		t.Fatalf("expected relative ..hidden.bin preserved, got %q", dl.Subfiles[2].Title)
	}
}

func TestCalcETAOverflowGuard(t *testing.T) {
	eta := calcETA(core.StatusActive, math.MaxInt64, 0, 1)
	if eta != time.Duration(math.MaxInt64) {
		t.Fatalf("expected MaxInt64 duration on overflow, got %v", eta)
	}
}

func TestMapAria2FollowedBy(t *testing.T) {
	dl := mapAria2Download(aria2Status{
		GID:        "gid-meta",
		Status:     "complete",
		FollowedBy: []string{"  gid-payload  ", "", "gid-extra"},
	})
	if len(dl.FollowedBy) != 2 || dl.FollowedBy[0] != "gid-payload" || dl.FollowedBy[1] != "gid-extra" {
		t.Fatalf("unexpected FollowedBy: %+v", dl.FollowedBy)
	}
}

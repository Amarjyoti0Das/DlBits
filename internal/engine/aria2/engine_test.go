package aria2

import (
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestBuildGlobalOptionsAndStatusMapping(t *testing.T) {
	cfg := core.DefaultConfig("/tmp/dl")
	cfg.Aria2.Split = 12
	cfg.Aria2.SeedTime = 0
	opts := BuildGlobalOptions(cfg)
	if opts["dir"] != "/tmp/dl" || opts["split"] != "12" || opts["seed-time"] != "0" {
		t.Fatalf("unexpected global options: %+v", opts)
	}
	if mapAria2Status("active") != core.StatusActive || mapAria2Status("waiting") != core.StatusQueued || mapAria2Status("complete") != core.StatusCompleted || mapAria2Status("removed") != core.StatusCanceled {
		t.Fatal("unexpected status mapping")
	}
}

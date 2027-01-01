package app

import (
	"context"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestAria2AdapterNilDaemon(t *testing.T) {
	adapter := &aria2Adapter{}
	client, health, err := adapter.Start(context.Background(), core.DefaultConfig(t.TempDir()), "")
	if err == nil {
		t.Fatalf("expected error when aria2 daemon is nil")
	}
	if client != nil || health.Aria2Available || health.Aria2External {
		t.Fatalf("unexpected result: client=%v health=%+v", client, health)
	}
	if adapter.Version() != "" {
		t.Fatalf("expected empty version when daemon is nil, got %q", adapter.Version())
	}
	if err := adapter.Shutdown(context.Background()); err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}
}

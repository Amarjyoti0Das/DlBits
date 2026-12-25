package app

import (
	"context"
	"testing"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/builtin"
)

func TestAria2AdapterFallbackToBuiltin(t *testing.T) {
	adapter := &aria2Adapter{}
	client, health, err := adapter.Start(context.Background(), core.DefaultConfig(t.TempDir()), "")
	if err != nil {
		t.Fatalf("expected nil error on builtin fallback, got %v", err)
	}
	if client == nil || !health.Aria2Available || health.Aria2External || health.Aria2Message != builtin.EngineMessage() {
		t.Fatalf("unexpected fallback result: client=%v health=%+v", client, health)
	}
	if adapter.Version() != "" {
		t.Fatalf("expected empty version when daemon is nil, got %q", adapter.Version())
	}
	if err := adapter.Shutdown(context.Background()); err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}
}

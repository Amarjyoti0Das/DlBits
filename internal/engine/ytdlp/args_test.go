package ytdlp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestDetectJSRuntimeEnvQjsBin(t *testing.T) {
	dir := t.TempDir()
	qjs := filepath.Join(dir, "qjs")
	if err := os.WriteFile(qjs, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write fake qjs: %v", err)
	}
	t.Setenv(core.EnvQjsBin, qjs)
	if got := detectJSRuntime(); got != "quickjs:"+qjs {
		t.Fatalf("got %q, want quickjs:%s", got, qjs)
	}
}

func TestYtDlpSupportsJSRuntimes(t *testing.T) {
	if ytDlpSupportsJSRuntimes("") {
		t.Fatalf("empty version must not enable --js-runtimes")
	}
	if ytDlpSupportsJSRuntimes("2025.10.22") {
		t.Fatalf("older version must not enable --js-runtimes")
	}
	if !ytDlpSupportsJSRuntimes("2025.11.12") {
		t.Fatalf("minimum version should enable --js-runtimes")
	}
	if !ytDlpSupportsJSRuntimes("2026.01.01") {
		t.Fatalf("newer version should enable --js-runtimes")
	}
}

func TestPresetFormatRules(t *testing.T) {
	rule, ok := presetFormatRuleFor(core.Preset1080p)
	if !ok || rule.video == "" || rule.audio == "" {
		t.Fatalf("expected 1080p rule, got %+v ok=%v", rule, ok)
	}
	if combined := combinedPresetFormat(rule); combined == "" {
		t.Fatalf("expected non-empty combined format")
	}
}

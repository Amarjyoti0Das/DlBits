package procutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLookPathFindsExecutableInGOPATHBin(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	tool := filepath.Join(binDir, "dlbits-test-tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write tool: %v", err)
	}
	t.Setenv("PATH", "")
	t.Setenv("GOPATH", tmp)

	got, err := LookPath("dlbits-test-tool")
	if err != nil {
		t.Fatalf("LookPath failed: %v", err)
	}
	if got != tool {
		t.Fatalf("LookPath = %q, want %q", got, tool)
	}
}

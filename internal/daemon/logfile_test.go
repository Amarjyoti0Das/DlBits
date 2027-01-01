package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotatingLogWriterAndReadTail(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "daemon.log")
	w, err := OpenRotatingLog(logPath, 64)
	if err != nil {
		t.Fatalf("open rotating log: %v", err)
	}
	defer func() { _ = w.Close() }()

	lines := []string{
		"line-0001-aaaaaaaaaaaaaaaaaaaaaa\n",
		"line-0002-bbbbbbbbbbbbbbbbbbbbbb\n",
		"line-0003-cccccccccccccccccccccc\n",
		"line-0004-dddddddddddddddddddddd\n",
	}
	for _, l := range lines {
		if _, err := w.Write([]byte(l)); err != nil {
			t.Fatalf("write log: %v", err)
		}
	}
	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("expected rotated backup file %s.1: %v", logPath, err)
	}
	tail, err := ReadLogTail(logPath, 2)
	if err != nil {
		t.Fatalf("read log tail: %v", err)
	}
	if len(tail) == 0 || !strings.Contains(tail[len(tail)-1], "line-0004") {
		t.Fatalf("expected latest line in tail, got %v", tail)
	}
}

func TestClientRefreshEndpointFromState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "daemon.json")
	if err := WriteState(statePath, State{
		URL:   "http://127.0.0.1:43210/api/v1",
		Token: "new-secret-token",
		PID:   os.Getpid(),
	}); err != nil {
		t.Fatalf("write state: %v", err)
	}
	client := NewClient("http://127.0.0.1:12345/api/v1", "old-token").WithStatePath(statePath)
	if !client.refreshEndpointFromState() {
		t.Fatal("expected refreshEndpointFromState to report update")
	}
	gotURL, gotToken := client.endpoint()
	if gotURL != "http://127.0.0.1:43210" || gotToken != "new-secret-token" {
		t.Fatalf("unexpected refreshed endpoint: url=%q token=%q", gotURL, gotToken)
	}
	if client.refreshEndpointFromState() {
		t.Fatal("expected second refresh with unchanged state to return false")
	}
}

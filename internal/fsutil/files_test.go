package fsutil

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsRegularFileAndSize(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sample.bin")
	payload := []byte("hello world")
	if err := os.WriteFile(filePath, payload, 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if !IsRegularFile(filePath) {
		t.Fatalf("expected regular file for %q", filePath)
	}
	if got := RegularFileSize(filePath); got != int64(len(payload)) {
		t.Fatalf("RegularFileSize = %d, want %d", got, len(payload))
	}

	if IsRegularFile(dir) {
		t.Fatalf("expected directory %q not to be regular file", dir)
	}
	if got := RegularFileSize(dir); got != 0 {
		t.Fatalf("RegularFileSize(dir) = %d, want 0", got)
	}

	if IsRegularFile("") || IsRegularFile(filepath.Join(dir, "missing")) {
		t.Fatal("expected false for empty or missing path")
	}
	if RegularFileSize("") != 0 || RegularFileSize(filepath.Join(dir, "missing")) != 0 {
		t.Fatal("expected 0 for empty or missing path")
	}
}

func TestReadBoundedReader(t *testing.T) {
	got, err := ReadBoundedReader(strings.NewReader("abcde"), 5, "payload")
	if err != nil {
		t.Fatalf("unexpected error at exact limit: %v", err)
	}
	if !bytes.Equal(got, []byte("abcde")) {
		t.Fatalf("got %q, want %q", got, "abcde")
	}

	if _, err := ReadBoundedReader(strings.NewReader("abcdef"), 5, "payload"); err == nil {
		t.Fatal("expected error when reader exceeds maxBytes")
	}
}

func TestReadBoundedFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "data.txt")
	if err := os.WriteFile(filePath, []byte("12345"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	got, err := ReadBoundedFile(filePath, 5, "data")
	if err != nil {
		t.Fatalf("unexpected error at exact limit: %v", err)
	}
	if !bytes.Equal(got, []byte("12345")) {
		t.Fatalf("got %q, want %q", got, "12345")
	}

	if _, err := ReadBoundedFile(filePath, 4, "data"); err == nil {
		t.Fatal("expected error when file exceeds maxBytes")
	}

	if _, err := ReadBoundedFile(dir, 1024, "dir"); err == nil {
		t.Fatal("expected error for directory")
	}

	if _, err := ReadBoundedFile(filepath.Join(dir, "missing"), 1024, "missing"); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sub", "state.json")

	if err := WriteFileAtomic(target, []byte("first"), ".state-*.tmp"); err != nil {
		t.Fatalf("first WriteFileAtomic: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat target: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Fatalf("got perm %o, want 0600", mode)
		}
	}

	if err := WriteFileAtomic(target, []byte("second"), ""); err != nil {
		t.Fatalf("second WriteFileAtomic: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(got) != "second" {
		t.Fatalf("got %q, want %q", got, "second")
	}

	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "state.json" {
		t.Fatalf("unexpected leftover files: %v", entries)
	}

	dirTarget := filepath.Join(dir, "occupied")
	if err := os.Mkdir(dirTarget, 0o700); err != nil {
		t.Fatalf("mkdir occupied: %v", err)
	}
	if err := WriteFileAtomic(dirTarget, []byte("boom"), ".fail-*.tmp"); err == nil {
		t.Fatal("expected rename error when target is a directory")
	}
	topEntries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir top: %v", err)
	}
	for _, entry := range topEntries {
		if strings.HasPrefix(entry.Name(), ".fail-") {
			t.Fatalf("expected temp file cleaned up, found %q", entry.Name())
		}
	}
}

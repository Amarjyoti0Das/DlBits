package aria2

import (
	"testing"
)

func TestReadBoundedFileRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := readBoundedFile(dir, 1024); err == nil {
		t.Fatal("expected readBoundedFile to reject non-regular directory path")
	}
}

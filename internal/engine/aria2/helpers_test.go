package aria2

import (
	"fmt"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

func TestReadBoundedFileRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := fsutil.ReadBoundedFile(dir, 1024, fmt.Sprintf("file %q", dir)); err == nil {
		t.Fatal("expected fsutil.ReadBoundedFile to reject non-regular directory path")
	}
}

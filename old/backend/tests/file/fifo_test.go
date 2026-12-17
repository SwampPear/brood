//go:build !windows

package file_test

import (
	. "github.com/SwampPear/brood/backend/internal/file"

	"path/filepath"
	"syscall"
	"testing"
)

func TestFilesThatAreNotRegularAreRefusedRatherThanBlocking(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	if _, err := OpenForEditor(dir, "pipe"); err == nil {
		t.Error("a named pipe was read")
	}
	if SaveForEditor(dir, "pipe", "x") == nil {
		t.Error("a named pipe was written")
	}
}

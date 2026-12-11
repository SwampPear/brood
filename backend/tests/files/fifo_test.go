//go:build !windows

package files_test

import (
	. "github.com/SwampPear/brood/backend/internal/files"

	"path/filepath"
	"syscall"
	"testing"
)

func TestFilesThatAreNotRegularAreRefusedRatherThanBlocking(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	if _, err := ReadFile(dir, "pipe"); err == nil {
		t.Error("a named pipe was read")
	}
	if WriteFile(dir, "pipe", "x") == nil {
		t.Error("a named pipe was written")
	}
}

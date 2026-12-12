package fs

import (
	"path/filepath"
	"strings"
)

// Real is a path with its links resolved, the way git records one, or the path as given when it cannot be resolved.
func Real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

// Within answers where path is relative to folder, and whether it is inside it at all.
func Within(folder, path string) (string, bool) {
	relative, err := filepath.Rel(folder, path)
	return relative, err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

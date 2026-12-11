package fs

import "path/filepath"

// Real is a path with its links resolved, the way git records one, or the path as given when it cannot be resolved.
func Real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

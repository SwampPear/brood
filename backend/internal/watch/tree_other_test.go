//go:build !(darwin && cgo)

package watch

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestTheFolderWatchNeverWalksIntoASkippedFolder(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "node_modules", "left-pad", "lib"), 0o755)
	os.MkdirAll(filepath.Join(dir, "src", ".git"), 0o755)
	var mutex sync.Mutex
	asked := []string{}
	stop, err := watchTree(dir, func(string) {}, func(folder string) bool {
		mutex.Lock()
		defer mutex.Unlock()
		asked = append(asked, folder)
		return filepath.Base(folder) == "node_modules"
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	mutex.Lock()
	defer mutex.Unlock()
	want := []string{dir, filepath.Join(dir, "node_modules"), filepath.Join(dir, "src")}
	if !slices.Equal(asked, want) {
		t.Errorf("asked about %v", asked)
	}
}

//go:build !(darwin && cgo)

package watch

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// watchTree adds a watch per folder, since inotify and ReadDirectoryChangesW watch folders rather than whole trees, and adds each new folder as it appears. Git's own folder and the folders git ignores, node_modules and the like, are left out: there may be tens of thousands of them, and inotify has a limit. A folder that cannot be watched, that limit reached most likely, is said once on stderr rather than going quiet.
func watchTree(dir string, heard func(path string), skipped func(folder string) bool) (func(), error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	var warning sync.Once
	addAll := func(top string) {
		filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return nil
			}
			if entry.Name() == ".git" || skipped(path) {
				return filepath.SkipDir
			}
			if err := watcher.Add(path); err != nil {
				warning.Do(func() {
					fmt.Fprintf(os.Stderr, "brood: could not watch %s, so changes made under it outside brood will not show until the page is reloaded: %v\n", path, err)
				})
			}
			return nil
		})
	}
	addAll(dir)
	go func() {
		for event := range watcher.Events {
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					addAll(event.Name)
				}
			}
			if event.Op != fsnotify.Chmod {
				heard(event.Name)
			}
		}
	}()
	go func() {
		for range watcher.Errors {
			heard(dir)
		}
	}()
	return func() { watcher.Close() }, nil
}

package watch

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/SwampPear/brood/backend/internal/utils/fs"
	"github.com/SwampPear/brood/backend/internal/utils/git"
)

// ignores is what git has said about each folder inside a checkout, ignored or not, asked the first time something is heard in it and kept until that checkout's .gitignore changes. Asked as folders are met rather than read up front, so one that appears later, a first npm install, is caught as well.
type ignores struct {
	mutex   sync.Mutex
	folders map[string]bool
}

// skips answers whether a path is inside a folder git ignores, or is one, in whichever of the checkouts holds it.
func (known *ignores) skips(checkouts map[string]string, path string) bool {
	_, checkout := holding(checkouts, path)
	if checkout == "" || path == checkout {
		return false
	}
	folders := []string{}
	for at := filepath.Dir(path); at != checkout && strings.HasPrefix(at, checkout); at = filepath.Dir(at) {
		folders = append(folders, at)
	}
	if info, err := os.Lstat(path); err == nil && info.IsDir() {
		folders = append(folders, path)
	}
	unasked := []string{}
	known.mutex.Lock()
	for _, folder := range folders {
		ignored, asked := known.folders[folder]
		if ignored {
			known.mutex.Unlock()
			return true
		}
		if !asked {
			unasked = append(unasked, folder)
		}
	}
	known.mutex.Unlock()
	if len(unasked) == 0 {
		return false
	}
	relative := make([]string, len(unasked))
	for index, folder := range unasked {
		relative[index], _ = filepath.Rel(checkout, folder)
		relative[index] = filepath.ToSlash(relative[index])
	}
	answers, err := git.Ignored(checkout, relative)
	if err != nil {
		return false
	}
	known.mutex.Lock()
	defer known.mutex.Unlock()
	skipped := false
	for index, folder := range unasked {
		known.folders[folder] = answers[relative[index]]
		skipped = skipped || answers[relative[index]]
	}
	return skipped
}

// forget drops what git said about the folders in a checkout, for its .gitignore changed.
func (known *ignores) forget(checkout string) {
	known.mutex.Lock()
	defer known.mutex.Unlock()
	for folder := range known.folders {
		if _, inside := fs.Within(checkout, folder); inside && folder != checkout {
			delete(known.folders, folder)
		}
	}
}

// holding is the deepest of the checkouts that a path is in, and the root that names it, or both empty.
func holding(checkouts map[string]string, path string) (string, string) {
	root, deepest := "", ""
	for name, checkout := range checkouts {
		if _, inside := fs.Within(checkout, path); inside && len(checkout) > len(deepest) {
			root, deepest = name, checkout
		}
	}
	return root, deepest
}

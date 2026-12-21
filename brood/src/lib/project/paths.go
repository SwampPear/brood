package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// Returns the folder of the root named so in a project. A name that is no root of the project is not found. A worktree's is one git lists as a checkout of its repo, so a root cannot name just any folder.
func RootFolder(projectFolder, root string) (string, error) {
	// the notes are the project's own folder
	if root == ProjectRoot {
		return projectFolder, nil
	}

	// find the repo it is a checkout of, whose own checkout is its folder in .repos
	repo, isWorktree := repoOfRoot(root)
	primary, err := primaryOf(projectFolder, repo)
	if failure.KindOf(err) == failure.KindNotFound {
		err = failure.NotFound("%s is not a root of this project", root)
	}
	if err != nil || !isWorktree {
		return primary, err
	}

	// a worktree is found among the checkouts git lists, of which a plain folder has none
	if git.IsRepository(primary) {
		checkouts, err := checkoutsOf(projectFolder, repo, primary)
		if err != nil {
			return "", err
		}
		for _, one := range checkouts {
			if one.Root == root {
				return one.Folder, nil
			}
		}
	}

	return "", failure.NotFound("%s is not a root of this project", root)
}

// Returns a repo's primary checkout, .repos/<repo>. The repo is found by its spelling on disk, a hidden folder being none.
func primaryOf(projectFolder, repo string) (string, error) {
	primaries, err := foldersIn(filepath.Join(projectFolder, ReposFolder))
	if err != nil {
		return "", err
	}
	for _, primary := range primaries {
		if filepath.Base(primary) == repo && !strings.HasPrefix(repo, ".") {
			return primary, nil
		}
	}

	return "", failure.NotFound("there is no repo named %s", repo)
}

// Returns the file the path names in a root's folder, with every link followed. A path that is absolute, climbs out with .., or leaves the folder by a link is refused.
func fileIn(rootFolder, path string) (string, error) {
	file, err := entryIn(rootFolder, path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a file", path)
	}

	return file, nil
}

// Returns the file or folder a path in a root's folder leads to, with every link followed. One outside that folder is refused.
func entryIn(rootFolder, path string) (string, error) {
	// follow the path's links
	folder, err := localFolder(rootFolder, path)
	if err != nil {
		return "", err
	}
	file, err := filepath.EvalSymlinks(filepath.Join(folder, path))
	if errors.Is(err, os.ErrNotExist) {
		return "", failure.NotFound("%s is not there", path)
	}
	if err != nil {
		return "", err
	}

	// refuse what they lead out to
	if !isWithin(folder, file) {
		return "", fmt.Errorf("%s is outside this folder", path)
	}

	return file, nil
}

// Returns where a file or folder that is not there yet goes in a root's folder, with the folders it goes in made. A path is refused as fileIn refuses it.
func newPlaceIn(rootFolder, path string) (string, error) {
	// find the place
	folder, err := localFolder(rootFolder, path)
	if err != nil {
		return "", err
	}
	place := filepath.Join(folder, path)

	// refuse a place a link leads out to, before anything is made through the link
	if !isWithin(folder, nearestFolder(filepath.Dir(place))) {
		return "", fmt.Errorf("%s is outside this folder", path)
	}

	// make the folders it goes in
	if err := os.MkdirAll(filepath.Dir(place), 0o755); err != nil {
		return "", err
	}

	return place, nil
}

// Returns a root's folder with every link followed, for a path that stays in it as written: one that is not empty, not absolute, and does not climb out with ...
func localFolder(rootFolder, path string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return "", fmt.Errorf("%q is not a path in this folder", path)
	}

	return filepath.EvalSymlinks(rootFolder)
}

// Returns the nearest folder to the path that is already there, with every link followed, or nothing when there is none.
func nearestFolder(path string) string {
	for {
		if there, err := filepath.EvalSymlinks(path); err == nil {
			return there
		}
		if path == filepath.Dir(path) {
			return ""
		}
		path = filepath.Dir(path)
	}
}

// Reports whether the path is the folder or in it. Both have every link followed.
func isWithin(folder, path string) bool {
	return path == folder || strings.HasPrefix(path, folder+string(filepath.Separator))
}

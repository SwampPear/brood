package project

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Moves a project's folder, and tells git where its worktrees went. A folder already at the new place is refused, and a move git cannot follow is put back.
func Move(from, to string) error {
	// refuse a taken place
	if err := checkFree(from, to); err != nil {
		return err
	}

	// move the folder
	if err := os.Rename(from, to); err != nil {
		return err
	}

	// repair its worktrees, or put it back
	if err := repairWorktrees(to); err != nil {
		_ = os.Rename(to, from)
		return err
	}

	return nil
}

// Refuses a place something else is at. A disk that ignores case answers for the folder itself under another spelling, which is free.
func checkFree(from, to string) error {
	there, err := os.Stat(to)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if here, err := os.Stat(from); err == nil && os.SameFile(here, there) {
		return nil
	}

	return failure.Taken("%s already exists", filepath.Base(to))
}

// Tells git where a moved project's checkouts are. A worktree keeps its primary checkout's path and the primary keeps the worktree's, so each repo is repaired from its primary.
func repairWorktrees(folder string) error {
	repos, err := foldersIn(filepath.Join(folder, ReposFolder))
	if err != nil {
		return err
	}

	for _, primary := range repos {
		// skip a hidden folder, and a repo not under git
		repo := filepath.Base(primary)
		if _, err := os.Stat(filepath.Join(primary, ".git")); strings.HasPrefix(repo, ".") || err != nil {
			continue
		}

		// repair the repo's worktrees
		worktrees, err := foldersIn(filepath.Join(folder, ContextFolder, WorktreesFolder, repo))
		if err != nil {
			return err
		}
		repair := exec.Command("git", append([]string{"worktree", "repair"}, worktrees...)...)
		repair.Dir = primary
		if said, err := repair.CombinedOutput(); err != nil {
			return failure.Internal("git could not follow %s's worktrees to their new folder: %s", repo, strings.TrimSpace(string(said)))
		}
	}

	return nil
}

// Returns the path of each folder in the folder, or none when it is not there.
func foldersIn(folder string) ([]string, error) {
	// read the folder
	found, err := os.ReadDir(folder)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// keep the folders
	var folders []string
	for _, item := range found {
		if item.IsDir() {
			folders = append(folders, filepath.Join(folder, item.Name()))
		}
	}

	return folders, nil
}

package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Worktrees is every checkout of the repository at dir, its own first.
func Worktrees(dir string) ([]Worktree, error) {
	result, err := Run(dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	return ParseWorktrees(result.Stdout), nil
}

// ParseWorktrees reads git worktree list --porcelain -z: attribute fields separated by NUL, and an empty field closing each worktree. The repository's own checkout comes first.
func ParseWorktrees(stdout string) []Worktree {
	worktrees := []Worktree{}
	var current *Worktree
	for _, field := range strings.Split(stdout, "\x00") {
		key, value, _ := strings.Cut(field, " ")
		if key == "worktree" {
			worktrees = append(worktrees, Worktree{Path: value})
			current = &worktrees[len(worktrees)-1]
			continue
		}
		if current == nil {
			continue
		}
		switch key {
		case "branch":
			current.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "detached":
			current.Detached = true
		case "locked":
			current.Locked = true
		case "prunable":
			current.Prunable = true
		case "":
			current = nil
		}
	}
	return worktrees
}

// AddWorktree checks out an existing branch, or any commit, in a new worktree at path.
func AddWorktree(dir, path, commitish string) error {
	_, err := Run(dir, "worktree", "add", path, commitish)
	return err
}

// AddWorktreeOnNewBranch cuts a new branch off startPoint and checks it out in a new worktree at path.
func AddWorktreeOnNewBranch(dir, path, branch, startPoint string) error {
	_, err := Run(dir, "worktree", "add", "-b", branch, path, startPoint)
	return err
}

// RemoveWorktree deletes a worktree, refusing one with changes or a lock in git's own words.
func RemoveWorktree(dir, path string) error {
	_, err := Run(dir, "worktree", "remove", path)
	return err
}

// PruneWorktrees forgets every worktree whose folder is gone.
func PruneWorktrees(dir string) error {
	_, err := Run(dir, "worktree", "prune")
	return err
}

// RepairWorktrees tells git, from a repository's primary checkout, where each of its worktrees now is. A path that holds no checkout is left out: git refuses the whole repair for one path it cannot use.
func RepairWorktrees(dir string, paths []string) error {
	present := slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
		info, err := os.Stat(filepath.Join(path, ".git"))
		return err != nil || info.IsDir()
	})
	if len(present) == 0 {
		return nil
	}
	_, err := Run(dir, append([]string{"worktree", "repair"}, present...)...)
	return err
}

package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Worktree is one checkout of a repository as git lists it. Its branch is empty when its HEAD is detached, and its path has every link resolved.
type Worktree struct {
	Path     string
	Branch   string
	Detached bool
	Locked   bool
	Prunable bool
}

// Worktrees is every checkout of the repository, its primary first.
func Worktrees(primary string) ([]Worktree, error) {
	result, err := Run(primary, "worktree", "list", "--porcelain", "-z")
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

// RepairWorktrees tells git where each of a repository's worktrees now is. A path that holds no checkout is left out: git refuses the whole repair for one path it cannot use.
func RepairWorktrees(primary string, paths []string) error {
	present := slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
		info, err := os.Stat(filepath.Join(path, ".git"))
		return err != nil || info.IsDir()
	})
	if len(present) == 0 {
		return nil
	}
	return Exec(primary, append([]string{"worktree", "repair"}, present...)...)
}

func AddWorktree(primary, path, branch string) error {
	return Exec(primary, "worktree", "add", path, branch)
}

func AddWorktreeOnNewBranch(primary, path, branch, startPoint string) error {
	return Exec(primary, "worktree", "add", "-b", branch, path, startPoint)
}

// RemoveWorktree refuses, in git's words, a worktree with changes or one that is locked: nothing is forced.
func RemoveWorktree(primary, path string) error {
	return Exec(primary, "worktree", "remove", path)
}

// PruneWorktrees forgets every worktree whose folder is gone.
func PruneWorktrees(primary string) error {
	return Exec(primary, "worktree", "prune")
}

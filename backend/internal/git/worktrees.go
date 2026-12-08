package git

import "strings"

// Worktree is one checkout of a repository as git lists it. Its branch is empty when its HEAD is detached, and its path has every link resolved.
type Worktree struct {
	Path     string
	Branch   string
	Detached bool
	Locked   bool
	Prunable bool
}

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

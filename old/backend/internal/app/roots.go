package app

import "strings"

const (
	repoPrefix  = "repo:"
	ProjectRoot = "project"
)

func RepoRoot(name string) string {
	return repoPrefix + name
}

// parseRepoRoot splits repo:<name> and a worktree's repo:<name>:<branch>; git takes no colon in a branch's name, and brood none in a repo's.
func parseRepoRoot(root string) (name, branch string, isRepo bool) {
	rest, isRepo := strings.CutPrefix(root, repoPrefix)
	name, branch, _ = strings.Cut(rest, ":")
	return name, branch, isRepo
}

func worktreeRoot(name, branch string) string { return repoPrefix + name + ":" + branch }

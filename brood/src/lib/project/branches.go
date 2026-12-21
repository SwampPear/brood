package project

import (
	"fmt"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// The branch a new one is cut from when the repo's settings and origin name none.
const fallbackBranch = "main"

// A branch, a checkout, or both.
type Branch struct {
	Name     string  `json:"name"`
	Root     *string `json:"root"`     // its checkout's, null for a branch with none
	Detached bool    `json:"detached"` // a checkout on no branch, named for its folder
	Locked   bool    `json:"locked"`
	Outside  bool    `json:"outside"` // checked out somewhere other than the repo's worktrees folder
}

// Returns every checkout of a repo, then every local branch that has none.
func Branches(projectFolder, repo string) ([]Branch, error) {
	// read the checkouts
	checkouts, err := Checkouts(projectFolder, repo)
	if err != nil {
		return nil, err
	}
	branches := []Branch{}
	checkedOut := map[string]bool{}
	for _, one := range checkouts {
		branches = append(branches, Branch{Name: one.Name(), Root: &one.Root, Detached: one.Branch == "", Locked: one.Locked, Outside: one.Outside})
		checkedOut[one.Branch] = true
	}

	// add the local branches with none
	heads, err := git.Run(checkouts[0].Folder, "for-each-ref", "--sort=refname", "--format=%(refname:lstrip=2)", "refs/heads")
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Fields(heads) {
		if !checkedOut[name] {
			branches = append(branches, Branch{Name: name})
		}
	}

	return branches, nil
}

// Cuts a new branch into a worktree of its own, and returns its root. It is cut from the branch given, or else from the one origin leads with, or else from main.
func CreateBranch(projectFolder, repo, from, name string) (string, error) {
	// check the name is one git takes, and free
	primary, err := repository(projectFolder, repo)
	if err != nil {
		return "", err
	}
	if err := git.CheckBranchName(primary, name); err != nil {
		return "", err
	}
	if git.HasRef(primary, "refs/heads/"+name) {
		return "", failure.Taken("the branch %s already exists", name)
	}

	// find what it is cut from
	if from == "" {
		from = leadingBranch(primary)
	}
	start := refOf(primary, from)
	if start == "" {
		return "", fmt.Errorf("there is no branch %s to cut a new branch from", from)
	}

	// cut it, not tracking what it was cut from, where a push would otherwise go
	root, folder, err := freeWorktreeFolder(projectFolder, repo, name)
	if err != nil {
		return "", err
	}
	_, err = git.Run(primary, "worktree", "add", "--no-track", "-b", name, folder, start)

	return root, err
}

// Returns the branch origin leads with, or main when it names none.
func leadingBranch(primary string) string {
	head, err := git.Run(primary, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return fallbackBranch
	}

	return strings.TrimPrefix(strings.TrimSpace(head), "origin/")
}

// Returns the ref of the local branch of that name, or else of origin's, or nothing when there is neither.
func refOf(primary, branch string) string {
	for _, ref := range []string{"refs/heads/" + branch, "refs/remotes/origin/" + branch} {
		if git.HasRef(primary, ref) {
			return ref
		}
	}

	return ""
}

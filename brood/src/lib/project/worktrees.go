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

// Returns the name of the root that is a worktree of a repo: "repo:<repo>:<folder>". The folder is its name in the repo's worktrees folder, or its whole path when it is anywhere else. Its branch can change under it.
func WorktreeRoot(repo, folder string) string {
	return RepoRoot(repo) + ":" + folder
}

// Returns the root of a branch's checkout, made when it has none: git checks a branch out only once. A branch only on origin is fetched, and tracked.
func OpenBranch(projectFolder, repo, branch string) (string, error) {
	// check the name is one git takes
	primary, err := repository(projectFolder, repo)
	if err != nil {
		return "", err
	}
	if err := git.CheckBranchName(primary, branch); err != nil {
		return "", err
	}

	// answer the checkout it already has
	checkouts, err := checkoutsOf(projectFolder, repo, primary)
	if err != nil {
		return "", err
	}
	for _, one := range checkouts {
		if one.Branch == branch {
			return one.Root, nil
		}
	}

	// find the branch here, or else on origin
	if !git.HasRef(primary, "refs/heads/"+branch) {
		git.Fetch(primary, branch)
	}
	start := refOf(primary, branch)
	if start == "" {
		return "", failure.NotFound("%s has no branch %s", repo, branch)
	}

	return addWorktree(projectFolder, repo, primary, branch, start)
}

// Takes a worktree off disk, and keeps its branch. Nothing is forced: one with changes or a lock is refused in git's words.
func RemoveWorktree(projectFolder, root string) error {
	// find the worktree
	repo, isWorktree := repoOfRoot(root)
	if !isWorktree {
		return fmt.Errorf("%s is not a worktree, so it is not removed", root)
	}
	checkouts, err := Checkouts(projectFolder, repo)
	if err != nil {
		return err
	}
	var found *Checkout
	for _, one := range checkouts {
		if one.Root == root {
			found = &one
		}
	}
	if found == nil {
		return failure.NotFound("%s is not a root of this project", root)
	}

	// leave one brood did not place
	if found.Outside {
		return fmt.Errorf("%s was made outside the project, at %s, and is left where it is", found.Name(), found.Folder)
	}

	// remove it
	_, err = git.Run(checkouts[0].Folder, "worktree", "remove", found.Folder)

	return err
}

// Returns the repo a root is a checkout of, and whether the root is a worktree of it. The notes are of no repo.
func repoOfRoot(root string) (string, bool) {
	rest, isRepo := strings.CutPrefix(root, RepoRoot(""))
	if !isRepo {
		return "", false
	}
	repo, _, isWorktree := strings.Cut(rest, ":")

	return repo, isWorktree
}

// Returns the folder that holds a repo's worktrees: .brood/worktrees/<repo>.
func worktreesOf(projectFolder, repo string) string {
	return filepath.Join(projectFolder, ContextFolder, WorktreesFolder, repo)
}

// Checks a branch that is at the ref out into a worktree of its own, and returns its root. A branch that is only origin's is made here, tracking it.
func addWorktree(projectFolder, repo, primary, branch, start string) (string, error) {
	// find its folder
	root, folder, err := freeWorktreeFolder(projectFolder, repo, branch)
	if err != nil {
		return "", err
	}

	// have git let go of a folder deleted by hand, which it holds the branch for
	listed, err := listCheckouts(primary)
	if err != nil {
		return "", err
	}
	for _, one := range listed {
		if one.branch == branch && !one.isThere() {
			if _, err := git.Run(primary, "worktree", "prune"); err != nil {
				return "", err
			}
		}
	}

	// check it out
	if strings.HasPrefix(start, "refs/heads/") {
		_, err = git.Run(primary, "worktree", "add", folder, branch)
	} else {
		_, err = git.Run(primary, "worktree", "add", "--track", "-b", branch, folder, start)
	}

	return root, err
}

// Returns the root and the folder a branch's worktree gets: directly in the repo's worktrees folder, each slash in its name a dash. A folder already there is refused.
func freeWorktreeFolder(projectFolder, repo, branch string) (string, string, error) {
	name := strings.ReplaceAll(branch, "/", "-")
	folder := filepath.Join(worktreesOf(projectFolder, repo), name)
	if _, err := os.Lstat(folder); err == nil {
		return "", "", failure.Taken("the folder %s is already there", folder)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}

	return WorktreeRoot(repo, name), folder, nil
}

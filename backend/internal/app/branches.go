package app

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type BranchList struct {
	Branches []worktree.Branch `json:"branches"`
	// Open is the branches whose worktrees the repo shows beside its primary checkout.
	Open []string `json:"open"`
}

type branchedRepo struct {
	worktree.Repo
	key string
	// from is the checkout the root names, which a new branch is cut from.
	from string
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// checkoutOf is the folder a repo's root reads: its primary checkout, or the worktree of the branch it names while that has one.
func checkoutOf(project, name, branch string) (string, error) {
	if branch == "" {
		return home.Checkout(project, name)
	}
	found, exists, err := worktree.Find(worktree.Repo{Project: project, Name: name}, branch)
	switch {
	case err != nil:
		return "", err
	case !exists || found.Prunable:
		return "", apperr.NotFoundf("%s has no checkout of %s.", name, branch)
	}
	return checkoutPath(project, found), nil
}

func checkoutPath(project string, branch worktree.Branch) string {
	if branch.Outside {
		return branch.Folder
	}
	return filepath.Join(project, branch.Folder)
}

// openWorktreesOf is the worktrees a repo shows, by branch, leaving out any whose checkout has gone, as one removed from a terminal has.
func openWorktreesOf(held config.Config, project, name string) []string {
	open := []string{}
	for _, branch := range held.OpenWorktrees[config.RepoKey(project, name)] {
		if _, err := checkoutOf(project, name, branch); err == nil {
			open = append(open, branch)
		}
	}
	return open
}

func (workspace *Workspace) branchedRepo(root string) (branchedRepo, error) {
	name, branch, isRepo := parseRepoRoot(root)
	if !isRepo {
		return branchedRepo{}, apperr.Invalidf("%q is not a repo.", root)
	}
	project, err := workspace.ProjectDir()
	if err != nil {
		return branchedRepo{}, err
	}
	if !isDir(filepath.Join(home.PrimaryOf(project, name), ".git")) {
		return branchedRepo{}, apperr.Invalidf("%s is a plain folder, with no git to branch.", name)
	}
	from, err := checkoutOf(project, name, branch)
	if err != nil {
		return branchedRepo{}, err
	}
	return branchedRepo{Repo: worktree.Repo{Project: project, Name: name}, key: config.RepoKey(project, name), from: from}, nil
}

func (workspace *Workspace) listOf(repo branchedRepo) (BranchList, error) {
	branches, err := worktree.List(repo.Repo)
	if err != nil {
		return BranchList{}, err
	}
	return BranchList{Branches: branches, Open: openWorktreesOf(workspace.Store.Config(), repo.Project, repo.Name)}, nil
}

func (workspace *Workspace) Branches(root string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	return workspace.listOf(repo)
}

// CreateBranch cuts a branch off the checkout the root names, into a worktree of its own, and opens it beside the others.
func (workspace *Workspace) CreateBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	if _, err := worktree.Create(repo.Repo, repo.from, name); err != nil {
		return BranchList{}, err
	}
	return workspace.OpenBranch(root, name)
}

// OpenBranch shows a branch's worktree in the tree beside the repo's primary checkout, making the worktree first if it has none. The primary checkout's own branch is always shown, as the repo itself.
func (workspace *Workspace) OpenBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	branch, err := worktree.Open(repo.Repo, name)
	if err != nil {
		return BranchList{}, err
	}
	if !branch.Primary {
		if _, err := workspace.Store.Update(func(next *config.Config) error {
			open := next.OpenWorktrees[repo.key]
			if !slices.Contains(open, branch.Name) {
				next.OpenWorktrees[repo.key] = append(slices.Clone(open), branch.Name)
			}
			return nil
		}); err != nil {
			return BranchList{}, err
		}
	}
	return workspace.listOf(repo)
}

// CloseWorktree takes a worktree out of the tree and off disk, keeping its branch. One made outside the project is not brood's to remove, so it is only taken out of the tree.
func (workspace *Workspace) CloseWorktree(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	found, exists, err := worktree.Find(repo.Repo, name)
	if err != nil {
		return BranchList{}, err
	}
	if exists && !found.Outside {
		if _, err := worktree.Remove(repo.Repo, name); err != nil {
			return BranchList{}, err
		}
	}
	return workspace.dropWorktree(repo, name)
}

// DeleteWorktree takes a worktree out of the tree and off disk, and deletes its branch with every commit only on it. A worktree made outside the project is not brood's and is refused.
func (workspace *Workspace) DeleteWorktree(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	if _, err := worktree.Delete(repo.Repo, name); err != nil {
		return BranchList{}, err
	}
	return workspace.dropWorktree(repo, name)
}

func (workspace *Workspace) dropWorktree(repo branchedRepo, name string) (BranchList, error) {
	if _, err := workspace.Store.Update(func(next *config.Config) error {
		next.OpenWorktrees[repo.key] = slices.DeleteFunc(slices.Clone(next.OpenWorktrees[repo.key]), func(open string) bool { return open == name })
		if len(next.OpenWorktrees[repo.key]) == 0 {
			delete(next.OpenWorktrees, repo.key)
		}
		return nil
	}); err != nil {
		return BranchList{}, err
	}
	return workspace.listOf(repo)
}

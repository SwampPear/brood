package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type BranchList struct {
	Branches []worktree.Branch `json:"branches"`
	// Active is the name of the branch the repo is open on.
	Active string `json:"active"`
}

type branchedRepo struct {
	key     string
	repoDir string
	open    string
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// checkoutOf is the folder a repo is open on: the checkout saved in the config while it is still there, and otherwise its primary one. A checkout removed from a terminal so falls back to local without anyone telling the config.
func checkoutOf(held config.Config, project, name string) (string, error) {
	primary, err := home.Checkout(project, name)
	if err != nil || !home.Layered(project) {
		return primary, err
	}
	saved := held.RepoCheckouts[config.RepoKey(project, name)]
	if saved == "" {
		return primary, nil
	}
	if !filepath.IsAbs(saved) {
		saved = filepath.Join(project, home.ReposFolder, name, saved)
	}
	if !isDir(saved) {
		return primary, nil
	}
	return saved, nil
}

func (workspace *Workspace) branchedRepo(root string) (branchedRepo, error) {
	name, isRepo := strings.CutPrefix(root, repoPrefix)
	if !isRepo {
		return branchedRepo{}, apperr.Invalidf("%q is not a repo.", root)
	}
	project, err := workspace.laidOutProject()
	if err != nil {
		return branchedRepo{}, err
	}
	open, err := checkoutOf(workspace.Store.Config(), project, name)
	if err != nil {
		return branchedRepo{}, err
	}
	if !home.Layered(project) {
		return branchedRepo{}, apperr.Invalidf("%s is from before .repos, so it has no branches to open here.", name)
	}
	if !isDir(filepath.Join(project, home.ReposFolder, name, home.PrimaryCheckout, ".git")) {
		return branchedRepo{}, apperr.Invalidf("%s is a plain folder, with no git to branch.", name)
	}
	return branchedRepo{key: config.RepoKey(project, name), repoDir: filepath.Join(project, home.ReposFolder, name), open: open}, nil
}

func (repo branchedRepo) list() (BranchList, error) {
	branches, err := worktree.List(repo.repoDir)
	if err != nil {
		return BranchList{}, err
	}
	list := BranchList{Branches: branches}
	for _, branch := range branches {
		if branch.CheckedOut && repo.checkoutPath(branch) == repo.open {
			list.Active = branch.Name
		}
	}
	return list, nil
}

func (repo branchedRepo) checkoutPath(branch worktree.Branch) string {
	if branch.Outside {
		return branch.Folder
	}
	return filepath.Join(repo.repoDir, branch.Folder)
}

func (workspace *Workspace) Branches(root string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	return repo.list()
}

// CreateBranch cuts a branch off the one the repo is open on, into a checkout of its own, and leaves the repo open where it was.
func (workspace *Workspace) CreateBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	if _, err := worktree.Create(repo.repoDir, repo.open, name); err != nil {
		return BranchList{}, err
	}
	return repo.list()
}

// OpenBranch makes a branch's checkout the one the repo's tree, documents and new terminals use, making the checkout first if it has none.
func (workspace *Workspace) OpenBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	branch, err := worktree.Open(repo.repoDir, name)
	if err != nil {
		return BranchList{}, err
	}
	if _, err := workspace.Store.Update(func(next *config.Config) error {
		if branch.Primary {
			delete(next.RepoCheckouts, repo.key)
		} else {
			next.RepoCheckouts[repo.key] = branch.Folder
		}
		return nil
	}); err != nil {
		return BranchList{}, err
	}
	repo.open = repo.checkoutPath(branch)
	return repo.list()
}

// RemoveBranch takes a checkout off disk, keeping its branch; a repo open on it goes back to local.
func (workspace *Workspace) RemoveBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	removed, err := worktree.Remove(repo.repoDir, name)
	if err != nil {
		return BranchList{}, err
	}
	if repo.checkoutPath(removed) == repo.open {
		if _, err := workspace.Store.Update(func(next *config.Config) error {
			delete(next.RepoCheckouts, repo.key)
			return nil
		}); err != nil {
			return BranchList{}, err
		}
		repo.open = filepath.Join(repo.repoDir, home.PrimaryCheckout)
	}
	return repo.list()
}

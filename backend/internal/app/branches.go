package app

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/git/worktree"
	"github.com/SwampPear/brood/backend/internal/project"
)

type BranchList struct {
	Branches []worktree.Branch `json:"branches"`
	// Open is the branches whose worktrees the repo shows beside its primary checkout.
	Open []string `json:"open"`
}

type branchedRepo struct {
	worktree.Repo
	key string
}

// defaultBranchOf is the branch a repo's settings chose, or else the one origin leads with.
func defaultBranchOf(held config.Config, repo worktree.Repo) string {
	if chosen := held.Repos[config.RepoKey(repo.Project, repo.Name)].DefaultBranch; chosen != "" {
		return chosen
	}
	return worktree.DefaultBranch(repo)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// checkoutOf is the folder a repo's root reads: its primary checkout, or the worktree of the branch it names while that has one.
func checkoutOf(projectDir, name, branch string) (string, error) {
	if branch == "" {
		return project.Checkout(projectDir, name)
	}
	found, exists, err := worktree.Find(worktree.Repo{Project: projectDir, Name: name}, branch)
	switch {
	case err != nil:
		return "", err
	case !exists || found.Prunable:
		return "", apperr.NotFoundf("%s has no checkout of %s.", name, branch)
	}
	return worktree.Repo{Project: projectDir, Name: name}.FolderOf(found), nil
}

// worktreesOf is the worktrees a repo shows: every checkout git has of it but the primary, so one an agent made in a terminal shows as well. Those opened here lead, in the order they were opened, and the rest follow in git's order. A plain folder has none. One git call answers for every worktree, since the watcher asks about once a second.
func worktreesOf(held config.Config, project, name string) []worktree.Branch {
	checkouts, err := worktree.Checkouts(worktree.Repo{Project: project, Name: name})
	if err != nil {
		return []worktree.Branch{}
	}
	opened := held.OpenWorktrees[config.RepoKey(project, name)]
	rank := func(checkout worktree.Branch) int {
		if at := slices.Index(opened, checkout.Name); at >= 0 {
			return at
		}
		return len(opened)
	}
	slices.SortStableFunc(checkouts, func(a, b worktree.Branch) int { return rank(a) - rank(b) })
	return checkouts
}

func openWorktreesOf(held config.Config, project, name string) []string {
	names := []string{}
	for _, checkout := range worktreesOf(held, project, name) {
		names = append(names, checkout.Name)
	}
	return names
}

func (workspace *Workspace) branchedRepo(root string) (branchedRepo, error) {
	name, branch, isRepo := parseRepoRoot(root)
	if !isRepo {
		return branchedRepo{}, apperr.Invalidf("%q is not a repo.", root)
	}
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return branchedRepo{}, err
	}
	if !isDir(filepath.Join(project.PrimaryOf(projectDir, name), ".git")) {
		return branchedRepo{}, apperr.Invalidf("%s is a plain folder, with no git to branch.", name)
	}
	if _, err := checkoutOf(projectDir, name, branch); err != nil {
		return branchedRepo{}, err
	}
	return branchedRepo{Repo: worktree.Repo{Project: projectDir, Name: name}, key: config.RepoKey(projectDir, name)}, nil
}

func (workspace *Workspace) listOf(repo branchedRepo) (BranchList, error) {
	branches, err := worktree.List(repo.Repo)
	if err != nil {
		return BranchList{}, err
	}
	return BranchList{Branches: branches, Open: openWorktreesOf(workspace.Store.Config(), repo.Project, repo.Name)}, nil
}

// Branches is a repo's branches with each worktree marked as a candidate for sleep, which only this listing pays for.
func (workspace *Workspace) Branches(root string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	list, err := workspace.listOf(repo)
	if err != nil {
		return BranchList{}, err
	}
	list.Branches = workspace.withDormancy(repo.Repo, list.Branches)
	return list, nil
}

// CreateBranch cuts a branch off the repo's default branch, whichever of its checkouts the root names, into a worktree of its own, and opens it beside the others.
func (workspace *Workspace) CreateBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	defer workspace.lockRepo(repo.key)()
	if _, err := worktree.Create(repo.Repo, defaultBranchOf(workspace.Store.Config(), repo.Repo), name); err != nil {
		return BranchList{}, err
	}
	return workspace.openBranch(repo, name)
}

// OpenBranch shows a branch's worktree in the tree beside the repo's primary checkout, making the worktree first if it has none, and waking it with its set-aside files if it was asleep. The primary checkout's own branch is always shown, as the repo itself.
func (workspace *Workspace) OpenBranch(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	defer workspace.lockRepo(repo.key)()
	return workspace.openBranch(repo, name)
}

func (workspace *Workspace) openBranch(repo branchedRepo, name string) (BranchList, error) {
	branch, err := worktree.Open(repo.Repo, name)
	if err != nil {
		return BranchList{}, err
	}
	if _, err := worktree.Wake(repo.Repo, branch.Name, repo.FolderOf(branch)); err != nil {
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

// DeleteWorktree takes a worktree off disk, keeping its branch. The tree shows every checkout git has, so one made outside the project, which is not brood's to remove, is refused rather than hidden until the next load.
func (workspace *Workspace) DeleteWorktree(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	defer workspace.lockRepo(repo.key)()
	_, exists, err := worktree.Find(repo.Repo, name)
	if err != nil {
		return BranchList{}, err
	}
	if exists {
		if _, err := worktree.Remove(repo.Repo, name); err != nil {
			return BranchList{}, err
		}
	}
	return workspace.dropWorktree(repo, name)
}

func (workspace *Workspace) dropWorktree(repo branchedRepo, names ...string) (BranchList, error) {
	if _, err := workspace.Store.Update(func(next *config.Config) error {
		next.OpenWorktrees[repo.key] = slices.DeleteFunc(slices.Clone(next.OpenWorktrees[repo.key]), func(open string) bool { return slices.Contains(names, open) })
		if len(next.OpenWorktrees[repo.key]) == 0 {
			delete(next.OpenWorktrees, repo.key)
		}
		return nil
	}); err != nil {
		return BranchList{}, err
	}
	return workspace.listOf(repo)
}

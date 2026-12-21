package app

import (
	"slices"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// A repo in a project.
type RepoPlace struct {
	Project string `json:"project"` // the project's folder
	Repo    string `json:"repo"`
}

// A branch to cut in a repo.
type NewBranch struct {
	Project string `json:"project"` // the project's folder
	Repo    string `json:"repo"`
	Name    string `json:"name"`
}

// A branch of a repo.
type BranchPlace struct {
	Project string `json:"project"` // the project's folder
	Repo    string `json:"repo"`
	Branch  string `json:"branch"`
}

// A root in a project.
type RootPlace struct {
	Project string `json:"project"` // the project's folder
	Root    string `json:"root"`
}

// Where a branch is checked out.
type CheckedOut struct {
	Root string `json:"root"`
}

// Returns a repo's checkouts, then its local branches with none.
func (a *App) Branches(_ users.User, repo RepoPlace) ([]project.Branch, error) {
	if _, err := a.knownProject(repo.Project); err != nil {
		return nil, err
	}

	return project.Branches(repo.Project, repo.Repo)
}

// Cuts a new branch into a worktree of its own, from the repo's chosen default branch, or origin's when it has chosen none.
func (a *App) CreateBranch(_ users.User, branch NewBranch) (CheckedOut, error) {
	config, err := a.knownProject(branch.Project)
	if err != nil {
		return CheckedOut{}, err
	}
	from := config.Repos[state.RepoKey(branch.Project, branch.Repo)].DefaultBranch
	root, err := project.CreateBranch(branch.Project, branch.Repo, from, branch.Name)

	return CheckedOut{Root: root}, err
}

// Returns where a branch is checked out, in a worktree made for it when it is nowhere yet.
func (a *App) OpenBranch(_ users.User, branch BranchPlace) (CheckedOut, error) {
	if _, err := a.knownProject(branch.Project); err != nil {
		return CheckedOut{}, err
	}
	root, err := project.OpenBranch(branch.Project, branch.Repo, branch.Branch)

	return CheckedOut{Root: root}, err
}

// Takes a worktree off disk and keeps its branch. The shells in it end only once git has let it go.
func (a *App) RemoveWorktree(_ users.User, worktree RootPlace) (struct{}, error) {
	// find its folder while it is still a root
	if _, err := a.knownProject(worktree.Project); err != nil {
		return struct{}{}, err
	}
	folder, err := project.RootFolder(worktree.Project, worktree.Root)
	if err != nil {
		return struct{}{}, err
	}

	// remove it, then end its shells
	if err := project.RemoveWorktree(worktree.Project, worktree.Root); err != nil {
		return struct{}{}, err
	}
	a.shells.FinishIn(folder)

	return struct{}{}, nil
}

// Returns the config when the folder is a project brood has opened, and refuses any other folder.
func (a *App) knownProject(folder string) (state.Config, error) {
	config := a.state.Config()
	if !slices.Contains(config.ProjectFolders, folder) {
		return state.Config{}, failure.NotFound("there is no project at %s", folder)
	}

	return config, project.Check(folder)
}

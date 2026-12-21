package app

import (
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// A repo to make in a project.
type NewRepo struct {
	Project   string          `json:"project"` // the project's folder
	Name      string          `json:"name"`
	Git       project.RepoGit `json:"git"`
	RemoteURL string          `json:"remoteUrl"` // read only for a clone
}

// A repo brood made.
type MadeRepo struct {
	Root string `json:"root"` // the root that is its primary checkout
}

// Makes a repo in a project brood has opened: a plain folder, a new repository, or a clone of a remote.
func (a *App) CreateRepo(_ users.User, made NewRepo) (MadeRepo, error) {
	// find the project
	if !slices.Contains(a.state.Config().ProjectFolders, made.Project) {
		return MadeRepo{}, failure.NotFound("there is no project at %s", made.Project)
	}
	if err := project.Check(made.Project); err != nil {
		return MadeRepo{}, err
	}

	// make the repo
	if _, err := project.StartRepo(made.Project, made.Name, made.Git, strings.TrimSpace(made.RemoteURL)); err != nil {
		return MadeRepo{}, err
	}

	return MadeRepo{Root: project.RepoRoot(made.Name)}, nil
}

// Deletes a repo of a project with its worktrees, ends the shells in them, and forgets its settings.
func (a *App) DeleteRepo(_ users.User, deleted RepoPlace) (struct{}, error) {
	// find its folders, or refuse before anything ends
	if _, err := a.knownProject(deleted.Project); err != nil {
		return struct{}{}, err
	}
	folders, err := project.RepoFolders(deleted.Project, deleted.Repo)
	if err != nil {
		return struct{}{}, err
	}

	// end its shells and delete it
	for _, folder := range folders {
		a.shells.FinishIn(folder)
	}
	if err := project.DeleteRepo(deleted.Project, deleted.Repo); err != nil {
		return struct{}{}, err
	}

	// forget its settings
	_, err = a.state.Update(func(config *state.Config) error {
		config.ForgetRepo(deleted.Project, deleted.Repo)

		return nil
	})

	return struct{}{}, err
}

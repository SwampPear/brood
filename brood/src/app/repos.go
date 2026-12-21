package app

import (
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/project"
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

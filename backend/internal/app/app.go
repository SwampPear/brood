// Package app is what one running server holds, the config and the folders of the brood home, and every change that has to keep the two in step.
package app

import (
	"errors"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type Workspace struct {
	Store *config.Store
	// Home holds a folder per profile, and each profile's folder its projects.
	Home        string
	passphrases *passphrases
}

func New(store *config.Store, brood string) *Workspace {
	return &Workspace{Store: store, Home: home.Real(brood), passphrases: &passphrases{byProfile: map[string]string{}}}
}

// open makes a project the open profile's open project.
func open(next *config.Config, project, dir string) error {
	if err := prepare(dir); err != nil {
		return err
	}
	next.OpenProjects[*next.Profile] = project
	return nil
}

// prepare refuses a folder that is not a brood project, and readies one that is: its context folder made, and repos kept the old way moved into the layout brood keeps now.
func prepare(dir string) error {
	if err := home.AssertProject(dir); err != nil {
		return err
	}
	if err := home.Prepare(dir); err != nil {
		return err
	}
	return worktree.Flatten(dir)
}

// PrepareOpenProject readies the project open when the server starts, as opening it would have, and closes it when it cannot be, answering why.
func (workspace *Workspace) PrepareOpenProject() error {
	dir, err := workspace.ProjectDir()
	if isNotFound(err) {
		return nil
	}
	if err == nil {
		err = prepare(dir)
	}
	if err == nil {
		return nil
	}
	_, closing := workspace.Store.Update(func(next *config.Config) error {
		if next.Profile != nil {
			delete(next.OpenProjects, *next.Profile)
		}
		return nil
	})
	return errors.Join(err, closing)
}

func isNotFound(err error) bool {
	var refusal *apperr.Error
	return errors.As(err, &refusal) && refusal.Kind == apperr.NotFound
}

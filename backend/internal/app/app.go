// Package app is what one running server holds, the config and the project folders it names, and every change that has to keep the two in step.
package app

import (
	"errors"
	"slices"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type Workspace struct {
	Store *config.Store
}

func New(store *config.Store) *Workspace {
	return &Workspace{Store: store}
}

// open makes a project folder the open project, and the most recently opened.
func open(next *config.Config, dir string) error {
	if err := prepare(dir); err != nil {
		return err
	}
	next.OpenProject = &dir
	next.ProjectFolders = append([]string{dir}, slices.DeleteFunc(next.ProjectFolders, func(folder string) bool { return folder == dir })...)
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
		next.OpenProject = nil
		return nil
	})
	return errors.Join(err, closing)
}

func isNotFound(err error) bool {
	var refusal *apperr.Error
	return errors.As(err, &refusal) && refusal.Kind == apperr.NotFound
}

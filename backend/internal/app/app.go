// Package app is what one running server holds, the projects home and the config, and every change that has to keep the two in step.
package app

import (
	"errors"
	"os"
	"slices"
	"sync"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
)

type Workspace struct {
	HomeDir   string
	Store     *config.Store
	layingOut sync.Mutex
}

func New(homeDir string, store *config.Store) (*Workspace, error) {
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		return nil, err
	}
	return &Workspace{HomeDir: homeDir, Store: store}, nil
}

func without(names []string, name string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(recent string) bool { return recent == name })
}

func open(config *config.Config, project, dir string) error {
	if err := home.Prepare(dir); err != nil {
		return err
	}
	config.Project = &project
	config.RecentProjects = append([]string{project}, without(config.RecentProjects, project)...)
	return nil
}

func isNotFound(err error) bool {
	var refusal *apperr.Error
	return errors.As(err, &refusal) && refusal.Kind == apperr.NotFound
}

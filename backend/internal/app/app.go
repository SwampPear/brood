// Package app is what one running server holds, the projects home and the config, and every change that has to keep the two in step.
package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/tree"
)

type Workspace struct {
	HomeDir string
	Store   *config.Store
}

func New(homeDir string, store *config.Store) (*Workspace, error) {
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		return nil, err
	}
	return &Workspace{HomeDir: homeDir, Store: store}, nil
}

type RepoTree struct {
	Root    string       `json:"root"`
	Label   string       `json:"label"`
	Entries []tree.Entry `json:"entries"`
}

const repoPrefix = "repo:"

func without(names []string, name string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(recent string) bool { return recent == name })
}

func open(config *config.Config, project string) {
	config.Project = &project
	config.RecentProjects = append([]string{project}, without(config.RecentProjects, project)...)
}

func isNotFound(err error) bool {
	var refusal *apperr.Error
	return errors.As(err, &refusal) && refusal.Kind == apperr.NotFound
}

func (workspace *Workspace) CreateProfile(profile config.Profile) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if err := home.AssertName("profile", profile.Name); err != nil {
			return err
		}
		if next.HasProfile(profile.Name) {
			return apperr.Takenf("%s already exists.", profile.Name)
		}
		next.Profiles = append(next.Profiles, profile)
		next.Profile = &profile.Name
		return nil
	})
}

func (workspace *Workspace) OpenProfile(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if !next.HasProfile(name) {
			return apperr.NotFoundf("There is no profile named %s.", name)
		}
		next.Profile = &name
		return nil
	})
}

func (workspace *Workspace) Projects() ([]string, error) { return home.Folders(workspace.HomeDir) }

func (workspace *Workspace) CreateProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, err := home.Create("project", workspace.HomeDir, name); err != nil {
			return err
		}
		open(next, name)
		return nil
	})
}

func (workspace *Workspace) OpenProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, err := home.Find("project", workspace.HomeDir, name); err != nil {
			return err
		}
		open(next, name)
		return nil
	})
}

func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if from == to {
			return nil
		}
		if err := home.Rename("project", workspace.HomeDir, from, to); err != nil {
			return err
		}
		next.RecentProjects = without(next.RecentProjects, to)
		for index, recent := range next.RecentProjects {
			if recent == from {
				next.RecentProjects[index] = to
			}
		}
		if next.Project != nil && *next.Project == from {
			next.Project = &to
		}
		return nil
	})
}

// DeleteProject also forgets a project whose folder went away outside the app, which would otherwise stay open in the config with no way to clear it.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		err := home.Delete("project", workspace.HomeDir, name)
		remembered := slices.Contains(next.RecentProjects, name) || (next.Project != nil && *next.Project == name)
		if err != nil && !(isNotFound(err) && remembered) {
			return err
		}
		next.RecentProjects = without(next.RecentProjects, name)
		if next.Project == nil || *next.Project != name {
			return nil
		}
		next.Project = nil
		for _, recent := range next.RecentProjects {
			if _, err := home.Find("project", workspace.HomeDir, recent); err == nil {
				next.Project = &recent
				return nil
			}
		}
		return nil
	})
}

func (workspace *Workspace) openProjectDir() (string, error) {
	project := workspace.Store.Config().Project
	if project == nil {
		return "", apperr.NotFoundf("No project is open.")
	}
	return home.Find("project", workspace.HomeDir, *project)
}

func repoTree(name, dir string) (RepoTree, error) {
	entries, err := tree.Read(dir)
	return RepoTree{Root: repoPrefix + name, Label: name, Entries: entries}, err
}

func (workspace *Workspace) Tree() ([]RepoTree, error) {
	if workspace.Store.Config().Project == nil {
		return []RepoTree{}, nil
	}
	project, err := workspace.openProjectDir()
	if err != nil {
		return nil, err
	}
	repos, err := home.Folders(project)
	if err != nil {
		return nil, err
	}
	trees := []RepoTree{}
	for _, name := range repos {
		repo, err := repoTree(name, filepath.Join(project, name))
		if err != nil {
			return nil, err
		}
		trees = append(trees, repo)
	}
	return trees, nil
}

func (workspace *Workspace) CreateRepo(name string) (RepoTree, error) {
	project, err := workspace.openProjectDir()
	if err != nil {
		return RepoTree{}, err
	}
	dir, err := home.CreateRepo(project, name)
	if err != nil {
		return RepoTree{}, err
	}
	return repoTree(name, dir)
}

func (workspace *Workspace) DeleteRepo(name string) error {
	project, err := workspace.openProjectDir()
	if err != nil {
		return err
	}
	return home.Delete("repo", project, name)
}

func (workspace *Workspace) repoDir(root string) (string, error) {
	name, isRepo := strings.CutPrefix(root, repoPrefix)
	if !isRepo {
		return "", apperr.Invalidf("%q is not a repo root.", root)
	}
	project, err := workspace.openProjectDir()
	if err != nil {
		return "", err
	}
	return home.Find("repo", project, name)
}

func (workspace *Workspace) CreateDoc(root, docPath string, kind tree.Kind) error {
	dir, err := workspace.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Create(dir, docPath, kind)
}

func (workspace *Workspace) MoveDoc(root, from, to string) error {
	dir, err := workspace.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Move(dir, from, to)
}

func (workspace *Workspace) DeleteDoc(root, docPath string) error {
	dir, err := workspace.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Remove(dir, docPath)
}

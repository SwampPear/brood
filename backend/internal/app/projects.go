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
)

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func (workspace *Workspace) Projects() ([]Project, error) {
	projects := []Project{}
	for _, known := range workspace.Store.Config().Projects {
		if info, err := os.Stat(known.Path); err == nil && info.IsDir() {
			projects = append(projects, Project{Name: known.Name, Path: known.Path})
		}
	}
	return projects, nil
}

func (workspace *Workspace) MigrateLegacyProjects(projectsHome string) error {
	if !workspace.Store.NeedsProjectMigration() {
		return nil
	}
	projectsHome = home.Real(projectsHome)
	names, err := home.Folders(projectsHome)
	if err != nil {
		return err
	}
	held := workspace.Store.Config()
	projects := held.Projects
	add := func(name, path string) {
		if !slices.ContainsFunc(projects, func(project config.ProjectFolder) bool { return project.Name == name }) {
			projects = append(projects, config.ProjectFolder{Name: name, Path: path})
		}
	}
	for _, name := range names {
		add(name, filepath.Join(projectsHome, name))
	}
	for _, name := range held.RecentProjects {
		if home.AssertName("project", name) == nil {
			add(name, filepath.Join(projectsHome, name))
		}
	}
	if held.Project != nil && home.AssertName("project", *held.Project) == nil {
		add(*held.Project, filepath.Join(projectsHome, *held.Project))
	}
	if slices.Equal(projects, held.Projects) {
		return nil
	}
	_, err = workspace.Store.Update(func(next *config.Config) error {
		next.Projects = projects
		return nil
	})
	return err
}

func (workspace *Workspace) projectDir(held config.Config, name string) (string, error) {
	known, isKnown := held.ProjectFolder(name)
	if !isKnown {
		return "", apperr.NotFoundf("There is no project named %s.", name)
	}
	info, err := os.Stat(known.Path)
	if errors.Is(err, os.ErrNotExist) {
		return "", apperr.NotFoundf("%s is no longer at %s.", name, known.Path)
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", apperr.Invalidf("%s is not a project folder.", name)
	}
	return known.Path, nil
}

func assertProjectNameFree(held config.Config, name string) error {
	if err := home.AssertName("project", name); err != nil {
		return err
	}
	if _, isKnown := held.ProjectFolder(name); isKnown {
		return apperr.Takenf("%s already exists.", name)
	}
	return nil
}

// CreateProject makes a project's folder in parent, with its .repos, and opens it. A folder already there is refused rather than adopted, and one made and then refused as a project is taken away again.
func (workspace *Workspace) CreateProject(name, parent string) (config.Config, error) {
	if parent == "" {
		return config.Config{}, apperr.Invalidf("A project needs a location.")
	}
	if !filepath.IsAbs(parent) {
		return config.Config{}, apperr.Invalidf("%q is not an absolute path.", parent)
	}
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return config.Config{}, apperr.NotFoundf("There is no folder at %s.", parent)
	}
	if err := assertProjectNameFree(workspace.Store.Config(), name); err != nil {
		return config.Config{}, err
	}
	dir, err := home.Create("project", parent, name)
	if err != nil {
		return config.Config{}, err
	}
	if err := os.Mkdir(filepath.Join(dir, home.ReposFolder), 0o755); err != nil {
		os.RemoveAll(dir)
		return config.Config{}, err
	}
	opened, err := workspace.LinkProject(dir)
	if err != nil {
		os.RemoveAll(dir)
	}
	return opened, err
}

func (workspace *Workspace) OpenProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		dir, err := workspace.projectDir(*next, name)
		if err != nil {
			return err
		}
		return open(next, name, dir)
	})
}

// within answers with path relative to parent when path is parent or inside it.
func within(parent, path string) (string, bool) {
	relative, err := filepath.Rel(parent, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return relative, true
}

// LinkProject opens a folder as a project where it stands, named after the folder; a folder already known is opened rather than added twice. Paths are compared with their links resolved, the way the folder dialog answers. A folder inside a known project, or holding one, is refused, since a project cannot hold another.
func (workspace *Workspace) LinkProject(path string) (config.Config, error) {
	if !filepath.IsAbs(path) {
		return config.Config{}, apperr.Invalidf("%q is not an absolute path.", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) {
		return config.Config{}, apperr.NotFoundf("There is no folder at %s.", path)
	}
	if err != nil {
		return config.Config{}, err
	}
	if info, err := os.Stat(resolved); err != nil {
		return config.Config{}, err
	} else if !info.IsDir() {
		return config.Config{}, apperr.Invalidf("%s is not a folder.", path)
	}
	return workspace.Store.Update(func(next *config.Config) error {
		for _, known := range next.Projects {
			if known.Path == resolved {
				return open(next, known.Name, resolved)
			}
			if _, inside := within(known.Path, resolved); inside {
				return apperr.Invalidf("%s is inside the project %s.", path, known.Name)
			}
			if _, holds := within(resolved, known.Path); holds {
				return apperr.Invalidf("%s holds the project %s.", path, known.Name)
			}
		}
		name := filepath.Base(resolved)
		if err := assertProjectNameFree(*next, name); err != nil {
			return err
		}
		next.Projects = append(next.Projects, config.ProjectFolder{Name: name, Path: resolved})
		return open(next, name, resolved)
	})
}

// RenameProject changes only the name brood knows a project by; its folder keeps its own name.
func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if from == to {
			return nil
		}
		if _, isKnown := next.ProjectFolder(from); !isKnown {
			return apperr.NotFoundf("There is no project named %s.", from)
		}
		if err := assertProjectNameFree(*next, to); err != nil {
			return err
		}
		for index := range next.Projects {
			if next.Projects[index].Name == from {
				next.Projects[index].Name = to
			}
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

// DeleteProject removes a project's folder, and also forgets a project whose folder went away outside the app, which would otherwise stay open in the config with no way to clear it.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, isKnown := next.ProjectFolder(name); !isKnown {
			return apperr.NotFoundf("There is no project named %s.", name)
		}
		dir, err := workspace.projectDir(*next, name)
		if err != nil && !isNotFound(err) {
			return err
		}
		if err == nil {
			moveRepoKeys(next, dir, "")
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
		next.Projects = slices.DeleteFunc(next.Projects, func(known config.ProjectFolder) bool { return known.Name == name })
		next.RecentProjects = without(next.RecentProjects, name)
		if next.Project == nil || *next.Project != name {
			return nil
		}
		next.Project = nil
		for _, recent := range next.RecentProjects {
			if dir, err := workspace.projectDir(*next, recent); err == nil {
				next.Project = &recent
				return home.Prepare(dir)
			}
		}
		return nil
	})
}

// moveRepoKeys files the open worktrees saved under one project folder under another, or forgets them when there is none.
func moveRepoKeys(next *config.Config, from, to string) {
	for key, open := range next.OpenWorktrees {
		repo, under := strings.CutPrefix(key, config.RepoKey(from, ""))
		if !under {
			continue
		}
		delete(next.OpenWorktrees, key)
		if to != "" {
			next.OpenWorktrees[config.RepoKey(to, repo)] = open
		}
	}
}

func (workspace *Workspace) ProjectDirOf(name string) (string, error) {
	return workspace.projectDir(workspace.Store.Config(), name)
}

func (workspace *Workspace) ProjectDir() (string, error) {
	held := workspace.Store.Config()
	if held.Project == nil {
		return "", apperr.NotFoundf("No project is open.")
	}
	return workspace.projectDir(held, *held.Project)
}

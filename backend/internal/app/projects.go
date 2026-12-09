package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// openProfileDir is the open profile's folder, which holds its projects.
// OpenProfileOf is the name of the profile open in held.
func OpenProfileOf(held config.Config) (string, error) {
	if held.Profile == nil {
		return "", apperr.NotFoundf("No profile is open.")
	}
	return *held.Profile, nil
}

func (workspace *Workspace) openProfileDir(held config.Config) (string, error) {
	profile, err := OpenProfileOf(held)
	if err != nil {
		return "", err
	}
	return workspace.profileDir(profile)
}

// Projects is the open profile's projects, the folders in its own that are brood projects; none when no profile is open.
func (workspace *Workspace) Projects() ([]Project, error) {
	profile, err := workspace.openProfileDir(workspace.Store.Config())
	if isNotFound(err) {
		return []Project{}, nil
	}
	if err != nil {
		return nil, err
	}
	names, err := home.Projects(profile)
	projects := []Project{}
	for _, name := range names {
		projects = append(projects, Project{Name: name, Path: filepath.Join(profile, name)})
	}
	return projects, err
}

func (workspace *Workspace) projectDir(held config.Config, name string) (string, error) {
	profile, err := OpenProfileOf(held)
	if err != nil {
		return "", err
	}
	return workspace.ProjectDirIn(profile, name)
}

// ProjectDirIn is a project's folder as one profile knows it, whichever profile is open.
func (workspace *Workspace) ProjectDirIn(profile, name string) (string, error) {
	profileDir, err := workspace.profileDir(profile)
	if err != nil {
		return "", err
	}
	dir, err := home.Find("project", profileDir, name)
	if err != nil {
		return "", err
	}
	return dir, home.AssertProject(dir)
}

// CreateProject makes a project's folder in the open profile's, with its .repos, and opens it.
func (workspace *Workspace) CreateProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		profile, err := workspace.openProfileDir(*next)
		if err != nil {
			return err
		}
		dir, err := home.Create("project", profile, name)
		if err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(dir, home.ReposFolder), 0o755); err != nil {
			return joinRemoving(err, dir)
		}
		if err := open(next, name, dir); err != nil {
			return joinRemoving(err, dir)
		}
		return nil
	})
}

func joinRemoving(err error, dir string) error {
	os.RemoveAll(dir)
	return err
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

// RenameProject renames a project's folder, and tells git where its checkouts went.
func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if from == to {
			return nil
		}
		dir, err := workspace.projectDir(*next, from)
		if err != nil {
			return err
		}
		target, err := folderFree("project", filepath.Dir(dir), to)
		if err != nil {
			return err
		}
		if err := moveFolder(next, dir, target, []string{"."}); err != nil {
			return err
		}
		if next.OpenProjects[*next.Profile] == from {
			next.OpenProjects[*next.Profile] = to
		}
		return nil
	})
}

// folderFree is where a folder of that name would go in parent, refused when one is already there.
func folderFree(what, parent, name string) (string, error) {
	_, err := home.Find(what, parent, name)
	if err == nil {
		return "", apperr.Takenf("%s already exists.", name)
	}
	if !isNotFound(err) {
		return "", err
	}
	return filepath.Join(parent, name), nil
}

// moveFolder moves a folder holding projects, each named by where it is in the folder, "." for the folder itself; what is saved for each repo goes with it, and git is told where each checkout went. When git cannot be told, the folder is put back where it was.
func moveFolder(next *config.Config, from, to string, projects []string) error {
	real := home.Real(from)
	if err := os.Rename(from, to); err != nil {
		return err
	}
	if err := relocate(real, to, projects); err != nil {
		realTo := home.Real(to)
		return errors.Join(err, os.Rename(to, from), relocate(realTo, from, projects))
	}
	for _, project := range projects {
		moveRepoKeys(next, filepath.Join(from, project), filepath.Join(to, project))
	}
	return nil
}

func relocate(from, to string, projects []string) error {
	for _, project := range projects {
		if err := worktree.Relocated(filepath.Join(from, project), filepath.Join(to, project)); err != nil {
			return err
		}
	}
	return nil
}

// DeleteProject removes a project's folder, or forgets it as the open project when its folder already went away outside the app, which would otherwise leave it open with no way to clear it.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		isOpen := next.OpenProject() != nil && *next.OpenProject() == name
		dir, err := workspace.projectDir(*next, name)
		switch {
		case err == nil:
			moveRepoKeys(next, dir, "")
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		case !isNotFound(err) || !isOpen:
			return err
		}
		if isOpen {
			workspace.openAnother(next)
		}
		return nil
	})
}

// openAnother opens the open profile's first project that opens, or none.
func (workspace *Workspace) openAnother(next *config.Config) {
	delete(next.OpenProjects, *next.Profile)
	profile, err := workspace.openProfileDir(*next)
	if err != nil {
		return
	}
	names, _ := home.Projects(profile)
	for _, name := range names {
		if open(next, name, filepath.Join(profile, name)) == nil {
			return
		}
	}
}

// moveRepoKeys files what is saved for each repo under one project folder under another, or forgets it when there is none.
func moveRepoKeys(next *config.Config, from, to string) {
	moveKeys(next.OpenWorktrees, from, to)
	moveKeys(next.Repos, from, to)
}

func moveKeys[Saved any](byRepo map[string]Saved, from, to string) {
	for key, saved := range byRepo {
		repo, under := strings.CutPrefix(key, config.RepoKey(from, ""))
		if !under {
			continue
		}
		delete(byRepo, key)
		if to != "" {
			byRepo[config.RepoKey(to, repo)] = saved
		}
	}
}

// renameKey files what is saved under one key under another, or forgets it when there is none.
func renameKey[Saved any](byRepo map[string]Saved, from, to string) {
	saved, isSaved := byRepo[from]
	delete(byRepo, from)
	if isSaved && to != "" {
		byRepo[to] = saved
	}
}

func (workspace *Workspace) ProjectDir() (string, error) {
	held := workspace.Store.Config()
	open := held.OpenProject()
	if open == nil {
		return "", apperr.NotFoundf("No project is open.")
	}
	return workspace.projectDir(held, *open)
}

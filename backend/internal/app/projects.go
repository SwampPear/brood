package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/git/worktree"
	"github.com/SwampPear/brood/backend/internal/home"
)

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Projects is every project folder brood has opened that is still there, by name; projects belong to no profile.
func (workspace *Workspace) Projects() ([]Project, error) {
	projects := []Project{}
	for _, folder := range workspace.Store.Config().ProjectFolders {
		if home.AssertProject(folder) == nil {
			projects = append(projects, Project{Name: filepath.Base(folder), Path: folder})
		}
	}
	slices.SortFunc(projects, func(one, other Project) int { return strings.Compare(one.Name, other.Name) })
	return projects, nil
}

func projectDir(held config.Config, name string) (string, error) {
	dir, isKnown := held.ProjectFolder(name)
	if !isKnown {
		return "", apperr.NotFoundf("There is no project named %s.", name)
	}
	return existingProject(name, dir)
}

func existingProject(name, dir string) (string, error) {
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return "", apperr.NotFoundf("%s is no longer at %s.", name, dir)
	}
	return dir, home.AssertProject(dir)
}

// assertNameFree refuses a name brood already knows a project by, unless for the folder itself: a project is named by its folder, and two of one name could not be told apart. A folder known but no longer a project, moved or removed outside the app, holds no name.
func assertNameFree(held config.Config, name, itself string) error {
	if known, isKnown := held.ProjectFolder(name); isKnown && known != itself && home.AssertProject(known) == nil {
		return apperr.Takenf("A project named %s is already at %s.", name, known)
	}
	return nil
}

// CreateProject makes a project's folder in parent, with its .repos, and opens it. A folder already there is refused rather than adopted.
func (workspace *Workspace) CreateProject(name, parent string) (config.Config, error) {
	if !filepath.IsAbs(parent) {
		return config.Config{}, apperr.Invalidf("A project needs a location, written as an absolute path.")
	}
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return config.Config{}, apperr.NotFoundf("There is no folder at %s.", parent)
	}
	return workspace.Store.Update(func(next *config.Config) error {
		if err := home.AssertName("project", name); err != nil {
			return err
		}
		if err := assertNameFree(*next, name, filepath.Join(home.Real(parent), name)); err != nil {
			return err
		}
		dir, err := home.Create("project", home.Real(parent), name)
		if err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(dir, home.ReposFolder), 0o755); err != nil {
			return errors.Join(err, os.RemoveAll(dir))
		}
		if err := open(next, dir); err != nil {
			return errors.Join(err, os.RemoveAll(dir))
		}
		return nil
	})
}

func (workspace *Workspace) OpenProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		dir, err := projectDir(*next, name)
		if err != nil {
			return err
		}
		return open(next, dir)
	})
}

// LinkProject opens a folder holding .repos as a project where it stands, named by the folder. Paths are compared with their links resolved, the way the folder dialog answers. A folder inside a known project, or holding one, is refused, since a project cannot hold another.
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
		for _, known := range next.ProjectFolders {
			if known == resolved || home.AssertProject(known) != nil {
				continue
			}
			if _, inside := worktree.Within(known, resolved); inside {
				return apperr.Invalidf("%s is inside the project %s.", path, filepath.Base(known))
			}
			if _, holds := worktree.Within(resolved, known); holds {
				return apperr.Invalidf("%s holds the project %s.", path, filepath.Base(known))
			}
		}
		if err := assertNameFree(*next, filepath.Base(resolved), resolved); err != nil {
			return err
		}
		return open(next, resolved)
	})
}

// RenameProject renames a project's folder where it stands, and tells git where its checkouts went.
func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if from == to {
			return nil
		}
		dir, err := projectDir(*next, from)
		if err != nil {
			return err
		}
		if err := home.AssertName("project", to); err != nil {
			return err
		}
		target := filepath.Join(filepath.Dir(dir), to)
		if err := assertFolderFree(dir, target); err != nil {
			return err
		}
		if err := assertNameFree(*next, to, dir); err != nil {
			return err
		}
		if err := moveFolder(next, dir, target); err != nil {
			return err
		}
		next.ProjectFolders = slices.DeleteFunc(forgetGoneNamed(next.ProjectFolders, to), func(folder string) bool { return folder == target })
		for index, folder := range next.ProjectFolders {
			if folder == dir {
				next.ProjectFolders[index] = target
			}
		}
		if next.OpenProject != nil && (*next.OpenProject == dir || !slices.Contains(next.ProjectFolders, *next.OpenProject)) {
			next.OpenProject = &target
		}
		return nil
	})
}

// assertFolderFree refuses a target a folder already stands at, unless it is the folder itself under another case on a disk that ignores case.
func assertFolderFree(dir, target string) error {
	there, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if itself, err := os.Lstat(dir); err == nil && os.SameFile(itself, there) {
		return nil
	}
	return apperr.Takenf("%s already exists.", filepath.Base(target))
}

// moveFolder moves a project's folder; what is saved for each repo goes with it, and git is told where each checkout went. When git cannot be told, the folder is put back where it was.
func moveFolder(next *config.Config, from, to string) error {
	real := home.Real(from)
	if err := os.Rename(from, to); err != nil {
		return err
	}
	if err := worktree.Relocated(real, to); err != nil {
		return errors.Join(err, os.Rename(to, from), worktree.Relocated(home.Real(to), from))
	}
	moveRepoKeys(next, from, to)
	return nil
}

// DeleteProject removes a project's folder, and forgets a project whose folder already went away outside the app, which would otherwise stay known with no way to clear it.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		dir, isKnown := next.ProjectFolder(name)
		if !isKnown {
			return apperr.NotFoundf("There is no project named %s.", name)
		}
		if _, err := os.Stat(dir); err == nil {
			if home.AssertProject(dir) == nil {
				if err := os.RemoveAll(dir); err != nil {
					return err
				}
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		moveRepoKeys(next, dir, "")
		next.ProjectFolders = slices.DeleteFunc(next.ProjectFolders, func(folder string) bool { return folder == dir })
		if next.OpenProject != nil && *next.OpenProject == dir {
			workspace.openAnother(next)
		}
		return nil
	})
}

// openAnother opens the most recently opened project that opens, or none.
func (workspace *Workspace) openAnother(next *config.Config) {
	next.OpenProject = nil
	for _, folder := range slices.Clone(next.ProjectFolders) {
		if open(next, folder) == nil {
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

// ProjectDirOf is a known project's folder, whether or not it is the open one.
func (workspace *Workspace) ProjectDirOf(name string) (string, error) {
	return projectDir(workspace.Store.Config(), name)
}

func (workspace *Workspace) ProjectDir() (string, error) {
	held := workspace.Store.Config()
	if held.OpenProject == nil {
		return "", apperr.NotFoundf("No project is open.")
	}
	return existingProject(filepath.Base(*held.OpenProject), *held.OpenProject)
}

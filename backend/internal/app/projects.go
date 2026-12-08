package app

import (
	"errors"
	"fmt"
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
	// Linked is a folder brood opens where it stands rather than one in the home.
	Linked bool `json:"linked"`
}

func (workspace *Workspace) Projects() ([]Project, error) {
	held := workspace.Store.Config()
	names, err := home.Folders(workspace.HomeDir)
	projects := []Project{}
	for _, name := range names {
		// A home folder made on disk under a linked project's name is shadowed by it, the way projectDir answers.
		if _, isLinked := held.LinkedProject(name); !isLinked {
			projects = append(projects, Project{Name: name, Path: filepath.Join(workspace.HomeDir, name)})
		}
	}
	for _, linked := range held.LinkedProjects {
		if info, err := os.Stat(linked.Path); err == nil && info.IsDir() {
			projects = append(projects, Project{Name: linked.Name, Path: linked.Path, Linked: true})
		}
	}
	return projects, err
}

// projectDir answers for a linked project with its own folder and for any other with its folder in the home.
func (workspace *Workspace) projectDir(held config.Config, name string) (string, error) {
	linked, isLinked := held.LinkedProject(name)
	if !isLinked {
		return home.Find("project", workspace.HomeDir, name)
	}
	if info, err := os.Stat(linked.Path); err != nil || !info.IsDir() {
		return "", apperr.NotFoundf("%s is no longer at %s.", name, linked.Path)
	}
	return linked.Path, nil
}

func assertNotLinked(held config.Config, name string) error {
	if _, isLinked := held.LinkedProject(name); isLinked {
		return apperr.Takenf("%s already exists.", name)
	}
	return nil
}

func (workspace *Workspace) assertProjectNameFree(held config.Config, name string) error {
	if err := assertNotLinked(held, name); err != nil {
		return err
	}
	_, err := home.Find("project", workspace.HomeDir, name)
	switch {
	case err == nil:
		return apperr.Takenf("%s already exists.", name)
	case isNotFound(err):
		return nil
	default:
		return err
	}
}

// CreateProjectIn makes a project's folder in parent and links it; a parent that is the projects home, or none, makes a home project. A folder already there is refused rather than adopted, and one made and then refused as a link is taken away again.
func (workspace *Workspace) CreateProjectIn(name, parent string) (config.Config, error) {
	if parent == "" || home.Real(parent) == home.Real(workspace.HomeDir) {
		return workspace.CreateProject(name)
	}
	if !filepath.IsAbs(parent) {
		return config.Config{}, apperr.Invalidf("%q is not an absolute path.", parent)
	}
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return config.Config{}, apperr.NotFoundf("There is no folder at %s.", parent)
	}
	if err := workspace.assertProjectNameFree(workspace.Store.Config(), name); err != nil {
		return config.Config{}, err
	}
	dir, err := home.Create("project", parent, name)
	if err != nil {
		return config.Config{}, err
	}
	linked, err := workspace.LinkProject(dir)
	if err != nil {
		os.RemoveAll(dir)
	}
	return linked, err
}

func (workspace *Workspace) CreateProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if err := assertNotLinked(*next, name); err != nil {
			return err
		}
		dir, err := home.Create("project", workspace.HomeDir, name)
		if err != nil {
			return err
		}
		return open(next, name, dir)
	})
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

// LinkProject opens a folder as a project where it stands, named after the folder; a folder already known, linked or in the home, is opened rather than linked twice. Paths are compared with their links resolved, the way the folder dialog answers. The home, a folder holding it and a folder inside a home project are refused, since each is or holds a project of the home's.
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
	homeDir, err := filepath.EvalSymlinks(workspace.HomeDir)
	if err != nil {
		return config.Config{}, err
	}
	return workspace.Store.Update(func(next *config.Config) error {
		if relative, inHome := within(homeDir, resolved); inHome {
			project, _, nested := strings.Cut(relative, string(filepath.Separator))
			switch {
			case relative == ".":
				return apperr.Invalidf("%s is the projects home, not a project.", path)
			case nested:
				return apperr.Invalidf("%s is inside the project %s.", path, project)
			}
			dir, err := home.Find("project", workspace.HomeDir, project)
			if err != nil {
				return err
			}
			return open(next, project, dir)
		}
		if _, holdsHome := within(resolved, homeDir); holdsHome {
			return apperr.Invalidf("%s holds the projects home.", path)
		}
		for _, linked := range next.LinkedProjects {
			if linked.Path == resolved {
				return open(next, linked.Name, resolved)
			}
		}
		name := filepath.Base(resolved)
		if err := home.AssertName("project", name); err != nil {
			return err
		}
		if err := workspace.assertProjectNameFree(*next, name); err != nil {
			return err
		}
		next.LinkedProjects = append(next.LinkedProjects, config.LinkedProject{Name: name, Path: resolved})
		return open(next, name, resolved)
	})
}

// renameLinked changes only the name brood knows a linked project by; its folder keeps its own name.
func (workspace *Workspace) renameLinked(next *config.Config, from, to string) error {
	if err := home.AssertName("project", to); err != nil {
		return err
	}
	if err := workspace.assertProjectNameFree(*next, to); err != nil {
		return err
	}
	for index := range next.LinkedProjects {
		if next.LinkedProjects[index].Name == from {
			next.LinkedProjects[index].Name = to
		}
	}
	return nil
}

// RenameProject moves a home project's folder, then mends every worktree inside it, which records the old absolute paths. The rename is done and saved by then, so a repair git refuses is reported rather than undoing it.
func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	var links home.GitLinks
	var movedFrom, movedTo string
	renamed, err := workspace.Store.Update(func(next *config.Config) error {
		if from == to {
			return nil
		}
		if _, isLinked := next.LinkedProject(from); isLinked {
			if err := workspace.renameLinked(next, from, to); err != nil {
				return err
			}
		} else {
			if err := assertNotLinked(*next, to); err != nil {
				return err
			}
			fromDir, toDir := filepath.Join(workspace.HomeDir, from), filepath.Join(workspace.HomeDir, to)
			links, movedFrom = home.ReadGitLinks(home.Checkouts(fromDir)), home.Real(fromDir)
			if err := home.Rename("project", workspace.HomeDir, from, to); err != nil {
				return err
			}
			movedTo = home.Real(toDir)
			moveRepoKeys(next, fromDir, toDir)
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
	if err == nil && movedTo != "" {
		reportRepairs(to, links.Repair(home.MovedProject(movedFrom, movedTo)))
	}
	return renamed, err
}

// reportRepairs says on stderr that worktrees were left unmended: what moved them is done and saved, and refusing the request now would leave the page naming folders that are gone.
func reportRepairs(project string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "brood: %s moved, but git could not repair every worktree in it: %v\n", project, err)
	}
}

// DeleteProject removes a project's folder, a linked one's where it stands, and also forgets a project whose folder went away outside the app, which would otherwise stay open in the config with no way to clear it.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		dir, dirErr := workspace.projectDir(*next, name)
		if dirErr == nil {
			moveRepoKeys(next, dir, "")
		}
		if _, isLinked := next.LinkedProject(name); isLinked {
			if dirErr == nil {
				if err := os.RemoveAll(dir); err != nil {
					return err
				}
			}
			next.LinkedProjects = slices.DeleteFunc(next.LinkedProjects, func(linked config.LinkedProject) bool { return linked.Name == name })
		} else {
			err := home.Delete("project", workspace.HomeDir, name)
			remembered := slices.Contains(next.RecentProjects, name) || (next.Project != nil && *next.Project == name)
			if err != nil && !(isNotFound(err) && remembered) {
				return err
			}
		}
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

// laidOutProject is the open project's folder, a home project's repos first moved into .repos if they are not there yet. A linked project is the user's folder and is read as it stands.
func (workspace *Workspace) laidOutProject() (string, error) {
	held := workspace.Store.Config()
	project, err := workspace.ProjectDir()
	if err != nil {
		return "", err
	}
	if _, isLinked := held.LinkedProject(*held.Project); isLinked {
		return project, nil
	}
	workspace.layingOut.Lock()
	defer workspace.layingOut.Unlock()
	repairs, err := home.LayOut(project)
	reportRepairs(*held.Project, repairs)
	return project, err
}

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// A project brood has opened, named for its folder.
type Project struct {
	Name   string `json:"name"`
	Folder string `json:"folder"` // its identity: two projects can share a name
}

// The projects brood has opened, most recent first, and the open one's folder. Every user shares them.
type Projects struct {
	Open     *string   `json:"open"`
	Projects []Project `json:"projects"`
}

// A project to open or delete, named by its folder.
type ProjectFolder struct {
	Folder string `json:"folder"`
}

// A project to make in the parent folder.
type NewProject struct {
	Name   string `json:"name"`
	Parent string `json:"parent"`
}

// A project to rename.
type ProjectRename struct {
	Folder string `json:"folder"`
	Name   string `json:"name"`
}

// Returns the projects brood has opened.
func (a *App) Projects(_ users.User, _ struct{}) (Projects, error) {
	return projectsOf(a.state.Config()), nil
}

// Opens the project in the folder, first among the ones opened.
func (a *App) OpenProject(_ users.User, opened ProjectFolder) (Projects, error) {
	if !filepath.IsAbs(opened.Folder) {
		return Projects{}, fmt.Errorf("%s is not an absolute path", opened.Folder)
	}

	return a.openProjectFolder(filepath.Clean(opened.Folder))
}

// Makes a project's folder in the parent, with its .repos, and opens it. A folder already there is refused, not adopted.
func (a *App) CreateProject(_ users.User, made NewProject) (Projects, error) {
	// find the parent folder
	if !filepath.IsAbs(made.Parent) {
		return Projects{}, errors.New("a project needs a location, written as an absolute path")
	}
	if info, err := os.Stat(made.Parent); err != nil || !info.IsDir() {
		return Projects{}, failure.NotFound("there is no folder at %s", made.Parent)
	}
	parent, err := filepath.EvalSymlinks(made.Parent)
	if err != nil {
		return Projects{}, err
	}

	// make the project and open it
	folder, err := project.Create(parent, strings.TrimSpace(made.Name))
	if err != nil {
		return Projects{}, err
	}

	return a.openProjectFolder(folder)
}

// Renames a project's folder where it stands, and keeps the project's place among the ones opened. Its shells follow it.
func (a *App) RenameProject(_ users.User, renamed ProjectRename) (Projects, error) {
	// check the name
	name := strings.TrimSpace(renamed.Name)
	if err := project.CheckName(name); err != nil {
		return Projects{}, err
	}
	from := renamed.Folder
	to := filepath.Join(filepath.Dir(from), name)

	// move the folder, then what the config keeps of it
	config, err := a.state.Update(func(config *state.Config) error {
		if !slices.Contains(config.ProjectFolders, from) {
			return failure.NotFound("there is no project at %s", from)
		}
		if to == from {
			return nil
		}
		if err := project.Move(from, to); err != nil {
			return err
		}
		moveProjectFolder(config, from, to)
		a.shells.ProjectMoved(from, to)
		a.runner.ProjectMoved(from, to)
		a.automations.ProjectMoved(from, to)

		return nil
	})

	return a.projectsAfter(config, err)
}

// Deletes a project's folder with every repo in it, ends its shells, and forgets the project. One whose folder is already gone is only forgotten. When it was the open project, the most recent one that still opens takes its place.
func (a *App) DeleteProject(_ users.User, deleted ProjectFolder) (Projects, error) {
	folder := deleted.Folder
	config, err := a.state.Update(func(config *state.Config) error {
		// let its runs go unlogged, end its shells and delete the folder
		if !slices.Contains(config.ProjectFolders, folder) {
			return failure.NotFound("there is no project at %s", folder)
		}
		a.automations.ForgetProject(folder)
		a.runner.ForgetProject(folder)
		a.shells.FinishProject(folder)
		if err := project.Delete(folder); err != nil {
			return err
		}

		// forget the project
		config.ForgetProjectRepos(folder)
		config.ProjectFolders = slices.DeleteFunc(config.ProjectFolders, func(one string) bool { return one == folder })

		// open the next one
		if config.OpenProject != nil && *config.OpenProject == folder {
			config.OpenProject = firstProject(config.ProjectFolders)
		}

		return nil
	})

	return a.projectsAfter(config, err)
}

// Opens the project in the folder, first among the ones opened.
func (a *App) openProjectFolder(folder string) (Projects, error) {
	// check it is a project
	if err := project.Check(folder); err != nil {
		return Projects{}, err
	}

	// list it first and open it
	config, err := a.state.Update(func(config *state.Config) error {
		others := slices.DeleteFunc(config.ProjectFolders, func(one string) bool { return one == folder })
		config.ProjectFolders = append([]string{folder}, others...)
		config.OpenProject = &folder

		return nil
	})

	return a.projectsAfter(config, err)
}

// Returns the projects the config lists after a change to them, which failed with the error or was made. Once it is made, brood watches the project that is now open.
func (a *App) projectsAfter(config state.Config, err error) (Projects, error) {
	if err == nil {
		err = a.watchOpenProject(config)
	}

	return projectsOf(config), err
}

// Returns the projects the config lists.
func projectsOf(config state.Config) Projects {
	projects := Projects{Open: config.OpenProject, Projects: []Project{}}
	for _, folder := range config.ProjectFolders {
		projects.Projects = append(projects.Projects, Project{Name: filepath.Base(folder), Folder: folder})
	}

	return projects
}

// Writes a project's new folder over its old one wherever the config keeps it.
func moveProjectFolder(config *state.Config, from, to string) {
	// move its repos' settings
	config.MoveProjectRepos(from, to)

	// keep its place among the ones opened
	config.ProjectFolders = slices.DeleteFunc(config.ProjectFolders, func(one string) bool { return one == to })
	for i, folder := range config.ProjectFolders {
		if folder == from {
			config.ProjectFolders[i] = to
		}
	}

	// keep it open when it was
	if config.OpenProject != nil && *config.OpenProject == from {
		config.OpenProject = &to
	}
}

// Returns the first of the folders that is still a project, or none.
func firstProject(folders []string) *string {
	for _, folder := range folders {
		if project.Check(folder) == nil {
			return &folder
		}
	}

	return nil
}

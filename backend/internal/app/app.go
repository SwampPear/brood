// Package app is what one running server holds, the projects home and the config, and every change that has to keep the two in step.
package app

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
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

var (
	hexColor  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	themeName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func assertLooks(profile config.Profile) error {
	if !hexColor.MatchString(profile.Color) {
		return apperr.Invalidf("%q is not a colour written as #rrggbb.", profile.Color)
	}
	if !themeName.MatchString(profile.Theme) {
		return apperr.Invalidf("%q is not a theme name.", profile.Theme)
	}
	return nil
}

func (workspace *Workspace) CreateProfile(profile config.Profile) (config.Config, error) {
	profile = profile.WithDefaults()
	return workspace.Store.Update(func(next *config.Config) error {
		if err := home.AssertName("profile", profile.Name); err != nil {
			return err
		}
		if err := assertLooks(profile); err != nil {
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

type ProfileChanges struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
	Theme *string `json:"theme"`
	// An empty line puts that agent back on its default.
	AgentCommands map[string]string `json:"agentCommands"`
}

func apply(field *string, change *string) {
	if change != nil {
		*field = *change
	}
}

func applyAgentCommands(commands map[string]string, changes map[string]string) error {
	for id, line := range changes {
		if _, known := config.AgentByID(id); !known {
			return apperr.Invalidf("There is no agent named %s.", id)
		}
		if line = strings.TrimSpace(line); line == "" {
			delete(commands, id)
		} else {
			commands[id] = line
		}
	}
	return nil
}

func (workspace *Workspace) UpdateProfile(from string, changes ProfileChanges) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		index := slices.IndexFunc(next.Profiles, func(known config.Profile) bool { return known.Name == from })
		if index < 0 {
			return apperr.NotFoundf("There is no profile named %s.", from)
		}
		profile := next.Profiles[index]
		apply(&profile.Name, changes.Name)
		apply(&profile.Color, changes.Color)
		apply(&profile.Theme, changes.Theme)
		if err := applyAgentCommands(profile.AgentCommands, changes.AgentCommands); err != nil {
			return err
		}
		if err := home.AssertName("profile", profile.Name); err != nil {
			return err
		}
		if err := assertLooks(profile); err != nil {
			return err
		}
		if profile.Name != from && next.HasProfile(profile.Name) {
			return apperr.Takenf("%s already exists.", profile.Name)
		}
		next.Profiles[index] = profile
		if next.Profile != nil && *next.Profile == from {
			next.Profile = &profile.Name
		}
		return nil
	})
}

// DeleteAllData forgets every profile and project, then removes the project folders; the config goes first so a removal that fails partway never leaves it naming a project that is gone. Only the folders brood lists are removed, never anything else in the home, and the user's settings.json stays.
func (workspace *Workspace) DeleteAllData() (config.Config, error) {
	emptied, err := workspace.Store.Update(func(next *config.Config) error {
		*next = config.Default()
		return nil
	})
	if err != nil {
		return config.Config{}, err
	}
	projects, err := home.Folders(workspace.HomeDir)
	if err != nil {
		return config.Config{}, err
	}
	for _, project := range projects {
		if err := os.RemoveAll(filepath.Join(workspace.HomeDir, project)); err != nil {
			return config.Config{}, err
		}
	}
	return emptied, nil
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

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Linked is a folder brood opens where it stands and only forgets on delete.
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
		projects = append(projects, Project{Name: linked.Name, Path: linked.Path, Linked: true})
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

func (workspace *Workspace) CreateProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if err := assertNotLinked(*next, name); err != nil {
			return err
		}
		if _, err := home.Create("project", workspace.HomeDir, name); err != nil {
			return err
		}
		open(next, name)
		return nil
	})
}

func (workspace *Workspace) OpenProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, err := workspace.projectDir(*next, name); err != nil {
			return err
		}
		open(next, name)
		return nil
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

// LinkProject opens a folder as a project where it stands, named after the folder; a folder already known, linked or in the home, is opened rather than linked twice. Paths are compared with their links resolved, the way the folder dialog answers. The home, a folder holding it and a folder inside a home project are refused, since brood removes those itself.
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
			if _, err := home.Find("project", workspace.HomeDir, project); err != nil {
				return err
			}
			open(next, project)
			return nil
		}
		if _, holdsHome := within(resolved, homeDir); holdsHome {
			return apperr.Invalidf("%s holds the projects home.", path)
		}
		for _, linked := range next.LinkedProjects {
			if linked.Path == resolved {
				open(next, linked.Name)
				return nil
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
		open(next, name)
		return nil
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

func (workspace *Workspace) RenameProject(from, to string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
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
			if err := home.Rename("project", workspace.HomeDir, from, to); err != nil {
				return err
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

// DeleteProject also forgets a project whose folder went away outside the app, which would otherwise stay open in the config with no way to clear it. A linked project is only forgotten: its folder is the user's and stays where it is.
func (workspace *Workspace) DeleteProject(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, isLinked := next.LinkedProject(name); isLinked {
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
			if _, err := workspace.projectDir(*next, recent); err == nil {
				next.Project = &recent
				return nil
			}
		}
		return nil
	})
}

func (workspace *Workspace) ProjectDirOf(name string) (string, error) {
	return workspace.projectDir(workspace.Store.Config(), name)
}

// AgentCommand is the line a new shell of this agent is handed, the open profile's own or the default; an empty agent is a plain shell and is handed nothing.
func (workspace *Workspace) AgentCommand(agentID string) (string, error) {
	if agentID == "" {
		return "", nil
	}
	agent, known := config.AgentByID(agentID)
	if !known {
		return "", apperr.NotFoundf("There is no agent named %s.", agentID)
	}
	held := workspace.Store.Config()
	for _, profile := range held.Profiles {
		if held.Profile != nil && profile.Name == *held.Profile {
			if line, written := profile.AgentCommands[agentID]; written {
				return line, nil
			}
		}
	}
	return agent.DefaultCommand, nil
}

func (workspace *Workspace) ProjectDir() (string, error) {
	held := workspace.Store.Config()
	if held.Project == nil {
		return "", apperr.NotFoundf("No project is open.")
	}
	return workspace.projectDir(held, *held.Project)
}

func repoTree(name, dir string) (RepoTree, error) {
	entries, err := tree.Read(dir)
	return RepoTree{Root: repoPrefix + name, Label: name, Entries: entries}, err
}

func (workspace *Workspace) Tree() ([]RepoTree, error) {
	if workspace.Store.Config().Project == nil {
		return []RepoTree{}, nil
	}
	docs, err := workspace.openDocs()
	if err != nil {
		return nil, err
	}
	return docs.Tree()
}

func (workspace *Workspace) CreateRepo(name string) (RepoTree, error) {
	project, err := workspace.ProjectDir()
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
	project, err := workspace.ProjectDir()
	if err != nil {
		return err
	}
	return home.Delete("repo", project, name)
}

func (workspace *Workspace) openDocs() (Docs, error) {
	dir, err := workspace.ProjectDir()
	return Docs{dir: dir}, err
}

// DocsOf is one project's repos and their documents, whether or not it is the project open in the app.
func (workspace *Workspace) DocsOf(project string) (Docs, error) {
	dir, err := workspace.ProjectDirOf(project)
	return Docs{dir: dir}, err
}

func (workspace *Workspace) CreateDoc(root, docPath string, kind tree.Kind) error {
	docs, err := workspace.openDocs()
	if err != nil {
		return err
	}
	return docs.CreateDoc(root, docPath, kind)
}

func (workspace *Workspace) MoveDoc(root, from, to string) error {
	docs, err := workspace.openDocs()
	if err != nil {
		return err
	}
	return docs.MoveDoc(root, from, to)
}

func (workspace *Workspace) DeleteDoc(root, docPath string) error {
	docs, err := workspace.openDocs()
	if err != nil {
		return err
	}
	return docs.DeleteDoc(root, docPath)
}

type Docs struct {
	dir string
}

func (docs Docs) Tree() ([]RepoTree, error) {
	repos, err := home.Folders(docs.dir)
	if err != nil {
		return nil, err
	}
	trees := []RepoTree{}
	for _, name := range repos {
		repo, err := repoTree(name, filepath.Join(docs.dir, name))
		if err != nil {
			return nil, err
		}
		trees = append(trees, repo)
	}
	return trees, nil
}

func (docs Docs) repoDir(root string) (string, error) {
	name, isRepo := strings.CutPrefix(root, repoPrefix)
	if !isRepo {
		return "", apperr.Invalidf("%q is not a repo root.", root)
	}
	return home.Find("repo", docs.dir, name)
}

func (docs Docs) CreateDoc(root, docPath string, kind tree.Kind) error {
	dir, err := docs.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Create(dir, docPath, kind)
}

func (docs Docs) MoveDoc(root, from, to string) error {
	dir, err := docs.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Move(dir, from, to)
}

func (docs Docs) DeleteDoc(root, docPath string) error {
	dir, err := docs.repoDir(root)
	if err != nil {
		return err
	}
	return tree.Remove(dir, docPath)
}

func (docs Docs) ReadDoc(root, docPath string) (string, error) {
	dir, err := docs.repoDir(root)
	if err != nil {
		return "", err
	}
	return tree.ReadText(dir, docPath)
}

func (docs Docs) WriteDoc(root, docPath, text string) error {
	dir, err := docs.repoDir(root)
	if err != nil {
		return err
	}
	return tree.WriteText(dir, docPath, text)
}

type DocMatch struct {
	Root string
	tree.Match
}

// SearchDocs looks through one repo, or through every repo when root is empty, stopping at limit matches.
func (docs Docs) SearchDocs(root, query string, limit int) ([]DocMatch, error) {
	if strings.TrimSpace(query) == "" {
		return nil, apperr.Invalidf("Say what to search for.")
	}
	roots := []string{root}
	if root == "" {
		trees, err := docs.Tree()
		if err != nil {
			return nil, err
		}
		roots = []string{}
		for _, repo := range trees {
			roots = append(roots, repo.Root)
		}
	}
	found := []DocMatch{}
	for _, each := range roots {
		dir, err := docs.repoDir(each)
		if err != nil {
			return nil, err
		}
		matches, err := tree.Search(dir, query, limit-len(found))
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			found = append(found, DocMatch{Root: each, Match: match})
		}
		if len(found) == limit {
			break
		}
	}
	return found, nil
}

// Repos are the repos a project folder holds, by name, whether or not it is the open project.
func (workspace *Workspace) Repos(projectDir string) ([]string, error) {
	return home.Folders(projectDir)
}

// OpenText and SaveText are the editor's, with stricter rules than an agent's ReadDoc and WriteDoc: only a regular UTF-8 file opens, and a save never makes a file, so one in flight when its file was moved or deleted cannot bring it back.
func (docs Docs) OpenText(root, docPath string) (string, error) {
	dir, err := docs.repoDir(root)
	if err != nil {
		return "", err
	}
	return tree.ReadFile(dir, docPath)
}

func (docs Docs) SaveText(root, docPath, text string) error {
	dir, err := docs.repoDir(root)
	if err != nil {
		return err
	}
	return tree.WriteFile(dir, docPath, text)
}

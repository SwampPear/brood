// Package app is what one running server holds, the projects home and the config, and every change that has to keep the two in step.
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/tree"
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

type RepoTree struct {
	Root    string       `json:"root"`
	Label   string       `json:"label,omitempty"`
	Entries []tree.Entry `json:"entries"`
	// Changes and Ignored are a repository's, by path; a folder of no repository has neither.
	Changes map[string]git.Change `json:"changes,omitempty"`
	Ignored []string              `json:"ignored,omitempty"`
	// Branch is what a repository's open checkout is on, empty when its HEAD is detached; a folder of no repository has none.
	Branch *string `json:"branch,omitempty"`
}

const (
	repoPrefix  = "repo:"
	ProjectRoot = "project"
)

func RepoRoot(name string) string {
	return repoPrefix + name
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
	return workspace.forgetProjectsThenRemoveThem(func(next *config.Config) error {
		*next = config.Default()
		return nil
	})
}

// DeleteProfile forgets the profile and opens the next one, then removes every project in the home: projects belong to no one profile, so the ones it worked on are everyone's. Linked folders are forgotten and kept, as DeleteAllData keeps them.
func (workspace *Workspace) DeleteProfile(name string) (config.Config, error) {
	return workspace.forgetProjectsThenRemoveThem(func(next *config.Config) error {
		index := slices.IndexFunc(next.Profiles, func(known config.Profile) bool { return known.Name == name })
		if index < 0 {
			return apperr.NotFoundf("There is no profile named %s.", name)
		}
		profiles := slices.Delete(next.Profiles, index, index+1)
		*next = config.Default()
		next.Profiles = profiles
		if len(profiles) > 0 {
			next.Profile = &profiles[0].Name
		}
		return nil
	})
}

func (workspace *Workspace) forgetProjectsThenRemoveThem(forget func(next *config.Config) error) (config.Config, error) {
	forgotten, err := workspace.Store.Update(forget)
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
	return forgotten, nil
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

// moveRepoKeys files the open checkouts saved under one project folder under another, or forgets them when there is none.
func moveRepoKeys(next *config.Config, from, to string) {
	for key, checkout := range next.RepoCheckouts {
		repo, under := strings.CutPrefix(key, config.RepoKey(from, ""))
		if !under {
			continue
		}
		delete(next.RepoCheckouts, key)
		if to != "" {
			next.RepoCheckouts[config.RepoKey(to, repo)] = checkout
		}
	}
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

// repoTree is a checkout's files as git sees them: each change marked, each ignored file listed to be drawn faintly, and each ignored folder left out unread, since node_modules and the like are no one's notes. A .git that git cannot read is no repository to report on, and the files are still shown.
func repoTree(name, dir string) (RepoTree, error) {
	repo := RepoTree{Root: repoPrefix + name, Label: name}
	ignoredFolders := map[string]bool{}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		status, err := git.StatusOf(dir)
		repo.Changes = status.Changes
		if err == nil {
			repo.Branch = &status.Branch
		}
		for _, path := range status.Ignored {
			if folder, isFolder := strings.CutSuffix(path, "/"); isFolder {
				ignoredFolders[folder] = true
			} else {
				repo.Ignored = append(repo.Ignored, path)
			}
		}
	}
	entries, err := tree.ReadWithout(dir, func(folder string) bool { return ignoredFolders[folder] })
	repo.Entries = entries
	return repo, err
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

func (workspace *Workspace) Tree() ([]RepoTree, error) {
	held := workspace.Store.Config()
	if held.Project == nil {
		return []RepoTree{}, nil
	}
	docs, err := workspace.openDocs()
	if err != nil {
		return nil, err
	}
	return docs.Tree()
}

// Watched is the open project's folder and each repo's checkout by root, read as they stand: nothing is laid out for the asking. No project open, or its folder gone, is nothing to watch.
func (workspace *Workspace) Watched() (string, map[string]string) {
	checkouts := map[string]string{}
	project, err := workspace.ProjectDir()
	if err != nil {
		return "", checkouts
	}
	held := workspace.Store.Config()
	repos, _ := home.Repos(project)
	for _, name := range repos {
		if checkout, err := checkoutOf(held, project, name); err == nil {
			checkouts[repoPrefix+name] = checkout
		}
	}
	return project, checkouts
}

func (workspace *Workspace) CreateRepo(request RepoCreate) (RepoTree, error) {
	if err := request.assertComplete(); err != nil {
		return RepoTree{}, err
	}
	project, err := workspace.laidOutProject()
	if err != nil {
		return RepoTree{}, err
	}
	if request.Git == GitLocal || request.Git == GitRemote {
		if err := assertIdentity(project); err != nil {
			return RepoTree{}, err
		}
	}
	checkout, err := home.CreateRepo(project, request.Name)
	if err != nil {
		return RepoTree{}, err
	}
	if err := fillRepo(project, checkout, request); err != nil {
		return RepoTree{}, errors.Join(err, home.DeleteRepo(project, request.Name))
	}
	return repoTree(request.Name, checkout)
}

func (workspace *Workspace) DeleteRepo(name string) error {
	project, err := workspace.laidOutProject()
	if err != nil {
		return err
	}
	_, err = workspace.Store.Update(func(next *config.Config) error {
		if err := home.DeleteRepo(project, name); err != nil {
			return err
		}
		delete(next.RepoCheckouts, config.RepoKey(project, name))
		return nil
	})
	return err
}

// openDocs is the open project's documents, its folder laid out first.
func (workspace *Workspace) openDocs() (Docs, error) {
	dir, err := workspace.laidOutProject()
	return Docs{held: workspace.Store.Config(), dir: dir}, err
}

// DocsOf is one project's roots and their documents, whether or not it is the project open in the app.
func (workspace *Workspace) DocsOf(project string) (Docs, error) {
	held := workspace.Store.Config()
	dir, err := workspace.projectDir(held, project)
	return Docs{held: held, dir: dir}, err
}

// RootDirOf is a root's folder in the named project, open or not, read as it stands.
func (workspace *Workspace) RootDirOf(project, root string) (string, error) {
	docs, err := workspace.DocsOf(project)
	if err != nil {
		return "", err
	}
	return docs.rootDir(root)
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

// Docs is one project's roots: its own notes where it keeps any, and each repo at the checkout it is open on.
type Docs struct {
	held config.Config
	dir  string
}

func (docs Docs) Tree() ([]RepoTree, error) {
	trees := []RepoTree{}
	if home.Layered(docs.dir) {
		entries, err := tree.Read(docs.dir)
		if err != nil {
			return nil, err
		}
		trees = append(trees, RepoTree{Root: ProjectRoot, Entries: entries})
	}
	repos, err := home.Repos(docs.dir)
	if err != nil {
		return nil, err
	}
	for _, name := range repos {
		checkout, err := checkoutOf(docs.held, docs.dir, name)
		if err != nil {
			return nil, err
		}
		repo, err := repoTree(name, checkout)
		if err != nil {
			return nil, err
		}
		trees = append(trees, repo)
	}
	return trees, nil
}

func (docs Docs) rootDir(root string) (string, error) {
	if root == ProjectRoot {
		if !home.Layered(docs.dir) {
			return "", apperr.NotFoundf("This project keeps no notes of its own: its top-level folders are its repos.")
		}
		return docs.dir, nil
	}
	name, isRepo := strings.CutPrefix(root, repoPrefix)
	if !isRepo {
		return "", apperr.Invalidf("%q is neither the project nor a repo.", root)
	}
	return checkoutOf(docs.held, docs.dir, name)
}

func (docs Docs) CreateDoc(root, docPath string, kind tree.Kind) error {
	dir, err := docs.rootDir(root)
	if err != nil {
		return err
	}
	return tree.Create(dir, docPath, kind)
}

func (docs Docs) MoveDoc(root, from, to string) error {
	dir, err := docs.rootDir(root)
	if err != nil {
		return err
	}
	return tree.Move(dir, from, to)
}

func (docs Docs) DeleteDoc(root, docPath string) error {
	dir, err := docs.rootDir(root)
	if err != nil {
		return err
	}
	return tree.Remove(dir, docPath)
}

func (docs Docs) ReadDoc(root, docPath string) (string, error) {
	dir, err := docs.rootDir(root)
	if err != nil {
		return "", err
	}
	return tree.ReadText(dir, docPath)
}

func (docs Docs) WriteDoc(root, docPath, text string) error {
	dir, err := docs.rootDir(root)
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
		dir, err := docs.rootDir(each)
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
	return home.Repos(projectDir)
}

// OpenText and SaveText are the editor's, with stricter rules than an agent's ReadDoc and WriteDoc: only a regular UTF-8 file opens, and a save never makes a file, so one in flight when its file was moved or deleted cannot bring it back.
func (docs Docs) OpenText(root, docPath string) (string, error) {
	dir, err := docs.rootDir(root)
	if err != nil {
		return "", err
	}
	return tree.ReadFile(dir, docPath)
}

func (docs Docs) SaveText(root, docPath, text string) error {
	dir, err := docs.rootDir(root)
	if err != nil {
		return err
	}
	return tree.WriteFile(dir, docPath, text)
}

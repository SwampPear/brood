package app

import (
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/tree"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

// OpenDocs is the open project's documents, its folder laid out first.
func (workspace *Workspace) OpenDocs() (Docs, error) {
	dir, err := workspace.ProjectDir()
	return Docs{held: workspace.Store.Config(), dir: dir}, err
}

// DocsOf is one of the open profile's projects' roots and their documents, whether or not it is the project open in the app.
func (workspace *Workspace) DocsOf(project string) (Docs, error) {
	held := workspace.Store.Config()
	dir, err := workspace.projectDir(held, project)
	return Docs{held: held, dir: dir}, err
}

// DocsIn is one profile's project's roots and their documents, whichever profile and project the app has open.
func (workspace *Workspace) DocsIn(profile, project string) (Docs, error) {
	dir, err := workspace.ProjectDirIn(profile, project)
	return Docs{held: workspace.Store.Config(), dir: dir}, err
}

// RootDirIn is a root's folder in one profile's project, open or not, read as it stands.
func (workspace *Workspace) RootDirIn(profile, project, root string) (string, error) {
	docs, err := workspace.DocsIn(profile, project)
	if err != nil {
		return "", err
	}
	return docs.rootDir(root)
}

// Docs is one project's roots: its own notes where it keeps any, each repo at its primary checkout, and each worktree open beside it.
type Docs struct {
	held config.Config
	dir  string
}

func (docs Docs) Tree() ([]RepoTree, error) {
	entries, err := tree.Read(docs.dir)
	if err != nil {
		return nil, err
	}
	trees := []RepoTree{{Root: ProjectRoot, Entries: entries}}
	repos, err := home.Repos(docs.dir)
	if err != nil {
		return nil, err
	}
	for _, name := range repos {
		checkout, err := checkoutOf(docs.dir, name, "")
		if err != nil {
			return nil, err
		}
		repo, err := repoTree(RepoRoot(name), name, checkout)
		if err != nil {
			return nil, err
		}
		checkouts, err := docs.withWorktrees(name, repo)
		if err != nil {
			return nil, err
		}
		trees = append(trees, checkouts...)
	}
	return trees, nil
}

// withWorktrees is a repo's own checkout followed by its open worktrees in the order they were opened, except that the default branch's checkout leads. Each is labeled by its repo, and by its branch too unless that is the default.
func (docs Docs) withWorktrees(name string, repo RepoTree) ([]RepoTree, error) {
	if repo.Branch == nil {
		return []RepoTree{repo}, nil
	}
	defaultBranch := defaultBranchOf(docs.held, worktree.Repo{Project: docs.dir, Name: name})
	repo.Label = checkoutLabel(name, *repo.Branch, defaultBranch)
	trees := []RepoTree{repo}
	for _, branch := range openWorktreesOf(docs.held, docs.dir, name) {
		checkout, err := checkoutOf(docs.dir, name, branch)
		if err != nil {
			return nil, err
		}
		tree, err := repoTree(worktreeRoot(name, branch), checkoutLabel(name, branch, defaultBranch), checkout)
		if err != nil {
			return nil, err
		}
		if branch == defaultBranch {
			trees = append([]RepoTree{tree}, trees...)
		} else {
			trees = append(trees, tree)
		}
	}
	return trees, nil
}

func checkoutLabel(name, branch, defaultBranch string) string {
	if branch == "" || branch == defaultBranch {
		return name
	}
	return name + " · " + branch
}

func (docs Docs) rootDir(root string) (string, error) {
	if root == ProjectRoot {
		return docs.dir, nil
	}
	name, branch, isRepo := parseRepoRoot(root)
	if !isRepo {
		return "", apperr.Invalidf("%q is neither the project nor a repo.", root)
	}
	return checkoutOf(docs.dir, name, branch)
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

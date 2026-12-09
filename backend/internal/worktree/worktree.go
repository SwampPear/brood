// Package worktree is a repo's branches, each checked out in a git worktree of its own in the project's .brood/worktrees/<repo>, apart from the primary checkout, .repos/<repo>. Which worktrees exist and what each holds is always asked of git, never read off folder names: a worktree can switch branch, or be made anywhere, from a terminal.
package worktree

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

const fetchTimeout = 30 * time.Second

// Branch is a branch, a checkout, or both. Folder is where its checkout is or would be made: a path inside the project, or an absolute path for a worktree made elsewhere. A detached checkout is named by its folder.
type Branch struct {
	Name       string `json:"name"`
	Folder     string `json:"folder"`
	CheckedOut bool   `json:"checkedOut"`
	Primary    bool   `json:"primary"`
	Outside    bool   `json:"outside"`
	Detached   bool   `json:"detached"`
	Locked     bool   `json:"locked"`
	Prunable   bool   `json:"prunable"`
	// RemoteOnly is a branch on origin with no local branch yet; opening it makes one that tracks it.
	RemoteOnly bool `json:"remoteOnly"`
}

// Repo is a repository of a project, named by its folder in .repos.
type Repo struct {
	Project string
	Name    string
}

func (repo Repo) primary() string {
	return home.PrimaryOf(repo.Project, repo.Name)
}

func (repo Repo) worktrees() string {
	return filepath.Join(home.ContextFolder, home.WorktreesFolder, repo.Name)
}

// folderFor is the folder a branch's checkout gets, a slash in its name turned to a dash so every checkout sits directly in the repo's worktrees folder.
func (repo Repo) folderFor(branch string) string {
	return filepath.Join(repo.worktrees(), strings.ReplaceAll(branch, "/", "-"))
}

func (repo Repo) path(folder string) string { return filepath.Join(repo.Project, folder) }

// asBranch takes the primary checkout and any checkout directly in the repo's worktrees folder as the repo's own.
func asBranch(checkout git.Worktree, repo Repo) Branch {
	branch := Branch{Name: checkout.Branch, CheckedOut: true, Detached: checkout.Detached, Locked: checkout.Locked, Prunable: checkout.Prunable}
	relative, err := filepath.Rel(home.Real(repo.Project), checkout.Path)
	parent := filepath.Dir(relative)
	primary, _ := filepath.Rel(repo.Project, repo.primary())
	isPrimary := err == nil && relative == primary
	inside := isPrimary || err == nil && parent == repo.worktrees()
	if inside {
		branch.Folder = relative
	} else {
		branch.Folder, branch.Outside = checkout.Path, true
	}
	branch.Primary = isPrimary
	if branch.Name == "" {
		branch.Name = filepath.Base(checkout.Path)
	}
	return branch
}

// List is every checkout first, the primary leading, then every branch with none, local or only on origin.
func List(repo Repo) ([]Branch, error) {
	checkouts, err := git.Worktrees(repo.primary())
	if err != nil {
		return nil, err
	}
	branches := []Branch{}
	taken := map[string]bool{}
	for _, checkout := range checkouts {
		branch := asBranch(checkout, repo)
		branches = append(branches, branch)
		taken[checkout.Branch] = true
	}
	slices.SortStableFunc(branches, func(a, b Branch) int {
		if a.Primary != b.Primary {
			if a.Primary {
				return -1
			}
			return 1
		}
		return 0
	})
	refs, err := git.Run(repo.primary(), "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, err
	}
	local := map[string]bool{}
	for _, ref := range strings.Fields(refs.Stdout) {
		if name, isLocal := strings.CutPrefix(ref, "refs/heads/"); isLocal {
			local[name] = true
		}
	}
	for _, ref := range strings.Fields(refs.Stdout) {
		name, isLocal := strings.CutPrefix(ref, "refs/heads/")
		if !isLocal {
			name = strings.TrimPrefix(ref, "refs/remotes/origin/")
			if name == "HEAD" || local[name] {
				continue
			}
		}
		if taken[name] {
			continue
		}
		taken[name] = true
		branches = append(branches, Branch{Name: name, Folder: repo.folderFor(name), RemoteOnly: !isLocal})
	}
	return branches, nil
}

// Find is the checkout a name names: the one on that branch, or a detached one by its folder.
// DefaultBranch is the branch origin's HEAD names, or main when the repo has no origin or origin names none.
func DefaultBranch(repo Repo) string {
	head, err := git.Run(repo.primary(), "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return "main"
	}
	return strings.TrimPrefix(strings.TrimSpace(head.Stdout), "origin/")
}

func Find(repo Repo, name string) (Branch, bool, error) {
	checkouts, err := git.Worktrees(repo.primary())
	if err != nil {
		return Branch{}, false, err
	}
	for _, checkout := range checkouts {
		if branch := asBranch(checkout, repo); branch.Name == name {
			return branch, true, nil
		}
	}
	return Branch{}, false, nil
}

func assertBranchName(dir, name string) error {
	if _, err := git.Run(dir, "check-ref-format", "--branch", name); err != nil || strings.HasPrefix(name, "-") {
		return apperr.Invalidf("%q is not a name git takes for a branch.", name)
	}
	return nil
}

func assertFolderFree(repo Repo, folder string) error {
	_, err := os.Lstat(repo.path(folder))
	if err == nil {
		return apperr.Takenf("The folder %s is already taken in this project.", folder)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Create cuts a new branch off another, the local one or else origin's, into a checkout of its own.
func Create(repo Repo, from, name string) (Branch, error) {
	primary := repo.primary()
	if err := assertBranchName(primary, name); err != nil {
		return Branch{}, err
	}
	if _, err := git.Run(primary, "rev-parse", "--verify", "--quiet", "refs/heads/"+name); err == nil {
		return Branch{}, apperr.Takenf("The branch %s already exists.", name)
	}
	startPoint, err := startPointOf(primary, from)
	if err != nil {
		return Branch{}, err
	}
	if err := assertFolderFree(repo, repo.folderFor(name)); err != nil {
		return Branch{}, err
	}
	if _, err := git.Run(primary, "worktree", "add", "-b", name, repo.path(repo.folderFor(name)), startPoint); err != nil {
		return Branch{}, err
	}
	branch, _, err := Find(repo, name)
	return branch, err
}

func startPointOf(primary, branch string) (string, error) {
	for _, ref := range []string{"refs/heads/" + branch, "refs/remotes/origin/" + branch} {
		if _, err := git.Run(primary, "rev-parse", "--verify", "--quiet", ref); err == nil {
			return ref, nil
		}
	}
	return "", apperr.Invalidf("There is no branch %s to cut a new branch from.", branch)
}

// HasBranch answers whether a repo has a local branch of that name.
func HasBranch(repo Repo, name string) bool {
	_, err := git.Run(repo.primary(), "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

// Open is a branch's checkout, made if it has none. One branch can be checked out in only one worktree, so a branch with a checkout answers with that one. A branch only on origin is fetched first, and git makes a local branch tracking it.
func Open(repo Repo, name string) (Branch, error) {
	found, exists, err := Find(repo, name)
	if err != nil {
		return Branch{}, err
	}
	if exists && !found.Prunable {
		return found, nil
	}
	primary := repo.primary()
	if exists {
		if _, err := git.Run(primary, "worktree", "prune"); err != nil {
			return Branch{}, err
		}
	}
	if err := assertBranchName(primary, name); err != nil {
		return Branch{}, err
	}
	if err := assertFolderFree(repo, repo.folderFor(name)); err != nil {
		return Branch{}, err
	}
	git.RunFor(fetchTimeout, primary, "fetch", "origin", name)
	if _, err := git.Run(primary, "worktree", "add", repo.path(repo.folderFor(name)), name); err != nil {
		return Branch{}, err
	}
	branch, _, err := Find(repo, name)
	return branch, err
}

// Remove takes a checkout off disk and keeps its branch. The primary checkout is the repository itself and a worktree made outside the project is not brood's, so neither is removed. A checkout git will not remove, one with changes or locked, is refused in git's words: nothing is forced.
func Remove(repo Repo, name string) (Branch, error) {
	found, exists, err := Find(repo, name)
	switch {
	case err != nil:
		return Branch{}, err
	case !exists:
		return Branch{}, apperr.NotFoundf("%s has no checkout.", name)
	case found.Primary:
		return Branch{}, apperr.Invalidf("%s is the repository itself and is not removed.", repo.Name)
	case found.Outside:
		return Branch{}, apperr.Invalidf("%s was made outside the project, at %s, and is left where it is.", name, found.Folder)
	case found.Prunable:
		_, err = git.Run(repo.primary(), "worktree", "prune")
	default:
		_, err = git.Run(repo.primary(), "worktree", "remove", repo.path(found.Folder))
	}
	return found, err
}

// Rename moves a repo's primary checkout and its worktrees folder to a new name, and tells git where each worktree went. A worktree made outside the project stays where it is.
func Rename(repo Repo, to string) error {
	renamed := Repo{Project: repo.Project, Name: to}
	for _, folder := range []string{renamed.primary(), renamed.path(renamed.worktrees())} {
		if _, err := os.Lstat(folder); err == nil {
			return apperr.Takenf("%s already exists.", folder)
		}
	}
	linked := []string{}
	if isDir(filepath.Join(repo.primary(), ".git")) {
		checkouts, err := git.Worktrees(repo.primary())
		if err != nil {
			return err
		}
		inWorktrees := home.Real(repo.path(repo.worktrees()))
		for _, checkout := range checkouts {
			switch {
			case checkout.Prunable || checkout.Path == home.Real(repo.primary()):
			case filepath.Dir(checkout.Path) == inWorktrees:
				linked = append(linked, renamed.path(filepath.Join(renamed.worktrees(), filepath.Base(checkout.Path))))
			default:
				linked = append(linked, checkout.Path)
			}
		}
	}
	if err := os.Rename(repo.primary(), renamed.primary()); err != nil {
		return err
	}
	if isDir(repo.path(repo.worktrees())) {
		if err := os.Rename(repo.path(repo.worktrees()), renamed.path(renamed.worktrees())); err != nil {
			return errors.Join(err, os.Rename(renamed.primary(), repo.primary()))
		}
	}
	if len(linked) == 0 {
		return nil
	}
	_, err := git.Run(renamed.primary(), append([]string{"worktree", "repair"}, linked...)...)
	return err
}

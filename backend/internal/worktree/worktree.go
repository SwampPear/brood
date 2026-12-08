// Package worktree is a repo's branches, each checked out in a git worktree of its own beside the primary checkout, local. Which worktrees exist and what each holds is always asked of git, never read off folder names: a worktree can switch branch, or be made anywhere, from a terminal.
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

// Branch is a branch, a checkout, or both. Folder is where its checkout is or would be made: a folder in the repo's own, or an absolute path for a worktree made elsewhere. A detached checkout is named by its folder.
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

func primaryOf(repoDir string) string { return filepath.Join(repoDir, home.PrimaryCheckout) }

// FolderFor is the folder a branch's checkout gets, a slash in its name turned to a dash so every checkout sits directly in the repo's folder.
func FolderFor(branch string) string { return strings.ReplaceAll(branch, "/", "-") }

// real is a path with its links resolved, the way git reports a worktree's: /tmp is /private/tmp on a Mac.
func real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

func asBranch(checkout git.Worktree, repoDir string) Branch {
	branch := Branch{Name: checkout.Branch, CheckedOut: true, Detached: checkout.Detached, Locked: checkout.Locked, Prunable: checkout.Prunable}
	relative, err := filepath.Rel(real(repoDir), checkout.Path)
	inside := err == nil && relative != "." && !strings.HasPrefix(relative, "..") && !strings.Contains(relative, string(filepath.Separator))
	if inside {
		branch.Folder = relative
	} else {
		branch.Folder, branch.Outside = checkout.Path, true
	}
	branch.Primary = inside && relative == home.PrimaryCheckout
	if branch.Name == "" {
		branch.Name = filepath.Base(checkout.Path)
	}
	return branch
}

// List is every checkout first, local leading, then every branch with none, local or only on origin.
func List(repoDir string) ([]Branch, error) {
	checkouts, err := git.Worktrees(primaryOf(repoDir))
	if err != nil {
		return nil, err
	}
	branches := []Branch{}
	taken := map[string]bool{}
	for _, checkout := range checkouts {
		branch := asBranch(checkout, repoDir)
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
	refs, err := git.Run(primaryOf(repoDir), "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes/origin")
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
		branches = append(branches, Branch{Name: name, Folder: FolderFor(name), RemoteOnly: !isLocal})
	}
	return branches, nil
}

// Find is the checkout a name names: the one on that branch, or a detached one by its folder.
func Find(repoDir, name string) (Branch, bool, error) {
	checkouts, err := git.Worktrees(primaryOf(repoDir))
	if err != nil {
		return Branch{}, false, err
	}
	for _, checkout := range checkouts {
		if branch := asBranch(checkout, repoDir); branch.Name == name {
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

func assertFolderFree(repoDir, folder string) error {
	_, err := os.Lstat(filepath.Join(repoDir, folder))
	if err == nil {
		return apperr.Takenf("The folder %s is already taken in this repo.", folder)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Create cuts a new branch off whatever the checkout it is cut from is on, into a checkout of its own.
func Create(repoDir, from, name string) (Branch, error) {
	if err := assertBranchName(from, name); err != nil {
		return Branch{}, err
	}
	if _, err := git.Run(from, "rev-parse", "--verify", "--quiet", "refs/heads/"+name); err == nil {
		return Branch{}, apperr.Takenf("The branch %s already exists.", name)
	}
	if err := assertFolderFree(repoDir, FolderFor(name)); err != nil {
		return Branch{}, err
	}
	if _, err := git.Run(from, "worktree", "add", "-b", name, filepath.Join(repoDir, FolderFor(name))); err != nil {
		return Branch{}, err
	}
	branch, _, err := Find(repoDir, name)
	return branch, err
}

// Open is a branch's checkout, made if it has none. One branch can be checked out in only one worktree, so a branch with a checkout answers with that one. A branch only on origin is fetched first, and git makes a local branch tracking it.
func Open(repoDir, name string) (Branch, error) {
	found, exists, err := Find(repoDir, name)
	if err != nil {
		return Branch{}, err
	}
	if exists && !found.Prunable {
		return found, nil
	}
	primary := primaryOf(repoDir)
	if exists {
		if _, err := git.Run(primary, "worktree", "prune"); err != nil {
			return Branch{}, err
		}
	}
	if err := assertBranchName(primary, name); err != nil {
		return Branch{}, err
	}
	if err := assertFolderFree(repoDir, FolderFor(name)); err != nil {
		return Branch{}, err
	}
	git.RunFor(fetchTimeout, primary, "fetch", "origin", name)
	if _, err := git.Run(primary, "worktree", "add", filepath.Join(repoDir, FolderFor(name)), name); err != nil {
		return Branch{}, err
	}
	branch, _, err := Find(repoDir, name)
	return branch, err
}

// Remove takes a checkout off disk and keeps its branch. local is the repository itself and a worktree made elsewhere is not brood's, so neither is removed. A checkout git will not remove, one with changes or locked, is refused in git's words: nothing is forced.
func Remove(repoDir, name string) (Branch, error) {
	found, exists, err := Find(repoDir, name)
	switch {
	case err != nil:
		return Branch{}, err
	case !exists:
		return Branch{}, apperr.NotFoundf("%s has no checkout.", name)
	case found.Primary:
		return Branch{}, apperr.Invalidf("local is the repository itself and is not removed.")
	case found.Outside:
		return Branch{}, apperr.Invalidf("%s was made outside the repo's folder, at %s, and is left where it is.", name, found.Folder)
	case found.Prunable:
		_, err = git.Run(primaryOf(repoDir), "worktree", "prune")
	default:
		_, err = git.Run(primaryOf(repoDir), "worktree", "remove", filepath.Join(repoDir, found.Folder))
	}
	return found, err
}

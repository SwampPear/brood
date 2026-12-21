package project

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// One checkout of a repository: its own in .repos/<repo>, or a worktree of another branch.
type Checkout struct {
	Root    string // "repo:<repo>" for the repo's own, "repo:<repo>:<folder>" for a worktree
	Folder  string
	Branch  string // empty when it is on no branch
	Locked  bool
	Outside bool // made somewhere other than the repo's worktrees folder, so not brood's to remove
}

// A checkout as git lists it.
type listedCheckout struct {
	path   string // with every link followed
	branch string // empty when it is on no branch
	locked bool
}

// Returns every checkout of a repo, its own first and the rest by name. Which there are is asked of git and never read off folder names, since a worktree can be made, or put on another branch, from a terminal.
func Checkouts(projectFolder, repo string) ([]Checkout, error) {
	primary, err := repository(projectFolder, repo)
	if err != nil {
		return nil, err
	}

	return checkoutsOf(projectFolder, repo, primary)
}

// Returns the branch the checkout is on, or its folder's name when it is on none.
func (c Checkout) Name() string {
	if c.Branch == "" {
		return filepath.Base(c.Folder)
	}

	return c.Branch
}

// Returns the primary checkout of a repo that is a repository. A plain folder is refused.
func repository(projectFolder, repo string) (string, error) {
	primary, err := primaryOf(projectFolder, repo)
	if err != nil {
		return "", err
	}
	if !git.IsRepository(primary) {
		return "", fmt.Errorf("%s is a plain folder, with no git to branch", repo)
	}

	return primary, nil
}

// Returns every checkout of the repository whose primary checkout is given, its own first and the rest by name. One whose folder is gone is left out.
func checkoutsOf(projectFolder, repo, primary string) ([]Checkout, error) {
	// ask git
	listed, err := listCheckouts(primary)
	if err != nil {
		return nil, err
	}
	if len(listed) == 0 {
		return nil, fmt.Errorf("git lists no checkout of %s", repo)
	}

	// the repo's own comes first
	own := Checkout{Root: RepoRoot(repo), Folder: primary, Branch: listed[0].branch}

	// then its worktrees, by name
	worktrees := []Checkout{}
	for _, one := range listed[1:] {
		if one.isThere() {
			worktrees = append(worktrees, worktreeOf(projectFolder, repo, one))
		}
	}
	slices.SortFunc(worktrees, compareCheckouts)

	return append([]Checkout{own}, worktrees...), nil
}

// Returns the checkouts git lists for a repository, its own first. It reads `git worktree list --porcelain -z`: fields separated by NUL, each checkout opening with its path.
func listCheckouts(primary string) ([]listedCheckout, error) {
	// ask git
	said, err := git.Run(primary, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}

	// read each field into the checkout it follows
	listed := []listedCheckout{}
	for _, field := range strings.Split(said, "\x00") {
		key, value, _ := strings.Cut(field, " ")
		if key == "worktree" {
			listed = append(listed, listedCheckout{path: value})
			continue
		}
		if len(listed) == 0 {
			continue
		}
		last := &listed[len(listed)-1]
		switch key {
		case "branch":
			last.branch = strings.TrimPrefix(value, "refs/heads/")
		case "locked":
			last.locked = true
		}
	}

	return listed, nil
}

// Reports whether the checkout's folder is still there.
func (l listedCheckout) isThere() bool {
	_, err := os.Stat(filepath.Join(l.path, ".git"))

	return err == nil
}

// Returns the worktree git lists so. One in the repo's worktrees folder is named for its folder there, and one anywhere else for its whole path.
func worktreeOf(projectFolder, repo string, listed listedCheckout) Checkout {
	worktree := Checkout{Branch: listed.branch, Locked: listed.locked}

	// see whether it is in the repo's worktrees folder, by the path the disk gives that
	ownFolder := worktreesOf(projectFolder, repo)
	realFolder, err := filepath.EvalSymlinks(ownFolder)
	worktree.Outside = err != nil || filepath.Dir(listed.path) != realFolder

	// name it
	if worktree.Outside {
		worktree.Root, worktree.Folder = WorktreeRoot(repo, listed.path), listed.path
	} else {
		folder := filepath.Base(listed.path)
		worktree.Root, worktree.Folder = WorktreeRoot(repo, folder), filepath.Join(ownFolder, folder)
	}

	return worktree
}

// Orders checkouts by name without regard to case, then by root.
func compareCheckouts(a, b Checkout) int {
	if byName := cmp.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name())); byName != 0 {
		return byName
	}

	return cmp.Compare(a.Root, b.Root)
}

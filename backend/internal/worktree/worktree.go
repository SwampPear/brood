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
	// Asleep is a worktree taken off disk to be woken by opening it. Gone is one asleep whose branch has since been deleted.
	Asleep  bool       `json:"asleep,omitempty"`
	SleptAt *time.Time `json:"sleptAt,omitempty"`
	Gone    bool       `json:"gone,omitempty"`
	// SetAside is the files kept for it that are not in its checkout: an asleep branch's, or a woken one's that could not go back. SleepProblem says why they are not a plain sleep, and they stay until discarded.
	SetAside     []string `json:"setAside,omitempty"`
	SleepProblem string   `json:"sleepProblem,omitempty"`
	// LastActivity, Dormant and Blocked are a checkout's as a candidate for sleep; Blocked is why it cannot sleep.
	LastActivity *time.Time `json:"lastActivity,omitempty"`
	Dormant      bool       `json:"dormant,omitempty"`
	Blocked      string     `json:"blocked,omitempty"`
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

// FolderOf is where a checkout is on disk.
func (repo Repo) FolderOf(branch Branch) string {
	if branch.Outside {
		return branch.Folder
	}
	return repo.path(branch.Folder)
}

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
	return withSetAsides(repo, branches)
}

// withSetAsides marks each branch with what sleep kept for it, and lists one whose branch is gone, since its files are still kept.
func withSetAsides(repo Repo, branches []Branch) ([]Branch, error) {
	records, err := SetAsides(repo)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		index := slices.IndexFunc(branches, func(branch Branch) bool { return branch.Name == record.Branch })
		if index < 0 {
			branches = append(branches, Branch{Name: record.Branch, Folder: repo.folderFor(record.Branch), Gone: true})
			index = len(branches) - 1
		}
		branch := &branches[index]
		if record.Problem == "" && record.WokenAt == nil && !branch.CheckedOut {
			sleptAt := record.SleptAt
			branch.Asleep, branch.SleptAt = true, &sleptAt
		}
		branch.SleepProblem = record.Problem
		if len(record.Files) > 0 || record.Problem != "" {
			branch.SetAside = record.Files
		}
	}
	return branches, nil
}

// Checkouts is every checkout of the repo but its primary, wherever and however it was made, in git's order, leaving out any git would prune, any whose folder is not there, as a locked one on a drive not mounted, and any its name does not reach: a detached one whose folder is named for a branch checked out elsewhere, which Find takes to be the branch's.
func Checkouts(repo Repo) ([]Branch, error) {
	all, err := checkoutsOf(repo)
	if err != nil {
		return nil, err
	}
	branches := []Branch{}
	for _, branch := range all {
		if !branch.Primary && !branch.Prunable && isDir(repo.FolderOf(branch)) && named(all, branch.Name).Folder == branch.Folder {
			branches = append(branches, branch)
		}
	}
	return branches, nil
}

func checkoutsOf(repo Repo) ([]Branch, error) {
	checkouts, err := git.Worktrees(repo.primary())
	if err != nil {
		return nil, err
	}
	all := []Branch{}
	for _, checkout := range checkouts {
		all = append(all, asBranch(checkout, repo))
	}
	return all, nil
}

// named is the checkout a name reaches: the one on that branch before a detached one whose folder has the name, and none when nothing has it.
func named(checkouts []Branch, name string) Branch {
	found := Branch{}
	for _, branch := range checkouts {
		if branch.Name != name {
			continue
		}
		if !branch.Detached {
			return branch
		}
		if found.Name == "" {
			found = branch
		}
	}
	return found
}

// DefaultBranch is the branch origin's HEAD names, or main when the repo has no origin or origin names none.
func DefaultBranch(repo Repo) string {
	head, err := git.Run(repo.primary(), "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return "main"
	}
	return strings.TrimPrefix(strings.TrimSpace(head.Stdout), "origin/")
}

// Find is the checkout a name names: the one on that branch, or else a detached one by its folder.
func Find(repo Repo, name string) (Branch, bool, error) {
	all, err := checkoutsOf(repo)
	if err != nil {
		return Branch{}, false, err
	}
	found := named(all, name)
	return found, found.Name != "", nil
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
	for _, folder := range []string{renamed.primary(), renamed.path(renamed.worktrees()), renamed.path(renamed.asleep())} {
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
	if err := repair(renamed.primary(), linked); err != nil {
		return err
	}
	if isDir(repo.path(repo.asleep())) {
		return os.Rename(repo.path(repo.asleep()), renamed.path(renamed.asleep()))
	}
	return nil
}

// Package worktree is a repo's branches, each checked out in a git worktree of its own in the project's .brood/worktrees/<repo>, apart from the primary checkout, .repos/<repo>. Which worktrees exist and what each holds is always asked of git, never read off folder names: a worktree can switch branch, or be made anywhere, from a terminal.
package worktree

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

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
func asBranch(checkout GitWorktree, repo Repo) Branch {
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
	branches, err := checkoutsOf(repo)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, branch := range branches {
		if !branch.Detached {
			taken[branch.Name] = true
		}
	}
	refs, err := git.Refs(repo.primary(), "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		name, isLocal := strings.CutPrefix(ref, "refs/heads/")
		if !isLocal {
			name = strings.TrimPrefix(ref, "refs/remotes/origin/")
		}
		if name == "HEAD" && !isLocal || taken[name] {
			continue
		}
		taken[name] = true
		branches = append(branches, Branch{Name: name, Folder: repo.folderFor(name), RemoteOnly: !isLocal})
	}
	return withSetAsides(repo, branches)
}

// withSetAsides marks each branch with what sleep kept for it, and lists one whose branch is gone, since its files are still kept.
func withSetAsides(repo Repo, branches []Branch) ([]Branch, error) {
	records, err := setAsides(repo)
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
		if record.Failed != "" {
			branch.SleepProblem = "git removed part of it and could not finish: " + record.Failed
		}
		branch.Asleep = record.Failed == "" && !branch.CheckedOut
		if branch.Asleep && !record.SleptAt.IsZero() {
			sleptAt := record.SleptAt
			branch.SleptAt = &sleptAt
		}
		if len(record.Files) > 0 || record.Failed != "" {
			branch.SetAside = record.Files
		}
	}
	return branches, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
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
	checkouts, err := listWorktrees(repo.primary())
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
	head, err := git.OriginHead(repo.primary())
	if err != nil {
		return "main"
	}
	return head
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
	if err := git.CheckBranchName(primary, name); err != nil {
		return Branch{}, err
	}
	if HasBranch(repo, name) {
		return Branch{}, apperr.Takenf("The branch %s already exists.", name)
	}
	startPoint, err := startPointOf(primary, from)
	if err != nil {
		return Branch{}, err
	}
	if err := assertFolderFree(repo, repo.folderFor(name)); err != nil {
		return Branch{}, err
	}
	if err := addWorktreeOnNewBranch(primary, repo.path(repo.folderFor(name)), name, startPoint); err != nil {
		return Branch{}, err
	}
	branch, _, err := Find(repo, name)
	return branch, err
}

func startPointOf(primary, branch string) (string, error) {
	for _, ref := range []string{"refs/heads/" + branch, "refs/remotes/origin/" + branch} {
		if git.HasRef(primary, ref) {
			return ref, nil
		}
	}
	return "", apperr.Invalidf("There is no branch %s to cut a new branch from.", branch)
}

// HasBranch answers whether a repo has a local branch of that name.
func HasBranch(repo Repo, name string) bool {
	return git.HasRef(repo.primary(), "refs/heads/"+name)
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
		if err := pruneWorktrees(primary); err != nil {
			return Branch{}, err
		}
	}
	if err := git.CheckBranchName(primary, name); err != nil {
		return Branch{}, err
	}
	if err := assertFolderFree(repo, repo.folderFor(name)); err != nil {
		return Branch{}, err
	}
	git.FetchFromOrigin(primary, name)
	if err := addWorktree(primary, repo.path(repo.folderFor(name)), name); err != nil {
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
		err = pruneWorktrees(repo.primary())
	default:
		err = removeWorktree(repo.primary(), repo.path(found.Folder))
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
		checkouts, err := listWorktrees(repo.primary())
		if err != nil {
			return err
		}
		linked = moved(checkouts, home.Real(repo.path(repo.worktrees())), renamed.path(renamed.worktrees()))
	}
	if err := os.Rename(repo.primary(), renamed.primary()); err != nil {
		return err
	}
	if isDir(repo.path(repo.worktrees())) {
		if err := os.Rename(repo.path(repo.worktrees()), renamed.path(renamed.worktrees())); err != nil {
			return errors.Join(err, os.Rename(renamed.primary(), repo.primary()))
		}
	}
	if err := repairWorktrees(renamed.primary(), linked); err != nil {
		return err
	}
	if isDir(repo.path(repo.asleep())) {
		return os.Rename(repo.path(repo.asleep()), renamed.path(renamed.asleep()))
	}
	return nil
}

// Relocated tells git where every checkout of a project went when its folder moved: each one that was inside the old folder is at the same place in the new one, and one made outside it stays where it is. from is the old folder with its links resolved, as git recorded it.
func Relocated(from, to string) error {
	to = home.Real(to)
	repos, err := home.Repos(to)
	if err != nil {
		return err
	}
	for _, name := range repos {
		primary := home.PrimaryOf(to, name)
		if !isDir(filepath.Join(primary, ".git")) {
			continue
		}
		checkouts, err := listWorktrees(primary)
		if err != nil {
			return err
		}
		if err := repairWorktrees(primary, moved(checkouts, from, to)); err != nil {
			return err
		}
	}
	return nil
}

// moved is where each of a repository's worktrees is after the folder from moved to to: one that was inside it is at the same place in to, and one outside it stays where it is.
func moved(checkouts []GitWorktree, from, to string) []string {
	linked := []string{}
	for _, checkout := range checkouts[1:] {
		if relative, inside := Within(from, checkout.Path); inside {
			linked = append(linked, filepath.Join(to, relative))
		} else if !checkout.Prunable {
			linked = append(linked, checkout.Path)
		}
	}
	return linked
}

// Within answers where path is relative to folder, and whether it is inside it at all.
func Within(folder, path string) (string, bool) {
	relative, err := filepath.Rel(folder, path)
	return relative, err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// listWorktrees is every checkout of the repository at dir, its own first.
func listWorktrees(dir string) ([]GitWorktree, error) {
	result, err := git.Run(dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	return ParseWorktrees(result.Stdout), nil
}

// ParseWorktrees reads git worktree list --porcelain -z: attribute fields separated by NUL, and an empty field closing each worktree. The repository's own checkout comes first.
func ParseWorktrees(stdout string) []GitWorktree {
	worktrees := []GitWorktree{}
	var current *GitWorktree
	for _, field := range strings.Split(stdout, "\x00") {
		key, value, _ := strings.Cut(field, " ")
		if key == "worktree" {
			worktrees = append(worktrees, GitWorktree{Path: value})
			current = &worktrees[len(worktrees)-1]
			continue
		}
		if current == nil {
			continue
		}
		switch key {
		case "branch":
			current.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "detached":
			current.Detached = true
		case "locked":
			current.Locked = true
		case "prunable":
			current.Prunable = true
		case "":
			current = nil
		}
	}
	return worktrees
}

// addWorktree checks out an existing branch, or any commit, in a new worktree at path.
func addWorktree(dir, path, commitish string) error {
	_, err := git.Run(dir, "worktree", "add", path, commitish)
	return err
}

// addWorktreeOnNewBranch cuts a new branch off startPoint and checks it out in a new worktree at path.
func addWorktreeOnNewBranch(dir, path, branch, startPoint string) error {
	_, err := git.Run(dir, "worktree", "add", "-b", branch, path, startPoint)
	return err
}

// removeWorktree deletes a worktree, refusing one with changes or a lock in git's own words.
func removeWorktree(dir, path string) error {
	_, err := git.Run(dir, "worktree", "remove", path)
	return err
}

// pruneWorktrees forgets every worktree whose folder is gone.
func pruneWorktrees(dir string) error {
	_, err := git.Run(dir, "worktree", "prune")
	return err
}

// repairWorktrees tells git, from a repository's primary checkout, where each of its worktrees now is. A path that holds no checkout is left out: git refuses the whole repair for one path it cannot use.
func repairWorktrees(dir string, paths []string) error {
	present := slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
		info, err := os.Stat(filepath.Join(path, ".git"))
		return err != nil || info.IsDir()
	})
	if len(present) == 0 {
		return nil
	}
	_, err := git.Run(dir, append([]string{"worktree", "repair"}, present...)...)
	return err
}

package worktree

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

// SetAsideLimit is the most ignored files a worktree sets aside to sleep. Past it, what is ignored is most likely a cache the rebuildable list does not know, and copying it would cost what sleeping saves.
const SetAsideLimit = 50 << 20

// Rebuildable is the ignored folders a sleeping worktree lets go, since an install or a build makes them again.
var Rebuildable = []string{"node_modules", ".next", "dist", "build", "target", ".venv", "__pycache__", ".turbo", "coverage"}

const (
	sleepFile   = "sleep.json"
	filesFolder = "files"
)

// Sleep is what is recorded beside the ignored files set aside from a worktree put to sleep. Failed is what git said when it removed part of the worktree and could not finish.
type Sleep struct {
	SleptAt time.Time `json:"sleptAt"`
	Failed  string    `json:"failed,omitempty"`
}

// Blocked is a worktree that cannot be put to sleep, and why, said so it follows the branch's name.
type Blocked struct {
	Branch string `json:"name"`
	Reason string `json:"reason"`
}

func (blocked *Blocked) Error() string {
	return fmt.Sprintf("%s cannot sleep: it %s.", blocked.Branch, blocked.Reason)
}

// Slept is a worktree put to sleep and the disk its checkout held.
type Slept struct {
	Branch     string
	FreedBytes int64
}

func (repo Repo) asleep() string {
	return filepath.Join(home.ContextFolder, home.AsleepFolder, repo.Name)
}

// asleepOf names a branch's folder by the whole of its name, escaped, so feat/x and feat-x, which share a checkout folder's name, never share what was set aside.
func (repo Repo) asleepOf(branch string) string {
	return repo.path(filepath.Join(repo.asleep(), url.PathEscape(branch)))
}

// Sleepable answers why a checkout cannot be put to sleep, empty when it can, and the ignored files it would set aside. busy is every folder a process is working in.
func Sleepable(repo Repo, branch Branch, busy []string) (blocker string, keep []string, err error) {
	switch {
	case !branch.CheckedOut:
		return "has no checkout", nil, nil
	case branch.Primary:
		return "is the repository itself", nil, nil
	case branch.Outside:
		return "was made outside the project", nil, nil
	case branch.Detached:
		return "is not on a branch to wake it by", nil, nil
	case branch.Locked:
		return "is locked", nil, nil
	case branch.Prunable:
		return "is missing from disk", nil, nil
	}
	checkout := repo.path(branch.Folder)
	for _, folder := range busy {
		if _, inside := Within(checkout, folder); inside {
			return "has a terminal working in it", nil, nil
		}
	}
	if _, err := os.Lstat(repo.asleepOf(branch.Name)); err == nil {
		return "has files set aside from its last sleep that were not put back", nil, nil
	}
	status, err := git.StatusOf(checkout)
	if err != nil {
		return "", nil, err
	}
	if len(status.Changes) > 0 {
		return "has changes not in a commit", nil, nil
	}
	hidden, err := hasHiddenChanges(checkout)
	if err != nil {
		return "", nil, err
	}
	if hidden {
		return "has files git was told not to watch, with skip-worktree or assume-unchanged", nil, nil
	}
	var size int64
	for _, path := range status.Ignored {
		path = strings.TrimSuffix(path, "/")
		if isRebuildable(path) {
			continue
		}
		keep = append(keep, path)
		size += sizeOf(filepath.Join(checkout, path))
	}
	if size > SetAsideLimit {
		return fmt.Sprintf("has more than %d MB of ignored files to set aside", SetAsideLimit>>20), nil, nil
	}
	return "", keep, nil
}

// hasHiddenChanges answers whether any tracked file is marked skip-worktree or assume-unchanged: git status says nothing of edits to those, and git worktree remove deletes them all the same.
func hasHiddenChanges(checkout string) (bool, error) {
	listed, err := git.Run(checkout, "ls-files", "-v", "-z")
	if err != nil {
		return false, err
	}
	for _, entry := range strings.Split(listed.Stdout, "\x00") {
		if entry != "" && (entry[0] == 'S' || entry[0] >= 'a' && entry[0] <= 'z') {
			return true, nil
		}
	}
	return false, nil
}

func isRebuildable(path string) bool {
	return slices.ContainsFunc(strings.Split(path, "/"), func(part string) bool { return slices.Contains(Rebuildable, part) })
}

// sizeOf is the bytes of every regular file at a path, a folder's all the way down.
func sizeOf(path string) int64 {
	var size int64
	filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if info, err := entry.Info(); err == nil {
				size += info.Size()
			}
		}
		return nil
	})
	return size
}

// LastActivity is when a checkout was last worked in, as git knows it: its own index or HEAD written, which any git command in it does, or its last commit made. Edits made without git cannot hide here, since a checkout with changes never sleeps.
func LastActivity(repo Repo, branch Branch) (time.Time, error) {
	checkout := repo.path(branch.Folder)
	gitDir, err := git.Run(checkout, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return time.Time{}, err
	}
	var latest time.Time
	for _, name := range []string{"index", "HEAD"} {
		if info, err := os.Stat(filepath.Join(strings.TrimSpace(gitDir.Stdout), name)); err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	if commit, err := git.Run(checkout, "log", "-1", "--format=%ct", "HEAD"); err == nil {
		var seconds int64
		if _, err := fmt.Sscan(commit.Stdout, &seconds); err == nil && time.Unix(seconds, 0).After(latest) {
			latest = time.Unix(seconds, 0)
		}
	}
	return latest, nil
}

// PutToSleep takes a worktree off disk and keeps what git does not: its ignored files, other than the rebuildable, are moved aside first. A removal git refuses has them put back, unless git has already forgotten the worktree: then they are kept with what git said.
func PutToSleep(repo Repo, name string, busy []string, now time.Time) (Slept, error) {
	found, exists, err := Find(repo, name)
	if err != nil {
		return Slept{}, err
	}
	if !exists {
		return Slept{}, apperr.NotFoundf("%s has no checkout to put to sleep.", name)
	}
	blocker, keep, err := Sleepable(repo, found, busy)
	if err != nil {
		return Slept{}, err
	}
	if blocker != "" {
		return Slept{}, &Blocked{Branch: name, Reason: blocker}
	}
	checkout, target := repo.path(found.Folder), repo.asleepOf(name)
	if err := claim(target); err != nil {
		return Slept{}, err
	}
	freed := sizeOf(checkout)
	record := Sleep{SleptAt: now}
	err = setAside(checkout, target, keep)
	if err == nil {
		err = writeSleep(target, record)
	}
	if err != nil {
		return Slept{}, putBack(target, checkout, err)
	}
	if _, removeErr := git.Run(repo.primary(), "worktree", "remove", checkout); removeErr != nil {
		return Slept{}, afterRefusedRemove(repo, name, checkout, target, record, removeErr)
	}
	return Slept{Branch: name, FreedBytes: freed}, nil
}

// claim makes the branch's folder for what is set aside, refusing when one is already there: it is never shared, so a sleep can only ever drop copies it made itself.
func claim(target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	err := os.Mkdir(target, 0o700)
	if errors.Is(err, fs.ErrExist) {
		return apperr.Takenf("Something is already set aside at %s.", target)
	}
	return err
}

// afterRefusedRemove decides what a failed removal leaves. A worktree git still lists is still there, and gets its files back. One git has forgotten was partly deleted, so its files are kept, marked with what git said.
func afterRefusedRemove(repo Repo, name, checkout, target string, record Sleep, removeErr error) error {
	found, exists, err := Find(repo, name)
	if err == nil && exists && !found.Prunable {
		return putBack(target, checkout, removeErr)
	}
	record.Failed = removeErr.Error()
	return errors.Join(
		apperr.Invalidf("git removed part of %s and could not finish, so its set-aside files are kept in %s: %s", name, target, removeErr),
		writeSleep(target, record),
	)
}

// setAside moves each path into the target's files. The target is in the same project as the checkout, so each move is a rename.
func setAside(checkout, target string, paths []string) error {
	for _, path := range paths {
		to := filepath.Join(target, filesFolder, path)
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(checkout, path), to); err != nil {
			return err
		}
	}
	return nil
}

// putBack returns what was set aside to a checkout that is still there, and drops the target only once every file is back.
func putBack(target, checkout string, cause error) error {
	if err := restore(target, checkout); err != nil {
		return errors.Join(cause, err)
	}
	return errors.Join(cause, os.RemoveAll(target))
}

func writeSleep(target string, sleep Sleep) error {
	return config.WriteJSON(filepath.Join(target, sleepFile), sleep)
}

// Wake puts a woken worktree's set-aside files back into its checkout. A path the checkout already holds, one the branch has since begun to track, is left set aside and answered, never written over, and its record of sleep goes.
func Wake(repo Repo, name, checkout string) ([]string, error) {
	target := repo.asleepOf(name)
	if _, err := os.Lstat(target); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err := restore(target, checkout); err != nil {
		return nil, err
	}
	left := filesIn(target)
	if len(left) == 0 {
		return left, os.RemoveAll(target)
	}
	if err := os.Remove(filepath.Join(target, sleepFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return left, err
	}
	return left, nil
}

// restore moves each set-aside file the checkout lacks back into it. A file the checkout already holds stays set aside.
func restore(target, checkout string) error {
	files := filepath.Join(target, filesFolder)
	return filepath.WalkDir(files, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return fs.SkipAll
		}
		if err != nil || path == files {
			return err
		}
		relative, _ := filepath.Rel(files, path)
		destination := filepath.Join(checkout, relative)
		_, taken := os.Lstat(destination)
		switch {
		case entry.IsDir() && taken != nil:
			info, err := entry.Info()
			if err != nil {
				return err
			}
			return os.Mkdir(destination, info.Mode().Perm())
		case entry.IsDir():
			return nil
		case taken != nil:
			return os.Rename(path, destination)
		}
		return nil
	})
}

func filesIn(target string) []string {
	files := filepath.Join(target, filesFolder)
	found := []string{}
	filepath.WalkDir(files, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			relative, _ := filepath.Rel(files, path)
			found = append(found, filepath.ToSlash(relative))
		}
		return nil
	})
	return found
}

// readSleep is a target's record, or none, when it is missing or will not read, since the files are what matter.
func readSleep(target string) Sleep {
	var sleep Sleep
	if body, err := os.ReadFile(filepath.Join(target, sleepFile)); err == nil {
		json.Unmarshal(body, &sleep)
	}
	return sleep
}

// setAsideRecord is a branch's record of sleep, with the files kept for it.
type setAsideRecord struct {
	Sleep
	Branch string
	Files  []string
}

// setAsides is every folder in the repo's asleep folder: branches asleep, branches woken with files that could not go back, and anything a sleep cut short left, so none of it is ever kept out of sight.
func setAsides(repo Repo) ([]setAsideRecord, error) {
	entries, err := os.ReadDir(repo.path(repo.asleep()))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	records := []setAsideRecord{}
	for _, entry := range entries {
		target := filepath.Join(repo.path(repo.asleep()), entry.Name())
		branch, err := url.PathUnescape(entry.Name())
		if err != nil {
			branch = entry.Name()
		}
		records = append(records, setAsideRecord{Sleep: readSleep(target), Branch: branch, Files: filesIn(target)})
	}
	return records, nil
}

// Discard throws away what was set aside for a branch, and its record of sleep with it. It is the one way brood lets set-aside files go.
func Discard(repo Repo, name string) error {
	target := repo.asleepOf(name)
	if _, err := os.Lstat(target); err != nil {
		return apperr.NotFoundf("Nothing is set aside for %s.", name)
	}
	return os.RemoveAll(target)
}

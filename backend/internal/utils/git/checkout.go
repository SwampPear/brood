package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func exists(path string) (os.FileInfo, bool) {
	info, err := os.Stat(path)
	return info, err == nil
}

// headRef is the branch HEAD names, read off the file rather than asked of git so it is cheap enough to poll; empty on a detached HEAD.
func headRef(gitDir string) string {
	body, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	ref, named := strings.CutPrefix(strings.TrimSpace(string(body)), "ref: ")
	if !named {
		return ""
	}
	return filepath.FromSlash(ref)
}

// IsRepository answers whether dir is a repository's own checkout, whose .git is a folder.
func IsRepository(dir string) bool {
	info, found := exists(filepath.Join(dir, ".git"))
	return found && info.IsDir()
}

// IsCheckout answers whether dir is any checkout: a repository's own, or a linked worktree, whose .git is a file.
func IsCheckout(dir string) bool {
	_, found := exists(filepath.Join(dir, ".git"))
	return found
}

// TopLevel is the root of the checkout dir is in.
func TopLevel(dir string) (string, error) {
	return Output(dir, "rev-parse", "--show-toplevel")
}

// GitDir is a checkout's own git folder: .git in a primary checkout, and the folder its .git file points to in a linked worktree.
func GitDir(checkout string) (string, error) {
	return Output(checkout, "rev-parse", "--absolute-git-dir")
}

// CommonDir is the git folder a checkout shares with every worktree of its repository.
func CommonDir(checkout string) (string, error) {
	return Output(checkout, "rev-parse", "--path-format=absolute", "--git-common-dir")
}

// StateStamp is the modification time and size of each of StateFiles, or that it is gone, run together: a different stamp means the checkout's git state changed.
func StateStamp(gitDir, commonDir string) string {
	var stamp strings.Builder
	for _, path := range StateFiles(gitDir, commonDir) {
		info, err := os.Stat(path)
		if err != nil {
			stamp.WriteString(path + ":gone;")
			continue
		}
		stamp.WriteString(path + ":" + info.ModTime().String() + ":" + strconv.FormatInt(info.Size(), 10) + ";")
	}
	return stamp.String()
}

// StateFiles are the few files that change whenever a checkout's git state does: the index on every stage and commit, HEAD when the checkout changes branch, the branch HEAD names on a commit or reset, packed-refs where that branch goes once packed, and the worktrees and refs/heads folders when a worktree or branch is made or removed.
func StateFiles(gitDir, commonDir string) []string {
	files := []string{
		filepath.Join(gitDir, "index"),
		filepath.Join(gitDir, "HEAD"),
		filepath.Join(commonDir, "packed-refs"),
		filepath.Join(commonDir, "worktrees"),
		filepath.Join(commonDir, "refs", "heads"),
	}
	if ref := headRef(gitDir); ref != "" {
		files = append(files, filepath.Join(commonDir, ref))
	}
	return files
}

func LastCommitTime(checkout string) (time.Time, error) {
	committed, err := Output(checkout, "log", "-1", "--format=%ct", "HEAD")
	if err != nil {
		return time.Time{}, err
	}
	var seconds int64
	if _, err := fmt.Sscan(committed, &seconds); err != nil {
		return time.Time{}, err
	}
	return time.Unix(seconds, 0), nil
}

// LastActivity is when a checkout was last worked in, as git knows it: its own index or HEAD written, which any git command in it does, or its last commit made.
func LastActivity(checkout string) (time.Time, error) {
	gitDir, err := GitDir(checkout)
	if err != nil {
		return time.Time{}, err
	}
	var latest time.Time
	for _, name := range []string{"index", "HEAD"} {
		if info, found := exists(filepath.Join(gitDir, name)); found && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	if committed, err := LastCommitTime(checkout); err == nil && committed.After(latest) {
		latest = committed
	}
	return latest, nil
}

// HasHiddenChanges answers whether any tracked file is marked skip-worktree or assume-unchanged: git status says nothing of edits to those, and git worktree remove deletes them all the same.
func HasHiddenChanges(checkout string) (bool, error) {
	listed, err := Run(checkout, "ls-files", "-v", "-z")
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

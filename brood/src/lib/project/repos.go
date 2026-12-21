package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// How a new repo starts.
type RepoGit string

const (
	GitNone   RepoGit = "none"   // a plain folder
	GitLocal  RepoGit = "local"  // a repository of its own
	GitRemote RepoGit = "remote" // a clone of a remote
)

// Returns the name of the root that is a repo's primary checkout: "repo:<repo>".
func RepoRoot(repo string) string {
	return "repo:" + repo
}

// Makes a repo in the project and fills it, and returns its folder. The remote's URL is read only for a clone. A repo that cannot be filled is taken away again.
func StartRepo(projectFolder, name string, start RepoGit, remoteURL string) (string, error) {
	// check how it starts
	if err := checkRepoStart(start, remoteURL); err != nil {
		return "", err
	}

	// make its folder
	folder, err := createRepo(projectFolder, name)
	if err != nil {
		return "", err
	}

	// fill it, or leave nothing behind
	if err := fillRepo(folder, name, start, remoteURL); err != nil {
		_ = os.RemoveAll(folder)
		return "", err
	}

	return folder, nil
}

// Returns the folders a repo is deleted with: its own, then the one that holds its worktrees. A repo with a worktree outside the project is refused, since that would be left with no repository.
func RepoFolders(projectFolder, repo string) ([]string, error) {
	// find its folder
	primary, err := primaryOf(projectFolder, repo)
	if err != nil {
		return nil, err
	}
	folders := []string{primary, worktreesOf(projectFolder, repo)}

	if !git.IsRepository(primary) {
		return folders, nil
	}

	// refuse to strand a worktree
	checkouts, err := checkoutsOf(projectFolder, repo, primary)
	if err != nil {
		return nil, err
	}
	for _, one := range checkouts[1:] {
		if one.Outside {
			return nil, fmt.Errorf("%s has a worktree outside the project, at %s: remove that first", repo, one.Folder)
		}
	}

	return folders, nil
}

// Deletes a repo and its worktrees with everything in them, pushed or not.
func DeleteRepo(projectFolder, repo string) error {
	folders, err := RepoFolders(projectFolder, repo)
	if err != nil {
		return err
	}
	for _, folder := range folders {
		if err := os.RemoveAll(folder); err != nil {
			return err
		}
	}

	return nil
}

// Refuses a start brood does not know, and a clone with no URL or one git would read as an option.
func checkRepoStart(start RepoGit, remoteURL string) error {
	switch start {
	case GitNone, GitLocal:
		return nil
	case GitRemote:
		if remoteURL == "" || strings.HasPrefix(remoteURL, "-") {
			return errors.New("a repo cloned from a remote needs its URL, which cannot start with a dash")
		}

		return nil
	}

	return fmt.Errorf("a repo starts as %s, %s or %s, not %q", GitNone, GitLocal, GitRemote, start)
}

// Makes the repo's folder, empty, which is its primary checkout: .repos/<name>. A folder already there is refused.
func createRepo(projectFolder, name string) (string, error) {
	// check the name
	if err := checkName("repo", name); err != nil {
		return "", err
	}

	// make the folder
	if err := os.MkdirAll(filepath.Join(projectFolder, ReposFolder), 0o755); err != nil {
		return "", err
	}
	folder := filepath.Join(projectFolder, ReposFolder, name)
	if err := os.Mkdir(folder, 0o755); errors.Is(err, os.ErrExist) {
		return "", failure.Taken("%s already exists", name)
	} else if err != nil {
		return "", err
	}

	return folder, nil
}

// Gives a new repo its first contents: a remote's as they are, or else a README, in a first commit when it is a repository. A remote with no commits yet is started as a local one is, pointing at it.
func fillRepo(folder, name string, start RepoGit, remoteURL string) error {
	// clone the remote, which is enough when it has commits
	if start == GitRemote {
		if _, err := git.Run(folder, "clone", "--quiet", "--", remoteURL, "."); err != nil {
			return err
		}
		if git.HasRef(folder, "HEAD") {
			return nil
		}
	}

	// write a README
	if err := os.WriteFile(filepath.Join(folder, "README.md"), []byte("# "+name+"\n"), 0o644); err != nil {
		return err
	}
	if start == GitNone {
		return nil
	}

	// commit it
	return commitFirst(folder, name)
}

// Commits a new repo's README, in a repository made here when the folder is not one yet.
func commitFirst(folder, name string) error {
	// make the repository
	if !git.IsRepository(folder) {
		if _, err := git.Run(folder, "init", "--quiet", "--initial-branch=main"); err != nil {
			return err
		}
	}

	// commit the README
	if _, err := git.Run(folder, "add", "README.md"); err != nil {
		return err
	}
	_, err := git.Run(folder, "commit", "--quiet", "--message", "brood: create repo "+name)

	return err
}

// Refuses a name that cannot be a folder's of its own, or that brood would hide. What is named, such as a repo, is said in the refusal.
func checkName(what, name string) error {
	switch {
	case name == "":
		return fmt.Errorf("a %s needs a name", what)
	case strings.ContainsAny(name, `/\`):
		return fmt.Errorf("a %s name cannot hold a slash", what)
	case strings.Contains(name, ":"):
		return fmt.Errorf("a %s name cannot hold a colon", what)
	case strings.HasPrefix(name, "."):
		return fmt.Errorf("a %s name cannot start with a dot", what)
	}

	return nil
}

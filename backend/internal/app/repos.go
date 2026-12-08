package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

type RepoGit string

const (
	GitNone   RepoGit = "none"
	GitLocal  RepoGit = "local"
	GitRemote RepoGit = "remote"
)

const (
	defaultBranch = "main"
	probeTimeout  = 15 * time.Second
	cloneTimeout  = 10 * time.Minute
)

// RepoCreate is a repo to make: a plain folder, a repository of its own, or a clone of a remote. An empty Git is a plain folder. An empty Branch clones the remote's default branch, and starts a new repository on main.
type RepoCreate struct {
	Name      string  `json:"name"`
	Git       RepoGit `json:"git"`
	RemoteURL string  `json:"remoteUrl"`
	Branch    string  `json:"branch"`
}

func (request *RepoCreate) assertComplete() error {
	request.RemoteURL = strings.TrimSpace(request.RemoteURL)
	request.Branch = strings.TrimSpace(request.Branch)
	switch request.Git {
	case "", GitNone, GitLocal:
	case GitRemote:
		if request.RemoteURL == "" {
			return apperr.Invalidf("A repo cloned from a remote needs the remote's URL.")
		}
	default:
		return apperr.Invalidf("%q is not a kind of repo: it is none, local or remote.", request.Git)
	}
	// Both are handed to git as arguments, where a leading dash would be read as an option.
	if strings.HasPrefix(request.RemoteURL, "-") || strings.HasPrefix(request.Branch, "-") {
		return apperr.Invalidf("A remote URL or branch cannot start with a dash.")
	}
	return nil
}

func assertIdentity(dir string) error {
	name, email := git.Identity(dir)
	switch {
	case name == "":
		return apperr.Invalidf("git has no user.name to sign the first commit with. Set it with git config --global user.name.")
	case email == "":
		return apperr.Invalidf("git has no user.email to sign the first commit with. Set it with git config --global user.email.")
	}
	return nil
}

// fillRepo gives a new, empty checkout its contents. A repository brood makes starts with a commit, since git will not make a worktree of a repository with none. A remote with no branches yet is started the same way, pointing at it.
func fillRepo(project, checkout string, request RepoCreate) error {
	if request.Git == GitRemote {
		probe, err := git.RunFor(probeTimeout, project, "ls-remote", "--heads", request.RemoteURL)
		if err != nil {
			return err
		}
		if strings.TrimSpace(probe.Stdout) != "" {
			args := []string{"clone"}
			if request.Branch != "" {
				args = append(args, "--branch", request.Branch)
			}
			_, err := git.RunFor(cloneTimeout, project, append(args, "--", request.RemoteURL, checkout)...)
			return err
		}
	}
	name := request.Name
	if err := os.WriteFile(filepath.Join(checkout, "README.md"), []byte("# "+name+"\n"), 0o644); err != nil {
		return err
	}
	if request.Git == "" || request.Git == GitNone {
		return nil
	}
	branch := request.Branch
	if branch == "" {
		branch = defaultBranch
	}
	steps := [][]string{{"init", "-b", branch}}
	if request.Git == GitRemote {
		steps = append(steps, []string{"remote", "add", "origin", request.RemoteURL})
	}
	steps = append(steps, []string{"add", "README.md"}, []string{"commit", "-m", "brood: create repo " + name})
	for _, args := range steps {
		if _, err := git.Run(checkout, args...); err != nil {
			return err
		}
	}
	return nil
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
	return repoTree(RepoRoot(request.Name), request.Name, checkout)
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
		delete(next.OpenWorktrees, config.RepoKey(project, name))
		return nil
	})
	return err
}

// Repos are the repos a project folder holds, by name, whether or not it is the open project.
func (workspace *Workspace) Repos(projectDir string) ([]string, error) {
	return home.Repos(projectDir)
}

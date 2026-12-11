package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/project"
	"github.com/SwampPear/brood/backend/internal/utils/git"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type RepoGit string

const (
	GitNone   RepoGit = "none"
	GitLocal  RepoGit = "local"
	GitRemote RepoGit = "remote"
)

// RepoCreate is a repo to make: a plain folder, a repository of its own, or a clone of a remote. An empty Git is a plain folder. A Branch given becomes the repo's default branch, unless it names a tag; an empty one clones the remote's default branch, and starts a new repository on main.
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

// fillRepo gives a new, empty checkout its contents. A remote with no branches yet is started like a local repository, pointing at it.
func fillRepo(projectDir, checkout string, request RepoCreate) error {
	remoteURL := ""
	if request.Git == GitRemote {
		if cloned, err := git.CloneUnlessEmpty(projectDir, request.RemoteURL, request.Branch, checkout); err != nil || cloned {
			return err
		}
		remoteURL = request.RemoteURL
	}
	if err := os.WriteFile(filepath.Join(checkout, "README.md"), []byte("# "+request.Name+"\n"), 0o644); err != nil {
		return err
	}
	if request.Git == "" || request.Git == GitNone {
		return nil
	}
	return git.InitWithFirstCommit(checkout, request.Branch, remoteURL, "brood: create repo "+request.Name)
}

func (workspace *Workspace) CreateRepo(request RepoCreate) (RepoTree, error) {
	if err := request.assertComplete(); err != nil {
		return RepoTree{}, err
	}
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return RepoTree{}, err
	}
	withGit := request.Git == GitLocal || request.Git == GitRemote
	if withGit {
		if err := git.AssertIdentity(projectDir); err != nil {
			return RepoTree{}, err
		}
	}
	checkout, err := project.CreateRepo(projectDir, request.Name)
	if err != nil {
		return RepoTree{}, err
	}
	if err := fillRepo(projectDir, checkout, request); err != nil {
		return RepoTree{}, errors.Join(err, project.DeleteRepo(projectDir, request.Name))
	}
	// git clone --branch also takes a tag, which leaves a detached checkout and no branch to lead with.
	if withGit && request.Branch != "" && worktree.HasBranch(worktree.Repo{Project: projectDir, Name: request.Name}, request.Branch) {
		if _, err := workspace.Store.Update(func(next *config.Config) error {
			next.Repos[config.RepoKey(projectDir, request.Name)] = config.RepoSettings{DefaultBranch: request.Branch}
			return nil
		}); err != nil {
			return RepoTree{}, errors.Join(err, project.DeleteRepo(projectDir, request.Name))
		}
	}
	return repoTree(RepoRoot(request.Name), request.Name, checkout)
}

func (workspace *Workspace) DeleteRepo(name string) error {
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return err
	}
	defer workspace.lockRepo(config.RepoKey(projectDir, name))()
	_, err = workspace.Store.Update(func(next *config.Config) error {
		if err := project.DeleteRepo(projectDir, name); err != nil {
			return err
		}
		next.RenameRepo(config.RepoKey(projectDir, name), "")
		return nil
	})
	return err
}

// RepoDetails is what a repo's settings show: whether it is a repository, where its origin is, and its default branch.
type RepoDetails struct {
	Name          string `json:"name"`
	IsRepository  bool   `json:"isRepository"`
	RemoteURL     string `json:"remoteUrl,omitempty"`
	DefaultBranch string `json:"defaultBranch,omitempty"`
}

func (workspace *Workspace) RepoDetails(name string) (RepoDetails, error) {
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return RepoDetails{}, err
	}
	checkout, err := project.Checkout(projectDir, name)
	if err != nil {
		return RepoDetails{}, err
	}
	details := RepoDetails{Name: name, IsRepository: isDir(filepath.Join(checkout, ".git"))}
	if !details.IsRepository {
		return details, nil
	}
	if origin, err := git.Output(checkout, "remote", "get-url", "origin"); err == nil {
		details.RemoteURL = origin
	}
	details.DefaultBranch = defaultBranchOf(workspace.Store.Config(), worktree.Repo{Project: projectDir, Name: name})
	return details, nil
}

// SetDefaultBranch chooses the branch new branches are cut from and whose checkout leads the repo. It must be one of the repo's own branches; an empty one goes back to origin's.
func (workspace *Workspace) SetDefaultBranch(name, branch string) (RepoDetails, error) {
	repo, err := workspace.branchedRepo(RepoRoot(name))
	if err != nil {
		return RepoDetails{}, err
	}
	if branch != "" && !worktree.HasBranch(repo.Repo, branch) {
		return RepoDetails{}, apperr.NotFoundf("%s has no branch %s.", name, branch)
	}
	if _, err := workspace.Store.Update(func(next *config.Config) error {
		if branch == "" {
			delete(next.Repos, repo.key)
		} else {
			next.Repos[repo.key] = config.RepoSettings{DefaultBranch: branch}
		}
		return nil
	}); err != nil {
		return RepoDetails{}, err
	}
	return workspace.RepoDetails(name)
}

// RenameRepo moves a repo's folder and its worktrees to the new name, and files its open worktrees under it.
func (workspace *Workspace) RenameRepo(from, to string) error {
	if from == to {
		return nil
	}
	if err := project.AssertName("repo", to); err != nil {
		return err
	}
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return err
	}
	if _, err := project.Checkout(projectDir, from); err != nil {
		return err
	}
	defer workspace.lockRepo(config.RepoKey(projectDir, from))()
	_, err = workspace.Store.Update(func(next *config.Config) error {
		if err := worktree.Rename(worktree.Repo{Project: projectDir, Name: from}, to); err != nil {
			return err
		}
		next.RenameRepo(config.RepoKey(projectDir, from), config.RepoKey(projectDir, to))
		return nil
	})
	return err
}

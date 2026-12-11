package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/file"
	"github.com/SwampPear/brood/backend/internal/project"
	"github.com/SwampPear/brood/backend/internal/utils/git"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

type RepoTree struct {
	Root    string       `json:"root"`
	Label   string       `json:"label,omitempty"`
	Entries []file.Entry `json:"entries"`
	// Changes and Ignored are a repository's, by path; a folder of no repository has neither.
	Changes map[string]git.Change `json:"changes,omitempty"`
	Ignored []string              `json:"ignored,omitempty"`
	// Branch is what a repository's open checkout is on, empty when its HEAD is detached; a folder of no repository has none.
	Branch *string `json:"branch,omitempty"`
}

// repoTree is a checkout's files as git sees them: each change marked, each ignored file listed to be drawn faintly, and each ignored folder left out unread, since node_modules and the like are no one's notes. A .git that git cannot read is no repository to report on, and the files are still shown.
func repoTree(root, label, dir string) (RepoTree, error) {
	repo := RepoTree{Root: root, Label: label}
	ignoredFolders := map[string]bool{}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		status, err := git.StatusOf(dir)
		repo.Changes = status.Changes
		if err == nil {
			repo.Branch = &status.Branch
		}
		for _, path := range status.Ignored {
			if folder, isFolder := strings.CutSuffix(path, "/"); isFolder {
				ignoredFolders[folder] = true
			} else {
				repo.Ignored = append(repo.Ignored, path)
			}
		}
	}
	entries, err := file.ReadTree(dir, func(folder string) bool { return ignoredFolders[folder] })
	repo.Entries = entries
	return repo, err
}

func (workspace *Workspace) Tree() ([]RepoTree, error) {
	if workspace.Store.Config().OpenProject == nil {
		return []RepoTree{}, nil
	}
	docs, err := workspace.OpenDocs()
	if err != nil {
		return nil, err
	}
	return docs.Tree()
}

// Watched is the open project's folder and each repo's checkout by root, read as they stand: nothing is laid out for the asking. No project open, or its folder gone, is nothing to watch.
func (workspace *Workspace) Watched() (string, map[string]string) {
	checkouts := map[string]string{}
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return "", checkouts
	}
	held := workspace.Store.Config()
	repos, _ := project.Repos(projectDir)
	for _, name := range repos {
		if checkout, err := checkoutOf(projectDir, name, ""); err == nil {
			checkouts[RepoRoot(name)] = checkout
		}
		for _, checkout := range worktreesOf(held, projectDir, name) {
			checkouts[worktreeRoot(name, checkout.Name)] = worktree.Repo{Project: projectDir, Name: name}.FolderOf(checkout)
		}
	}
	return projectDir, checkouts
}

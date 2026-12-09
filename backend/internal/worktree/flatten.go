package worktree

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

// legacyPrimary is the folder in .repos/<repo> that held a repo's primary checkout before the checkout became .repos/<repo> itself.
const legacyPrimary = "local"

// Flatten moves each repo of a project kept the old way, its primary checkout in .repos/<repo>/local and branches' checkouts beside it, into the layout brood keeps now: the checkout up into .repos/<repo>, and the branches' checkouts into .brood/worktrees/<repo>. git is told where each went, so no worktree loses its repository. A repo already in the new layout is left alone.
func Flatten(project string) error {
	names, err := home.Repos(project)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := flatten(Repo{Project: project, Name: name}); err != nil {
			return err
		}
	}
	return nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// keptTheOldWay answers whether a repo's folder holds local and, beside it, nothing but branches' checkouts: a repo in the new layout may well have a folder named local of its own.
func keptTheOldWay(dir string) (bool, error) {
	if !isDir(filepath.Join(dir, legacyPrimary)) {
		return false, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name != legacyPrimary && name != ".DS_Store" && !isFile(filepath.Join(dir, name, ".git")) {
			return false, nil
		}
	}
	return true, nil
}

func flatten(repo Repo) error {
	dir := repo.primary()
	oldLayout, err := keptTheOldWay(dir)
	if err != nil || !oldLayout {
		return err
	}
	old := filepath.Join(dir, legacyPrimary)
	isRepository := isDir(filepath.Join(old, ".git"))
	linked := []string{}
	if isRepository {
		if linked, err = moveCheckoutsBeside(repo, old); err != nil {
			return err
		}
	}
	if err := liftUp(old, dir); err != nil {
		return err
	}
	if !isRepository || len(linked) == 0 {
		return nil
	}
	_, err = git.Run(dir, append([]string{"worktree", "repair"}, linked...)...)
	return err
}

// moveCheckoutsBeside moves every worktree beside local into the repo's worktrees folder, and answers with where each of the repo's worktrees now is.
func moveCheckoutsBeside(repo Repo, old string) ([]string, error) {
	checkouts, err := git.Worktrees(old)
	if err != nil {
		return nil, err
	}
	beside := home.Real(repo.primary())
	linked := []string{}
	for _, checkout := range checkouts {
		if checkout.Prunable || checkout.Path == home.Real(old) {
			continue
		}
		if filepath.Dir(checkout.Path) != beside {
			linked = append(linked, checkout.Path)
			continue
		}
		folder := filepath.Join(repo.worktrees(), filepath.Base(checkout.Path))
		if err := assertFolderFree(repo, folder); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(repo.path(repo.worktrees()), 0o755); err != nil {
			return nil, err
		}
		if _, err := git.Run(old, "worktree", "move", checkout.Path, repo.path(folder)); err != nil {
			return nil, err
		}
		linked = append(linked, repo.path(folder))
	}
	return linked, nil
}

// liftUp makes local the repo's folder by way of a hidden sibling, which nothing lists while the two trade places.
func liftUp(old, dir string) error {
	passing := filepath.Join(filepath.Dir(dir), "."+filepath.Base(dir)+"."+legacyPrimary)
	if _, err := os.Lstat(passing); err == nil {
		return apperr.Takenf("%s is in the way of moving %s up.", passing, old)
	}
	if err := os.Rename(old, passing); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, ".DS_Store")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.Join(err, os.Rename(passing, old))
	}
	if err := os.Remove(dir); err != nil {
		return errors.Join(err, os.Rename(passing, old))
	}
	return os.Rename(passing, dir)
}

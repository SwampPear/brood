package worktree

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

// legacyPrimary is the folder in .repos/<repo> that held a repo's primary checkout before the checkout became .repos/<repo> itself.
const legacyPrimary = "local"

// Flatten moves each repo of a project kept the old way, its primary checkout in .repos/<repo>/local and branches' checkouts beside it, into the layout brood keeps now: the checkout up into .repos/<repo>, and everything beside it into .brood/worktrees/<repo>. git is told where each worktree went, so none loses its repository. A repo already in the new layout is left alone, and one a stopped run left half moved is finished.
func Flatten(project string) error {
	if err := finishLiftUps(project); err != nil {
		return err
	}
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
	linked, err := moveEverythingBeside(repo, old)
	if err != nil {
		return err
	}
	if err := liftUp(old, dir); err != nil {
		return err
	}
	if !isDir(filepath.Join(dir, ".git")) {
		return nil
	}
	return repair(dir, linked)
}

// moveEverythingBeside empties the repo's folder of all but local, each checkout beside it into the repo's worktrees folder, and answers with where each of the repo's worktrees now is. A worktree git knows is moved by git, a locked one too; a folder git does not know, a stale checkout or another repository, is moved as it is.
func moveEverythingBeside(repo Repo, old string) ([]string, error) {
	known := map[string]bool{}
	linked := []string{}
	if isDir(filepath.Join(old, ".git")) {
		checkouts, err := git.Worktrees(old)
		if err != nil {
			return nil, err
		}
		beside := home.Real(repo.primary())
		for _, checkout := range checkouts[1:] {
			if filepath.Dir(checkout.Path) == beside && !checkout.Prunable {
				known[filepath.Base(checkout.Path)] = true
			} else {
				linked = append(linked, checkout.Path)
			}
		}
	}
	entries, err := os.ReadDir(repo.primary())
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == legacyPrimary || name == ".DS_Store" {
			continue
		}
		folder := filepath.Join(repo.worktrees(), name)
		if err := assertFolderFree(repo, folder); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(repo.path(repo.worktrees()), 0o755); err != nil {
			return nil, err
		}
		from, to := filepath.Join(repo.primary(), name), repo.path(folder)
		if !known[name] {
			if err := os.Rename(from, to); err != nil {
				return nil, err
			}
			continue
		}
		if _, err := git.Run(old, "worktree", "move", "--force", "--force", from, to); err != nil {
			return nil, err
		}
		linked = append(linked, to)
	}
	return linked, nil
}

// finishLiftUps finishes a repo a stopped run left in its hidden passing folder, its own folder already taken away, and tells git where its worktrees are.
func finishLiftUps(project string) error {
	parent := filepath.Join(project, home.ReposFolder)
	entries, err := os.ReadDir(parent)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name, passing := strings.CutSuffix(strings.TrimPrefix(entry.Name(), "."), "."+legacyPrimary)
		if !passing || !strings.HasPrefix(entry.Name(), ".") || name == "" {
			continue
		}
		repo := Repo{Project: project, Name: name}
		if _, err := os.Lstat(repo.primary()); err == nil {
			continue
		}
		if err := os.Rename(filepath.Join(parent, entry.Name()), repo.primary()); err != nil {
			return err
		}
		if !isDir(filepath.Join(repo.primary(), ".git")) {
			continue
		}
		folders, _ := home.Folders(repo.path(repo.worktrees()))
		linked := []string{}
		for _, folder := range folders {
			linked = append(linked, filepath.Join(repo.path(repo.worktrees()), folder))
		}
		if err := repair(repo.primary(), linked); err != nil {
			return err
		}
	}
	return nil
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

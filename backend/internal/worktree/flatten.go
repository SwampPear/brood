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
	if err := repair(dir, linked); err != nil {
		return err
	}
	return relinkSubmodules(linked)
}

// relinkSubmodules has git point each worktree's submodules at their repositories again, written relative as git writes them: the links it wrote lead nowhere once the repo's git folder has moved, and worktree repair does not reach them. Only a submodule .gitmodules lists and git links by a .git file is touched, so a clone of the user's own is never folded into the repo, and one worktree git refuses leaves the rest relinked.
func relinkSubmodules(linked []string) error {
	var failed []error
	for _, worktree := range linked {
		submodules := linkedSubmodules(worktree)
		if len(submodules) == 0 {
			continue
		}
		if _, err := git.Run(worktree, append([]string{"submodule", "absorbgitdirs", "--"}, submodules...)...); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

func linkedSubmodules(worktree string) []string {
	if !isFile(filepath.Join(worktree, ".gitmodules")) || !isFile(filepath.Join(worktree, ".git")) {
		return nil
	}
	listed, err := git.Run(worktree, "config", "--file", ".gitmodules", "--get-regexp", `^submodule\..*\.path$`)
	if err != nil {
		return nil
	}
	submodules := []string{}
	for _, line := range strings.Split(strings.TrimSpace(listed.Stdout), "\n") {
		if _, path, found := strings.Cut(line, " "); found && isFile(filepath.Join(worktree, path, ".git")) {
			submodules = append(submodules, path)
		}
	}
	return submodules
}

// moveEverythingBeside empties the repo's folder of all but local into the repo's worktrees folder, each entry moved as it is, and answers with where each of the repo's worktrees now is for git to be told. A move by git is refused for a worktree with submodules, which would leave the project unable to open. Every destination is checked before the first move, so a taken one moves nothing.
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
			if filepath.Dir(checkout.Path) == beside {
				known[filepath.Base(checkout.Path)] = true
			} else if !checkout.Prunable {
				linked = append(linked, checkout.Path)
			}
		}
	}
	entries, err := os.ReadDir(repo.primary())
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if name := entry.Name(); name != legacyPrimary && name != ".DS_Store" {
			names = append(names, name)
		}
	}
	for _, name := range names {
		if err := assertFolderFree(repo, filepath.Join(repo.worktrees(), name)); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(repo.path(repo.worktrees()), 0o755); err != nil {
		return nil, err
	}
	for _, name := range names {
		to := repo.path(filepath.Join(repo.worktrees(), name))
		if err := os.Rename(filepath.Join(repo.primary(), name), to); err != nil {
			return nil, err
		}
		if known[name] {
			linked = append(linked, to)
		}
	}
	return linked, nil
}

// finishLiftUps finishes a repo a stopped run left in its hidden passing folder, its own folder emptied or already taken away, and tells git where its worktrees are.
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
		os.Remove(filepath.Join(repo.primary(), ".DS_Store"))
		if err := os.Remove(repo.primary()); err != nil && !errors.Is(err, os.ErrNotExist) {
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
			if path := filepath.Join(repo.path(repo.worktrees()), folder); worktreeOfRepo(path, repo.primary()) {
				linked = append(linked, path)
			}
		}
		if err := repair(repo.primary(), linked); err != nil {
			return err
		}
		if err := relinkSubmodules(linked); err != nil {
			return err
		}
	}
	return nil
}

// worktreeOfRepo answers whether a folder's .git file points into the repo kept at primary, at any of the places it has been kept.
func worktreeOfRepo(folder, primary string) bool {
	body, err := os.ReadFile(filepath.Join(folder, ".git"))
	if err != nil {
		return false
	}
	gitdir, isLink := strings.CutPrefix(strings.TrimSpace(string(body)), "gitdir: ")
	_, inside := Within(home.Real(primary), gitdir)
	return isLink && inside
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

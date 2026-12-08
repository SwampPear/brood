// Package home is where the projects live: one folder per project, and in it the project's own notes and a .repos folder holding one folder per repo with its primary checkout, local; a branch's own checkouts are in .brood/worktrees/<repo>.
package home

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
)

const (
	ReposFolder     = ".repos"
	PrimaryCheckout = "local"
	movingFolder    = ".repos-moving"
	ContextFolder   = ".brood"
	WorktreesFolder = "worktrees"
)

func DefaultDir() (string, error) {
	user, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(user, ".brood"), nil
}

func AssertName(what, name string) error {
	switch {
	case name == "":
		return apperr.Invalidf("A %s needs a name.", what)
	case strings.ContainsAny(name, `/\`):
		return apperr.Invalidf("A %s name cannot hold a slash.", what)
	case strings.Contains(name, ":"):
		return apperr.Invalidf("A %s name cannot hold a colon.", what)
	case strings.HasPrefix(name, "."):
		return apperr.Invalidf("A %s name cannot start with a dot.", what)
	}
	return nil
}

// Folders are listed by their spelling on disk, which is the only spelling a name is matched against: a case-insensitive disk would otherwise answer to "FOO" for "Foo" and the config would keep both.
func Folders(dir string) ([]string, error) {
	found, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, item := range found {
		if item.IsDir() && !strings.HasPrefix(item.Name(), ".") {
			names = append(names, item.Name())
		}
	}
	return names, nil
}

func listed(parent, name string) (bool, error) {
	names, err := Folders(parent)
	return slices.Contains(names, name), err
}

func Find(what, parent, name string) (string, error) {
	if err := AssertName(what, name); err != nil {
		return "", err
	}
	found, err := listed(parent, name)
	if err != nil {
		return "", err
	}
	if !found {
		return "", apperr.NotFoundf("There is no %s named %s.", what, name)
	}
	return filepath.Join(parent, name), nil
}

func Create(what, parent, name string) (string, error) {
	if err := AssertName(what, name); err != nil {
		return "", err
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	dir := filepath.Join(parent, name)
	err := os.Mkdir(dir, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return "", apperr.Takenf("%s already exists.", name)
	}
	return dir, err
}

func Rename(what, parent, from, to string) error {
	source, err := Find(what, parent, from)
	if err != nil {
		return err
	}
	if err := AssertName(what, to); err != nil {
		return err
	}
	alreadyListed, err := listed(parent, to)
	if err != nil {
		return err
	}
	target := filepath.Join(parent, to)
	_, statErr := os.Lstat(target)
	onlyRecasing := statErr == nil && strings.EqualFold(from, to)
	if alreadyListed || (statErr == nil && !onlyRecasing) {
		return apperr.Takenf("%s already exists.", to)
	}
	return os.Rename(source, target)
}

// Prepare gives a project the folder brood keeps its context in.
func Prepare(project string) error {
	return os.MkdirAll(filepath.Join(project, ContextFolder), 0o755)
}

func Delete(what, parent, name string) error {
	dir, err := Find(what, parent, name)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// Layered answers whether a project keeps its repos in .repos. A project that does not is one from before .repos, whose top-level folders are its repos and which has no notes of its own.
func Layered(project string) bool {
	info, err := os.Stat(filepath.Join(project, ReposFolder))
	return err == nil && info.IsDir()
}

func reposParent(project string) string {
	if Layered(project) {
		return filepath.Join(project, ReposFolder)
	}
	return project
}

func Repos(project string) ([]string, error) {
	return Folders(reposParent(project))
}

// Checkout is the folder holding a repo's files: its primary checkout, or the repo's own folder in a project from before .repos.
func Checkout(project, name string) (string, error) {
	if _, err := Find("repo", reposParent(project), name); err != nil {
		return "", err
	}
	return PrimaryOf(project, name), nil
}

// PrimaryOf is the folder holding a repo's own files, unchecked: .repos/<name>/local, or the repo's folder in a project from before .repos.
func PrimaryOf(project, name string) string {
	if Layered(project) {
		return filepath.Join(project, ReposFolder, name, PrimaryCheckout)
	}
	return filepath.Join(project, name)
}

// CreateRepo makes the repo's folder and its empty primary checkout, and answers with the checkout.
func CreateRepo(project, name string) (string, error) {
	dir, err := Create("repo", reposParent(project), name)
	if err != nil || !Layered(project) {
		return dir, err
	}
	checkout := filepath.Join(dir, PrimaryCheckout)
	return checkout, os.Mkdir(checkout, 0o755)
}

// DeleteRepo takes a repo's folder in .repos and its worktrees in .brood with it.
func DeleteRepo(project, name string) error {
	if err := Delete("repo", reposParent(project), name); err != nil {
		return err
	}
	return os.RemoveAll(filepath.Join(project, ContextFolder, WorktreesFolder, name))
}

// LayOut moves a project's top-level folders, its repos from before .repos, each to .repos/<name>/local. They are gathered under .repos-moving and renamed into place last, so a project is never read half laid out, and a run that stopped part way is finished by the next. The worktrees of every repository moved, and every folder moved that is itself a worktree, are mended afterwards; that failing is answered as repairs, apart from err, since the move itself is done and stays done.
func LayOut(project string) (repairs error, err error) {
	if Layered(project) {
		return nil, nil
	}
	names, err := Folders(project)
	if err != nil {
		return nil, err
	}
	realProject := Real(project)
	before := map[string]string{}
	for _, name := range names {
		before[filepath.Join(realProject, name)] = filepath.Join(realProject, ReposFolder, name, PrimaryCheckout)
	}
	links := ReadGitLinks(slices.Collect(maps.Keys(before)))
	moving := filepath.Join(project, movingFolder)
	if err := os.MkdirAll(moving, 0o755); err != nil {
		return nil, err
	}
	for _, name := range names {
		if err := os.MkdirAll(filepath.Join(moving, name), 0o755); err != nil {
			return nil, err
		}
		if err := os.Rename(filepath.Join(project, name), filepath.Join(moving, name, PrimaryCheckout)); err != nil {
			return nil, err
		}
	}
	if err := os.Rename(moving, filepath.Join(project, ReposFolder)); err != nil {
		return nil, err
	}
	return links.Repair(movedBy(before)), nil
}

// Checkouts is every checkout folder in a project's .repos, the primary ones and the worktrees beside them, with links resolved.
func Checkouts(project string) []string {
	checkouts := []string{}
	repos, _ := Repos(project)
	for _, name := range repos {
		inside, _ := os.ReadDir(filepath.Join(project, ReposFolder, name))
		for _, checkout := range inside {
			if checkout.IsDir() {
				checkouts = append(checkouts, Real(filepath.Join(project, ReposFolder, name, checkout.Name())))
			}
		}
	}
	return checkouts
}

// Real is a path with its links resolved, the way git records one.
func Real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

// GitLinks is what a move of folders will break, read before the move: a repository and each of its worktrees record one another's absolute paths, and git records them with every link resolved.
type GitLinks struct {
	// worktrees is each repository among the folders, and the worktrees it records wherever they are.
	worktrees map[string][]string
	// strays are folders that are worktrees of a repository not among them.
	strays []string
}

func ReadGitLinks(folders []string) GitLinks {
	links := GitLinks{worktrees: map[string][]string{}}
	covered := map[string]bool{}
	for _, folder := range folders {
		if info, err := os.Stat(filepath.Join(folder, ".git")); err != nil || !info.IsDir() {
			continue
		}
		worktrees, err := git.Worktrees(folder)
		if err != nil {
			continue
		}
		for _, worktree := range worktrees[1:] {
			links.worktrees[folder] = append(links.worktrees[folder], worktree.Path)
			covered[worktree.Path] = true
		}
	}
	for _, folder := range folders {
		if info, err := os.Stat(filepath.Join(folder, ".git")); err == nil && !info.IsDir() && !covered[folder] {
			links.strays = append(links.strays, folder)
		}
	}
	return links
}

// movedBy answers where a path is after a move of folders, given where each folder went; a path in none of them stayed where it was.
func movedBy(folders map[string]string) func(string) string {
	return func(path string) string {
		for from, to := range folders {
			if path == from {
				return to
			}
			if rest, inside := strings.CutPrefix(path, from+string(filepath.Separator)); inside {
				return filepath.Join(to, rest)
			}
		}
		return path
	}
}

// Repair hands each repository the new folder of every worktree it records, which git mends in both directions, and has each stray worktree find its repository again. Every repository is tried, whatever one says.
func (links GitLinks) Repair(moved func(string) string) error {
	var failures []error
	for repository, worktrees := range links.worktrees {
		args := []string{"worktree", "repair"}
		for _, worktree := range worktrees {
			if _, err := os.Stat(moved(worktree)); err == nil {
				args = append(args, moved(worktree))
			}
		}
		if _, err := git.Run(moved(repository), args...); err != nil {
			failures = append(failures, err)
		}
	}
	for _, stray := range links.strays {
		if _, err := git.Run(moved(stray), "worktree", "repair"); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// MovedProject is movedBy for a whole project folder renamed.
func MovedProject(from, to string) func(string) string {
	return movedBy(map[string]string{from: to})
}

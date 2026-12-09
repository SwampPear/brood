// Package home is how brood's folders are laid out: the home holds a folder per profile, <profile>/profile.json, and a profile's folder holds its projects; a project is its own notes and a .repos folder holding each repo's primary checkout, .repos/<repo>; a branch's own checkouts are in .brood/worktrees/<repo>.
package home

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

const (
	ProfileFile     = "profile.json"
	ReposFolder     = ".repos"
	ContextFolder   = ".brood"
	WorktreesFolder = "worktrees"
	AsleepFolder    = "asleep"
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

func foldersHolding(parent string, holds func(dir string) bool) ([]string, error) {
	names, err := Folders(parent)
	return slices.DeleteFunc(names, func(name string) bool { return !holds(filepath.Join(parent, name)) }), err
}

// Profiles is the folders of the home that hold a profile.json.
func Profiles(home string) ([]string, error) {
	return foldersHolding(home, func(dir string) bool {
		info, err := os.Stat(filepath.Join(dir, ProfileFile))
		return err == nil && !info.IsDir()
	})
}

// Projects is the folders of a profile that are brood projects.
func Projects(profile string) ([]string, error) {
	return foldersHolding(profile, func(dir string) bool { return AssertProject(dir) == nil })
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

// AssertProject refuses a folder that is not a brood project: one is a folder of notes with its repos in .repos.
func AssertProject(project string) error {
	info, err := os.Stat(filepath.Join(project, ReposFolder))
	if err == nil && info.IsDir() {
		return nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return apperr.Invalidf("%s is not a brood project: it has no %s folder.", project, ReposFolder)
}

func reposParent(project string) string {
	return filepath.Join(project, ReposFolder)
}

func Repos(project string) ([]string, error) {
	return Folders(reposParent(project))
}

// Checkout is the folder holding a repo's files, its primary checkout, refused when there is no such repo.
func Checkout(project, name string) (string, error) {
	if _, err := Find("repo", reposParent(project), name); err != nil {
		return "", err
	}
	return PrimaryOf(project, name), nil
}

// PrimaryOf is the folder holding a repo's own files, unchecked: .repos/<name>.
func PrimaryOf(project, name string) string {
	return filepath.Join(reposParent(project), name)
}

// CreateRepo makes the repo's folder, empty, which is its primary checkout.
func CreateRepo(project, name string) (string, error) {
	return Create("repo", reposParent(project), name)
}

// DeleteRepo takes a repo's folder in .repos and its worktrees and sleeping worktrees in .brood with it.
func DeleteRepo(project, name string) error {
	if err := Delete("repo", reposParent(project), name); err != nil {
		return err
	}
	return errors.Join(
		os.RemoveAll(filepath.Join(project, ContextFolder, WorktreesFolder, name)),
		os.RemoveAll(filepath.Join(project, ContextFolder, AsleepFolder, name)),
	)
}

// Real is a path with its links resolved, the way git records one.
func Real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

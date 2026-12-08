// Package home is how a project folder is laid out: the project's own notes and a .repos folder holding one folder per repo with its primary checkout, local; a branch's own checkouts are in .brood/worktrees/<repo>.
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
	ReposFolder     = ".repos"
	PrimaryCheckout = "local"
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

// Real is a path with its links resolved, the way git records one.
func Real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

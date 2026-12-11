// Package project is how a project folder is laid out: a project is its own notes and a .repos folder holding each repo's primary checkout, .repos/<repo>; a branch's own checkouts are in .brood/worktrees/<repo>.
package project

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
	ReposFolder   = ".repos"
	ContextFolder = ".brood"
	// WorktreesFolder and AsleepFolder are relative to the project, and hold a folder for each repo.
	WorktreesFolder = ContextFolder + "/worktrees"
	AsleepFolder    = ContextFolder + "/asleep"
)

// folders are listed by their spelling on disk, which is the only spelling a name is matched against: a case-insensitive disk would otherwise answer to "FOO" for "Foo" and the config would keep both.
func folders(dir string) ([]string, error) {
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

// AssertName refuses a name that cannot be a folder's of its own, or that brood would hide.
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

// Prepare gives a project the folder brood keeps its context in, and lays out one kept before automations became agents as brood keeps it now.
func Prepare(project string) error {
	if err := os.MkdirAll(filepath.Join(project, ContextFolder), 0o755); err != nil {
		return err
	}
	return MoveFromBeforeRename(project)
}

// Repos is the name of every repo in the project.
func Repos(project string) ([]string, error) {
	return folders(filepath.Join(project, ReposFolder))
}

// PrimaryOf is the folder holding a repo's own files, unchecked: .repos/<name>.
func PrimaryOf(project, name string) string {
	return filepath.Join(project, ReposFolder, name)
}

// Checkout is the folder holding a repo's files, its primary checkout, refused when there is no such repo.
func Checkout(project, name string) (string, error) {
	if err := AssertName("repo", name); err != nil {
		return "", err
	}
	names, err := Repos(project)
	if err != nil {
		return "", err
	}
	if !slices.Contains(names, name) {
		return "", apperr.NotFoundf("There is no repo named %s.", name)
	}
	return PrimaryOf(project, name), nil
}

// CreateRepo makes the repo's folder, empty, which is its primary checkout.
func CreateRepo(project, name string) (string, error) {
	if err := AssertName("repo", name); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(project, ReposFolder), 0o755); err != nil {
		return "", err
	}
	dir := PrimaryOf(project, name)
	if err := os.Mkdir(dir, 0o755); errors.Is(err, fs.ErrExist) {
		return "", apperr.Takenf("%s already exists.", name)
	} else if err != nil {
		return "", err
	}
	return dir, nil
}

// DeleteRepo takes a repo's folder in .repos and its worktrees and sleeping worktrees in .brood with it.
func DeleteRepo(project, name string) error {
	dir, err := Checkout(project, name)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return errors.Join(
		os.RemoveAll(filepath.Join(project, WorktreesFolder, name)),
		os.RemoveAll(filepath.Join(project, AsleepFolder, name)),
	)
}

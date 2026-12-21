package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The folders brood keeps in a project's folder, beside its notes.
const (
	ReposFolder     = ".repos"    // each repo's primary checkout, .repos/<repo>
	ContextFolder   = ".brood"    // what brood itself keeps of the project
	WorktreesFolder = "worktrees" // in the context folder: each branch's own checkout, worktrees/<repo>/<folder>
)

// Refuses a name that cannot be a folder's of its own, or that brood would hide.
func CheckName(name string) error {
	switch {
	case name == "":
		return errors.New("a project needs a name")
	case strings.ContainsAny(name, `/\`):
		return errors.New("a project name cannot hold a slash")
	case strings.Contains(name, ":"):
		return errors.New("a project name cannot hold a colon")
	case strings.HasPrefix(name, "."):
		return errors.New("a project name cannot start with a dot")
	}

	return nil
}

// Refuses a folder that is not a project: one is a folder of notes with its repos in .repos.
func Check(folder string) error {
	found, err := isProject(folder)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%s is not a brood project: it has no %s folder", folder, ReposFolder)
	}

	return nil
}

// Makes a project's folder in the parent, with its .repos, and returns it. A folder already there is refused, not adopted.
func Create(parent, name string) (string, error) {
	// check the name
	if err := CheckName(name); err != nil {
		return "", err
	}

	// make the folder
	folder := filepath.Join(parent, name)
	if err := os.Mkdir(folder, 0o755); errors.Is(err, os.ErrExist) {
		return "", failure.Taken("%s already exists", name)
	} else if err != nil {
		return "", err
	}

	// make its .repos, or leave nothing behind
	if err := os.Mkdir(filepath.Join(folder, ReposFolder), 0o755); err != nil {
		_ = os.RemoveAll(folder)
		return "", err
	}

	return folder, nil
}

// Deletes a project's folder with every repo in it. A folder that is gone, or is not a project, is left as it is.
func Delete(folder string) error {
	found, err := isProject(folder)
	if err != nil || !found {
		return err
	}

	return os.RemoveAll(folder)
}

// Reports whether the folder is a project.
func isProject(folder string) (bool, error) {
	info, err := os.Stat(filepath.Join(folder, ReposFolder))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return info.IsDir(), nil
}

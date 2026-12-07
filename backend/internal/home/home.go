// Package home is where the projects live: one folder per project, one folder per repo inside it.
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

func Delete(what, parent, name string) error {
	dir, err := Find(what, parent, name)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

func CreateRepo(project, name string) (string, error) {
	dir, err := Create("repo", project, name)
	if err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "README.md"), []byte("# "+name+"\n"), 0o644)
}

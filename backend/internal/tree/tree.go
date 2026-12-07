// Package tree reads a folder as the sidebar draws it and makes the changes the sidebar asks for, confined to that folder.
package tree

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

type Kind string

const (
	File   Kind = "file"
	Folder Kind = "dir"
)

type Entry struct {
	Kind     Kind
	Path     string
	Name     string
	Children []Entry
}

func (entry Entry) MarshalJSON() ([]byte, error) {
	if entry.Kind == File {
		return json.Marshal(struct {
			Kind Kind   `json:"kind"`
			Path string `json:"path"`
			Name string `json:"name"`
		}{entry.Kind, entry.Path, entry.Name})
	}
	return json.Marshal(struct {
		Kind     Kind    `json:"kind"`
		Path     string  `json:"path"`
		Name     string  `json:"name"`
		Children []Entry `json:"children"`
	}{entry.Kind, entry.Path, entry.Name, append([]Entry{}, entry.Children...)})
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }

func Read(dir string) ([]Entry, error) {
	return read(os.DirFS(dir), ".")
}

func read(fsys fs.FS, folder string) ([]Entry, error) {
	found, err := fs.ReadDir(fsys, folder)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, item := range found {
		if hidden(item.Name()) {
			continue
		}
		entryPath := path.Join(folder, item.Name())
		if !item.IsDir() {
			entries = append(entries, Entry{Kind: File, Path: entryPath, Name: item.Name()})
			continue
		}
		children, err := read(fsys, entryPath)
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{Kind: Folder, Path: entryPath, Name: item.Name(), Children: children})
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		if a.Kind != b.Kind {
			if a.Kind == Folder {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return entries, nil
}

func checkPath(entryPath string) error {
	if entryPath == "" || !fs.ValidPath(entryPath) || entryPath == "." {
		return apperr.Invalidf("%q is not a path inside the repo.", entryPath)
	}
	return nil
}

func exists(confined *os.Root, entryPath string) bool {
	_, err := confined.Lstat(entryPath)
	return err == nil
}

func within(dir string, change func(confined *os.Root) error) error {
	confined, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer confined.Close()
	return change(confined)
}

func Create(dir, entryPath string, kind Kind) error {
	if kind != File && kind != Folder {
		return apperr.Invalidf("A document is a %s or a %s.", File, Folder)
	}
	if err := checkPath(entryPath); err != nil {
		return err
	}
	return within(dir, func(confined *os.Root) error {
		if exists(confined, entryPath) {
			return apperr.Takenf("%s is already here.", path.Base(entryPath))
		}
		if kind == Folder {
			return confined.MkdirAll(entryPath, 0o755)
		}
		if err := confined.MkdirAll(path.Dir(entryPath), 0o755); err != nil {
			return err
		}
		return confined.WriteFile(entryPath, nil, 0o644)
	})
}

func Move(dir, from, to string) error {
	if err := errors.Join(checkPath(from), checkPath(to)); err != nil {
		return err
	}
	if to == from || strings.HasPrefix(to, from+"/") {
		return apperr.Invalidf("%s cannot move into itself.", path.Base(from))
	}
	return within(dir, func(confined *os.Root) error {
		if !exists(confined, from) {
			return apperr.NotFoundf("%s is not here.", from)
		}
		if exists(confined, to) {
			return apperr.Takenf("%s is already here.", path.Base(to))
		}
		return confined.Rename(from, to)
	})
}

func Remove(dir, entryPath string) error {
	if err := checkPath(entryPath); err != nil {
		return err
	}
	return within(dir, func(confined *os.Root) error {
		if !exists(confined, entryPath) {
			return apperr.NotFoundf("%s is not here.", entryPath)
		}
		return confined.RemoveAll(entryPath)
	})
}

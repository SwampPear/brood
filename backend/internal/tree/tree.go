// Package tree reads a folder as the sidebar draws it and makes the changes the sidebar asks for, confined to that folder.
package tree

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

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

// hidden is what no tree shows: git's own folder, and the file Finder leaves in each folder it opens. Every other dot name is shown.
func hidden(name string) bool { return name == ".git" || name == ".DS_Store" }

func Read(dir string) ([]Entry, error) {
	return ReadWithout(dir, func(string) bool { return false })
}

// ReadWithout leaves out, without reading inside, each folder skipped answers true for by its path.
func ReadWithout(dir string, skipped func(folder string) bool) ([]Entry, error) {
	return read(os.DirFS(dir), ".", skipped)
}

func read(fsys fs.FS, folder string, skipped func(folder string) bool) ([]Entry, error) {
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
		if skipped(entryPath) {
			continue
		}
		children, err := read(fsys, entryPath, skipped)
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

func ReadText(dir, entryPath string) (string, error) {
	if err := checkPath(entryPath); err != nil {
		return "", err
	}
	var text string
	err := within(dir, func(confined *os.Root) error {
		info, err := confined.Stat(entryPath)
		if errors.Is(err, fs.ErrNotExist) {
			return apperr.NotFoundf("%s is not here.", entryPath)
		}
		if err != nil {
			return err
		}
		if info.IsDir() {
			return apperr.Invalidf("%s is a folder.", entryPath)
		}
		body, err := confined.ReadFile(entryPath)
		text = string(body)
		return err
	})
	return text, err
}

func WriteText(dir, entryPath, text string) error {
	if err := checkPath(entryPath); err != nil {
		return err
	}
	return within(dir, func(confined *os.Root) error {
		if info, err := confined.Stat(entryPath); err == nil && info.IsDir() {
			return apperr.Invalidf("%s is a folder.", entryPath)
		}
		if err := confined.MkdirAll(path.Dir(entryPath), 0o755); err != nil {
			return err
		}
		return confined.WriteFile(entryPath, []byte(text), 0o644)
	})
}

type Match struct {
	Path string
	Line int
	Text string
}

// largestSearched skips what is too big to be a document somebody wrote.
const largestSearched = 1 << 20

// Flatten is every entry under entries, each folder before what it holds.
func Flatten(entries []Entry) []Entry {
	flat := []Entry{}
	for _, entry := range entries {
		flat = append(flat, entry)
		flat = append(flat, Flatten(entry.Children)...)
	}
	return flat
}

// Search finds the lines that mention query, matched without case, in the files the sidebar draws, stopping at limit.
func Search(dir, query string, limit int) ([]Match, error) {
	return SearchWithout(dir, query, limit, func(string) bool { return false })
}

// SearchWithout searches as Search does, leaving out each folder ReadWithout would.
func SearchWithout(dir, query string, limit int, skipped func(folder string) bool) ([]Match, error) {
	entries, err := ReadWithout(dir, skipped)
	if err != nil {
		return nil, err
	}
	wanted := strings.ToLower(query)
	found := []Match{}
	err = within(dir, func(confined *os.Root) error {
		for _, entry := range Flatten(entries) {
			file := entry.Path
			if entry.Kind != File {
				continue
			}
			if info, err := confined.Stat(file); err != nil || info.Size() > largestSearched {
				continue
			}
			body, err := confined.ReadFile(file)
			if err != nil || bytes.IndexByte(body, 0) >= 0 {
				continue
			}
			for index, line := range strings.Split(string(body), "\n") {
				if len(found) == limit {
					return nil
				}
				if strings.Contains(strings.ToLower(line), wanted) {
					found = append(found, Match{Path: file, Line: index + 1, Text: strings.TrimSpace(line)})
				}
			}
		}
		return nil
	})
	return found, err
}

// The largest file opened as text; an open document is re-read every second while it is shown.
const MaxTextBytes = 4 << 20

func ReadFile(dir, entryPath string) (string, error) {
	if err := checkPath(entryPath); err != nil {
		return "", err
	}
	var text string
	err := within(dir, func(confined *os.Root) error {
		info, err := confined.Stat(entryPath)
		if err != nil {
			return apperr.NotFoundf("%s is not here.", entryPath)
		}
		if info.IsDir() {
			return apperr.Invalidf("%s is a folder.", path.Base(entryPath))
		}
		if !info.Mode().IsRegular() {
			return apperr.Invalidf("%s is not a file that can be opened as text.", path.Base(entryPath))
		}
		if info.Size() > MaxTextBytes {
			return apperr.Invalidf("%s is too large to open.", path.Base(entryPath))
		}
		content, err := confined.ReadFile(entryPath)
		if err != nil {
			return err
		}
		if !utf8.Valid(content) {
			return apperr.Invalidf("%s is not text.", path.Base(entryPath))
		}
		text = string(content)
		return nil
	})
	return text, err
}

// The largest image served for a document to show, such as a picture a notebook's markdown links to.
const MaxImageBytes = 32 << 20

var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".bmp":  "image/bmp",
	".svg":  "image/svg+xml",
}

// ReadImage gives an image file's bytes and MIME type, taken from its extension.
func ReadImage(dir, entryPath string) ([]byte, string, error) {
	if err := checkPath(entryPath); err != nil {
		return nil, "", err
	}
	mimeType, known := imageTypes[strings.ToLower(path.Ext(entryPath))]
	if !known {
		return nil, "", apperr.Invalidf("%s is not an image.", path.Base(entryPath))
	}
	var content []byte
	err := within(dir, func(confined *os.Root) error {
		info, err := confined.Stat(entryPath)
		if err != nil {
			return apperr.NotFoundf("%s is not here.", entryPath)
		}
		if !info.Mode().IsRegular() {
			return apperr.Invalidf("%s is not a file.", path.Base(entryPath))
		}
		if info.Size() > MaxImageBytes {
			return apperr.Invalidf("%s is too large to show.", path.Base(entryPath))
		}
		content, err = confined.ReadFile(entryPath)
		return err
	})
	return content, mimeType, err
}

// WriteFile replaces a file's text in one step, through a hidden file beside it that is renamed over it, so a reader never sees it half written and a failed write leaves it as it was. It refuses a file that is gone rather than making it again: a save still in flight when the file was moved or deleted would otherwise bring it back.
func WriteFile(dir, entryPath, text string) error {
	if err := checkPath(entryPath); err != nil {
		return err
	}
	return within(dir, func(confined *os.Root) error {
		info, err := confined.Stat(entryPath)
		if err != nil {
			return apperr.NotFoundf("%s is not here.", entryPath)
		}
		if info.IsDir() {
			return apperr.Invalidf("%s is a folder.", path.Base(entryPath))
		}
		if !info.Mode().IsRegular() {
			return apperr.Invalidf("%s is not a file that can be opened as text.", path.Base(entryPath))
		}
		saving := path.Join(path.Dir(entryPath), "."+path.Base(entryPath)+"."+rand.Text()+".saving")
		file, err := confined.OpenFile(saving, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, err = file.WriteString(text)
		err = errors.Join(err, file.Sync(), file.Close(), confined.Chmod(saving, info.Mode().Perm()))
		if err == nil {
			err = confined.Rename(saving, entryPath)
		}
		if err != nil {
			confined.Remove(saving)
		}
		return err
	})
}

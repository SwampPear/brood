package project

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// What an entry is.
type EntryKind string

const (
	KindFile   EntryKind = "file"
	KindFolder EntryKind = "dir"
)

// One file or folder in a root.
type Entry struct {
	Kind     EntryKind `json:"kind"`
	Path     string    `json:"path"` // from the root's folder, with slashes
	Name     string    `json:"name"`
	Children []Entry   `json:"children,omitzero"` // a folder's entries, empty when it has none; a file has no list
}

// Returns a root's files, read whole. A repository's checkout leaves out what git ignores there, and the notes leave out the project's repos and its context folder, which are roots of their own.
func ReadRoot(root Root) ([]Entry, error) {
	// find what is left out
	leftOut := []string{}
	if root.Name == ProjectRoot {
		leftOut = []string{ReposFolder, ContextFolder}
	} else if root.Branch != nil {
		ignored, err := git.Ignored(root.Folder)
		if err != nil {
			return nil, err
		}
		leftOut = ignored
	}

	// read the rest
	return readFolder(root.Folder, "", leftOut)
}

// Returns the entries of the folder at the path in a root: folders first, then by name without regard to case. A link is a file and is not followed. A folder that cannot be read fails the whole read.
func readFolder(rootFolder, folderPath string, leftOut []string) ([]Entry, error) {
	// read the folder
	found, err := os.ReadDir(filepath.Join(rootFolder, filepath.FromSlash(folderPath)))
	if err != nil {
		return nil, err
	}

	// keep what is shown, each folder with its own entries
	entries := []Entry{}
	for _, item := range found {
		entry := Entry{Kind: KindFile, Path: path.Join(folderPath, item.Name()), Name: item.Name()}
		if hiddenFromTree(entry.Name) || slices.Contains(leftOut, entry.Path) {
			continue
		}
		if item.IsDir() {
			entry.Kind = KindFolder
			if entry.Children, err = readFolder(rootFolder, entry.Path, leftOut); err != nil {
				return nil, err
			}
		}
		entries = append(entries, entry)
	}

	// order them
	slices.SortStableFunc(entries, compareEntries)

	return entries, nil
}

// Reports whether a name is never shown: git's own folder, and the file Finder leaves in each folder it opens. Every other dot name is shown.
func hiddenFromTree(name string) bool {
	return name == ".git" || name == ".DS_Store"
}

// Orders folders before files, then by name without regard to case.
func compareEntries(a, b Entry) int {
	if a.Kind != b.Kind {
		if a.Kind == KindFolder {
			return -1
		}

		return 1
	}

	return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}

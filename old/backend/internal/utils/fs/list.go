package fs

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type heldList[Item any] struct {
	items []Item
	// modifiedAt and size are the file's as the items were read or written, so a file changed or replaced since is read again.
	modifiedAt time.Time
	size       int64
}

// CappedList is not safe for two goroutines at once: its owner calls it with its own mutex held.
type CappedList[Item any] struct {
	file     string
	maxItems int
	// copyOf answers an item that shares nothing its owner goes on to change, so neither a caller nor the list sees the other's changes.
	copyOf func(Item) Item
	held   map[string]heldList[Item]
}

func (list *CappedList[Item]) copies(items []Item) []Item {
	copies := make([]Item, len(items))
	for index, item := range items {
		copies[index] = list.copyOf(item)
	}
	return copies
}

// NewCappedList is a JSON list kept in each project at the file named, relative to the project's folder, of at most maxItems items, newest first, with a copy held in memory so that changing one item does not read and parse the whole file again.
func NewCappedList[Item any](file string, maxItems int, copyOf func(Item) Item) *CappedList[Item] {
	return &CappedList[Item]{file: file, maxItems: maxItems, copyOf: copyOf, held: map[string]heldList[Item]{}}
}

// Read is a project's items, newest first, and none for a project that has written none.
func (list *CappedList[Item]) Read(projectDir string) ([]Item, error) {
	file := filepath.Join(projectDir, list.file)
	info, err := os.Stat(file)
	if errors.Is(err, os.ErrNotExist) {
		delete(list.held, projectDir)
		return []Item{}, nil
	}
	if err != nil {
		return nil, err
	}
	one, isHeld := list.held[projectDir]
	if !isHeld || !one.modifiedAt.Equal(info.ModTime()) || one.size != info.Size() {
		body, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		items := []Item{}
		if err := json.Unmarshal(body, &items); err != nil {
			return nil, err
		}
		one = heldList[Item]{items: items, modifiedAt: info.ModTime(), size: info.Size()}
		list.held[projectDir] = one
	}
	return list.copies(one.items), nil
}

// Write replaces a project's items with the newest maxItems of those given.
func (list *CappedList[Item]) Write(projectDir string, items []Item) error {
	file := filepath.Join(projectDir, list.file)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	items = list.copies(items[:min(len(items), list.maxItems)])
	delete(list.held, projectDir)
	if err := WriteJSON(file, items); err != nil {
		return err
	}
	if info, err := os.Stat(file); err == nil {
		list.held[projectDir] = heldList[Item]{items: items, modifiedAt: info.ModTime(), size: info.Size()}
	}
	return nil
}

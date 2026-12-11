// Package runlog keeps a project's log of runs: a JSON file of the newest few, with a copy held in memory so that changing one run does not read and parse the whole file again.
package runlog

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/SwampPear/brood/backend/internal/file"
)

type held[Run any] struct {
	runs []Run
	// modifiedAt and size are the file's as the runs were read or written, so a file changed or replaced since is read again.
	modifiedAt time.Time
	size       int64
}

// Log is not safe for two goroutines at once: the runner that owns it calls it with its mutex held.
type Log[Run any] struct {
	file     string
	keptRuns int
	// copyOf answers a run that shares nothing its owner goes on to change, so neither a caller nor the log sees the other's changes.
	copyOf func(Run) Run
	held   map[string]held[Run]
}

// New is a log kept in each project at the file named, relative to the project's folder, of at most keptRuns runs, newest first.
func New[Run any](file string, keptRuns int, copyOf func(Run) Run) *Log[Run] {
	return &Log[Run]{file: file, keptRuns: keptRuns, copyOf: copyOf, held: map[string]held[Run]{}}
}

func (log *Log[Run]) copies(runs []Run) []Run {
	copies := make([]Run, len(runs))
	for index, run := range runs {
		copies[index] = log.copyOf(run)
	}
	return copies
}

// Read is a project's runs, newest first, and none for a project that has logged none.
func (log *Log[Run]) Read(projectDir string) ([]Run, error) {
	file := filepath.Join(projectDir, log.file)
	info, err := os.Stat(file)
	if errors.Is(err, fs.ErrNotExist) {
		delete(log.held, projectDir)
		return []Run{}, nil
	}
	if err != nil {
		return nil, err
	}
	one, isHeld := log.held[projectDir]
	if !isHeld || !one.modifiedAt.Equal(info.ModTime()) || one.size != info.Size() {
		body, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		runs := []Run{}
		if err := json.Unmarshal(body, &runs); err != nil {
			return nil, err
		}
		one = held[Run]{runs: runs, modifiedAt: info.ModTime(), size: info.Size()}
		log.held[projectDir] = one
	}
	return log.copies(one.runs), nil
}

// Write replaces a project's runs with the newest keptRuns of those given.
func (log *Log[Run]) Write(projectDir string, runs []Run) error {
	runsFile := filepath.Join(projectDir, log.file)
	if err := os.MkdirAll(filepath.Dir(runsFile), 0o755); err != nil {
		return err
	}
	runs = log.copies(runs[:min(len(runs), log.keptRuns)])
	delete(log.held, projectDir)
	if err := file.WriteJSON(runsFile, runs); err != nil {
		return err
	}
	if info, err := os.Stat(runsFile); err == nil {
		log.held[projectDir] = held[Run]{runs: runs, modifiedAt: info.ModTime(), size: info.Size()}
	}
	return nil
}

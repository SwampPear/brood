package watch

import (
	"fmt"
	"path/filepath"
	"reflect"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/automations"
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/project"
)

// How long after the first change of a burst the project is read again. The wait does not start over with each change, so a steady stream still gets through.
const settle = 100 * time.Millisecond

// The folder a repository keeps its own files in, and the one file there that says what its checkout is on.
const (
	gitFolder = ".git"
	gitHead   = "HEAD"
)

// The watch on one project, and what it last read there to compare with what it reads next.
type following struct {
	projectFolder string
	feed          *events.Feed
	heard         *fsnotify.Watcher
	roots         []project.Root
	trees         map[string][]project.Entry // each root's files, by the root's name; a root that could not be read has none
	agents        []agents.Agent             // the project's agents, as their files stood
	automations   []automations.Automation   // the project's automations, as their files and the agents' stood
	ended         chan struct{}              // closed once the watch has told the feed its last
}

// Starts a watch on the project in the folder, which tells the feed of every change from now on.
func follow(projectFolder string, feed *events.Feed) (*following, error) {
	// hear the project's own folder
	heard, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("brood could not watch %s: %w", projectFolder, err)
	}
	if err := heard.Add(projectFolder); err != nil {
		_ = heard.Close()
		return nil, fmt.Errorf("brood could not watch %s: %w", projectFolder, err)
	}

	// read the project as it stands, and hear every folder it shows
	roots, err := project.Roots(projectFolder)
	if err != nil {
		_ = heard.Close()
		return nil, err
	}
	found, _ := agents.ReadAll(projectFolder)       // agents that cannot be read are told of once they can
	graphs, _ := automations.ReadAll(projectFolder) // as are automations
	started := &following{projectFolder: projectFolder, feed: feed, heard: heard, roots: roots, trees: readTrees(roots), agents: found, automations: graphs, ended: make(chan struct{})}
	started.hearFolders()

	go started.run()

	return started, nil
}

// Ends the watch, and returns once it has told the feed its last.
func (f *following) stop() {
	_ = f.heard.Close()
	<-f.ended
}

// Reads the project again a moment after each burst of changes, until the watch is stopped.
func (f *following) run() {
	defer close(f.ended)

	var due <-chan time.Time // when the burst now heard is read; nil between bursts
	for {
		select {
		case event, open := <-f.heard.Events:
			if !open {
				return
			}
			if due == nil && mayChangeTheProject(event) {
				due = time.After(settle)
			}
		case _, open := <-f.heard.Errors:
			if !open {
				return
			}
			// an error is changes that went unheard, so read as though one was heard
			if due == nil {
				due = time.After(settle)
			}
		case <-due:
			due = nil
			f.readAgain()
		}
	}
}

// Reports whether what was heard can change a root or its files. A change of mode cannot, and of all that git writes in its own folder only HEAD says what a checkout is on.
func mayChangeTheProject(event fsnotify.Event) bool {
	if event.Op == fsnotify.Chmod {
		return false
	}
	inGitFolder := filepath.Base(filepath.Dir(event.Name)) == gitFolder

	return !inGitFolder || filepath.Base(event.Name) == gitHead
}

// Reads the project again and tells the pages what is not as they have it: to read everything when the roots changed, or else each root whose files did, the agents when a file of theirs did, and the automations when one reads another way. A project whose roots cannot be read keeps what it had, and so do agents and automations that cannot be.
func (f *following) readAgain() {
	for {
		// read the roots, their files, the agents and the automations
		roots, err := project.Roots(f.projectFolder)
		if err != nil {
			return
		}
		trees := readTrees(roots)
		found, err := agents.ReadAll(f.projectFolder)
		if err != nil {
			found = f.agents
		}
		graphs, err := automations.ReadAll(f.projectFolder)
		if err != nil {
			graphs = f.automations
		}

		// tell the pages what changed
		if !reflect.DeepEqual(roots, f.roots) {
			f.feed.Publish(events.Event{Type: events.KindResync})
		} else {
			f.tellOfChangedTrees(trees)
			if !reflect.DeepEqual(found, f.agents) {
				f.feed.Publish(events.Event{Type: events.KindAgents})
			}
			if !reflect.DeepEqual(graphs, f.automations) {
				f.feed.Publish(events.Event{Type: events.KindAutomations})
			}
		}
		f.roots, f.trees, f.agents, f.automations = roots, trees, found, graphs

		// a folder heard only now may have changed before it was, so read again
		if !f.hearFolders() {
			return
		}
	}
}

// Tells the pages of each root whose files are not the ones last read.
func (f *following) tellOfChangedTrees(trees map[string][]project.Entry) {
	for _, root := range f.roots {
		if !reflect.DeepEqual(trees[root.Name], f.trees[root.Name]) {
			f.feed.Publish(events.Event{Type: events.KindTree, Root: root.Name})
		}
	}
}

// Returns each root's files by the root's name, with none for a root that cannot be read.
func readTrees(roots []project.Root) map[string][]project.Entry {
	trees := map[string][]project.Entry{}
	for _, root := range roots {
		entries, err := project.ReadRoot(root)
		if err != nil {
			entries = nil
		}
		trees[root.Name] = entries
	}

	return trees
}

// Hears every folder that can change the project, lets go of the ones that no longer can, and reports whether any is newly heard. A folder that cannot be heard is still shown.
func (f *following) hearFolders() bool {
	// find the folders to hear
	wanted := map[string]bool{filepath.Join(f.projectFolder, project.ReposFolder): true}
	for _, root := range f.roots {
		wanted[root.Folder] = true
		if root.Branch != nil {
			wanted[filepath.Join(root.Folder, gitFolder)] = true
		}
		addFolders(wanted, root.Folder, f.trees[root.Name])
	}

	// let go of the rest
	for _, folder := range f.heard.WatchList() {
		if wanted[folder] {
			delete(wanted, folder)
		} else {
			_ = f.heard.Remove(folder)
		}
	}

	// hear the new ones
	anyNew := false
	for folder := range wanted {
		if f.heard.Add(folder) == nil {
			anyNew = true
		}
	}

	return anyNew
}

// Adds every folder among a root's entries, and the folders in those.
func addFolders(folders map[string]bool, rootFolder string, entries []project.Entry) {
	for _, entry := range entries {
		if entry.Kind == project.KindFolder {
			folders[filepath.Join(rootFolder, filepath.FromSlash(entry.Path))] = true
			addFolders(folders, rootFolder, entry.Children)
		}
	}
}

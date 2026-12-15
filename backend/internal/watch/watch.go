// Package watch tells the page when what it shows changed on disk, whoever changed it: the open project's files, and the git state of each of its repos.
package watch

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/fs"
	"github.com/SwampPear/brood/backend/internal/utils/git"
)

const (
	ProjectRoot = "project"
	settle      = 100 * time.Millisecond
	// listenerQueue is how many events wait for one listener, and how many are held for a page not yet listening.
	listenerQueue = 64
	reconcile     = time.Second
)

// Event says a root changed and is worth reading again. It carries no paths: the page reads a root whole. A slept event also names the worktrees a sweep put to sleep and the disk it let go, a terminal event says a shell's state changed, and an extension event names the extension, by source and name, a file of which changed.
type Event struct {
	Type       string   `json:"type"`
	Root       string   `json:"root,omitempty"`
	Branches   []string `json:"branches,omitempty"`
	FreedBytes int64    `json:"freedBytes,omitempty"`
	Session    string   `json:"session,omitempty"`
	State      string   `json:"state,omitempty"`
	Source     string   `json:"source,omitempty"`
	Name       string   `json:"name,omitempty"`
}

// Target is what to watch: the project's folder, each repo's checkout under the root that names it, and each folder of extensions under the source it holds.
type Target struct {
	Project          string
	Checkouts        map[string]string
	ExtensionFolders map[string]string
}

type Hub struct {
	mutex     sync.Mutex
	listeners map[chan Event]struct{}
	follow    func()
	// held is what was kept for a page that was not there to hear it.
	held []Event
}

func NewHub() *Hub {
	return &Hub{listeners: map[chan Event]struct{}{}}
}

func (hub *Hub) Listen() (<-chan Event, func()) {
	heard := make(chan Event, listenerQueue)
	hub.mutex.Lock()
	hub.listeners[heard] = struct{}{}
	for _, event := range hub.held {
		heard <- event
	}
	hub.held = nil
	hub.mutex.Unlock()
	return heard, func() {
		hub.mutex.Lock()
		delete(hub.listeners, heard)
		hub.mutex.Unlock()
	}
}

// Refresh has the watcher take up its targets now rather than on its next round, so a change the app just made, a project opened or a repo made, is watched before anything is written into it.
func (hub *Hub) Refresh() {
	hub.mutex.Lock()
	follow := hub.follow
	hub.mutex.Unlock()
	if follow != nil {
		follow()
	}
}

// Hold publishes an event the page must not miss, and keeps it for the next page to listen when none is listening now, as at startup.
func (hub *Hub) Hold(event Event) {
	hub.mutex.Lock()
	nobody := len(hub.listeners) == 0
	if nobody && len(hub.held) < listenerQueue {
		hub.held = append(hub.held, event)
	}
	hub.mutex.Unlock()
	if !nobody {
		hub.Publish(event)
	}
}

// Publish never waits on a listener: one too far behind to take another event is let go, its channel closed, since an event it missed may be one nothing will say again; it comes back and reads everything.
func (hub *Hub) Publish(event Event) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	for listener := range hub.listeners {
		select {
		case listener <- event:
		default:
			delete(hub.listeners, listener)
			close(listener)
		}
	}
}

type Watcher struct {
	hub     *Hub
	targets func() Target
	stop    chan struct{}
	once    sync.Once

	// following holds one round of follow at a time, the ticker's and Refresh's, so an older answer from targets can never be applied after a newer one. The tree and repo watches are only touched under it.
	following sync.Mutex
	tree      func()
	// repos is keyed by checkout folder, not root: a worktree's root is named for its branch, and a poll kept across a switch sees the switch back, where a new one started after it would take that as where it began.
	repos map[string]*repo
	// extensions is keyed by folder, each a watch of its own, since the user's and brood's own are outside the project.
	extensions map[string]func()

	// mutex guards what the watches' own callbacks read and write, kept apart so a round starting watches, which runs git, never holds them up.
	mutex    sync.Mutex
	current  Target
	settling map[string]*time.Timer
	// ignores is the folders git ignores: nothing heard inside them is a change to any tree.
	ignores ignores
}

// Start follows whatever targets answers, asked again every second, so a project opened, a repo added or a checkout switched is picked up however it happened.
func Start(hub *Hub, targets func() Target) *Watcher {
	watcher := &Watcher{
		hub:        hub,
		targets:    targets,
		stop:       make(chan struct{}),
		repos:      map[string]*repo{},
		extensions: map[string]func(){},
		settling:   map[string]*time.Timer{},
		ignores:    ignores{folders: map[string]bool{}},
	}
	watcher.follow()
	hub.mutex.Lock()
	hub.follow = watcher.follow
	hub.mutex.Unlock()
	go func() {
		ticker := time.NewTicker(reconcile)
		defer ticker.Stop()
		for {
			select {
			case <-watcher.stop:
				return
			case <-ticker.C:
				watcher.follow()
			}
		}
	}()
	return watcher
}

func (watcher *Watcher) follow() {
	watcher.following.Lock()
	defer watcher.following.Unlock()
	next := watcher.targets()
	watcher.mutex.Lock()
	watched := watcher.current.Project
	watcher.mutex.Unlock()
	watcher.mutex.Lock()
	watcher.current.ExtensionFolders = maps.Clone(next.ExtensionFolders)
	watcher.mutex.Unlock()
	// A project left behind stops being watched before the new checkouts are recorded, or a write heard there meanwhile would match none of them and be told as the project's.
	if next.Project != watched && watcher.tree != nil {
		watcher.tree()
		watcher.tree = nil
	}
	// The checkouts are recorded before any watch or poll starts on them, so whatever is heard in one from the start is told under its root, not the project's.
	watcher.mutex.Lock()
	watcher.current.Checkouts = maps.Clone(next.Checkouts)
	watcher.mutex.Unlock()
	if next.Project != watched {
		if next.Project != "" {
			watcher.tree, _ = fs.WatchTree(next.Project, watcher.heard)
		}
	}
	held := slices.Collect(maps.Values(next.Checkouts))
	for checkout, watched := range watcher.repos {
		if !slices.Contains(held, checkout) || !git.IsCheckout(checkout) {
			watched.close()
			delete(watcher.repos, checkout)
		}
	}
	for startedAs, checkout := range next.Checkouts {
		if _, watching := watcher.repos[checkout]; watching || !git.IsCheckout(checkout) {
			continue
		}
		if watched := watchRepo(checkout, func() { watcher.changed(watcher.rootOf(checkout, startedAs)) }); watched != nil {
			watcher.repos[checkout] = watched
		}
	}
	watcher.followExtensions(next.Project, next.ExtensionFolders)
	// A project whose watch would not start is tried again on the next round.
	project := next.Project
	if watcher.tree == nil {
		project = ""
	}
	watcher.mutex.Lock()
	watcher.current.Project = project
	watcher.mutex.Unlock()
}

// followExtensions watches each folder of extensions outside the project, which the project's own watch already hears; one that does not exist yet is tried again on the next round.
func (watcher *Watcher) followExtensions(project string, folders map[string]string) {
	outside := map[string]string{}
	for source, folder := range folders {
		if folder != "" && !isInside(project, folder) {
			outside[source] = folder
		}
	}
	for folder, stop := range watcher.extensions {
		if !slices.Contains(slices.Collect(maps.Values(outside)), folder) {
			stop()
			delete(watcher.extensions, folder)
		}
	}
	for source, folder := range outside {
		if _, watching := watcher.extensions[folder]; watching {
			continue
		}
		if stop, err := fs.WatchTree(folder, func(path string) { watcher.heardExtension(source, folder, path) }); err == nil {
			watcher.extensions[folder] = stop
		}
	}
}

// heardExtension names the extension a path is in by its folder under the source's folder. The folder itself, heard when the stream lost events, names none.
func (watcher *Watcher) heardExtension(source, folder, path string) {
	inside, found := strings.CutPrefix(path, folder+string(filepath.Separator))
	if !found {
		return
	}
	name, _, _ := strings.Cut(inside, string(filepath.Separator))
	watcher.settle("extension:"+source+"/"+name, Event{Type: "extension", Source: source, Name: name})
}

func isInside(dir, path string) bool {
	return dir != "" && strings.HasPrefix(path, dir+string(filepath.Separator))
}

// rootOf is the root a checkout is shown as now, which a branch switch renames. A poll closed by a round that no longer holds its checkout can fire once more, and that is told under the root it started under.
func (watcher *Watcher) rootOf(checkout, startedAs string) string {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	for root, held := range watcher.current.Checkouts {
		if held == checkout {
			return root
		}
	}
	return startedAs
}

// heard takes a path the tree watch reported, drops git's own files, and names the root it is in: the deepest checkout holding it, or else the project.
func (watcher *Watcher) heard(path string) {
	if slices.Contains(strings.Split(path, string(filepath.Separator)), ".git") {
		return
	}
	watcher.mutex.Lock()
	checkouts := watcher.current.Checkouts
	extensionFolders := watcher.current.ExtensionFolders
	watcher.mutex.Unlock()
	if watcher.ignores.skips(checkouts, path) {
		return
	}
	root, deepest := holding(checkouts, path)
	if deepest == "" {
		for source, folder := range extensionFolders {
			watcher.heardExtension(source, folder, path)
		}
		watcher.changed(ProjectRoot)
		return
	}
	if filepath.Base(path) == ".gitignore" {
		watcher.ignores.forget(deepest)
	}
	watcher.changed(root)
}

func (watcher *Watcher) changed(root string) {
	watcher.settle(root, Event{Type: "tree", Root: root})
}

// settle publishes a moment after the first change it hears under a key, folding in whatever else arrives meanwhile: a burst of writes is read once, and a steady stream of them is still read every tenth of a second rather than held back until it stops.
func (watcher *Watcher) settle(key string, event Event) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	if _, waiting := watcher.settling[key]; waiting {
		return
	}
	watcher.settling[key] = time.AfterFunc(settle, func() {
		watcher.mutex.Lock()
		delete(watcher.settling, key)
		watcher.mutex.Unlock()
		watcher.hub.Publish(event)
	})
}

func (watcher *Watcher) Close() {
	watcher.once.Do(func() {
		close(watcher.stop)
		watcher.following.Lock()
		defer watcher.following.Unlock()
		if watcher.tree != nil {
			watcher.tree()
		}
		for _, watched := range watcher.repos {
			watched.close()
		}
		for _, stop := range watcher.extensions {
			stop()
		}
	})
}

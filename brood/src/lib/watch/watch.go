package watch

import (
	"sync"

	"github.com/SwampPear/brood/brood/src/lib/events"
)

// The watch on the open project, which tells the feed when a root or its files change.
type Watcher struct {
	feed      *events.Feed
	lock      sync.Mutex
	following *following // the watch on the open project; nil while it has none
}

// Returns a watcher that watches nothing yet, and tells the feed what it sees.
func New(feed *events.Feed) *Watcher {
	return &Watcher{feed: feed}
}

// Watches this project's folder in place of the one watched until now, or nothing when there is none, and tells the pages to read everything. A folder already watched stays as it is, and the pages are told nothing.
func (w *Watcher) Follow(projectFolder *string) error {
	w.lock.Lock()
	defer w.lock.Unlock()

	// keep a watch that is already on the folder
	if w.following == nil && projectFolder == nil {
		return nil
	}
	if w.following != nil && projectFolder != nil && w.following.projectFolder == *projectFolder {
		return nil
	}

	// let go of the old watch, and have the pages read the project that is now open
	w.stop()
	defer w.feed.Publish(events.Event{Type: events.KindResync})
	if projectFolder == nil {
		return nil
	}

	// start the new one
	started, err := follow(*projectFolder, w.feed)
	if err != nil {
		return err
	}
	w.following = started

	return nil
}

// Stops watching, so brood can stop.
func (w *Watcher) Close() {
	w.lock.Lock()
	defer w.lock.Unlock()

	w.stop()
}

// Ends the watch on the open project, when there is one.
func (w *Watcher) stop() {
	if w.following != nil {
		w.following.stop()
		w.following = nil
	}
}

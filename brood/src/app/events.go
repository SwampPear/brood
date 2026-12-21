package app

import (
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Returns what brood says changed from now on, and what stops the listening. Every user hears the same events.
func (a *App) Events(_ users.User) (<-chan events.Event, func()) {
	return a.events.Listen()
}

// Watches the project that is open as brood starts, so the pages hear of its changes.
func (a *App) WatchOpenProject() error {
	return a.watchOpenProject(a.state.Config())
}

// Watches the project the config has open in place of the one watched until now, which tells every page to read everything when the two differ.
func (a *App) watchOpenProject(config state.Config) error {
	return a.watcher.Follow(config.OpenProject)
}

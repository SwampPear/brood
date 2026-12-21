package app

import (
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/watch"
)

var Version = "0.3.3"

// An instance of brood.
type App struct {
	usersFile        auth.UsersFile
	state            *state.State
	events           *events.Feed   // what every page is told changed
	watcher          *watch.Watcher // tells the events of what changes in the open project
	extensionsFolder string         // where the extensions are, each in a folder of its name
}

// Spawns a brood instance that keeps who may reach it over SSH in the users file, and what it remembers in the state, and shows the extensions in the folder.
func New(usersFile auth.UsersFile, state *state.State, extensionsFolder string) *App {
	feed := events.NewFeed()

	return &App{usersFile: usersFile, state: state, events: feed, watcher: watch.New(feed), extensionsFolder: extensionsFolder}
}

// Ends what brood keeps running between requests, so it can stop: the watch on the open project, and each page's events.
func (a *App) Close() {
	a.watcher.Close()
	a.events.Close()
}

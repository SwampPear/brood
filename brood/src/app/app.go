package app

import (
	"sync"

	"github.com/SwampPear/brood/brood/src/lib/a2a"
	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/automations"
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/github"
	"github.com/SwampPear/brood/brood/src/lib/inbox"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/watch"
)

var Version = "0.3.3"

// The command GitHub is asked through, so the login is the person's own.
const gitHubProgram = "gh"

// An instance of brood.
type App struct {
	usersFile        auth.UsersFile
	state            *state.State
	events           *events.Feed     // what every page is told changed
	watcher          *watch.Watcher   // tells the events of what changes in the open project
	shells           *terminal.Shells // the running shells, which outlive the pages watching them
	lock             sync.Mutex
	closing          bool                  // brood is stopping, and takes no new page on a shell
	attached         sync.WaitGroup        // the pages attached to shells
	extensionsFolder string                // where the extensions are, each in a folder of its name
	models           *models.Models        // the decision and reasoning models, and their settings
	url              string                // where a shell on this machine reaches brood
	broker           *a2a.Broker           // how the agents in a project reach each other
	inbox            *inbox.Inbox          // what the agents have asked the person
	runner           *agents.Runner        // runs the project's agents, each in a shell no page asked for
	automations      *automations.Runner   // runs the project's automations, each step a run of an agent
	triggers         *automations.Triggers // starts the open project's automations, on their schedules and on what is opened on GitHub
}

// Spawns a brood instance that keeps who may reach it over SSH in the users file, and what it remembers in the state, shows the extensions in the folder, keeps the models' settings in their file, and tells its shells it is at the url. It starts the open project's automations by their triggers from now on.
func New(usersFile auth.UsersFile, state *state.State, extensionsFolder, modelsFile, url string) *App {
	feed := events.NewFeed()
	shells := terminal.NewShells(feed)
	brood := &App{usersFile: usersFile, state: state, events: feed, watcher: watch.New(feed), shells: shells, extensionsFolder: extensionsFolder, models: models.New(modelsFile), url: url}
	brood.broker = a2a.NewBroker(shells, brood.nudgesOn)
	brood.inbox = inbox.New(shells, feed)
	brood.runner = agents.NewRunner(shells, brood.inbox, feed)
	brood.automations = automations.NewRunner(brood.runner, shells, brood.models, feed)
	brood.triggers = automations.NewTriggers(github.New(gitHubProgram), brood.automations, feed)
	go brood.triggers.Watch(brood.openProjectNow, brood.agentStarterFor(users.Local()))

	return brood
}

// Ends what brood keeps running between requests, so it can stop: the automations' triggers and the starting of their steps, an agent's wait on its inbox, the shells, once each page on one is told why, the watch on the open project, and each page's events.
func (a *App) Close() {
	// take no new page on a shell
	a.lock.Lock()
	a.closing = true
	a.lock.Unlock()

	// start no run and no step from now on
	a.triggers.Close()
	a.automations.Close()

	// end the waits on an inbox, then the shells, and wait for their pages to hear of it
	a.broker.Close()
	a.shells.Close()
	a.attached.Wait()

	a.watcher.Close()
	a.events.Close()
}

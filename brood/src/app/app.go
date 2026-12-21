package app

import (
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/state"
)

var Version = "0.3.3"

// An instance of brood.
type App struct {
	usersFile auth.UsersFile
	state     *state.State
}

// Spawns a brood instance that keeps who may reach it over SSH in the users file, and what it remembers in the state.
func New(usersFile auth.UsersFile, state *state.State) *App {
	return &App{usersFile: usersFile, state: state}
}

package app

import "github.com/SwampPear/brood/brood/src/lib/auth"

var Version = "0.3.3"

// An instance of brood.
type App struct {
	usersFile auth.UsersFile
}

// Spawns a brood instance that keeps who may reach it over SSH in the users file.
func New(usersFile auth.UsersFile) *App {
	return &App{usersFile: usersFile}
}

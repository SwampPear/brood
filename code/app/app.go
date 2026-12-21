package app

import "github.com/SwampPear/brood/code/auth"

// An instance of the brood app.
type App struct{}

// Spawns an instance of brood.
func New() *App {
	return &App{}
}
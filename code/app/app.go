package app

import "github.com/SwampPear/brood/code/auth"

var Version = "0.1.0"

// Status is brood's version and the user it sees.
type Status struct {
	Version string `json:"version"`
	User    string `json:"user"`
}

// App is brood itself: what the api calls on behalf of a user.
type App struct{}

// New creates the app.
func New() *App {
	return &App{}
}

// Status reports brood's version and who is asking.
func (a *App) Status(user auth.User) Status {
	return Status{Version: Version, User: user.Name()}
}

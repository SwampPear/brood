package app

import "github.com/SwampPear/brood/code/auth"

var Version = "0.1.0"

// Status is brood's version and the caller it sees.
type Status struct {
	Version       string `json:"version"`
	Caller        string `json:"caller"`
	CallerIsOwner bool   `json:"caller_is_owner"`
}

// App is brood itself: what every interface calls on behalf of a caller.
type App struct{}

// New creates the app.
func New() *App {
	return &App{}
}

// Status reports brood's version and who is asking.
func (a *App) Status(caller auth.Caller) Status {
	return Status{
		Version:       Version,
		Caller:        caller.Name(),
		CallerIsOwner: caller.IsOwner(),
	}
}

package app

import "github.com/SwampPear/brood/code/src/auth"

// Status report with general info.
type Status struct {
	Version string `json:"version"`
	User    string `json:"user"`
}

// Returns brood status.
func (a *App) Status(user auth.User) Status {
	return Status{Version: a.Version, User: user.Name()}
}

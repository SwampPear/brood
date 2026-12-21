package app

import "github.com/SwampPear/brood/code/auth"

var Version = "0.3.3"

// Status report with general info.
type Status struct {
	Version string `json:"version"`
	User    string `json:"user"`
}

// Returns brood status.
func (a *App) Status(user auth.User) Status {
	return Status{Version: Version, User: user.Name()}
}

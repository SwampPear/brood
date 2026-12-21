package app

import "github.com/SwampPear/brood/brood/src/lib/users"

// Status report with general info.
type Status struct {
	Version string `json:"version"`
	User    string `json:"user"`
}

// Returns brood status.
func (a *App) Status(user users.User, _ struct{}) (Status, error) {
	return Status{Version: Version, User: user.Name}, nil
}

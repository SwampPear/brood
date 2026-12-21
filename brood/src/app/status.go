// The status report: brood's version and who it sees as the user.

package app

import "github.com/SwampPear/brood/brood/src/users"

// Status report with general info.
type Status struct {
	Version string `json:"version"`
	User    string `json:"user"`
}

// Returns brood status.
func (a *App) Status(user users.User) Status {
	return Status{Version: Version, User: user.Name}
}

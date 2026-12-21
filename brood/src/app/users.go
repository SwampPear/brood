// The users who may reach brood over SSH: linking a public key to one, and removing one.

package app

import "github.com/SwampPear/brood/brood/src/users"

// A user to let in over SSH, with the public key that proves who they are.
type UserToAdd struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// A user to keep out.
type UserToRemove struct {
	Name string `json:"name"`
}

// Links the public key to the user, so they reach brood over SSH with it.
func (a *App) AddUser(_ users.User, user UserToAdd) error {
	return a.usersFile.Add(user.Name, user.Key)
}

// Removes the user and every key linked to them, so they no longer reach brood over SSH.
func (a *App) RemoveUser(_ users.User, user UserToRemove) error {
	return a.usersFile.Remove(user.Name)
}

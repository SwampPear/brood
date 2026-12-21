package app

import "github.com/SwampPear/brood/brood/src/lib/users"

// A user to let in over SSH, with the public key that proves who they are.
type NewUser struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// Links the public key to the user, so they reach brood over SSH with it.
func (a *App) AddUser(_ users.User, user NewUser) (struct{}, error) {
	return struct{}{}, a.usersFile.Add(user.Name, user.Key)
}

// Removes the user and every key linked to them, so they no longer reach brood over SSH.
func (a *App) RemoveUser(_ users.User, user users.User) (struct{}, error) {
	return struct{}{}, a.usersFile.Remove(user.Name)
}

package auth

import (
	"fmt"
	"os/user"
	"regexp"
)

// A known identity to brood. Users are either local to the machine or authenticated via SSH.
type User struct {
	name string
}

// Returns the user logged in on this machine, or "local" when the system cannot say.
func Local() User {
	if account, err := user.Current(); err == nil {
		return User{name: account.Username}
	}
	return User{name: "local"}
}

// Returns the user with this name, refusing a name that is invalid.
func Named(name string) (User, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`).MatchString(name) {
		return User{}, fmt.Errorf("%q is not a user name: use 1 to 64 letters, digits, '-', '_' or '.'", name)
	}
	return User{name: name}, nil
}

// Returns the user's name.
func (u User) Name() string {
	return u.name
}

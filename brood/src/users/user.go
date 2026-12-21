// A user of brood: what one is, what name one may have, and who the local one is.

package users

import (
	"fmt"
	"os/user"
	"regexp"
)

// A known identity to brood. Users are either local to the machine or authenticated via SSH.
type User struct {
	Name string
}

// Returns the user logged in on this machine, or "local" when the system cannot say.
func Local() User {
	if account, err := user.Current(); err == nil {
		return User{Name: account.Username}
	}

	return User{Name: "local"}
}

// Returns the user with this name, refusing a name that is invalid.
func Named(name string) (User, error) {
	if err := validateName(name); err != nil {
		return User{}, err
	}

	return User{Name: name}, nil
}

// Validates a user's name.
func validateName(name string) error {
	// refuse a name that is not 1 to 64 letters, digits, '-', '_' or '.'
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`).MatchString(name) {
		return fmt.Errorf("%q is not a user name: use 1 to 64 letters, digits, '-', '_' or '.'", name)
	}

	return nil
}

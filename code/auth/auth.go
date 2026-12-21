package auth

import (
	"context"
	"fmt"
	"os/user"
	"regexp"
)

// User is a person brood knows: by their login on this machine, or by the SSH keys the users file links to their name.
type User struct {
	name string
}

// Local returns the user who is logged in on this machine, as everyone on the local port is.
func Local() User {
	return User{name: loginName()}
}

// Named returns the user with this name, refusing a name that is invalid.
func Named(name string) (User, error) {
	if !userNamePattern.MatchString(name) {
		return User{}, fmt.Errorf("%q is not a user name: use 1 to 64 letters, digits, '-', '_' or '.'", name)
	}
	return User{name: name}, nil
}

// Name returns the user's name.
func (u User) Name() string {
	return u.name
}

// ContextWithUser returns a copy of ctx that carries the user.
func ContextWithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userContextKey{}, user)
}

// UserFromContext returns the user ctx carries, and whether it carries one.
func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userContextKey{}).(User)
	return user, ok
}

var userNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// loginName returns the name of the account brood runs as, or "local" when the system cannot say.
func loginName() string {
	if account, err := user.Current(); err == nil {
		return account.Username
	}
	return "local"
}

// userContextKey is the key a request context keeps its user under.
type userContextKey struct{}

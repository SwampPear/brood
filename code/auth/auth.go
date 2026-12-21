package auth

import (
	"context"
	"fmt"
	"os/user"
	"regexp"
)

// Caller is who is calling brood: the owner, or a person named by their SSH key.
type Caller struct {
	name    string
	isOwner bool
}

// Owner returns the caller who runs brood, as everyone on the local port is, named by their login.
func Owner() Caller {
	return Caller{name: loginName(), isOwner: true}
}

// Named returns the caller with this name, refusing a name that is invalid. A named caller is never the owner.
func Named(name string) (Caller, error) {
	if !callerNamePattern.MatchString(name) {
		return Caller{}, fmt.Errorf("%q is not a caller name: use 1 to 64 letters, digits, '-', '_' or '.'", name)
	}
	return Caller{name: name}, nil
}

// Name returns the caller's name.
func (c Caller) Name() string {
	return c.name
}

// IsOwner reports whether the caller is whoever runs brood.
func (c Caller) IsOwner() bool {
	return c.isOwner
}

// ContextWithCaller returns a copy of ctx that carries the caller.
func ContextWithCaller(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, callerContextKey{}, caller)
}

// CallerFromContext returns the caller ctx carries, and whether it carries one.
func CallerFromContext(ctx context.Context) (Caller, bool) {
	caller, ok := ctx.Value(callerContextKey{}).(Caller)
	return caller, ok
}

var callerNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// loginName returns the name of the account brood runs as, or "owner" when the system cannot say.
func loginName() string {
	if account, err := user.Current(); err == nil {
		return account.Username
	}
	return "owner"
}

// callerContextKey is the key a request context keeps its caller under.
type callerContextKey struct{}

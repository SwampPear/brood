package app

import (
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Returns brood's config.
func (a *App) Config(_ users.User, _ struct{}) (state.Config, error) {
	return a.state.Config(), nil
}

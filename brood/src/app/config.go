package app

import (
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Returns brood's config, as the user sees it.
func (a *App) Config(user users.User, _ struct{}) (state.Config, error) {
	return configFor(user, a.state.Config()), nil
}

// Returns the config as the user sees it: its profile is the one the user has open.
func configFor(user users.User, config state.Config) state.Config {
	config.Profile = config.OpenProfileOf(user.Name)

	return config
}

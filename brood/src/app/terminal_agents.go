package app

import (
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Returns every terminal agent, in the order they are offered.
func (a *App) TerminalAgents(_ users.User, _ struct{}) ([]terminal.Agent, error) {
	return terminal.Agents, nil
}

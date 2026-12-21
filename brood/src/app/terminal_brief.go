package app

import (
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/brief"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Returns what a new shell is born with: the brief, in each form a terminal agent takes it. A command that takes brood's tools from the environment is told to reach brood through them, and the shell of an agent's run that nobody watches it.
func (a *App) briefEnvironment(user users.User, opening terminal.Opening, unattended bool) ([]string, error) {
	// find how the shell reaches brood, and the user's open profile
	surface := brief.OverHTTP
	if strings.Contains(opening.Command, "BROOD_MCP_") {
		surface = brief.OverMCP
	}
	profile := ""
	if open := a.state.Config().OpenProfileOf(user.Name); open != nil {
		profile = *open
	}

	// write the brief
	told, err := brief.Of(surface, a.url, profile, opening.Project, opening.Folder)
	if err != nil {
		return nil, err
	}
	told.Unattended = unattended
	written := told.Write()

	return []string{"BROOD_BRIEF=" + written, "BROOD_BRIEF_TOML=" + brief.AsTOMLString(written), "BROOD_BRIEF_MUSE=" + brief.AsFirstMessage(written)}, nil
}

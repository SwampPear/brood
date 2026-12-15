package app

import (
	"regexp"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/project"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

var (
	hexColor  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	themeName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func assertLooks(profile config.Profile) error {
	if !hexColor.MatchString(profile.Color) {
		return apperr.Invalidf("%q is not a colour written as #rrggbb.", profile.Color)
	}
	if !themeName.MatchString(profile.Theme) {
		return apperr.Invalidf("%q is not a theme name.", profile.Theme)
	}
	return nil
}

func (workspace *Workspace) CreateProfile(profile config.Profile) (config.Config, error) {
	profile = profile.WithDefaults()
	return workspace.Store.Update(func(next *config.Config) error {
		if err := project.AssertName("profile", profile.Name); err != nil {
			return err
		}
		if err := assertLooks(profile); err != nil {
			return err
		}
		if next.HasProfile(profile.Name) {
			return apperr.Takenf("%s already exists.", profile.Name)
		}
		next.Profiles = append(next.Profiles, profile)
		next.Profile = &profile.Name
		return nil
	})
}

type ProfileChanges struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
	Theme *string `json:"theme"`
	// An empty line puts that agent back on its default.
	TerminalAgentCommands map[string]string `json:"terminalAgentCommands"`
	SleepAfterDays        *int              `json:"sleepAfterDays"`
	Nudges                map[string]bool   `json:"nudges"`
}

const mostSleepAfterDays = 365

func apply(field *string, change *string) {
	if change != nil {
		*field = *change
	}
}

func applyTerminalAgentCommands(commands map[string]string, changes map[string]string) error {
	for id, line := range changes {
		if _, known := terminal.AgentByID(id); !known {
			return apperr.Invalidf("There is no agent named %s.", id)
		}
		if line = strings.TrimSpace(line); line == "" {
			delete(commands, id)
		} else {
			commands[id] = line
		}
	}
	return nil
}

func applyNudges(nudges map[string]bool, changes map[string]bool) error {
	for id, on := range changes {
		if _, known := terminal.AgentByID(id); !known {
			return apperr.Invalidf("There is no agent named %s.", id)
		}
		if on {
			delete(nudges, id)
		} else {
			nudges[id] = false
		}
	}
	return nil
}

func (workspace *Workspace) profileNamed(name string) (config.Profile, error) {
	held := workspace.Store.Config()
	index := slices.IndexFunc(held.Profiles, func(known config.Profile) bool { return known.Name == name })
	if index < 0 {
		return config.Profile{}, apperr.NotFoundf("There is no profile named %s.", name)
	}
	return held.Profiles[index].WithDefaults(), nil
}

func (workspace *Workspace) UpdateProfile(from string, changes ProfileChanges) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		index := slices.IndexFunc(next.Profiles, func(known config.Profile) bool { return known.Name == from })
		if index < 0 {
			return apperr.NotFoundf("There is no profile named %s.", from)
		}
		profile := next.Profiles[index].WithDefaults()
		apply(&profile.Name, changes.Name)
		apply(&profile.Color, changes.Color)
		apply(&profile.Theme, changes.Theme)
		if err := applyTerminalAgentCommands(profile.TerminalAgentCommands, changes.TerminalAgentCommands); err != nil {
			return err
		}
		if err := applyNudges(profile.Nudges, changes.Nudges); err != nil {
			return err
		}
		if days := changes.SleepAfterDays; days != nil {
			if *days < 0 || *days > mostSleepAfterDays {
				return apperr.Invalidf("Worktrees sleep after 0 to %d days, and %d is not in that.", mostSleepAfterDays, *days)
			}
			profile.SleepAfterDays = days
		}
		if err := project.AssertName("profile", profile.Name); err != nil {
			return err
		}
		if err := assertLooks(profile); err != nil {
			return err
		}
		if profile.Name != from && next.HasProfile(profile.Name) {
			return apperr.Takenf("%s already exists.", profile.Name)
		}
		next.Profiles[index] = profile
		if next.Profile != nil && *next.Profile == from {
			next.Profile = &profile.Name
		}
		return nil
	})
}

// DeleteProfile forgets the profile and opens the next one, or none when it was the last; projects belong to no profile, so they stay.
func (workspace *Workspace) DeleteProfile(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		index := slices.IndexFunc(next.Profiles, func(known config.Profile) bool { return known.Name == name })
		if index < 0 {
			return apperr.NotFoundf("There is no profile named %s.", name)
		}
		next.Profiles = slices.Delete(next.Profiles, index, index+1)
		if next.Profile != nil && *next.Profile == name {
			next.Profile = nil
			if len(next.Profiles) > 0 {
				next.Profile = &next.Profiles[0].Name
			}
		}
		return nil
	})
}

func (workspace *Workspace) OpenProfile(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if !next.HasProfile(name) {
			return apperr.NotFoundf("There is no profile named %s.", name)
		}
		next.Profile = &name
		return nil
	})
}

// TerminalAgentCommand is the line a new shell of this agent is handed, the open profile's own or the default; an empty agent is a plain shell and is handed nothing.
func (workspace *Workspace) TerminalAgentCommand(terminalAgentID string) (string, error) {
	if terminalAgentID == "" {
		return "", nil
	}
	terminalAgent, known := terminal.AgentByID(terminalAgentID)
	if !known {
		return "", apperr.NotFoundf("There is no agent named %s.", terminalAgentID)
	}
	held := workspace.Store.Config()
	for _, profile := range held.Profiles {
		if held.Profile != nil && profile.Name == *held.Profile {
			if line, written := profile.TerminalAgentCommands[terminalAgentID]; written {
				return line, nil
			}
		}
	}
	return terminalAgent.DefaultCommand, nil
}

// Profiles is every profile, each with its defaults filled in, as the page is shown it.
func (workspace *Workspace) Profiles() []config.Profile {
	profiles := []config.Profile{}
	for _, profile := range workspace.Store.Config().Profiles {
		profiles = append(profiles, profile.WithDefaults())
	}
	return profiles
}

// NudgesOn is whether brood types a nudge into an agent's terminal when it has mail: unless the profile switched it off, and never for a profile it cannot read.
func (workspace *Workspace) NudgesOn(profileName, terminalAgentID string) bool {
	profile, err := workspace.profileNamed(profileName)
	return err == nil && profile.NudgesOn(terminalAgentID)
}

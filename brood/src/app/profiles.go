package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// A profile to make.
type NewProfile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// A profile to open.
type ProfileToOpen struct {
	Name string `json:"name"`
}

// What to change of a profile. What is left out stays as it is.
type ProfileChanges struct {
	Name                  *string            `json:"name"`
	Color                 *string            `json:"color"`
	Theme                 *string            `json:"theme"`
	TerminalAgentCommands map[string]*string `json:"terminalAgentCommands"` // by agent id, empty for the default
	Nudges                map[string]*bool   `json:"nudges"`                // by agent id
}

// Makes a profile and opens it for the user.
func (a *App) CreateProfile(user users.User, profile NewProfile) (state.Config, error) {
	// check the name and colour
	name := strings.TrimSpace(profile.Name)
	if err := checkProfile(name, profile.Color); err != nil {
		return state.Config{}, err
	}

	// add it and open it
	config, err := a.state.Update(func(config *state.Config) error {
		if config.HasProfile(name) {
			return failure.Taken("%s already exists", name)
		}
		config.Profiles = append(config.Profiles, state.Profile{Name: name, Color: profile.Color})
		config.OpenProfiles[user.Name] = name

		return nil
	})

	return configFor(user, config), err
}

// Opens the profile for the user, and for nobody else. The open project stays open.
func (a *App) OpenProfile(user users.User, profile ProfileToOpen) (state.Config, error) {
	config, err := a.state.Update(func(config *state.Config) error {
		if !config.HasProfile(profile.Name) {
			return failure.NotFound("there is no profile named %s", profile.Name)
		}
		config.OpenProfiles[user.Name] = profile.Name

		return nil
	})

	return configFor(user, config), err
}

// Changes the named profile, and keeps it open for every user who had it open.
func (a *App) ChangeProfile(user users.User, name string, changes ProfileChanges) (state.Config, error) {
	config, err := a.state.Update(func(config *state.Config) error {
		// find the profile
		index := slices.IndexFunc(config.Profiles, func(profile state.Profile) bool { return profile.Name == name })
		if index < 0 {
			return failure.NotFound("there is no profile named %s", name)
		}

		// change it
		profile, err := changedProfile(config.Profiles[index], changes)
		if err != nil {
			return err
		}
		if profile.Name != name && config.HasProfile(profile.Name) {
			return failure.Taken("%s already exists", profile.Name)
		}
		config.Profiles[index] = profile

		// keep it open where it was
		keepProfileOpen(config, name, profile.Name)

		return nil
	})

	return configFor(user, config), err
}

// Writes a profile's new name over its old one for every user who has it open.
func keepProfileOpen(config *state.Config, from, to string) {
	if config.Profile != nil && *config.Profile == from {
		config.Profile = &to
	}
	for user, opened := range config.OpenProfiles {
		if opened == from {
			config.OpenProfiles[user] = to
		}
	}
}

// Returns the profile with the changes made, or why one is refused.
func changedProfile(profile state.Profile, changes ProfileChanges) (state.Profile, error) {
	// change the name and the look
	if changes.Name != nil {
		profile.Name = strings.TrimSpace(*changes.Name)
	}
	if changes.Color != nil {
		profile.Color = *changes.Color
	}
	if changes.Theme != nil {
		profile.Theme = *changes.Theme
	}
	if err := checkProfile(profile.Name, profile.Color); err != nil {
		return state.Profile{}, err
	}

	// change the terminal agents
	if err := setAgentCommands(profile.TerminalAgentCommands, changes.TerminalAgentCommands); err != nil {
		return state.Profile{}, err
	}

	return profile, setAgentNudges(profile.Nudges, changes.Nudges)
}

// Writes each agent's command line over the one kept. An empty line, or the default itself, goes back to the default.
func setAgentCommands(kept map[string]string, commands map[string]*string) error {
	for id, command := range commands {
		agent, known := terminal.AgentByID(id)
		if !known {
			return fmt.Errorf("there is no terminal agent %s", id)
		}
		if command == nil {
			return fmt.Errorf("the command line for %s is not text", id)
		}

		line := strings.TrimSpace(*command)
		if line == "" || line == agent.DefaultCommand {
			delete(kept, id)
		} else {
			kept[id] = line
		}
	}

	return nil
}

// Switches each agent's nudges on or off. Only those off are kept.
func setAgentNudges(kept map[string]bool, nudges map[string]*bool) error {
	for id, on := range nudges {
		if _, known := terminal.AgentByID(id); !known {
			return fmt.Errorf("there is no terminal agent %s", id)
		}
		if on == nil {
			return fmt.Errorf("the nudges for %s are neither true nor false", id)
		}

		if *on {
			delete(kept, id)
		} else {
			kept[id] = false
		}
	}

	return nil
}

// Refuses a name that cannot sit in a menu and a config key, and a colour not written as #rrggbb.
func checkProfile(name, color string) error {
	switch {
	case name == "":
		return errors.New("a profile needs a name")
	case strings.ContainsAny(name, `/\`):
		return errors.New("a profile name cannot hold a slash")
	case strings.Contains(name, ":"):
		return errors.New("a profile name cannot hold a colon")
	case strings.HasPrefix(name, "."):
		return errors.New("a profile name cannot start with a dot")
	case !regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`).MatchString(color):
		return fmt.Errorf("%q is not a colour written as #rrggbb", color)
	}

	return nil
}

package state

import (
	"encoding/json"
	"fmt"
)

// What a profile and a worktree sweep start as.
const (
	DefaultTheme          = "sand"
	DefaultSleepAfterDays = 14
)

// Everything brood remembers between runs, as config.json keeps it.
type Config struct {
	Profile         *string                 `json:"profile"`         // the open profile's name, nil when none is open
	Profiles        []Profile                `json:"profiles"`        // every profile there is
	OpenProject    *string                 `json:"openProject"`    // the open project's folder, kept across profile switches
	ProjectFolders []string                `json:"projectFolders"` // every project folder opened, most recent first
	OpenWorktrees  map[string][]string     `json:"openWorktrees"`  // opened branches by repo key, in opening order
	Repos          map[string]RepoSettings `json:"repos"`          // settings by repo key
}

// One way of using brood on this machine: a name, a look, and how its terminal agents behave.
type Profile struct {
	Name                  string            `json:"name"`
	Color                 string            `json:"color"`
	Theme                 string            `json:"theme"`
	TerminalAgentCommands map[string]string `json:"terminalAgentCommands"`   // custom command lines by agent id
	Nudges                map[string]bool   `json:"nudges"`                  // agents with nudges off, each as false
	SleepAfterDays        *int              `json:"sleepAfterDays"`          // idle days before a worktree sleeps, 0 for never
	LegacyAgentCommands   map[string]string `json:"agentCommands,omitempty"` // as v0.2.0 wrote them: read, never written
}

// The settings of one repo.
type RepoSettings struct {
	DefaultBranch string `json:"defaultBranch,omitempty"` // the branch new branches are cut from, empty for origin's
}

// Returns the key a repo's saved data is kept under: "<project folder>#<repo>".
func RepoKey(projectFolder, repo string) string {
	return projectFolder + "#" + repo
}

// Returns the config with defaults filled in, empty lists in place of missing ones, and an open profile that no longer exists closed.
func (c Config) normalized() Config {
	// fill in each profile
	if c.Profiles == nil {
		c.Profiles = []Profile{}
	}
	for i, profile := range c.Profiles {
		c.Profiles[i] = profile.withDefaults()
	}

	// close an open profile that is gone
	if c.Profile != nil && !c.hasProfile(*c.Profile) {
		c.Profile = nil
	}

	// keep missing lists as empty ones, so the file and the api never say null for them
	if c.ProjectFolders == nil {
		c.ProjectFolders = []string{}
	}
	if c.OpenWorktrees == nil {
		c.OpenWorktrees = map[string][]string{}
	}
	if c.Repos == nil {
		c.Repos = map[string]RepoSettings{}
	}

	return c
}

// Reports whether there is a profile of that name.
func (c Config) hasProfile(name string) bool {
	for _, profile := range c.Profiles {
		if profile.Name == name {
			return true
		}
	}

	return false
}

// Returns a copy that shares nothing with the config.
func (c Config) clone() Config {
	// copy through JSON, which every field of a config goes through anyway
	content, err := json.Marshal(c)
	if err == nil {
		var copied Config
		if err = json.Unmarshal(content, &copied); err == nil {
			return copied.normalized()
		}
	}

	panic(fmt.Sprintf("brood could not copy its config: %v", err))
}

// Returns the profile with the settings it leaves out filled in.
func (p Profile) withDefaults() Profile {
	// default the theme and the sweep
	if p.Theme == "" {
		p.Theme = DefaultTheme
	}
	if p.SleepAfterDays == nil {
		days := DefaultSleepAfterDays
		p.SleepAfterDays = &days
	}

	// take the command lines v0.2.0 wrote
	if p.TerminalAgentCommands == nil {
		p.TerminalAgentCommands = p.LegacyAgentCommands
	}
	if p.TerminalAgentCommands == nil {
		p.TerminalAgentCommands = map[string]string{}
	}
	p.LegacyAgentCommands = nil

	// keep only the nudges switched off
	off := map[string]bool{}
	for agent, on := range p.Nudges {
		if !on {
			off[agent] = false
		}
	}
	p.Nudges = off

	return p
}

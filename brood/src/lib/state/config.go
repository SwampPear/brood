package state

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/terminal"
)

// A profile's defaults.
const (
	DefaultTheme          = "sand"
	DefaultSleepAfterDays = 14
)

// What config.json holds.
type Config struct {
	Profile        *string                 `json:"profile"`      // the profile a user who has opened none starts on: v0.3's one open profile
	OpenProfiles   map[string]string       `json:"openProfiles"` // the open profile's name by user
	Profiles       []Profile               `json:"profiles"`
	OpenProject    *string                 `json:"openProject"`    // the open project's folder
	ProjectFolders []string                `json:"projectFolders"` // most recent first
	OpenWorktrees  map[string][]string     `json:"openWorktrees"`  // open branches by repo key
	Repos          map[string]RepoSettings `json:"repos"`          // by repo key
}

// A profile: a name, a look, and its terminal agents' settings.
type Profile struct {
	Name                  string            `json:"name"`
	Color                 string            `json:"color"`
	Theme                 string            `json:"theme"`
	TerminalAgentCommands map[string]string `json:"terminalAgentCommands"`   // by agent id
	Nudges                map[string]bool   `json:"nudges"`                  // agents with nudges off, each false
	SleepAfterDays        *int              `json:"sleepAfterDays"`          // 0 for never
	LegacyAgentCommands   map[string]string `json:"agentCommands,omitempty"` // v0.2.0's name, read only
}

// A repo's settings.
type RepoSettings struct {
	DefaultBranch string `json:"defaultBranch,omitempty"` // empty for origin's
}

// Returns a repo's key: "<project folder>#<repo>".
func RepoKey(projectFolder, repo string) string {
	return projectFolder + "#" + repo
}

// Moves what the config keeps of a project's repos to the project's new folder.
func (c *Config) MoveProjectRepos(from, to string) {
	for _, key := range c.repoKeysOf(from) {
		moved := RepoKey(to, strings.TrimPrefix(key, RepoKey(from, "")))
		if worktrees, kept := c.OpenWorktrees[key]; kept {
			c.OpenWorktrees[moved] = worktrees
		}
		if settings, kept := c.Repos[key]; kept {
			c.Repos[moved] = settings
		}
	}
	c.ForgetProjectRepos(from)
}

// Forgets what the config keeps of a project's repos.
func (c *Config) ForgetProjectRepos(projectFolder string) {
	for _, key := range c.repoKeysOf(projectFolder) {
		delete(c.OpenWorktrees, key)
		delete(c.Repos, key)
	}
}

// Forgets what the config keeps of one repo of a project.
func (c *Config) ForgetRepo(projectFolder, repo string) {
	key := RepoKey(projectFolder, repo)
	delete(c.OpenWorktrees, key)
	delete(c.Repos, key)
}

// Returns the key of each of a project's repos the config keeps something of.
func (c Config) repoKeysOf(projectFolder string) []string {
	var keys []string
	for key := range c.OpenWorktrees {
		if strings.HasPrefix(key, RepoKey(projectFolder, "")) {
			keys = append(keys, key)
		}
	}
	for key := range c.Repos {
		if strings.HasPrefix(key, RepoKey(projectFolder, "")) {
			keys = append(keys, key)
		}
	}

	return keys
}

// Returns the config with its defaults filled in.
func (c Config) normalized() Config {
	// fill in profiles
	if c.Profiles == nil {
		c.Profiles = []Profile{}
	}
	for i, profile := range c.Profiles {
		c.Profiles[i] = profile.withDefaults()
	}

	// close a missing profile
	if c.Profile != nil && !c.HasProfile(*c.Profile) {
		c.Profile = nil
	}
	open := map[string]string{}
	for user, profile := range c.OpenProfiles {
		if c.HasProfile(profile) {
			open[user] = profile
		}
	}
	c.OpenProfiles = open

	// write empty lists, never null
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

// Reports whether the profile exists.
func (c Config) HasProfile(name string) bool {
	for _, profile := range c.Profiles {
		if profile.Name == name {
			return true
		}
	}

	return false
}

// Returns the name of the profile the user has open, or none.
func (c Config) OpenProfileOf(user string) *string {
	if profile, opened := c.OpenProfiles[user]; opened {
		return &profile
	}

	return c.Profile
}

// Returns a deep copy.
func (c Config) clone() Config {
	content, err := json.Marshal(c)
	if err == nil {
		var copied Config
		if err = json.Unmarshal(content, &copied); err == nil {
			return copied.normalized()
		}
	}

	panic(fmt.Sprintf("brood could not copy its config: %v", err))
}

// Returns the profile with its defaults filled in.
func (p Profile) withDefaults() Profile {
	// default theme and sleep
	if p.Theme == "" {
		p.Theme = DefaultTheme
	}
	if p.SleepAfterDays == nil {
		days := DefaultSleepAfterDays
		p.SleepAfterDays = &days
	}

	// read v0.2.0's commands
	if p.TerminalAgentCommands == nil {
		p.TerminalAgentCommands = p.LegacyAgentCommands
	}
	p.LegacyAgentCommands = nil

	// keep known agents' commands
	commands := map[string]string{}
	for id, command := range p.TerminalAgentCommands {
		if _, known := terminal.AgentByID(id); known {
			commands[id] = command
		}
	}
	p.TerminalAgentCommands = commands

	// keep known agents' nudges that are off
	off := map[string]bool{}
	for id, on := range p.Nudges {
		if _, known := terminal.AgentByID(id); known && !on {
			off[id] = false
		}
	}
	p.Nudges = off

	return p
}

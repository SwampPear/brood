// Package config is the app's own state, kept in the user data directory: which profile is open and which project each has open. Profiles and their projects are folders in the brood home and are read from there.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"
)

const DefaultTheme = "sand"

// Profile is a profile's own settings, kept in profile.json in its folder; its name is the folder's.
type Profile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Theme string `json:"theme"`
	// AgentCommands holds only the lines this profile has written; an agent missing from it runs its default.
	AgentCommands map[string]string `json:"agentCommands"`
	// Nudges holds only the agents this profile has switched nudges on for; brood types a nudge into their terminals when they have mail. Off by default, since a nudge is typed into whatever has the terminal.
	Nudges map[string]bool `json:"nudges"`
	Mother *Mother         `json:"mother"`
}

// Mother is the agent that settles the others' disputes, and the hash of the passphrase it proves its role with; the passphrase itself is never written down.
type Mother struct {
	Agent          string `json:"agent"`
	PassphraseHash string `json:"-"`
	PassphraseSalt string `json:"-"`
	// Unlocked is whether the server holds the passphrase now, as it does from being given it until it stops.
	Unlocked bool `json:"unlocked"`
}

func (profile Profile) NudgesOn(agentID string) bool { return profile.Nudges[agentID] }

// WithDefaults fills in what a profile saved before a setting existed, or made without naming it, leaves out.
func (profile Profile) WithDefaults() Profile {
	if profile.Theme == "" {
		profile.Theme = DefaultTheme
	}
	commands := map[string]string{}
	for id, command := range profile.AgentCommands {
		if _, known := AgentByID(id); known {
			commands[id] = command
		}
	}
	profile.AgentCommands = commands
	nudges := map[string]bool{}
	for id, on := range profile.Nudges {
		if _, known := AgentByID(id); known && on {
			nudges[id] = true
		}
	}
	profile.Nudges = nudges
	return profile
}

type Config struct {
	Profile *string `json:"profile"`
	// OpenProjects is the project each profile has open, by the profile's name.
	OpenProjects map[string]string `json:"openProjects"`
	// OpenWorktrees is the branches whose worktrees each repo shows beside its primary checkout, keyed <project folder>#<repo>.
	OpenWorktrees map[string][]string `json:"openWorktrees"`
	// Repos is what each repo's settings set, keyed as OpenWorktrees is.
	Repos map[string]RepoSettings `json:"repos"`
}

type RepoSettings struct {
	// DefaultBranch is the branch new branches are cut from and whose checkout leads its repo; empty leaves it to origin.
	DefaultBranch string `json:"defaultBranch,omitempty"`
}

func RepoKey(projectDir, repo string) string { return projectDir + "#" + repo }

func Default() Config {
	return Config{OpenProjects: map[string]string{}, OpenWorktrees: map[string][]string{}, Repos: map[string]RepoSettings{}}
}

func (config Config) Clone() Config {
	config.OpenProjects = maps.Clone(config.OpenProjects)
	config.OpenWorktrees = maps.Clone(config.OpenWorktrees)
	config.Repos = maps.Clone(config.Repos)
	return config
}

// OpenProject is the open profile's open project, nil when either is not.
func (config Config) OpenProject() *string {
	if config.Profile == nil {
		return nil
	}
	if project, open := config.OpenProjects[*config.Profile]; open {
		return &project
	}
	return nil
}

type Store struct {
	File string
	// SetAside is where a config.json that would not parse was moved, so the app can start on the defaults without the next save destroying it; empty when nothing was.
	SetAside string

	mutex   sync.Mutex
	current Config
}

func Open(file string) (*Store, error) {
	store := &Store{File: file, current: Default()}
	body, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	read := Default()
	if json.Unmarshal(body, &read) != nil {
		store.SetAside = file + ".malformed"
		return store, os.Rename(file, store.SetAside)
	}
	if read.OpenProjects == nil {
		read.OpenProjects = map[string]string{}
	}
	if read.OpenWorktrees == nil {
		read.OpenWorktrees = map[string][]string{}
	}
	if read.Repos == nil {
		read.Repos = map[string]RepoSettings{}
	}
	store.current = read
	return store, nil
}

func (store *Store) Config() Config {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.current.Clone()
}

// Update applies a change and saves it, holding the lock throughout so the disk work inside the change and the config it leads to cannot interleave with another.
func (store *Store) Update(change func(config *Config) error) (Config, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	next := store.current.Clone()
	if err := change(&next); err != nil {
		return Config{}, err
	}
	if err := WriteJSON(store.File, next); err != nil {
		return Config{}, err
	}
	store.current = next
	return next.Clone(), nil
}

// WriteJSON writes a value as indented JSON in one step, so a reader never finds the file half written.
func WriteJSON(file string, value any) error {
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(file), ".config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(body.Bytes())
	if err := errors.Join(writeErr, temporary.Sync(), temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), file)
}

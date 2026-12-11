// Package config is the app's own state, kept in the user data directory: its profiles and which is open, the project folders it has opened and which is open, and what each repo's settings set.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/SwampPear/brood/backend/internal/jsonfile"
	"github.com/SwampPear/brood/backend/internal/terminalagent"
)

const DefaultTheme = "sand"

// DefaultSleepAfterDays is how long a worktree goes without activity before the sweep puts it to sleep, for a profile that has not chosen.
const DefaultSleepAfterDays = 14

func (profile Profile) NudgesOn(terminalAgentID string) bool {
	on, said := profile.Nudges[terminalAgentID]
	return !said || on
}

// WithDefaults fills in what a profile saved before a setting existed, or made without naming it, leaves out.
func (profile Profile) WithDefaults() Profile {
	if profile.Theme == "" {
		profile.Theme = DefaultTheme
	}
	commands := map[string]string{}
	for id, command := range profile.TerminalAgentCommands {
		if _, known := terminalagent.ByID(id); known {
			commands[id] = command
		}
	}
	profile.TerminalAgentCommands = commands
	nudges := map[string]bool{}
	for id, on := range profile.Nudges {
		if _, known := terminalagent.ByID(id); known && !on {
			nudges[id] = false
		}
	}
	profile.Nudges = nudges
	if profile.SleepAfterDays == nil {
		days := DefaultSleepAfterDays
		profile.SleepAfterDays = &days
	}
	return profile
}

func RepoKey(projectDir, repo string) string { return projectDir + "#" + repo }

func Default() Config {
	return Config{Profiles: []Profile{}, ProjectFolders: []string{}, OpenWorktrees: map[string][]string{}, Repos: map[string]RepoSettings{}}
}

func (config Config) Clone() Config {
	config.Profiles = slices.Clone(config.Profiles)
	for index := range config.Profiles {
		config.Profiles[index].TerminalAgentCommands = maps.Clone(config.Profiles[index].TerminalAgentCommands)
		config.Profiles[index].Nudges = maps.Clone(config.Profiles[index].Nudges)
		if mother := config.Profiles[index].Mother; mother != nil {
			copied := *mother
			config.Profiles[index].Mother = &copied
		}
	}
	config.ProjectFolders = slices.Clone(config.ProjectFolders)
	config.OpenWorktrees = maps.Clone(config.OpenWorktrees)
	config.Repos = maps.Clone(config.Repos)
	return config
}

func (config Config) HasProfile(name string) bool {
	return slices.ContainsFunc(config.Profiles, func(profile Profile) bool { return profile.Name == name })
}

// ProjectFolder is the folder of the known project by that name, its folder's own.
func (config Config) ProjectFolder(name string) (string, bool) {
	index := slices.IndexFunc(config.ProjectFolders, func(folder string) bool { return filepath.Base(folder) == name })
	if index < 0 {
		return "", false
	}
	return config.ProjectFolders[index], true
}

// OpenProjectName is the open project's name, nil when none is open.
func (config Config) OpenProjectName() *string {
	if config.OpenProject == nil {
		return nil
	}
	name := filepath.Base(*config.OpenProject)
	return &name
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
	if read.Profiles == nil {
		read.Profiles = []Profile{}
	}
	for index := range read.Profiles {
		read.Profiles[index] = read.Profiles[index].WithDefaults()
	}
	if read.Profile != nil && !read.HasProfile(*read.Profile) {
		read.Profile = nil
	}
	if read.ProjectFolders == nil {
		read.ProjectFolders = []string{}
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
	if err := jsonfile.Write(store.File, next); err != nil {
		return Config{}, err
	}
	store.current = next
	return next.Clone(), nil
}

func DefaultUserDataDir() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "brood"), nil
}

func EnsureUserDataDir(dir string) (UserDataDir, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return UserDataDir{}, err
	}
	user := filepath.Join(dir, "User")
	if err := os.MkdirAll(user, 0o700); err != nil {
		return UserDataDir{}, err
	}
	userData := UserDataDir{Dir: dir, SettingsFile: filepath.Join(user, "settings.json"), ConfigFile: filepath.Join(dir, "config.json")}
	file, err := os.OpenFile(userData.SettingsFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return userData, nil
	}
	if err != nil {
		return UserDataDir{}, err
	}
	_, writeErr := file.WriteString("{}\n")
	return userData, errors.Join(writeErr, file.Close())
}

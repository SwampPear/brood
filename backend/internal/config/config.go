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

const DefaultSleepAfterDays = 14

func (profile Profile) NudgesOn(terminalAgentID string) bool {
	on, isSet := profile.Nudges[terminalAgentID]
	return !isSet || on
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
	openWorktrees := make(map[string][]string, len(config.OpenWorktrees))
	for key, branches := range config.OpenWorktrees {
		openWorktrees[key] = slices.Clone(branches)
	}
	config.OpenWorktrees = openWorktrees
	config.Repos = maps.Clone(config.Repos)
	return config
}

func (config Config) HasProfile(name string) bool {
	return slices.ContainsFunc(config.Profiles, func(profile Profile) bool { return profile.Name == name })
}

func (config Config) ProjectFolder(name string) (string, bool) {
	index := slices.IndexFunc(config.ProjectFolders, func(folder string) bool { return filepath.Base(folder) == name })
	if index < 0 {
		return "", false
	}
	return config.ProjectFolders[index], true
}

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
	loaded := Default()
	if json.Unmarshal(body, &loaded) != nil {
		store.SetAside = file + ".malformed"
		return store, os.Rename(file, store.SetAside)
	}
	if loaded.Profiles == nil {
		loaded.Profiles = []Profile{}
	}
	for index := range loaded.Profiles {
		loaded.Profiles[index] = loaded.Profiles[index].WithDefaults()
	}
	if loaded.Profile != nil && !loaded.HasProfile(*loaded.Profile) {
		loaded.Profile = nil
	}
	if loaded.ProjectFolders == nil {
		loaded.ProjectFolders = []string{}
	}
	if loaded.OpenWorktrees == nil {
		loaded.OpenWorktrees = map[string][]string{}
	}
	if loaded.Repos == nil {
		loaded.Repos = map[string]RepoSettings{}
	}
	store.current = loaded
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
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(userConfigDir, "brood"), nil
}

func EnsureUserDataDir(dir string) (UserDataDir, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return UserDataDir{}, err
	}
	userDir := filepath.Join(dir, "User")
	if err := os.MkdirAll(userDir, 0o700); err != nil {
		return UserDataDir{}, err
	}
	userData := UserDataDir{Dir: dir, SettingsFile: filepath.Join(userDir, "settings.json"), ConfigFile: filepath.Join(dir, "config.json")}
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

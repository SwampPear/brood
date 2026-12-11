// Package config is the app's own state, kept in the user data directory: its profiles and which is open, the project folders it has opened and which is open, and what each repo's settings set.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const DefaultTheme = "sand"

// DefaultSleepAfterDays is how long a worktree goes without activity before the sweep puts it to sleep, for a profile that has not chosen.
const DefaultSleepAfterDays = 14

type Profile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Theme string `json:"theme"`
	// AgentCommands holds only the lines this profile has written; an agent missing from it runs its default.
	AgentCommands map[string]string `json:"agentCommands"`
	// Nudges holds only the agents this profile has switched nudges off for, each as false; brood types a nudge into every other agent's terminal when it has mail.
	Nudges map[string]bool `json:"nudges"`
	Mother *Mother         `json:"mother"`
	// SleepAfterDays is how many days a worktree goes without activity before the sweep puts it to sleep; 0 turns the sweep off.
	SleepAfterDays *int `json:"sleepAfterDays"`
}

// Mother is the agent that settles the others' disputes, and the hash of the passphrase it proves its role with; the passphrase itself is never written down, and the page is shown neither.
type Mother struct {
	Agent          string `json:"agent"`
	PassphraseHash string `json:"passphraseHash"`
	PassphraseSalt string `json:"passphraseSalt"`
}

func (profile Profile) NudgesOn(agentID string) bool {
	on, said := profile.Nudges[agentID]
	return !said || on
}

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
		if _, known := AgentByID(id); known && !on {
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

type Config struct {
	Profile  *string   `json:"profile"`
	Profiles []Profile `json:"profiles"`
	// OpenProject is the open project's folder; projects belong to no profile, so it stays open when another profile opens.
	OpenProject *string `json:"openProject"`
	// ProjectFolders is every project folder brood has opened, most recently opened first.
	ProjectFolders []string `json:"projectFolders"`
	// OpenWorktrees is the branches opened in brood for each repo, in the order they were opened, keyed <project folder>#<repo>. The tree shows every checkout git has and only puts these first.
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
	return Config{Profiles: []Profile{}, ProjectFolders: []string{}, OpenWorktrees: map[string][]string{}, Repos: map[string]RepoSettings{}}
}

func (config Config) Clone() Config {
	config.Profiles = slices.Clone(config.Profiles)
	for index := range config.Profiles {
		config.Profiles[index].AgentCommands = maps.Clone(config.Profiles[index].AgentCommands)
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
	if err := WriteJSON(store.File, next); err != nil {
		return Config{}, err
	}
	store.current = next
	return next.Clone(), nil
}

// WriteJSON writes a value as indented JSON in one step, so a reader never finds the file half written.
func WriteJSON(file string, value any) error {
	return writeJSON(file, value, true)
}

// WriteJSONWithoutSync writes as WriteJSON does without waiting for the disk, for a file rewritten often that a power cut may leave stale or empty.
func WriteJSONWithoutSync(file string, value any) error {
	return writeJSON(file, value, false)
}

func writeJSON(file string, value any, waitForTheDisk bool) error {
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
	_, err = temporary.Write(body.Bytes())
	if err == nil && waitForTheDisk {
		err = temporary.Sync()
	}
	if err := errors.Join(err, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), file)
}

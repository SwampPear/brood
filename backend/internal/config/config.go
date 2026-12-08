// Package config is the app's own state: who it is working as and which projects were opened, kept in the user data directory.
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

type Profile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Theme string `json:"theme"`
	// AgentCommands holds only the lines this profile has written; an agent missing from it runs its default.
	AgentCommands map[string]string `json:"agentCommands"`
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
	return profile
}

// LinkedProject is a folder outside the projects home that brood opens where it is; brood never creates, moves or removes the folder itself.
type LinkedProject struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Config struct {
	Profile *string `json:"profile"`
	Project *string `json:"project"`
	// RecentProjects is most recently opened first.
	RecentProjects []string        `json:"recentProjects"`
	Profiles       []Profile       `json:"profiles"`
	LinkedProjects []LinkedProject `json:"linkedProjects"`
	// RepoCheckouts is each repo's open checkout, keyed <project folder>#<repo>: a folder in .repos/<repo>, or an absolute path for a worktree made elsewhere. A repo missing from it is open on local.
	RepoCheckouts map[string]string `json:"repoCheckouts"`
}

func RepoKey(projectDir, repo string) string { return projectDir + "#" + repo }

func Default() Config {
	return Config{RecentProjects: []string{}, Profiles: []Profile{}, LinkedProjects: []LinkedProject{}, RepoCheckouts: map[string]string{}}
}

func (config Config) Clone() Config {
	config.RecentProjects = append([]string{}, config.RecentProjects...)
	config.Profiles = append([]Profile{}, config.Profiles...)
	config.LinkedProjects = append([]LinkedProject{}, config.LinkedProjects...)
	config.RepoCheckouts = maps.Clone(config.RepoCheckouts)
	for index := range config.Profiles {
		config.Profiles[index].AgentCommands = maps.Clone(config.Profiles[index].AgentCommands)
	}
	return config
}

func (config Config) LinkedProject(name string) (LinkedProject, bool) {
	index := slices.IndexFunc(config.LinkedProjects, func(linked LinkedProject) bool { return linked.Name == name })
	if index < 0 {
		return LinkedProject{}, false
	}
	return config.LinkedProjects[index], true
}

func (config Config) HasProfile(name string) bool {
	return slices.ContainsFunc(config.Profiles, func(profile Profile) bool { return profile.Name == name })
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
	var read Config
	if json.Unmarshal(body, &read) != nil {
		store.SetAside = file + ".malformed"
		return store, os.Rename(file, store.SetAside)
	}
	if read.RecentProjects == nil {
		read.RecentProjects = []string{}
	}
	if read.Profiles == nil {
		read.Profiles = []Profile{}
	}
	if read.LinkedProjects == nil {
		read.LinkedProjects = []LinkedProject{}
	}
	if read.RepoCheckouts == nil {
		read.RepoCheckouts = map[string]string{}
	}
	for index := range read.Profiles {
		read.Profiles[index] = read.Profiles[index].WithDefaults()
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
	if err := save(store.File, next); err != nil {
		return Config{}, err
	}
	store.current = next
	return next.Clone(), nil
}

func save(file string, config Config) error {
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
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

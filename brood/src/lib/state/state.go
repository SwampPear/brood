package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// The name of the config file in brood's data folder.
const ConfigFileName = "config.json"

// Brood's own state: the config, held in memory and saved to its file on every change.
type State struct {
	SetAside string // where a config file that could not be read was moved, empty when none was
	file     string
	mutex    sync.Mutex
	config   Config
}

// Opens the state kept in the config file, on the defaults when there is no file yet. A file that is not a config is moved aside, so the next save does not destroy it.
func Open(file string) (*State, error) {
	// start on the defaults when there is no file
	content, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return &State{file: file, config: Config{}.normalized()}, nil
	}
	if err != nil {
		return nil, err
	}

	// move aside a file that is not a config
	var config Config
	if err := json.Unmarshal(content, &config); err != nil {
		aside := file + ".malformed"
		if err := os.Rename(file, aside); err != nil {
			return nil, err
		}
		return &State{SetAside: aside, file: file, config: Config{}.normalized()}, nil
	}

	return &State{file: file, config: config.normalized()}, nil
}

// Returns a copy of the config.
func (s *State) Config() Config {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.config.clone()
}

// Applies the change to the config and saves it, and returns the config it leads to. A change that fails, or that cannot be saved, leaves the config as it was.
func (s *State) Update(change func(*Config) error) (Config, error) {
	// hold the lock throughout, so two changes cannot interleave
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// change a copy
	next := s.config.clone()
	if err := change(&next); err != nil {
		return Config{}, err
	}
	next = next.normalized()

	// save it
	if err := save(s.file, next); err != nil {
		return Config{}, err
	}
	s.config = next

	return next.clone(), nil
}

// Writes the config to a temporary file and renames it over the config file, so a reader never finds it half written.
func save(file string, config Config) error {
	// write the config as JSON
	content, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	// write a temporary file beside the config file
	temporary, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*")
	if err != nil {
		return err
	}
	_, err = temporary.Write(append(content, '\n'))
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}

	// rename it over the config file
	if err == nil {
		err = os.Rename(temporary.Name(), file)
	}
	if err != nil {
		_ = os.Remove(temporary.Name())
	}

	return err
}

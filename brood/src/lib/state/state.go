package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// The config file's name in the data folder.
const ConfigFileName = "config.json"

// The config in memory, saved on every change.
type State struct {
	SetAside string // where an unreadable config file was moved
	file     string
	mutex    sync.Mutex
	config   Config
}

// Opens the config file. A missing file gives the defaults, and an unreadable one is moved aside so a save does not destroy it.
func Open(file string) (*State, error) {
	// default a missing file
	content, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return &State{file: file, config: Config{}.normalized()}, nil
	}
	if err != nil {
		return nil, err
	}

	// move aside an unreadable file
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

// Applies the change and saves it. A failure leaves the config as it was.
func (s *State) Update(change func(*Config) error) (Config, error) {
	// lock
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// change a copy
	next := s.config.clone()
	if err := change(&next); err != nil {
		return Config{}, err
	}
	next = next.normalized()

	// save
	if err := save(s.file, next); err != nil {
		return Config{}, err
	}
	s.config = next

	return next.clone(), nil
}

// Writes the config through a temporary file, so a reader never finds it half written.
func save(file string, config Config) error {
	// encode
	content, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	// write temporary file
	temporary, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*")
	if err != nil {
		return err
	}
	_, err = temporary.Write(append(content, '\n'))
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}

	// rename over the config file
	if err == nil {
		err = os.Rename(temporary.Name(), file)
	}
	if err != nil {
		_ = os.Remove(temporary.Name())
	}

	return err
}

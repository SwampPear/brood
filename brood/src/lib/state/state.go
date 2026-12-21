package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The config file's name in the data folder.
const ConfigFileName = "config.json"

// The config file, read afresh each time it is asked for, so what another program saved is seen and kept.
type State struct {
	SetAside string // where an unreadable config file was moved
	file     string
	mutex    sync.Mutex
	config   Config // as last read or saved, for when the file cannot be read
}

var errNotAConfig = errors.New("the file is not a config")

// Opens the config file. A missing file gives the defaults, and an unreadable one is moved aside so a save does not destroy it.
func Open(file string) (*State, error) {
	config, err := read(file)

	// move aside an unreadable file
	if errors.Is(err, errNotAConfig) {
		aside := file + ".malformed"
		if err := os.Rename(file, aside); err != nil {
			return nil, err
		}
		return &State{SetAside: aside, file: file, config: Config{}.normalized()}, nil
	}
	if err != nil {
		return nil, err
	}

	return &State{file: file, config: config}, nil
}

// Returns a copy of the config, as the file holds it now, or as it last was when the file cannot be read.
func (s *State) Config() Config {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if config, err := read(s.file); err == nil {
		s.config = config
	}

	return s.config.clone()
}

// Applies the change to what the file holds now and saves it. A failure leaves the config as it was.
func (s *State) Update(change func(*Config) error) (Config, error) {
	// lock
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// read the file, and never write over one that cannot be read
	next, err := read(s.file)
	if err != nil {
		return Config{}, failure.Internal("brood could not read its config, so it changed nothing: %w", err)
	}

	// change it
	if err := change(&next); err != nil {
		return Config{}, err
	}
	next = next.normalized()

	// save
	if err := save(s.file, next); err != nil {
		return Config{}, failure.Internal("brood could not save its config: %w", err)
	}
	s.config = next

	return next.clone(), nil
}

// Returns the config the file holds, or the defaults when there is no file.
func read(file string) (Config, error) {
	// default a missing file
	content, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}.normalized(), nil
	}
	if err != nil {
		return Config{}, err
	}

	// decode
	var config Config
	if err := json.Unmarshal(content, &config); err != nil {
		return Config{}, fmt.Errorf("%w: %s", errNotAConfig, file)
	}

	return config.normalized(), nil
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

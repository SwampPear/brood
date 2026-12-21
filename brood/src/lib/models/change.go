package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// A change to the settings, which holds only what changes.
type Change struct {
	Decision      *Choice         `json:"decision"`
	Reasoning     *Choice         `json:"reasoning"`
	Keys          map[Host]string `json:"keys"` // a key given empty removes that host's key
	CustomBaseURL *string         `json:"customBaseUrl"`
}

// Saves a change where only its owner can read it, and returns the settings after it. A change that cannot work saves nothing.
func (m *Models) Change(change Change) (Settings, error) {
	// lock
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// read what is saved
	saved, err := m.saved()
	if err != nil {
		return Settings{}, err
	}

	// change it
	if err := saved.apply(change); err != nil {
		return Settings{}, err
	}

	// save
	if err := save(m.file, saved); err != nil {
		return Settings{}, failure.Internal("brood could not save the models' settings: %w", err)
	}

	return saved.shown(), nil
}

// Makes the change, or refuses one that cannot work.
func (s *saved) apply(change Change) error {
	// choose the models
	if change.Decision != nil {
		if err := checkChoice("decision", *change.Decision); err != nil {
			return err
		}
		s.Decision = *change.Decision
	}
	if change.Reasoning != nil {
		if err := checkChoice("reasoning", *change.Reasoning); err != nil {
			return err
		}
		s.Reasoning = *change.Reasoning
	}

	// keep or remove each key
	s.keep(change.Keys)

	// set the custom host's base URL
	if change.CustomBaseURL != nil {
		if err := checkBaseURL(*change.CustomBaseURL); err != nil {
			return err
		}
		s.CustomBaseURL = *change.CustomBaseURL
	}

	return nil
}

// Keeps each host's key, or removes the key of a host whose key is given empty.
func (s *saved) keep(keys map[Host]string) {
	for host, key := range keys {
		if key = strings.TrimSpace(key); key == "" {
			delete(s.Keys, host)
		} else {
			s.Keys[host] = key
		}
	}
}

// Refuses a choice that names no host or no model.
func checkChoice(role string, choice Choice) error {
	if choice.Host == "" {
		return fmt.Errorf("the %s model needs a host", role)
	}
	if strings.TrimSpace(choice.Model) == "" {
		return fmt.Errorf("the %s model needs a model id", role)
	}

	return nil
}

// Refuses a base URL that is not a web address, or that would send the key in the clear to another computer. An empty one sets none.
func checkBaseURL(baseURL string) error {
	if baseURL == "" {
		return nil
	}

	// parse
	address, err := url.Parse(baseURL)
	if err != nil || (address.Scheme != "https" && address.Scheme != "http") || address.Hostname() == "" {
		return fmt.Errorf("the Other host's base URL must be a web address, such as https://openrouter.ai/api/v1, not %q", baseURL)
	}

	// keep plain http to this computer
	ip := net.ParseIP(address.Hostname())
	thisComputer := address.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if address.Scheme == "http" && !thisComputer {
		return errors.New("the Other host's base URL must start with https://, since its key goes with every call; plain http:// is for this computer alone")
	}

	return nil
}

// Writes the settings through a temporary file, which only its owner can read, so a reader never finds them half written.
func save(file string, settings saved) error {
	// encode
	content, err := json.MarshalIndent(settings, "", "  ")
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

	// rename over the settings file
	if err == nil {
		err = os.Rename(temporary.Name(), file)
	}
	if err != nil {
		_ = os.Remove(temporary.Name())
	}

	return err
}

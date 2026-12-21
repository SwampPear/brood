package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Where a model is reached.
type Host string

const (
	HostOpenRouter Host = "openrouter"
	HostGateway    Host = "gateway"
	HostCustom     Host = "custom" // laid out as OpenRouter is, under a base URL the person gives: a local stand-in or a proxy
)

// The models a role has until the person chooses another, both on OpenRouter.
const (
	defaultDecisionModel  = "typesafe/jev-1.14"
	defaultReasoningModel = "anthropic/claude-sonnet-5.5"
)

// A model and the host it is asked on.
type Choice struct {
	Host  Host   `json:"host"`
	Model string `json:"model"` // its id on the host
}

// What the person sees of a host: never its key, only whether one is saved.
type HostShown struct {
	ID      Host    `json:"id"`
	HasKey  bool    `json:"hasKey"`
	BaseURL *string `json:"baseUrl,omitempty"` // the custom host's alone
}

// The settings as the person sees them.
type Settings struct {
	Hosts     []HostShown `json:"hosts"`
	Decision  Choice      `json:"decision"`
	Reasoning Choice      `json:"reasoning"`
}

// What the settings file holds, in the form v0.3 writes too.
type saved struct {
	Keys          map[Host]string `json:"keys,omitempty"`
	CustomBaseURL string          `json:"customBaseUrl,omitempty"`
	Decision      Choice          `json:"decision"`
	Reasoning     Choice          `json:"reasoning"`
}

// Reads a host's name, and refuses one brood does not know.
func (h *Host) UnmarshalText(text []byte) error {
	switch host := Host(text); host {
	case HostOpenRouter, HostGateway, HostCustom:
		*h = host
		return nil
	}

	return fmt.Errorf("a model's host is %s, %s or %s, not %q", HostOpenRouter, HostGateway, HostCustom, text)
}

// Returns the settings saved, or the defaults with no keys when none are.
func (m *Models) Settings() (Settings, error) {
	saved, err := m.saved()

	return saved.shown(), err
}

// Returns what the settings file holds, or the defaults when there is no file.
func (m *Models) saved() (saved, error) {
	settings := saved{Keys: map[Host]string{}}

	// read the file
	content, err := os.ReadFile(m.file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return saved{}, failure.Internal("brood could not read the models' settings: %w", err)
	}

	// decode it, and name the place alone: the words of the failure could quote a key
	if err == nil && json.Unmarshal(content, &settings) != nil {
		return saved{}, fmt.Errorf("the models' settings, in %s, do not read", m.file)
	}

	// default a model not chosen
	if settings.Decision == (Choice{}) {
		settings.Decision = Choice{Host: HostOpenRouter, Model: defaultDecisionModel}
	}
	if settings.Reasoning == (Choice{}) {
		settings.Reasoning = Choice{Host: HostOpenRouter, Model: defaultReasoningModel}
	}
	if settings.Decision.Host == "" || settings.Reasoning.Host == "" {
		return saved{}, fmt.Errorf("the models' settings, in %s, do not read", m.file)
	}

	return settings, nil
}

// Returns the settings as the person sees them.
func (s saved) shown() Settings {
	settings := Settings{Hosts: []HostShown{}, Decision: s.Decision, Reasoning: s.Reasoning}
	for _, id := range []Host{HostOpenRouter, HostGateway, HostCustom} {
		_, hasKey := s.Keys[id]
		host := HostShown{ID: id, HasKey: hasKey}
		if id == HostCustom {
			host.BaseURL = &s.CustomBaseURL
		}
		settings.Hosts = append(settings.Hosts, host)
	}

	return settings
}

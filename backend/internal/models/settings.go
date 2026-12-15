// Package models asks the models the person sets in Settings, for an extension holding the permission each needs, with keys brood keeps and no extension sees: a decision model answers typed questions, and a reasoning model writes JSON in a schema.
package models

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	broodfs "github.com/SwampPear/brood/backend/internal/utils/fs"
)

const (
	settingsFileName = "models.json"

	OpenRouterHost = "openrouter"
	GatewayHost    = "gateway"
	// CustomHost is laid out as OpenRouter is, under a base URL the person gives: a local stand-in or a proxy.
	CustomHost = "custom"

	DefaultDecisionModel  = "typesafe/jev-1.14"
	DefaultReasoningModel = "anthropic/claude-sonnet-5.5"

	decisionsPath = "decisions"
	chatPath      = "chat/completions"

	openRouterBase     = "https://openrouter.ai/api/v1/"
	gatewayDecisionURL = "https://ai-gateway.vercel.sh/typesafe/v1/systemone"
	gatewayChatURL     = "https://ai-gateway.vercel.sh/v1/chat/completions"
)

var Hosts = []string{OpenRouterHost, GatewayHost, CustomHost}

// settingsWrites holds each write to the settings while it reads, merges and writes, so two changes made at once both land.
var settingsWrites sync.Mutex

type savedSettings struct {
	Keys          map[string]string `json:"keys,omitempty"`
	CustomBaseURL string            `json:"customBaseUrl,omitempty"`
	Decision      ModelChoice       `json:"decision"`
	Reasoning     ModelChoice       `json:"reasoning"`
}

func settingsFileOf(userDataDir string) string {
	return filepath.Join(userDataDir, settingsFileName)
}

func readSaved(userDataDir string) (savedSettings, error) {
	saved := savedSettings{
		Keys:      map[string]string{},
		Decision:  ModelChoice{Host: OpenRouterHost, Model: DefaultDecisionModel},
		Reasoning: ModelChoice{Host: OpenRouterHost, Model: DefaultReasoningModel},
	}
	text, err := os.ReadFile(settingsFileOf(userDataDir))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return saved, nil
	case err != nil:
		return saved, err
	case json.Unmarshal(text, &saved) != nil:
		return saved, apperr.Invalidf("The models' settings, in %s, are not a JSON object.", settingsFileOf(userDataDir))
	}
	if saved.Keys == nil {
		saved.Keys = map[string]string{}
	}
	return saved, nil
}

func shownOf(saved savedSettings) Settings {
	hosts := []HostSettings{}
	for _, host := range Hosts {
		shown := HostSettings{ID: host, HasKey: saved.Keys[host] != ""}
		if host == CustomHost {
			shown.BaseURL = saved.CustomBaseURL
		}
		hosts = append(hosts, shown)
	}
	return Settings{Hosts: hosts, Decision: saved.Decision, Reasoning: saved.Reasoning}
}

func assertChoice(role string, choice ModelChoice) error {
	if !slices.Contains(Hosts, choice.Host) {
		return apperr.Invalidf("The %s model's host is %q, which must be %q, %q or %q.", role, choice.Host, OpenRouterHost, GatewayHost, CustomHost)
	}
	if strings.TrimSpace(choice.Model) == "" {
		return apperr.Invalidf("The %s model needs a model id.", role)
	}
	return nil
}

func isLoopback(hostname string) bool {
	ip := net.ParseIP(hostname)
	return hostname == "localhost" || (ip != nil && ip.IsLoopback())
}

func assertBaseURL(baseURL string) error {
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return apperr.Invalidf("The Other host's base URL must be a web address, such as %s, not %q.", strings.TrimSuffix(openRouterBase, "/"), baseURL)
	}
	if parsed.Scheme == "http" && !isLoopback(parsed.Hostname()) {
		return apperr.Invalidf("The Other host's base URL must start with https://, since its key goes with every call; plain http:// is for this computer alone.")
	}
	return nil
}

// endpointOf is where a call of the kind at path goes on the host chosen, and the key it is sent with; an empty key means none is set.
func endpointOf(saved savedSettings, choice ModelChoice, path string) (string, string) {
	key := saved.Keys[choice.Host]
	switch {
	case choice.Host == GatewayHost && path == decisionsPath:
		return gatewayDecisionURL, key
	case choice.Host == GatewayHost:
		return gatewayChatURL, key
	case choice.Host == CustomHost:
		return strings.TrimSuffix(saved.CustomBaseURL, "/") + "/" + path, key
	}
	return openRouterBase + path, key
}

// ModelChoice is the host a model is reached on and its id there.
type ModelChoice struct {
	Host  string `json:"host"`
	Model string `json:"model"`
}

// HostSettings is what the person sees of a host: never its key, only whether one is saved.
type HostSettings struct {
	ID      string `json:"id"`
	HasKey  bool   `json:"hasKey"`
	BaseURL string `json:"baseUrl,omitempty"`
}

type Settings struct {
	Hosts     []HostSettings `json:"hosts"`
	Decision  ModelChoice    `json:"decision"`
	Reasoning ModelChoice    `json:"reasoning"`
}

// SettingsChange holds only what changes: a key given empty removes that host's key.
type SettingsChange struct {
	Decision      *ModelChoice      `json:"decision"`
	Reasoning     *ModelChoice      `json:"reasoning"`
	Keys          map[string]string `json:"keys"`
	CustomBaseURL *string           `json:"customBaseUrl"`
}

// ReadSettings is the settings saved, or Jev and Claude Sonnet on OpenRouter with no keys when none are.
func ReadSettings(userDataDir string) (Settings, error) {
	saved, err := readSaved(userDataDir)
	return shownOf(saved), err
}

// WriteSettings saves the change to models.json in the user data directory, which only its owner can read.
func WriteSettings(userDataDir string, change SettingsChange) (Settings, error) {
	if change.Decision != nil {
		if err := assertChoice("decision", *change.Decision); err != nil {
			return Settings{}, err
		}
	}
	if change.Reasoning != nil {
		if err := assertChoice("reasoning", *change.Reasoning); err != nil {
			return Settings{}, err
		}
	}
	for host := range change.Keys {
		if !slices.Contains(Hosts, host) {
			return Settings{}, apperr.Invalidf("There is no host %q to keep a key for.", host)
		}
	}
	if change.CustomBaseURL != nil && *change.CustomBaseURL != "" {
		if err := assertBaseURL(*change.CustomBaseURL); err != nil {
			return Settings{}, err
		}
	}
	settingsWrites.Lock()
	defer settingsWrites.Unlock()
	saved, err := readSaved(userDataDir)
	if err != nil {
		return Settings{}, err
	}
	if change.Decision != nil {
		saved.Decision = *change.Decision
	}
	if change.Reasoning != nil {
		saved.Reasoning = *change.Reasoning
	}
	for host, key := range change.Keys {
		if key == "" {
			delete(saved.Keys, host)
		} else {
			saved.Keys[host] = key
		}
	}
	if change.CustomBaseURL != nil {
		saved.CustomBaseURL = *change.CustomBaseURL
	}
	if err := broodfs.WriteJSON(settingsFileOf(userDataDir), saved); err != nil {
		return Settings{}, err
	}
	return shownOf(saved), nil
}

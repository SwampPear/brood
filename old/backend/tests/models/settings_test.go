package models_test

import (
	. "github.com/SwampPear/brood/backend/internal/models"

	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func shown(settings Settings) string {
	encoded, _ := json.Marshal(settings)
	return string(encoded)
}

func TestUnsavedSettingsAreJevAndSonnetOnOpenRouterWithNoKeys(t *testing.T) {
	settings, err := ReadSettings(t.TempDir())
	want := `{"hosts":[{"id":"openrouter","hasKey":false},{"id":"gateway","hasKey":false},{"id":"custom","hasKey":false}],"decision":{"host":"openrouter","model":"typesafe/jev-1.14"},"reasoning":{"host":"openrouter","model":"anthropic/claude-sonnet-5.5"}}`
	if err != nil || shown(settings) != want {
		t.Errorf("read %s, %v", shown(settings), err)
	}
}

func TestAKeyIsKeptForItsHostByItsOwnerAloneAndNeverShown(t *testing.T) {
	userDataDir := t.TempDir()
	settings, err := WriteSettings(userDataDir, SettingsChange{Keys: map[string]string{OpenRouterHost: "sk-or"}})
	if err != nil || !settings.Hosts[0].HasKey || settings.Hosts[1].HasKey {
		t.Fatalf("wrote %s, %v", shown(settings), err)
	}
	info, err := os.Stat(filepath.Join(userDataDir, "models.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("models.json is %v, %v; want 0600", info.Mode().Perm(), err)
	}
	gateway := ModelChoice{Host: GatewayHost, Model: "anthropic/claude-opus-5"}
	settings, _ = WriteSettings(userDataDir, SettingsChange{Reasoning: &gateway})
	if !settings.Hosts[0].HasKey || settings.Reasoning != gateway || settings.Decision.Model != DefaultDecisionModel {
		t.Errorf("a change to one model lost the key or the other model: %s", shown(settings))
	}
	if settings, _ = WriteSettings(userDataDir, SettingsChange{Keys: map[string]string{OpenRouterHost: ""}}); settings.Hosts[0].HasKey {
		t.Error("an empty key did not remove the key")
	}
}

func TestSettingsThatCannotWorkAreRefused(t *testing.T) {
	userDataDir := t.TempDir()
	notAWebAddress := "file:///etc/passwd"
	cleartextElsewhere := "http://proxy.example.com/v1"
	for name, change := range map[string]SettingsChange{
		"an unknown host":   {Decision: &ModelChoice{Host: "elsewhere", Model: DefaultDecisionModel}},
		"no model":          {Reasoning: &ModelChoice{Host: OpenRouterHost}},
		"a key for nothing": {Keys: map[string]string{"elsewhere": "sk"}},
		"not a web address": {CustomBaseURL: &notAWebAddress},
		"http to elsewhere": {CustomBaseURL: &cleartextElsewhere},
	} {
		if _, err := WriteSettings(userDataDir, change); err == nil {
			t.Errorf("%s was saved", name)
		}
	}
}

package config_test

import (
	. "github.com/SwampPear/brood/backend/internal/config"

	"os"
	"path/filepath"
	"testing"
)

func TestEnsureLaysOutAnEmptySettingsFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "brood")
	userData, err := EnsureUserDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if userData.SettingsFile != filepath.Join(dir, "User", "settings.json") || userData.ConfigFile != filepath.Join(dir, "config.json") {
		t.Errorf("laid out as %+v", userData)
	}
	written, err := os.ReadFile(userData.SettingsFile)
	if err != nil || string(written) != "{}\n" {
		t.Errorf("got %q, %v", written, err)
	}
}

func TestEnsureLeavesExistingSettingsAlone(t *testing.T) {
	dir := t.TempDir()
	first, err := EnsureUserDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first.SettingsFile, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureUserDataDir(dir); err != nil {
		t.Fatal(err)
	}
	kept, _ := os.ReadFile(first.SettingsFile)
	if string(kept) != `{"theme":"dark"}` {
		t.Errorf("settings overwritten: %q", kept)
	}
}

func TestDefaultSitsInTheUserConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir, err := DefaultUserDataDir()
	if err != nil {
		t.Fatal(err)
	}
	config, _ := os.UserConfigDir()
	if dir != filepath.Join(config, "brood") {
		t.Errorf("got %q", dir)
	}
}

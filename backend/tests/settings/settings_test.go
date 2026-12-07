package settings_test

import (
	. "github.com/SwampPear/brood/backend/internal/settings"

	"os"
	"path/filepath"
	"testing"
)

func TestEnsureLaysOutAnEmptySettingsFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "brood")
	dir, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if dir.SettingsFile != filepath.Join(root, "User", "settings.json") {
		t.Errorf("settings file at %q", dir.SettingsFile)
	}
	written, err := os.ReadFile(dir.SettingsFile)
	if err != nil || string(written) != "{}\n" {
		t.Errorf("got %q, %v", written, err)
	}
}

func TestEnsureLeavesExistingSettingsAlone(t *testing.T) {
	root := t.TempDir()
	first, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first.SettingsFile, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Ensure(root); err != nil {
		t.Fatal(err)
	}
	kept, _ := os.ReadFile(first.SettingsFile)
	if string(kept) != `{"theme":"dark"}` {
		t.Errorf("settings overwritten: %q", kept)
	}
}

func TestDefaultRootSitsInTheUserConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root, err := DefaultUserDataDirRoot()
	if err != nil {
		t.Fatal(err)
	}
	config, _ := os.UserConfigDir()
	if root != filepath.Join(config, "brood") {
		t.Errorf("got %q", root)
	}
}

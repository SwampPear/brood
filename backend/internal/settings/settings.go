// Package settings lays out brood's user data directory, the way VS Code lays out its own.
package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type UserDataDir struct {
	Root         string
	SettingsFile string
}

func DefaultUserDataDirRoot() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "brood"), nil
}

func Ensure(root string) (UserDataDir, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return UserDataDir{}, err
	}
	user := filepath.Join(root, "User")
	if err := os.MkdirAll(user, 0o700); err != nil {
		return UserDataDir{}, err
	}
	dir := UserDataDir{Root: root, SettingsFile: filepath.Join(user, "settings.json")}
	file, err := os.OpenFile(dir.SettingsFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return dir, nil
	}
	if err != nil {
		return UserDataDir{}, err
	}
	_, writeErr := file.WriteString("{}\n")
	return dir, errors.Join(writeErr, file.Close())
}

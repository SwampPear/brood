// Package settings lays out brood's user data directory, the way VS Code lays out its own.
package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type UserDataDir struct {
	Dir          string
	SettingsFile string
	ConfigFile   string
}

func DefaultUserDataDir() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "brood"), nil
}

func Ensure(dir string) (UserDataDir, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return UserDataDir{}, err
	}
	user := filepath.Join(dir, "User")
	if err := os.MkdirAll(user, 0o700); err != nil {
		return UserDataDir{}, err
	}
	userData := UserDataDir{Dir: dir, SettingsFile: filepath.Join(user, "settings.json"), ConfigFile: filepath.Join(dir, "config.json")}
	file, err := os.OpenFile(userData.SettingsFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return userData, nil
	}
	if err != nil {
		return UserDataDir{}, err
	}
	_, writeErr := file.WriteString("{}\n")
	return userData, errors.Join(writeErr, file.Close())
}

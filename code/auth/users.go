package auth

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"
)

const usersFileMode = 0o600

// Users is the file on the host that links each user's name to their public SSH keys, one "<name> <public key>" per line.
type Users struct {
	path string
}

// usersEntry is one line of the users file: a user and one of their keys.
type usersEntry struct {
	name string
	key  ssh.PublicKey
	line string
}

// OpenUsers returns the users file at the path, which need not exist yet.
func OpenUsers(path string) Users {
	return Users{path: path}
}

// Add links the public key to the user, refusing a key that is invalid or already linked.
func (u Users) Add(name, publicKey string) error {
	if _, err := Named(name); err != nil {
		return err
	}
	key, _, _, rest, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil || len(bytes.TrimSpace(rest)) > 0 {
		return fmt.Errorf("%q is not one public SSH key, such as the line in ~/.ssh/id_ed25519.pub", publicKey)
	}
	entries, err := u.read()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if bytes.Equal(entry.key.Marshal(), key.Marshal()) {
			return fmt.Errorf("that key is already linked to %s", entry.name)
		}
	}
	entries = append(entries, usersEntry{name: name, key: key, line: name + " " + strings.TrimSpace(publicKey)})
	return u.write(entries)
}

// Remove removes the user and every key linked to them.
func (u Users) Remove(name string) error {
	entries, err := u.read()
	if err != nil {
		return err
	}
	var kept []usersEntry
	for _, entry := range entries {
		if entry.name != name {
			kept = append(kept, entry)
		}
	}
	if len(kept) == len(entries) {
		return fmt.Errorf("there is no user named %q", name)
	}
	return u.write(kept)
}

// UserOf returns the user the key is linked to, reading the file afresh so changes take effect on the next connection.
func (u Users) UserOf(key ssh.PublicKey) (User, error) {
	entries, err := u.read()
	if err != nil {
		return User{}, err
	}
	for _, entry := range entries {
		if bytes.Equal(entry.key.Marshal(), key.Marshal()) {
			return Named(entry.name)
		}
	}
	return User{}, errors.New("the key is not linked to any user")
}

// read returns the file's entries, or none when the file does not exist yet.
func (u Users) read() ([]usersEntry, error) {
	content, err := os.ReadFile(u.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []usersEntry
	for number, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, publicKey, _ := strings.Cut(line, " ")
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(publicKey))
		if _, nameErr := Named(name); nameErr != nil || err != nil {
			return nil, fmt.Errorf("line %d of %s is not \"<name> <public key>\"", number+1, u.path)
		}
		entries = append(entries, usersEntry{name: name, key: key, line: line})
	}
	return entries, nil
}

// write replaces the file with the entries, readable only by the account brood runs as.
func (u Users) write(entries []usersEntry) error {
	var content strings.Builder
	for _, entry := range entries {
		content.WriteString(entry.line + "\n")
	}
	return os.WriteFile(u.path, []byte(content.String()), usersFileMode)
}

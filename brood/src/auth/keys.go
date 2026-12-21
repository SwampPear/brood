// The users file, which links each user's name to their public SSH keys: adding and removing users, and finding the user a key belongs to.

package auth

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/SwampPear/brood/brood/src/users"
	"github.com/SwampPear/brood/brood/src/utils/fs"
	"golang.org/x/crypto/ssh"
)

// The path of the file on the host that links each user's name to their public SSH keys, one "<name> <public key>" per line.
type UsersFile string

// One line of the file: a user and one of their keys.
type linkedKey struct {
	name string
	key  ssh.PublicKey
	line string
}

// Links the public key to the user, refusing a key that is invalid or already linked.
func (f UsersFile) Add(name, publicKey string) error {
	// check the name and the key
	if _, err := users.Named(name); err != nil {
		return err
	}
	key, _, _, rest, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil || len(bytes.TrimSpace(rest)) > 0 {
		return fmt.Errorf("%q is not one public SSH key, such as the line in ~/.ssh/id_ed25519.pub", publicKey)
	}

	// refuse a key some user already has
	entries, err := f.read()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if sameKey(entry.key, key) {
			return fmt.Errorf("that key is already linked to %s", entry.name)
		}
	}

	// add its line
	line := name + " " + strings.TrimSpace(publicKey)
	entries = append(entries, linkedKey{name: name, key: key, line: line})

	return f.write(entries)
}

// Removes the user and every key linked to them.
func (f UsersFile) Remove(name string) error {
	entries, err := f.read()
	if err != nil {
		return err
	}

	// keep every other user's lines
	var kept []linkedKey
	for _, entry := range entries {
		if entry.name != name {
			kept = append(kept, entry)
		}
	}
	if len(kept) == len(entries) {
		return fmt.Errorf("there is no user named %q", name)
	}

	return f.write(kept)
}

// Returns the user the key is linked to, reading the file afresh so changes take effect on the next connection.
func (f UsersFile) UserOf(key ssh.PublicKey) (users.User, error) {
	entries, err := f.read()
	if err != nil {
		return users.User{}, err
	}

	// find the key's line
	for _, entry := range entries {
		if sameKey(entry.key, key) {
			return users.User{Name: entry.name}, nil
		}
	}

	return users.User{}, errors.New("the key is not linked to any user")
}

// Returns the file's entries, or none when the file does not exist yet.
func (f UsersFile) read() ([]linkedKey, error) {
	// read the lines
	lines, err := fs.ReadLines(string(f))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// read each line as a name and a key
	var entries []linkedKey
	for number, line := range lines {
		if line == "" {
			continue
		}
		name, publicKey, _ := strings.Cut(line, " ")
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(publicKey))
		if _, nameErr := users.Named(name); nameErr != nil || err != nil {
			return nil, fmt.Errorf("line %d of %s is not \"<name> <public key>\"", number+1, string(f))
		}
		entries = append(entries, linkedKey{name: name, key: key, line: line})
	}

	return entries, nil
}

// Replaces the file with the entries.
func (f UsersFile) write(entries []linkedKey) error {
	lines := make([]string, len(entries))
	for i, entry := range entries {
		lines[i] = entry.line
	}

	return fs.WriteLines(string(f), lines)
}

// Reports whether the two keys are the same key.
func sameKey(a, b ssh.PublicKey) bool {
	return bytes.Equal(a.Marshal(), b.Marshal())
}

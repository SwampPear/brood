package keys

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/SwampPear/brood/brood/src/auth"
	"golang.org/x/crypto/ssh"
)

const fileMode = 0o600

// The file on the host that links each user's name to their public SSH keys, one "<name> <public key>" per line.
type File struct {
	path string
}

// One line of the file: a user and one of their keys.
type linkedKey struct {
	name string
	key  ssh.PublicKey
	line string
}

// Returns the file at the path, which need not exist yet.
func Open(path string) File {
	return File{path: path}
}

// Links the public key to the user, refusing a key that is invalid or already linked.
func (f File) Add(name, publicKey string) error {
	if _, err := auth.Named(name); err != nil {
		return err
	}
	key, _, _, rest, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil || len(bytes.TrimSpace(rest)) > 0 {
		return fmt.Errorf("%q is not one public SSH key, such as the line in ~/.ssh/id_ed25519.pub", publicKey)
	}
	entries, err := f.read()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if bytes.Equal(entry.key.Marshal(), key.Marshal()) {
			return fmt.Errorf("that key is already linked to %s", entry.name)
		}
	}
	entries = append(entries, linkedKey{name: name, key: key, line: name + " " + strings.TrimSpace(publicKey)})
	return f.write(entries)
}

// Removes the user and every key linked to them.
func (f File) Remove(name string) error {
	entries, err := f.read()
	if err != nil {
		return err
	}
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
func (f File) UserOf(key ssh.PublicKey) (auth.User, error) {
	entries, err := f.read()
	if err != nil {
		return auth.User{}, err
	}
	for _, entry := range entries {
		if bytes.Equal(entry.key.Marshal(), key.Marshal()) {
			return auth.Named(entry.name)
		}
	}
	return auth.User{}, errors.New("the key is not linked to any user")
}

// Returns the file's entries, or none when the file does not exist yet.
func (f File) read() ([]linkedKey, error) {
	content, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []linkedKey
	for number, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, publicKey, _ := strings.Cut(line, " ")
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(publicKey))
		if _, nameErr := auth.Named(name); nameErr != nil || err != nil {
			return nil, fmt.Errorf("line %d of %s is not \"<name> <public key>\"", number+1, f.path)
		}
		entries = append(entries, linkedKey{name: name, key: key, line: line})
	}
	return entries, nil
}

// Replaces the file with the entries, readable only by the account brood runs as.
func (f File) write(entries []linkedKey) error {
	var content strings.Builder
	for _, entry := range entries {
		content.WriteString(entry.line + "\n")
	}
	return os.WriteFile(f.path, []byte(content.String()), fileMode)
}

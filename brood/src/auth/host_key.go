// The SSH key brood proves itself to users with: read from disk, or made the first time.

package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"os"

	"golang.org/x/crypto/ssh"
)

// Reads the SSH key brood proves itself to users with from the path, creating it the first time.
func HostKey(path string) (ssh.Signer, error) {
	// read the key when it exists
	content, err := os.ReadFile(path)
	if err == nil {
		return ssh.ParsePrivateKey(content)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// generate a key
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	// save it
	block, err := ssh.MarshalPrivateKey(private, "brood host key")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o644); err != nil {
		return nil, err
	}

	return ssh.NewSignerFromKey(private)
}

package config

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// OWASP's floor for PBKDF2-HMAC-SHA256.
const passphraseRounds = 600_000

func hashOf(passphrase string, salt []byte) (string, error) {
	key, err := pbkdf2.Key(sha256.New, passphrase, salt, passphraseRounds, sha256.Size)
	return hex.EncodeToString(key), err
}

func (mother *Mother) SetPassphrase(passphrase string) error {
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := hashOf(passphrase, salt)
	if err != nil {
		return err
	}
	mother.PassphraseHash, mother.PassphraseSalt = hash, hex.EncodeToString(salt)
	return nil
}

func (mother *Mother) PassphraseMatches(passphrase string) bool {
	if mother == nil || mother.PassphraseHash == "" {
		return false
	}
	salt, err := hex.DecodeString(mother.PassphraseSalt)
	if err != nil {
		return false
	}
	hash, err := hashOf(passphrase, salt)
	return err == nil && subtle.ConstantTimeCompare([]byte(hash), []byte(mother.PassphraseHash)) == 1
}

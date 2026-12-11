package hash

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

func Passphrase(passphrase string) (hash, salt string, err error) {
	saltBytes := make([]byte, 16)
	rand.Read(saltBytes)
	hash, err = hashOf(passphrase, saltBytes)
	return hash, hex.EncodeToString(saltBytes), err
}

func PassphraseMatches(passphrase, hash, salt string) bool {
	if hash == "" {
		return false
	}
	saltBytes, err := hex.DecodeString(salt)
	if err != nil {
		return false
	}
	hashed, err := hashOf(passphrase, saltBytes)
	return err == nil && subtle.ConstantTimeCompare([]byte(hashed), []byte(hash)) == 1
}

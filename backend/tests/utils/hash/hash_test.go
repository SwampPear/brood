package hash_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/hash"

	"testing"
)

func TestAHashMatchesOnlyThePassphraseItWasMadeFrom(t *testing.T) {
	hash, salt, err := Passphrase("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" || hash == "correct horse battery" || salt == "" {
		t.Errorf("the passphrase should be kept only as a salted hash: %q, %q", hash, salt)
	}
	if !PassphraseMatches("correct horse battery", hash, salt) || PassphraseMatches("wrong horse battery", hash, salt) {
		t.Errorf("only the passphrase hashed should match")
	}
	if PassphraseMatches("correct horse battery", "", "") || PassphraseMatches("", "", "") || PassphraseMatches("correct horse battery", hash, "not hex") {
		t.Errorf("no hash, or a salt that is not hex, should match nothing")
	}
}

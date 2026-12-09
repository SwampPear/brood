package app

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
)

const (
	// OWASP's floor for PBKDF2-HMAC-SHA256.
	passphraseRounds   = 600_000
	shortestPassphrase = 12
)

// passphrases holds each profile's mother passphrase in memory, from being given it until the server stops, so mother's shell can be handed it while only its hash is on disk.
type passphrases struct {
	mutex     sync.Mutex
	byProfile map[string]string
}

func (held *passphrases) held(profile string) (string, bool) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	passphrase, found := held.byProfile[profile]
	return passphrase, found
}

func (held *passphrases) hold(profile, passphrase string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	held.byProfile[profile] = passphrase
}

func (held *passphrases) forget(profile string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	delete(held.byProfile, profile)
}

func (held *passphrases) rename(from, to string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	if passphrase, found := held.byProfile[from]; found && from != to {
		delete(held.byProfile, from)
		held.byProfile[to] = passphrase
	}
}

type MotherChanges struct {
	Agent *string `json:"agent"`
	// Passphrase replaces mother's passphrase; it is kept only as a hash on disk, and in memory until the server stops.
	Passphrase *string `json:"passphrase"`
}

const defaultMotherAgent = "claude"

func hashOf(passphrase string, salt []byte) (string, error) {
	key, err := pbkdf2.Key(sha256.New, passphrase, salt, passphraseRounds, sha256.Size)
	return hex.EncodeToString(key), err
}

func passphraseMatches(mother *config.Mother, passphrase string) bool {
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

// applyMother sets mother's agent and passphrase, answering the passphrase given so it can be held once the profile is saved.
func applyMother(profile *config.Profile, changes *MotherChanges) (string, error) {
	if changes == nil {
		return "", nil
	}
	if profile.Mother == nil && changes.Passphrase == nil {
		return "", apperr.Invalidf("Give mother a passphrase to set it up.")
	}
	if profile.Mother == nil {
		profile.Mother = &config.Mother{Agent: defaultMotherAgent}
	}
	if changes.Agent != nil {
		if _, known := config.AgentByID(*changes.Agent); !known {
			return "", apperr.Invalidf("There is no agent named %s.", *changes.Agent)
		}
		profile.Mother.Agent = *changes.Agent
	}
	if changes.Passphrase == nil {
		return "", nil
	}
	passphrase := strings.TrimSpace(*changes.Passphrase)
	if utf8.RuneCountInString(passphrase) < shortestPassphrase {
		return "", apperr.Invalidf("Mother's passphrase needs at least %d characters.", shortestPassphrase)
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := hashOf(passphrase, salt)
	if err != nil {
		return "", err
	}
	profile.Mother.PassphraseHash, profile.Mother.PassphraseSalt = hash, hex.EncodeToString(salt)
	return passphrase, nil
}

func applyNudges(nudges map[string]bool, changes map[string]bool) error {
	for id, on := range changes {
		if _, known := config.AgentByID(id); !known {
			return apperr.Invalidf("There is no agent named %s.", id)
		}
		if on {
			nudges[id] = true
		} else {
			delete(nudges, id)
		}
	}
	return nil
}

// UnlockMother holds the open profile's mother passphrase again, as after a restart, once it matches the hash on disk.
func (workspace *Workspace) UnlockMother(passphrase string) error {
	name, err := OpenProfileOf(workspace.Store.Config())
	if err != nil {
		return err
	}
	profile, err := workspace.readProfile(name)
	if err != nil {
		return err
	}
	if profile.Mother == nil {
		return apperr.NotFoundf("Mother is not set up: choose its agent and passphrase in Settings.")
	}
	passphrase = strings.TrimSpace(passphrase)
	if !passphraseMatches(profile.Mother, passphrase) {
		return apperr.Invalidf("That is not mother's passphrase.")
	}
	workspace.passphrases.hold(name, passphrase)
	return nil
}

// CheckMotherPassphrase is whether a passphrase is the profile's mother's.
func (workspace *Workspace) CheckMotherPassphrase(profileName, passphrase string) bool {
	profile, err := workspace.readProfile(profileName)
	return err == nil && passphraseMatches(profile.Mother, strings.TrimSpace(passphrase))
}

// MotherOf is the agent a profile's mother runs as and the passphrase its shell is handed, refused when it is not set up or is locked.
func (workspace *Workspace) MotherOf(profileName string) (agent, passphrase string, err error) {
	profile, err := workspace.readProfile(profileName)
	if err != nil {
		return "", "", err
	}
	if profile.Mother == nil {
		return "", "", apperr.NotFoundf("Mother is not set up: choose its agent and passphrase in Settings.")
	}
	passphrase, unlocked := workspace.passphrases.held(profileName)
	if !unlocked {
		return "", "", apperr.Invalidf("Mother is locked: give its passphrase to open it.")
	}
	return profile.Mother.Agent, passphrase, nil
}

// NudgesOn is whether brood types a nudge into an agent's terminal when it has mail: only when the profile switched it on, and never for a profile it cannot read.
func (workspace *Workspace) NudgesOn(profileName, agentID string) bool {
	profile, err := workspace.readProfile(profileName)
	return err == nil && profile.NudgesOn(agentID)
}

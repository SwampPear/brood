package a2a_test

import (
	. "github.com/SwampPear/brood/backend/internal/a2a"

	"strings"
	"testing"
)

func TestTheRightPassphraseMakesMotherAndAWrongOneIsRefusedAndReported(t *testing.T) {
	held := newTerminalAgents(t)
	mother, codex := held.mother("m0"), held.open("a1", "codex")

	_, err := codex.ClaimMother("guess")
	refused(t, "", err, "That is not mother's passphrase.")
	if got := inbox(t, mother); !strings.Contains(got, "codex#2 tried to claim the mother role with a wrong passphrase.") {
		t.Errorf("mother was not told: %q", got)
	}
	if got := ok(t)(codex.Whoami()); !strings.Contains(got, "worker") || !strings.Contains(got, "Mother is claude#1") {
		t.Errorf("got %q", got)
	}
}

func TestMotherOnlyToolsRefuseAWorker(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")
	id := strings.Fields(ok(t)(codex.RaiseDispute("who owns sync", "me", []string{"b2"}, nil)))[1]

	_, err := codex.Rule(id, "codex owns it", "it said so")
	refused(t, "", err, "Only mother can do that")
	_, err = muse.Escalate(id, "who?")
	refused(t, "", err, "Only mother can do that")
	_, err = codex.Broadcast("listen")
	refused(t, "", err, "Only mother can do that")
}

func TestASecondClaimTakesTheRoleAndTellsTheFirstMother(t *testing.T) {
	held := newTerminalAgents(t)
	first := held.mother("m0")
	second := held.open("m1", "codex")

	if got := ok(t)(second.ClaimMother(passphrase)); got != "You are this project's mother." {
		t.Errorf("got %q", got)
	}
	if got := inbox(t, first); !strings.Contains(got, "codex#2 claimed the mother role, so you are no longer mother.") {
		t.Errorf("got %q", got)
	}
	if got := ok(t)(first.Whoami()); !strings.Contains(got, "worker") || !strings.Contains(got, "Mother is codex#2") {
		t.Errorf("got %q", got)
	}
	_, err := first.Broadcast("still me")
	refused(t, "", err, "Only mother can do that")
}

func TestMothersBroadcastReachesEveryOtherTerminalAgent(t *testing.T) {
	held := newTerminalAgents(t)
	mother, codex, muse := held.mother("m0"), held.open("a1", "codex"), held.open("b2", "muse")
	if got := ok(t)(mother.Broadcast("nobody touches main")); got != "broadcast to 2 agents" {
		t.Errorf("got %q", got)
	}
	for _, seat := range []Seat{codex, muse} {
		if got := inbox(t, seat); !strings.Contains(got, "broadcast] from mother claude#1:\nnobody touches main") {
			t.Errorf("got %q", got)
		}
	}
	if got := inbox(t, mother); got != "Nothing new." {
		t.Errorf("mother heard its own broadcast: %q", got)
	}
}

func TestACardThatGaveAWrongPassphraseWaitsBeforeTryingAgain(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	_, err := codex.ClaimMother("guess")
	refused(t, "", err, "That is not mother's passphrase.")
	_, err = codex.ClaimMother(passphrase)
	refused(t, "", err, "try again in 10 seconds")
	ok(t)(held.open("b2", "muse").ClaimMother(passphrase))
}

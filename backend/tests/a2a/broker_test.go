package a2a_test

import (
	. "github.com/SwampPear/brood/backend/internal/a2a"

	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

const passphrase = "correct horse battery staple"

type nudged struct {
	id          string
	line        string
	stillWanted func() bool
}

type terminalAgents struct {
	t      *testing.T
	broker *Broker
	dir    string
	nudges chan nudged

	mutex   sync.Mutex
	gone    map[string]bool
	quieted map[string]bool
}

func newTerminalAgents(t *testing.T) *terminalAgents {
	t.Helper()
	held := &terminalAgents{t: t, dir: t.TempDir(), nudges: make(chan nudged, 64), gone: map[string]bool{}, quieted: map[string]bool{}}
	held.broker = NewBroker(Hooks{
		Alive: func(id string) bool {
			held.mutex.Lock()
			defer held.mutex.Unlock()
			return !held.gone[id]
		},
		CheckPassphrase: func(profile, given string) bool { return profile == "you" && given == passphrase },
		NudgesOn: func(profile, terminalAgent string) bool {
			held.mutex.Lock()
			defer held.mutex.Unlock()
			return !held.quieted[terminalAgent]
		},
		Nudge: func(id, line string, stillWanted func() bool) { held.nudges <- nudged{id, line, stillWanted} },
	})
	held.broker.NudgeEvery(0)
	return held
}

// open files a card for a shell opened as agent, its token named for its id.
func (held *terminalAgents) open(id, terminalAgent string) Seat {
	held.broker.File("token-"+id, Card{ID: id, TerminalAgent: terminalAgent, Profile: "you", Project: "p", Dir: held.dir})
	return held.broker.As("token-" + id)
}

func (held *terminalAgents) mother(id string) Seat {
	held.t.Helper()
	seat := held.open(id, "claude")
	ok(held.t)(seat.ClaimMother(passphrase))
	return seat
}

func (held *terminalAgents) close(id string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	held.gone[id] = true
}

// ok is what a call answered, failing the test when it was refused: ok(t)(seat.Send(...)).
func ok(t *testing.T) func(string, error) string {
	t.Helper()
	return func(said string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("refused: %v", err)
		}
		return said
	}
}

func refused(t *testing.T, said string, err error, reason string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("want a refusal saying %q, got %q and %v", reason, said, err)
	}
}

func inbox(t *testing.T, seat Seat) string {
	t.Helper()
	return ok(t)(seat.Inbox(context.Background(), 0))
}

func TestAMessageReachesItsTerminalAgentOnceAndTheInboxEmpties(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")

	sent := ok(t)(codex.Send("b2", "I am taking notes/sync.md", ""))
	if sent != "sent m1 in thread m1" {
		t.Errorf("got %q", sent)
	}
	if got := inbox(t, muse); !strings.Contains(got, "message m1, thread m1] from codex#1 to b2:\nI am taking notes/sync.md") {
		t.Errorf("got %q", got)
	}
	if got := inbox(t, muse); got != "Nothing new." {
		t.Errorf("read twice: %q", got)
	}
	if got := inbox(t, codex); got != "Nothing new." {
		t.Errorf("the sender got its own message: %q", got)
	}
	ok(t)(muse.Send("a1", "fine", "m1"))
	if got := inbox(t, codex); !strings.Contains(got, "thread m1] from muse#2 to a1:\nfine") {
		t.Errorf("the reply left its thread: %q", got)
	}
}

func TestMailToAllReachesEveryOtherTerminalAgentAndMailToMotherReachesMother(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse, mother := held.open("a1", "codex"), held.open("b2", "muse"), held.mother("m0")

	ok(t)(codex.Send("all", "standup", ""))
	for _, seat := range []Seat{muse, mother} {
		if got := inbox(t, seat); !strings.Contains(got, "message m1") || !strings.Contains(got, "standup") {
			t.Errorf("got %q", got)
		}
	}
	ok(t)(muse.Send("mother", "who owns sync?", ""))
	if got := inbox(t, mother); !strings.Contains(got, "] from muse#2 to mother:\nwho owns sync?") || strings.Contains(got, "cc") {
		t.Errorf("got %q", got)
	}
	if got := inbox(t, codex); got != "Nothing new." {
		t.Errorf("mail to mother reached a worker: %q", got)
	}
}

func TestMotherSeesMailBetweenTwoWorkersAsACc(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse, mother := held.open("a1", "codex"), held.open("b2", "muse"), held.mother("m0")

	ok(t)(codex.Send("b2", "I will rename the module", ""))
	if got := inbox(t, mother); !strings.Contains(got, "cc m1, thread m1] from codex#1 to b2:\nI will rename the module") {
		t.Errorf("got %q", got)
	}
	if got := inbox(t, muse); !strings.Contains(got, "message m1") {
		t.Errorf("the cc took the message from its recipient: %q", got)
	}
}

func TestSendingToNobodyHereIsRefusedWithWhoIs(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	_, err := codex.Send("zz", "hi", "")
	refused(t, "", err, "There is no agent zz in this project. Send to mother, to all, or to one of: codex#1, muse#2")
	_, err = codex.Send("mother", "hi", "")
	refused(t, "", err, "There is no mother in this project right now.")
	_, err = codex.Send("b2", "  ", "")
	refused(t, "", err, "the message is empty")
}

func TestAPlainShellCannotReachTheTerminalAgents(t *testing.T) {
	held := newTerminalAgents(t)
	plain := held.open("s1", "")
	held.open("a1", "codex")
	_, err := plain.Send("a1", "hi", "")
	refused(t, "", err, "This shell is not one of brood's agents")
	_, err = plain.Inbox(context.Background(), 0)
	refused(t, "", err, "This shell is not one of brood's agents")
	if listed := ok(t)(held.open("a2", "muse").TerminalAgents()); strings.Contains(listed, "s1") {
		t.Errorf("a plain shell is listed: %q", listed)
	}
}

func TestACardWhoseShellIsGoneIsDropped(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	held.close("b2")

	if _, known := held.broker.Card("token-b2"); known {
		t.Error("the card outlived its shell")
	}
	if listed := ok(t)(codex.TerminalAgents()); strings.Contains(listed, "b2") {
		t.Errorf("got %q", listed)
	}
	_, err := codex.Send("b2", "hi", "")
	refused(t, "", err, "There is no agent b2")
}

func TestAnInboxHoldsTheLatest500(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")
	for range 510 {
		ok(t)(codex.Send("b2", "again", ""))
	}
	got := inbox(t, muse)
	if count := strings.Count(got, "again"); count != 500 || strings.Contains(got, "message m10,") || !strings.Contains(got, "message m11,") {
		t.Errorf("held %d, first held m10: %v", count, strings.Contains(got, "message m10,"))
	}
}

func TestAnInboxWaitsForMailWhenAsked(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")
	go func() {
		time.Sleep(100 * time.Millisecond)
		codex.Send("b2", "late", "")
	}()
	started := time.Now()
	if got := ok(t)(muse.Inbox(context.Background(), 5*time.Second)); !strings.Contains(got, "late") || time.Since(started) > 4*time.Second {
		t.Errorf("got %q after %v", got, time.Since(started))
	}
	started = time.Now()
	if got := ok(t)(muse.Inbox(context.Background(), 200*time.Millisecond)); !strings.HasPrefix(got, "Nothing new.\n") || time.Since(started) < 200*time.Millisecond {
		t.Errorf("got %q after %v", got, time.Since(started))
	}
}

func TestAWaitThatEndsWithNothingSaysHowTheNextMailWillComeAsTheNudgesNowStand(t *testing.T) {
	held := newTerminalAgents(t)
	muse := held.open("b2", "muse")
	if got := ok(t)(muse.Inbox(context.Background(), 0)); got != "Nothing new." {
		t.Errorf("a read with no wait should say only that: %q", got)
	}
	if got := ok(t)(muse.Inbox(context.Background(), 100*time.Millisecond)); !strings.HasSuffix(got, "so you can stop until then. A nudge goes only to claude, codex or muse holding the terminal, so if you run as some other program, wait on your inbox again.") {
		t.Errorf("got %q", got)
	}
	held.mutex.Lock()
	held.quieted["muse"] = true
	held.mutex.Unlock()
	if got := ok(t)(muse.Inbox(context.Background(), 100*time.Millisecond)); !strings.HasSuffix(got, "Your nudges are off, so nothing will tell you when mail comes: wait on your inbox again.") {
		t.Errorf("a switch made while the agent runs should be told: %q", got)
	}
}

func TestANameWhoseModelIsNotTheCardsReachesNobody(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	_, err := codex.Send("codex#2", "meant for codex", "")
	refused(t, "", err, "There is no agent codex#2 in this project")
	_, err = codex.Send("#2", "no name", "")
	refused(t, "", err, "There is no agent #2 in this project")
	ok(t)(codex.Send("Muse#2", "a name is matched as hello cleans it", ""))
}

func TestATerminalAgentIsNamedForTheModelItSaysAndStillReachedByItsOldName(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")
	if got := ok(t)(codex.Hello("  GPT-5 Codex (high) ")); got != "You are gpt-5-codex-high#1." {
		t.Errorf("got %q", got)
	}
	if listed := ok(t)(muse.TerminalAgents()); !strings.Contains(listed, "gpt-5-codex-high#1  a1  worker") || !strings.Contains(listed, "muse#2  b2  worker  (you)") {
		t.Errorf("got %q", listed)
	}
	ok(t)(muse.Send("codex#1", "said before it named its model", ""))
	if got := inbox(t, codex); !strings.Contains(got, "from muse#2 to codex#1:\nsaid before it named its model") {
		t.Errorf("got %q", got)
	}
	if got := ok(t)(muse.Hello(strings.Repeat("long-", 20))); len(strings.TrimSuffix(strings.TrimPrefix(got, "You are "), "#2.")) > 40 {
		t.Errorf("a model this long should be cut: %q", got)
	}
	_, err := codex.Hello(" #! ")
	refused(t, "", err, "Say the model you run on")
}

func TestWhoamiSaysWhoMotherIs(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	if got := ok(t)(codex.Whoami()); !strings.Contains(got, "You are codex#1 (card a1), a worker, in project p.") || !strings.Contains(got, "no mother") {
		t.Errorf("got %q", got)
	}
	held.mother("m0")
	if got := ok(t)(codex.Whoami()); !strings.Contains(got, "Mother is claude#2.") {
		t.Errorf("got %q", got)
	}
}

func TestAShellReopenedUnderItsOldIdReplacesItsOldCard(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	held.broker.File("token-b2-again", Card{ID: "b2", TerminalAgent: "muse", Profile: "you", Project: "p", Dir: held.dir})

	if _, known := held.broker.Card("token-b2"); known {
		t.Error("the old card lived on beside the new one")
	}
	if listed := ok(t)(codex.TerminalAgents()); strings.Count(listed, "b2") != 1 {
		t.Errorf("got %q", listed)
	}
	ok(t)(codex.Send("b2", "hi", ""))
	if got := inbox(t, held.broker.As("token-b2-again")); !strings.Contains(got, "hi") {
		t.Errorf("the reopened shell missed its mail: %q", got)
	}
}

func TestARenamedProfilesCardsKeepTheirMotherPassphrase(t *testing.T) {
	held := newTerminalAgents(t)
	held.broker.File("token-m0", Card{ID: "m0", TerminalAgent: "claude", Profile: "before", Project: "p", Dir: held.dir})
	held.broker.RenameProfile("before", "you")
	ok(t)(held.broker.As("token-m0").ClaimMother(passphrase))
}

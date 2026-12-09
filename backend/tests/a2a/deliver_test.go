package a2a_test

import (
	"slices"
	"testing"
	"time"
)

func (held *agents) nextNudge() (nudged, bool) {
	select {
	case got := <-held.nudges:
		return got, true
	case <-time.After(300 * time.Millisecond):
		return nudged{}, false
	}
}

func TestMotherIsNudgedForACcAndNoWorkerForMailToAnother(t *testing.T) {
	held := newAgents(t)
	held.mother("m0")
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	held.open("c3", "claude")

	ok(t)(codex.Send("b2", "mine", ""))
	got := map[string]string{}
	for {
		one, found := held.nextNudge()
		if !found {
			break
		}
		got[one.id] = one.line
	}
	if got["m0"] != "[brood a2a] Waiting for you: cc 1. Call a2a_inbox." || got["b2"] != "[brood a2a] Waiting for you: message 1. Call a2a_inbox." {
		t.Errorf("got %q", got)
	}
	if _, nudgedC3 := got["c3"]; nudgedC3 {
		t.Error("an agent the mail was not for was nudged")
	}
}

func TestABurstOfMailIsOneNudgeAWindow(t *testing.T) {
	held := newAgents(t)
	held.broker.NudgeEvery(time.Hour)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")

	ok(t)(codex.Send("b2", "one", ""))
	if first, found := held.nextNudge(); !found || first.line != "[brood a2a] Waiting for you: message 1. Call a2a_inbox." {
		t.Fatalf("got %q", first)
	}
	ok(t)(codex.Send("b2", "two", ""))
	ok(t)(codex.Send("b2", "three", ""))
	if again, found := held.nextNudge(); found {
		t.Errorf("nudged again inside the window: %q", again)
	}
}

func (held *agents) nudgesFor(id string) []string {
	lines := []string{}
	for {
		got, found := held.nextNudge()
		if !found {
			return lines
		}
		if got.id == id {
			lines = append(lines, got.line)
		}
	}
}

func TestABurstIsWordedFromWhatIsUnreadWhenTheNudgeGoes(t *testing.T) {
	held := newAgents(t)
	held.broker.NudgeEvery(200 * time.Millisecond)
	codex, mother := held.open("a1", "codex"), held.mother("m0")
	held.open("b2", "muse")

	ok(t)(mother.Broadcast("listen"))
	time.Sleep(50 * time.Millisecond)
	ok(t)(codex.Send("b2", "one", ""))
	ok(t)(codex.Send("b2", "two", ""))
	got := held.nudgesFor("b2")
	if !slices.Equal(got, []string{"[brood a2a] Waiting for you: broadcast 1. Call a2a_inbox.", "[brood a2a] Waiting for you: message 2, broadcast 1. Call a2a_inbox."}) {
		t.Errorf("got %q", got)
	}
}

func TestAnAgentWithNudgesOffIsNotNudged(t *testing.T) {
	held := newAgents(t)
	held.quieted["muse"] = true
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	ok(t)(codex.Send("b2", "quiet", ""))
	if got, found := held.nextNudge(); found {
		t.Errorf("got %q", got)
	}
}

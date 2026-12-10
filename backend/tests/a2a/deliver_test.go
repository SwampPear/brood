package a2a_test

import (
	"testing"
	"time"
)

const line = "[brood a2a] There is mail for you. Read your inbox."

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
	if got["m0"] != line || got["b2"] != line {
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
	if first, found := held.nextNudge(); !found || first.line != line {
		t.Fatalf("got %q", first.line)
	}
	ok(t)(codex.Send("b2", "two", ""))
	ok(t)(codex.Send("b2", "three", ""))
	if again, found := held.nextNudge(); found {
		t.Errorf("nudged again inside the window: %q", again.line)
	}
}

func TestNudgesSwitchedOffAfterOneIsWaitingStopIt(t *testing.T) {
	held := newAgents(t)
	held.broker.NudgeEvery(200 * time.Millisecond)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	ok(t)(codex.Send("b2", "one", ""))
	held.nextNudge()
	ok(t)(codex.Send("b2", "two", ""))
	held.mutex.Lock()
	held.quieted["muse"] = true
	held.mutex.Unlock()
	if got, found := held.nextNudge(); found {
		t.Errorf("a nudge waiting went out after nudges were switched off: %q", got.line)
	}
}

func TestAnAgentWithNudgesOffIsNotNudged(t *testing.T) {
	held := newAgents(t)
	held.quieted["muse"] = true
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	ok(t)(codex.Send("b2", "quiet", ""))
	if got, found := held.nextNudge(); found {
		t.Errorf("got %q", got.line)
	}
}

func TestANudgeIsNotWantedOnceItsMailIsRead(t *testing.T) {
	held := newAgents(t)
	codex, muse := held.open("a1", "codex"), held.open("b2", "muse")
	ok(t)(codex.Send("b2", "hi", ""))
	waiting, found := held.nextNudge()
	if !found || !waiting.stillWanted() {
		t.Fatal("no nudge was waiting")
	}
	inbox(t, muse)
	if waiting.stillWanted() {
		t.Error("a nudge was still wanted for mail already read")
	}
}

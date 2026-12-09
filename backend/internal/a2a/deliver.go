package a2a

import (
	"fmt"
	"strings"
	"time"
)

type nudging struct {
	last    time.Time
	pending *time.Timer
}

// nudge has brood type a line into a card's terminal, since an idle agent calls no tool and would never see its mail. At most one goes out per nudgeEvery, worded from what is unread when it goes. Called with the mutex held.
func (broker *Broker) nudge(one *held) {
	if one.nudging.pending != nil || !broker.hooks.NudgesOn(one.Profile, one.Agent) {
		return
	}
	wait := max(one.nudging.last.Add(broker.nudgeEvery).Sub(broker.now()), 0)
	one.nudging.pending = time.AfterFunc(wait, func() {
		broker.mutex.Lock()
		one.nudging.pending = nil
		line := nudgeLine(one.inbox)
		if line != "" {
			one.nudging.last = broker.now()
		}
		broker.mutex.Unlock()
		if line != "" {
			broker.hooks.Nudge(one.ID, line)
		}
	})
}

func nudgeLine(inbox []Entry) string {
	if len(inbox) == 0 {
		return ""
	}
	counts := map[Kind]int{}
	for _, entry := range inbox {
		counts[entry.Kind]++
	}
	parts := []string{}
	for _, kind := range []Kind{Message, Cc, Broadcast, Raised, Position, Escalated, Ruling, Notice} {
		if counts[kind] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", kind, counts[kind]))
		}
	}
	return "[brood a2a] Waiting for you: " + strings.Join(parts, ", ") + ". Call a2a_inbox."
}

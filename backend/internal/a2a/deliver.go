package a2a

import "time"

type nudging struct {
	last    time.Time
	pending *time.Timer
}

// nudge has brood type a line into a card's terminal, since an idle agent calls no tool and would never see its mail. At most one goes out per nudgeEvery. The terminal types it only once the agent has gone quiet, which can be long after, so whether there is still mail and the agent's nudges are still on is asked again as it is typed. Called with the mutex held.
func (broker *Broker) nudge(one *held) {
	if one.nudging.pending != nil {
		return
	}
	wait := max(one.nudging.last.Add(broker.nudgeEvery).Sub(broker.now()), 0)
	one.nudging.pending = time.AfterFunc(wait, func() {
		broker.mutex.Lock()
		one.nudging.pending = nil
		unread := len(one.inbox) > 0
		if unread {
			one.nudging.last = broker.now()
		}
		broker.mutex.Unlock()
		if unread && broker.stillWanted(one) {
			broker.hooks.Nudge(one.ID, nudgeLine, func() bool { return broker.stillWanted(one) })
		}
	})
}

func (broker *Broker) stillWanted(one *held) bool {
	broker.mutex.Lock()
	unread, profile := len(one.inbox) > 0, one.Profile
	broker.mutex.Unlock()
	return unread && broker.hooks.NudgesOn(profile, one.TerminalAgent)
}

// nudgeLine holds no digit and no y or n alone, since it may land in a menu that takes those as answers.
const nudgeLine = "[brood a2a] There is mail for you. Read your inbox."

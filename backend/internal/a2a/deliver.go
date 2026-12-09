package a2a

import "time"

type nudging struct {
	last    time.Time
	pending *time.Timer
}

// nudge has brood type a line into a card's terminal, since an idle agent calls no tool and would never see its mail. At most one goes out per nudgeEvery, and whether the agent's nudges are on is asked as it goes, outside the lock, since that reads the profile from disk. Called with the mutex held.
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
		if unread && broker.hooks.NudgesOn(one.Profile, one.Agent) {
			broker.hooks.Nudge(one.ID, nudgeLine)
		}
	})
}

// nudgeLine holds no digit and no y or n alone, since it may land in a menu that takes those as answers.
const nudgeLine = "[brood a2a] There is mail for you. Call a2a_inbox."

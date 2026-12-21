package a2a

import (
	"context"
	"errors"
	"time"
)

// The longest an inbox is waited on: under the 60 seconds an MCP client such as Codex gives a tool by default, since an inbox is emptied before its answer is sent and a client that gave up first would lose it.
const longestWait = 45 * time.Second

// Hands over what is unread and empties it. With nothing unread it waits up to the wait for something, and then says how the next mail will come.
func (s Seat) Inbox(ctx context.Context, wait time.Duration) (string, error) {
	deadline := time.After(min(wait, longestWait))
	for {
		// take what is unread
		unread, arrived, err := s.takeUnread()
		if err != nil {
			return "", err
		}
		if len(unread) > 0 || wait == 0 {
			return inboxText(unread), nil
		}

		// wait for mail
		select {
		case <-arrived:
		case <-deadline:
			return inboxText(nil) + "\n" + s.nextMailComes(), nil
		case <-ctx.Done():
			return "", ctx.Err()
		case <-s.broker.stopped:
			return "", errors.New("brood is stopping")
		}
	}
}

// Empties the caller's inbox, and returns what was in it and what tells of the next mail.
func (s Seat) takeUnread() ([]mail, <-chan struct{}, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	card, _, err := s.seated()
	if err != nil {
		return nil, nil, err
	}
	unread := card.inbox
	card.inbox = nil
	card.owedAnAnswer = false

	// forget mail that came before this read, which it has just taken
	select {
	case <-card.arrived:
	default:
	}

	return unread, card.arrived, nil
}

// Says how the caller will learn of its next mail. It is asked as the wait ends, since the person can switch the nudges either way while the agent runs.
func (s Seat) nextMailComes() string {
	s.broker.lock.Lock()
	card, filed := s.broker.byToken[s.token]
	s.broker.lock.Unlock()

	if filed && s.broker.nudgesOn(card.user, card.agent) {
		return "Your nudges are on: brood types a line starting [brood a2a] into your terminal when mail comes, so you can stop until then."
	}

	return "Your nudges are off, so nothing will tell you when mail comes: wait on your inbox again."
}

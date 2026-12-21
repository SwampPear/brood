package a2a

import (
	"fmt"
	"strings"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How many unread messages an inbox holds: the oldest goes for each one more.
const inboxHolds = 500

// How long an agent goes between nudges, so a burst of mail becomes one line.
const nudgeEvery = 30 * time.Second

// What is typed into an agent's terminal when there is mail. It holds no digit and no y or n alone, since it may land in a menu that takes those as answers.
const nudgeLine = "[brood a2a] There is mail for you. Read your inbox."

// One message in an inbox.
type mail struct {
	id     string
	thread string
	from   string // the sender's name as it was when it sent
	to     string
	text   string
	at     time.Time
}

// Puts a message in an agent's inbox, wakes a wait on it, and has the agent nudged unless a nudge is already on its way. The broker's lock must be held.
func (b *Broker) deliver(token string, message mail) {
	// keep the message
	card := b.byToken[token]
	card.inbox = append(card.inbox, message)
	if len(card.inbox) > inboxHolds {
		card.inbox = card.inbox[1:]
	}

	// wake a wait on the inbox
	select {
	case card.arrived <- struct{}{}:
	default:
	}

	// nudge the agent, no sooner than a while after its last nudge
	if card.nudgeWaiting {
		return
	}
	card.nudgeWaiting = true
	wait := time.Duration(0)
	if !card.nudgedAt.IsZero() {
		wait = max(0, nudgeEvery-time.Since(card.nudgedAt))
	}
	time.AfterFunc(wait, func() { b.nudge(token) })
}

// Has a line typed into an agent's terminal, since an idle agent calls no tool and would never see its mail. The terminal types it only once the agent has gone quiet, which can be long after, so whether it is still wanted is asked again as it is typed.
func (b *Broker) nudge(token string) {
	// see whether there is still mail
	b.lock.Lock()
	card, filed := b.byToken[token]
	if filed {
		card.nudgeWaiting = false
	}
	if !filed || len(card.inbox) == 0 {
		b.lock.Unlock()
		return
	}
	card.nudgedAt = time.Now()
	session := card.session
	b.lock.Unlock()

	// leave the line with the shell
	if b.stillWanted(token) {
		b.shells.Nudge(session, nudgeLine, func() bool { return b.stillWanted(token) })
	}
}

// Puts the person's answer in the inbox of the agent that asked them, which is nudged of it whatever its nudges.
func (b *Broker) Tell(session, text string) error {
	b.lock.Lock()
	defer b.lock.Unlock()

	// find the agent's card
	_, alive := b.shells.ProjectOf(session)
	for token, card := range b.byToken {
		if card.session != session || !alive {
			continue
		}

		// deliver the answer
		card.owedAnAnswer = true
		b.messages++
		id := fmt.Sprintf("m%d", b.messages)
		b.deliver(token, mail{id: id, thread: id, from: "the person, answering you", to: card.name(), text: text, at: time.Now()})

		return nil
	}

	return failure.NotFound("that agent's shell has ended")
}

// Reports whether an agent has unread mail it is to be told of: its nudges are on, or the mail is the person's answer.
func (b *Broker) stillWanted(token string) bool {
	b.lock.Lock()
	card, filed := b.byToken[token]
	if !filed || len(card.inbox) == 0 {
		b.lock.Unlock()
		return false
	}
	user, agent, owed := card.user, card.agent, card.owedAnAnswer
	b.lock.Unlock()

	return owed || (agent != "" && b.nudgesOn(user, agent))
}

// Returns an inbox as its agent reads it.
func inboxText(inbox []mail) string {
	if len(inbox) == 0 {
		return "Nothing new."
	}
	messages := []string{}
	for _, message := range inbox {
		age := int(time.Since(message.at).Seconds())
		messages = append(messages, fmt.Sprintf("[message %s, thread %s, %ds ago] from %s to %s:\n%s", message.id, message.thread, age, message.from, message.to, message.text))
	}

	return strings.Join(messages, "\n\n")
}

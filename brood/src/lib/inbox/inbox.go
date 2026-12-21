package inbox

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The most bytes a question holds: more belongs in a file that it names.
const QuestionBytes = 8 * 1024

// The shells, as the inbox reaches them.
type Shells interface {
	Holds(session string) bool // whether a session's shell is still running
}

// What an agent asked the person.
type Question struct {
	ID       string `json:"id"`
	Session  string `json:"session"` // the shell that asked
	Asker    string `json:"asker"`   // the agent's name as it was when it asked
	Question string `json:"question"`
	AskedAt  int64  `json:"askedAt"` // milliseconds since 1970
}

// What the agents have asked the person, each kept until it is answered or dismissed, or its shell ends.
type Inbox struct {
	shells    Shells
	events    *events.Feed
	lock      sync.Mutex
	questions []Question // oldest first
}

// Returns an inbox with no questions yet, which tells the events when one comes or goes.
func New(shells Shells, feed *events.Feed) *Inbox {
	return &Inbox{shells: shells, events: feed}
}

// Puts a shell's question to the person, in place of the last one it asked.
func (i *Inbox) Ask(session, asker, question string) error {
	// refuse one that says nothing or too much
	question = strings.TrimSpace(question)
	if question == "" {
		return errors.New("say in question what you need the person to decide")
	}
	if len(question) > QuestionBytes {
		return fmt.Errorf("a question is at most %d bytes and this one is %d: write the rest to a file and name it in the question", QuestionBytes, len(question))
	}

	// keep it in place of the shell's last
	asked := Question{ID: rand.Text(), Session: session, Asker: asker, Question: question, AskedAt: time.Now().UnixMilli()}
	i.lock.Lock()
	i.questions = slices.DeleteFunc(i.questions, func(one Question) bool { return one.Session == session })
	i.questions = append(i.questions, asked)
	i.lock.Unlock()
	i.tellPages()

	return nil
}

// Returns every question still open, oldest first. One whose shell has ended goes, since nobody is left to hear its answer.
func (i *Inbox) Open() []Question {
	i.lock.Lock()
	defer i.lock.Unlock()

	i.questions = slices.DeleteFunc(i.questions, func(one Question) bool { return !i.shells.Holds(one.Session) })

	return slices.Clone(i.questions)
}

// Reports whether a shell has a question in the inbox.
func (i *Inbox) IsAsking(session string) bool {
	i.lock.Lock()
	defer i.lock.Unlock()

	return slices.ContainsFunc(i.questions, func(one Question) bool { return one.Session == session })
}

// Takes a question out of the inbox once settle has dealt with it. One no longer open, as after its agent asked another, is refused, and one settle could not deal with stays.
func (i *Inbox) Settle(id string, settle func(Question) error) error {
	// find the question
	open := i.Open()
	at := slices.IndexFunc(open, func(one Question) bool { return one.ID == id })
	if at < 0 {
		return failure.NotFound("that question is no longer open")
	}

	// deal with it
	if err := settle(open[at]); err != nil {
		return err
	}

	// take it out
	i.lock.Lock()
	i.questions = slices.DeleteFunc(i.questions, func(one Question) bool { return one.ID == id })
	i.lock.Unlock()
	i.tellPages()

	return nil
}

// Tells every page the inbox changed.
func (i *Inbox) tellPages() {
	i.events.Publish(events.Event{Type: events.KindInbox})
}

// Package a2a lets the agents brood launches reach each other, and one of them, mother, see all of it and settle their disputes.
package a2a

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

type Role string

const (
	Worker Role = "worker"
	Mother Role = "mother"
)

// Card is one shell brood opened. Agent is empty for a plain shell, which is not in A2A.
type Card struct {
	ID            string    `json:"id"`
	TerminalAgent string    `json:"agent"`
	Profile       string    `json:"profile"`
	Project       string    `json:"project"`
	Dir           string    `json:"-"`
	Role          Role      `json:"role"`
	Since         time.Time `json:"since"`
	// Model is what the agent said it runs on, and Number is given when the card is filed, so a name stays unique and still reaches the card after the model is said.
	Model  string `json:"model"`
	Number int    `json:"number"`
}

func (card Card) inA2A() bool { return card.TerminalAgent != "" }

// Name is how the agents know each other: the model the agent said it runs on, or its agent until it has, and its number.
func (card Card) Name() string {
	base := card.Model
	if base == "" {
		base = card.TerminalAgent
	}
	return base + "#" + strconv.Itoa(card.Number)
}

// Hooks are how the broker reaches the rest of the app.
type Hooks struct {
	Alive           func(id string) bool
	CheckPassphrase func(profile, passphrase string) bool
	NudgesOn        func(profile, terminalAgent string) bool
	Nudge           func(id, line string, stillWanted func() bool)
}

type Kind string

const (
	Message   Kind = "message"
	Cc        Kind = "cc"
	Broadcast Kind = "broadcast"
	Raised    Kind = "dispute"
	Position  Kind = "position"
	Escalated Kind = "escalated"
	Ruling    Kind = "ruling"
	Notice    Kind = "notice"
)

type Entry struct {
	Kind   Kind
	ID     string
	Thread string
	From   string
	// FromName is the sender's name as it was when it sent, shown in place of its card id.
	FromName string
	To       string
	Dispute  string
	Text     string
	At       time.Time
}

const (
	inboxHolds = 500
	// longestWait stays under the 60 seconds an MCP client such as Codex gives a tool by default, since an inbox read is emptied before its answer is sent and a client that gave up first would lose it.
	longestWait = 45 * time.Second
)

type held struct {
	Card
	inbox   []Entry
	arrived chan struct{}
	nudging nudging
	// wrongClaim is when this card last gave a wrong passphrase, so it cannot guess at the rate a passphrase check allows.
	wrongClaim time.Time
}

// claimPause is how long a card that gave a wrong passphrase waits before it may try again.
const claimPause = 10 * time.Second

type Broker struct {
	hooks Hooks
	now   func() time.Time
	// nudgeEvery is how long a card goes between nudges, so a burst of mail becomes one line.
	nudgeEvery time.Duration

	// mutex guards the cards and their inboxes, and is held only for moments, since every agent's tool call asks it who is calling. disputes keeps two changes to the dispute files from crossing, and is taken before mutex, never inside it.
	mutex    sync.Mutex
	byToken  map[string]*held
	messages int
	filed    int
	disputes sync.Mutex
}

func NewBroker(hooks Hooks) *Broker {
	return &Broker{hooks: hooks, now: time.Now, nudgeEvery: 30 * time.Second, byToken: map[string]*held{}}
}

// NudgeEvery sets how long a card goes between nudges; tests shorten it.
func (broker *Broker) NudgeEvery(every time.Duration) { broker.nudgeEvery = every }

// File gives a new shell its card, reached by the token in its MCP URL. A tab whose shell had gone opens a new one under the same id, so a card left from the old shell is dropped rather than seen alive again.
func (broker *Broker) File(token string, card Card) {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	for old, one := range broker.byToken {
		if one.ID == card.ID {
			broker.forget(old, one)
		}
	}
	broker.filed++
	card.Role = Worker
	card.Since = broker.now()
	card.Number = broker.filed
	broker.byToken[token] = &held{Card: card, arrived: make(chan struct{})}
}

// Card is the card a token names, while its shell lives.
func (broker *Broker) Card(token string) (Card, bool) {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	one := broker.live(token)
	if one == nil {
		return Card{}, false
	}
	return one.Card, true
}

// live is the card a token names, dropped when its shell has gone. Called with the mutex held.
func (broker *Broker) live(token string) *held {
	one := broker.byToken[token]
	if one != nil && !broker.hooks.Alive(one.ID) {
		broker.forget(token, one)
		return nil
	}
	return one
}

// forget drops a card and the nudge it had waiting. Called with the mutex held.
func (broker *Broker) forget(token string, one *held) {
	delete(broker.byToken, token)
	if one.nudging.pending != nil {
		one.nudging.pending.Stop()
	}
}

// RenameProfile moves the cards of a renamed profile onto its new name, so their mother passphrase and nudges are still found.
func (broker *Broker) RenameProfile(from, to string) {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	for _, one := range broker.byToken {
		if one.Profile == from {
			one.Profile = to
		}
	}
}

// inProject is every live card in A2A in a project, oldest first. Called with the mutex held.
func (broker *Broker) inProject(dir string) []*held {
	cards := []*held{}
	for token := range broker.byToken {
		if one := broker.live(token); one != nil && one.inA2A() && one.Dir == dir {
			cards = append(cards, one)
		}
	}
	slices.SortFunc(cards, func(a, b *held) int { return a.Since.Compare(b.Since) })
	return cards
}

func (broker *Broker) motherOf(dir string) *held {
	for _, one := range broker.inProject(dir) {
		if one.Role == Mother {
			return one
		}
	}
	return nil
}

// byID is the card an agent named, by its card id or its name. A name's model may be the agent's own, as it was before the agent said its model, so a name said early still reaches it; any other mismatch reaches nobody.
func (broker *Broker) byID(dir, id string) *held {
	base, number, named := strings.Cut(id, "#")
	base = modelName(base)
	named = named && base != ""
	for _, one := range broker.inProject(dir) {
		if one.ID == id || named && number == strconv.Itoa(one.Number) && (base == one.Model || base == one.TerminalAgent) {
			return one
		}
	}
	return nil
}

// deliver puts an entry in a card's inbox, wakes anyone waiting on it, and has the card nudged. Called with the mutex held.
func (broker *Broker) deliver(to *held, entry Entry) {
	entry.At = broker.now()
	to.inbox = append(to.inbox, entry)
	if len(to.inbox) > inboxHolds {
		to.inbox = slices.Clone(to.inbox[len(to.inbox)-inboxHolds:])
	}
	close(to.arrived)
	to.arrived = make(chan struct{})
	broker.nudge(to)
}

// Tell puts the person's words in the inbox of the agent a card id names. An agent that asked them stopped to wait for this, so it is nudged whatever its nudges are set to; any other is nudged as its mail is.
func (broker *Broker) Tell(dir, id, text string, asked bool) error {
	broker.mutex.Lock()
	one := broker.byID(dir, id)
	if one == nil {
		broker.mutex.Unlock()
		return apperr.NotFoundf("That agent's shell is gone.")
	}
	broker.deliver(one, Entry{Kind: Notice, Text: "The person answers you:\n" + text})
	profile, terminalAgent := one.Profile, one.TerminalAgent
	broker.mutex.Unlock()
	if asked && !broker.hooks.NudgesOn(profile, terminalAgent) {
		broker.hooks.Nudge(one.ID, nudgeLine, func() bool {
			broker.mutex.Lock()
			defer broker.mutex.Unlock()
			return len(one.inbox) > 0
		})
	}
	return nil
}

// Seat is the broker as one card sees it: every tool an agent calls goes through the seat its token names.
type Seat struct {
	broker *Broker
	token  string
}

func (broker *Broker) As(token string) Seat { return Seat{broker: broker, token: token} }

// caller is the seat's card, refused when its shell is not in A2A. Called with the mutex held.
func (seat Seat) caller() (*held, error) {
	one := seat.broker.live(seat.token)
	if one == nil {
		return nil, apperr.NotFoundf("This shell is gone.")
	}
	if !one.inA2A() {
		return nil, apperr.Invalidf("This shell is not one of brood's agents: only a terminal opened as an agent can reach the other agents.")
	}
	return one, nil
}

func (seat Seat) asMother() (*held, error) {
	one, err := seat.caller()
	if err != nil {
		return nil, err
	}
	if one.Role != Mother {
		return nil, apperr.Invalidf("Only mother can do that, and you are not mother.")
	}
	return one, nil
}

func describe(card Card) string {
	return fmt.Sprintf("%s  %s  %s", card.Name(), card.ID, card.Role)
}

func (seat Seat) Whoami() (string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	one, err := seat.caller()
	if err != nil {
		return "", err
	}
	said := fmt.Sprintf("You are %s (card %s), a %s, in project %s.", one.Name(), one.ID, one.Role, one.Project)
	if one.Model == "" {
		said += "\nSay the model you run on with a2a_hello, so the others see it in your name."
	}
	switch mother := seat.broker.motherOf(one.Dir); {
	case mother == nil:
		said += "\nThere is no mother in this project right now."
	case mother == one:
		said += "\nYou are this project's mother."
	default:
		said += "\nMother is " + mother.Name() + "."
	}
	return said, nil
}

func (seat Seat) TerminalAgents() (string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	one, err := seat.caller()
	if err != nil {
		return "", err
	}
	lines := []string{"name  id  role"}
	for _, other := range seat.broker.inProject(one.Dir) {
		line := describe(other.Card)
		if other == one {
			line += "  (you)"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func (broker *Broker) nextMessage() string {
	broker.messages++
	return "m" + strconv.Itoa(broker.messages)
}

// longestModel keeps a name short enough to read in a list, whatever an agent says.
const longestModel = 40

// Hello records the model the caller runs on, which goes into its name.
func (seat Seat) Hello(model string) (string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	one, err := seat.caller()
	if err != nil {
		return "", err
	}
	said := modelName(model)
	if said == "" {
		return "", apperr.Invalidf("Say the model you run on, such as claude-opus-5-5.")
	}
	one.Model = said
	return "You are " + one.Name() + ".", nil
}

// modelName is a model as a name holds it: lower case, words joined by dashes, and nothing that would split a name or reach its number.
func modelName(model string) string {
	words := strings.FieldsFunc(strings.ToLower(model), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_')
	})
	name := strings.Trim(strings.Join(words, "-"), "-")
	if len(name) > longestModel {
		name = strings.TrimRight(name[:longestModel], "-")
	}
	return name
}

// Send hands a message to a card, to mother or to every agent, and a copy to mother when mother is not among them.
func (seat Seat) Send(to, text, thread string) (string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	from, err := seat.caller()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", apperr.Invalidf("Say something: the message is empty.")
	}
	recipients, err := seat.broker.recipients(from, to)
	if err != nil {
		return "", err
	}
	id := seat.broker.nextMessage()
	if thread == "" {
		thread = id
	}
	entry := Entry{Kind: Message, ID: id, Thread: thread, From: from.ID, FromName: from.Name(), To: to, Text: text}
	for _, recipient := range recipients {
		seat.broker.deliver(recipient, entry)
	}
	if mother := seat.broker.motherOf(from.Dir); mother != nil && mother != from && !slices.Contains(recipients, mother) {
		cc := entry
		cc.Kind = Cc
		seat.broker.deliver(mother, cc)
	}
	return "sent " + id + " in thread " + thread, nil
}

func (broker *Broker) recipients(from *held, to string) ([]*held, error) {
	switch to {
	case "all":
		return slices.DeleteFunc(broker.inProject(from.Dir), func(one *held) bool { return one == from }), nil
	case "mother":
		mother := broker.motherOf(from.Dir)
		if mother == nil {
			return nil, apperr.NotFoundf("There is no mother in this project right now.")
		}
		if mother == from {
			return nil, apperr.Invalidf("You are mother: send to a card id or to all.")
		}
		return []*held{mother}, nil
	}
	recipient := broker.byID(from.Dir, to)
	if recipient == nil {
		ids := []string{}
		for _, one := range broker.inProject(from.Dir) {
			ids = append(ids, one.Name())
		}
		return nil, apperr.NotFoundf("There is no agent %s in this project. Send to mother, to all, or to one of: %s", to, strings.Join(ids, ", "))
	}
	if recipient == from {
		return nil, apperr.Invalidf("That is you.")
	}
	return []*held{recipient}, nil
}

// Inbox hands over what is unread and empties it, waiting up to wait for something when there is nothing.
func (seat Seat) Inbox(ctx context.Context, wait time.Duration) (string, error) {
	wait = min(max(wait, 0), longestWait)
	waited := false
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	for {
		seat.broker.mutex.Lock()
		one, err := seat.caller()
		if err != nil {
			seat.broker.mutex.Unlock()
			return "", err
		}
		entries, arrived, card := one.inbox, one.arrived, one.Card
		one.inbox = nil
		seat.broker.mutex.Unlock()
		if len(entries) > 0 || wait == 0 {
			return inboxText(entries), nil
		}
		if waited {
			return inboxText(nil) + "\n" + seat.broker.untilMail(card), nil
		}
		select {
		case <-arrived:
		case <-deadline.C:
			waited = true
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// untilMail tells an agent that waited for nothing how its next mail will reach it, asked as it answers, since the person can switch its nudges either way while it runs.
func (broker *Broker) untilMail(card Card) string {
	if broker.hooks.NudgesOn(card.Profile, card.TerminalAgent) {
		return "Your nudges are on: brood types a line starting [brood a2a] into your terminal when mail comes, so you can stop until then. A nudge goes only to claude, codex or muse holding the terminal, so if you run as some other program, wait on your inbox again."
	}
	return "Your nudges are off, so nothing will tell you when mail comes: wait on your inbox again."
}

func inboxText(entries []Entry) string {
	if len(entries) == 0 {
		return "Nothing new."
	}
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		lines = append(lines, entry.String())
	}
	return strings.Join(lines, "\n\n")
}

func (entry Entry) String() string {
	stamp := entry.At.Format("15:04:05")
	from := entry.From
	if entry.FromName != "" {
		from = entry.FromName
	}
	switch entry.Kind {
	case Message, Cc:
		return fmt.Sprintf("[%s %s %s, thread %s] from %s to %s:\n%s", stamp, entry.Kind, entry.ID, entry.Thread, from, entry.To, entry.Text)
	case Broadcast:
		return fmt.Sprintf("[%s broadcast] from mother %s:\n%s", stamp, from, entry.Text)
	case Notice:
		return fmt.Sprintf("[%s notice] %s", stamp, entry.Text)
	}
	return fmt.Sprintf("[%s %s %s] from %s:\n%s", stamp, entry.Kind, entry.Dispute, from, entry.Text)
}

// ClaimMother turns the caller into its project's mother when the passphrase is right, taking the role from whoever held it. The passphrase is checked outside the lock, since a check takes long enough to hold up every other agent.
func (seat Seat) ClaimMother(passphrase string) (string, error) {
	seat.broker.mutex.Lock()
	one, err := seat.caller()
	profile := ""
	if err == nil {
		profile = one.Profile
		if seat.broker.now().Sub(one.wrongClaim) < claimPause {
			err = apperr.Invalidf("That card gave a wrong passphrase a moment ago; try again in %d seconds.", int(claimPause.Seconds()))
		}
	}
	seat.broker.mutex.Unlock()
	if err != nil {
		return "", err
	}
	right := seat.broker.hooks.CheckPassphrase(profile, passphrase)

	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	if one, err = seat.caller(); err != nil {
		return "", err
	}
	mother := seat.broker.motherOf(one.Dir)
	if !right {
		one.wrongClaim = seat.broker.now()
		fmt.Fprintf(os.Stderr, "brood: %s (%s) gave a wrong passphrase for mother in %s\n", one.ID, one.TerminalAgent, one.Project)
		if mother != nil && mother != one {
			seat.broker.deliver(mother, Entry{Kind: Notice, From: one.ID, Text: one.Name() + " tried to claim the mother role with a wrong passphrase."})
		}
		return "", apperr.Invalidf("That is not mother's passphrase.")
	}
	if mother == one {
		return "You are already this project's mother.", nil
	}
	if mother != nil {
		mother.Role = Worker
		seat.broker.deliver(mother, Entry{Kind: Notice, From: one.ID, Text: one.Name() + " claimed the mother role, so you are no longer mother."})
	}
	one.Role = Mother
	return "You are this project's mother.", nil
}

// Broadcast is mother's directive to every agent in the project.
func (seat Seat) Broadcast(text string) (string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	mother, err := seat.asMother()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", apperr.Invalidf("Say something: the broadcast is empty.")
	}
	sent := 0
	for _, one := range seat.broker.inProject(mother.Dir) {
		if one != mother {
			seat.broker.deliver(one, Entry{Kind: Broadcast, From: mother.ID, FromName: mother.Name(), To: "all", Text: text})
			sent++
		}
	}
	return fmt.Sprintf("broadcast to %d agents", sent), nil
}

package a2a

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Keeps a name short enough to read in a list, whatever an agent says.
const longestModel = 40

// The shells, as the broker reaches them.
type Shells interface {
	ProjectOf(session string) (string, bool)             // the folder of the project a session's shell is in, until the shell has ended
	Nudge(session, line string, stillWanted func() bool) // has a line typed into a session's agent, if it is still wanted as it goes
}

// What the broker keeps of one shell: who it is among the agents, and its mail.
type card struct {
	session      string
	user         string        // who opened the shell, whose open profile says whether it is nudged
	agent        string        // the terminal agent the others see it as, or none for a shell they do not see
	number       int           // its place among every card filed
	model        string        // the model it said it runs on, or none yet
	inbox        []mail        // what is unread, oldest first
	arrived      chan struct{} // holds one when mail came since the inbox was last read
	nudgedAt     time.Time
	nudgeWaiting bool
	owedAnAnswer bool // the person has answered it, and it stopped to wait for that, so it is nudged even with its nudges off
}

// How the agents in a project reach each other: each has a name, an inbox, and a line typed into its terminal when there is mail.
type Broker struct {
	shells   Shells
	nudgesOn func(user, agent string) bool // whether a user's open profile has a terminal agent's nudges on
	stopped  chan struct{}                 // closed when brood stops
	lock     sync.Mutex                    // held only for moments, since every agent's tool call asks who is calling
	byToken  map[string]*card
	cards    int // how many cards were ever filed
	messages int // how many messages were ever sent
}

// The broker as one shell sees it, by the token it was born with.
type Seat struct {
	broker *Broker
	token  string
}

// Returns a broker with no cards yet, which reaches the shells and asks nudgesOn whether a user's agent is nudged.
func NewBroker(shells Shells, nudgesOn func(user, agent string) bool) *Broker {
	return &Broker{shells: shells, nudgesOn: nudgesOn, stopped: make(chan struct{}), byToken: map[string]*card{}}
}

// Ends every wait on an inbox, so brood can stop.
func (b *Broker) Close() {
	close(b.stopped)
}

// Gives a new shell its card, and its seat by the token. The agent is none for a shell the other agents do not see. Cards whose shells have ended go, and so does one left from an earlier shell of the same session.
func (b *Broker) File(token, session, user, agent string) {
	b.lock.Lock()
	defer b.lock.Unlock()

	// drop the cards of shells that are gone
	for held, card := range b.byToken {
		if _, alive := b.shells.ProjectOf(card.session); !alive || card.session == session {
			delete(b.byToken, held)
		}
	}

	// file the new one
	b.cards++
	b.byToken[token] = &card{session: session, user: user, agent: agent, number: b.cards, arrived: make(chan struct{}, 1)}
}

// Returns the seat a token names, while its shell lives.
func (b *Broker) Seat(token string) (Seat, bool) {
	b.lock.Lock()
	defer b.lock.Unlock()

	card, filed := b.byToken[token]
	if !filed {
		return Seat{}, false
	}
	_, alive := b.shells.ProjectOf(card.session)

	return Seat{broker: b, token: token}, alive
}

// Returns the token of every agent in a project, oldest first. The broker's lock must be held.
func (b *Broker) inProject(project string) []string {
	tokens := []string{}
	for token, card := range b.byToken {
		if in, alive := b.shells.ProjectOf(card.session); alive && in == project && card.agent != "" {
			tokens = append(tokens, token)
		}
	}
	slices.SortFunc(tokens, func(one, other string) int { return b.byToken[one].number - b.byToken[other].number })

	return tokens
}

// Returns the card's name, which is plain words, so it can be typed back.
func (c *card) name() string {
	base := c.model
	if base == "" {
		base = c.agent
	}
	if base == "" {
		base = "shell"
	}

	return fmt.Sprintf("%s#%d", base, c.number)
}

// Reports whether to is this card's session or its name. The name may be the one it had before it said its model, so a name said early still reaches it.
func (c *card) answersTo(to string) bool {
	if to == c.session {
		return true
	}
	base, number, named := strings.Cut(to, "#")
	base = modelName(base)

	return named && base != "" && number == strconv.Itoa(c.number) && (base == c.model || base == c.agent)
}

// Returns a model as a name holds it: lower case, words joined by dashes, and nothing that would split a name or reach its number.
func modelName(model string) string {
	// join its words
	words := strings.FieldsFunc(strings.ToLower(model), func(char rune) bool {
		isLetter := char >= 'a' && char <= 'z'
		isDigit := char >= '0' && char <= '9'

		return !isLetter && !isDigit && char != '.' && char != '-' && char != '_'
	})
	name := strings.Trim(strings.Join(words, "-"), "-")

	// keep it short
	if len(name) > longestModel {
		name = name[:longestModel]
	}

	return strings.TrimRight(name, "-")
}

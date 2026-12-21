package a2a

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Returns the caller's card and the project it is in, refused when its shell has ended or is not one of the agents. The broker's lock must be held.
func (s Seat) seated() (*card, string, error) {
	card, filed := s.broker.byToken[s.token]
	if !filed {
		return nil, "", failure.NotFound("this shell has ended")
	}
	project, alive := s.broker.shells.ProjectOf(card.session)
	if !alive {
		return nil, "", failure.NotFound("this shell has ended")
	}
	if card.agent == "" {
		return nil, "", errors.New("this shell is not one of brood's agents: only a terminal opened as an agent, on a line that connects brood's tools, can reach the others")
	}

	return card, project, nil
}

// Returns who opened the caller's shell.
func (s Seat) User() (string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	card, _, err := s.seated()
	if err != nil {
		return "", err
	}

	return card.user, nil
}

// Returns the caller's session and its name.
func (s Seat) Caller() (string, string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	card, _, err := s.seated()
	if err != nil {
		return "", "", err
	}

	return card.session, card.name(), nil
}

// Tells the caller its name, its card and its project.
func (s Seat) Whoami() (string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	card, project, err := s.seated()
	if err != nil {
		return "", err
	}
	said := fmt.Sprintf("You are %s (card %s), in project %s.", card.name(), card.session, filepath.Base(project))
	if card.model == "" {
		said += "\nSay the model you run on with a2a_hello, so the others see it in your name."
	}

	return said, nil
}

// Lists every agent in the caller's project, oldest first, each by its name and its card.
func (s Seat) Agents() (string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	_, project, err := s.seated()
	if err != nil {
		return "", err
	}
	lines := []string{"name  id"}
	for _, token := range s.broker.inProject(project) {
		card := s.broker.byToken[token]
		line := card.name() + "  " + card.session
		if token == s.token {
			line += "  (you)"
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n"), nil
}

// Records the model the caller runs on, which goes into its name.
func (s Seat) Hello(model string) (string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	card, _, err := s.seated()
	if err != nil {
		return "", err
	}
	name := modelName(model)
	if name == "" {
		return "", errors.New("say the model you run on, such as claude-opus-5-5")
	}
	card.model = name

	return fmt.Sprintf("You are %s.", card.name()), nil
}

// Hands a message to one agent, by its name or card, or to all the others. A thread left out opens a new one.
func (s Seat) Send(to, text, thread string) (string, error) {
	s.broker.lock.Lock()
	defer s.broker.lock.Unlock()

	// find who it is for
	card, project, err := s.seated()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("say something: the message is empty")
	}
	recipients, err := s.recipients(to, s.broker.inProject(project))
	if err != nil {
		return "", err
	}

	// deliver it to each
	s.broker.messages++
	id := fmt.Sprintf("m%d", s.broker.messages)
	if thread == "" {
		thread = id
	}
	for _, recipient := range recipients {
		s.broker.deliver(recipient, mail{id: id, thread: thread, from: card.name(), to: to, text: text, at: time.Now()})
	}

	return fmt.Sprintf("sent %s in thread %s", id, thread), nil
}

// Returns the tokens a message goes to, of the agents here: all the others, or the one that answers to the name. The broker's lock must be held.
func (s Seat) recipients(to string, here []string) ([]string, error) {
	// all the others
	if to == "all" {
		return slices.DeleteFunc(here, func(token string) bool { return token == s.token }), nil
	}

	// the one named
	names := []string{}
	for _, token := range here {
		card := s.broker.byToken[token]
		if card.answersTo(to) && token == s.token {
			return nil, errors.New("that is you")
		}
		if card.answersTo(to) {
			return []string{token}, nil
		}
		names = append(names, card.name())
	}

	return nil, failure.NotFound("there is no agent %s in this project: send to all, or to one of: %s", to, strings.Join(names, ", "))
}

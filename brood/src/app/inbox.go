package app

import (
	"errors"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/inbox"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// The project whose inbox a page asks for.
type InboxAsked struct {
	Project string `json:"project"` // the project's folder
}

// What waits on the person in a project.
type Waiting struct {
	Questions []inbox.Question `json:"questions"` // what its agents asked, oldest first
	Stuck     []agents.Run     `json:"stuck"`     // the runs whose terminal needs the person, oldest first
}

// The person's answer to a question.
type QuestionAnswer struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
}

// A question to take out of the inbox unanswered.
type QuestionDismissed struct {
	ID string `json:"id"`
}

// Returns what waits on the person in a project brood knows: the questions its agents asked, and the runs whose terminal needs them. Every user sees them all.
func (a *App) Inbox(_ users.User, asked InboxAsked) (Waiting, error) {
	if _, err := a.knownProject(asked.Project); err != nil {
		return Waiting{}, err
	}
	questions := slices.DeleteFunc(a.inbox.Open(), func(one inbox.Question) bool {
		project, alive := a.shells.ProjectOf(one.Session)

		return !alive || project != asked.Project
	})
	if questions == nil {
		questions = []inbox.Question{}
	}

	return Waiting{Questions: questions, Stuck: a.runner.Stuck(asked.Project)}, nil
}

// Sends the person's answer to the agent that asked, as mail, and takes the question out of the inbox.
func (a *App) AnswerQuestion(_ users.User, answered QuestionAnswer) (struct{}, error) {
	answer := strings.TrimSpace(answered.Answer)
	if answer == "" {
		return struct{}{}, errors.New("an answer needs to say something")
	}

	return struct{}{}, a.inbox.Settle(answered.ID, func(question inbox.Question) error {
		return a.broker.Tell(question.Session, answer)
	})
}

// Takes a question out of the inbox unanswered, as one answered in the terminal itself.
func (a *App) DismissQuestion(_ users.User, dismissed QuestionDismissed) (struct{}, error) {
	return struct{}{}, a.inbox.Settle(dismissed.ID, func(inbox.Question) error { return nil })
}

// Puts an agent's question to the person, asked by the project's agent when its shell is a run of one, and tells the agent to stop until the answer comes.
func (c agentCaller) askPerson(question string) (string, error) {
	session, asker, err := c.seat.Caller()
	if err != nil {
		return "", err
	}
	if agent, isRun := c.app.runner.AgentOf(session); isRun {
		asker = agent
	}
	if err := c.app.inbox.Ask(session, asker, question); err != nil {
		return "", err
	}

	return "Asked: your question is in the person's inbox. Stop now. Brood types a line starting [brood a2a] into your terminal when they answer, and the answer is in your inbox.", nil
}

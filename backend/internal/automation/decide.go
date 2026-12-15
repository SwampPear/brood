package automation

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/models"
)

const (
	// routedFrom is how likely the decision model must hold its answer of a part for it to stand: a part it is less sure of counts as one for every step.
	routedFrom = 0.5
	// mostParts is the most parts one decision routes: the rest of what it was handed goes with the last one routed.
	mostParts = 60
	// partsAskedAtOnce is how many parts the decision model is asked of at a time.
	partsAskedAtOnce = 8
	// everyStep and noStep are what a part may be for in place of one step. A step's own choice starts with its number, so neither can be taken for one.
	everyStep = "every step"
	noStep    = "no step"
	routeKey  = "for"
)

var betweenParts = regexp.MustCompile(`\n[ \t]*\n\s*`)

// A notePart is one part of a note a decision was handed, as a blank line sets it apart, and what the decision model said it is for.
type notePart struct {
	from string
	text string
	// choice is the option's choice, everyStep or noStep.
	choice string
}

// decisionState is what the decision model reads of one part: where the run stands, the step whose note the part is of, and the part. A decision handed nothing is asked with neither.
type decisionState struct {
	Automation string `json:"automation"`
	Step       string `json:"step"`
	From       string `json:"from,omitempty"`
	Part       string `json:"part,omitempty"`
}

func partsOf(handoffs []agent.Handoff) []notePart {
	parts := []notePart{}
	for _, handoff := range handoffs {
		for index, text := range betweenParts.Split(strings.TrimSpace(handoff.Note), -1) {
			if len(parts) >= mostParts && index > 0 {
				parts[len(parts)-1].text += "\n\n" + text
				continue
			}
			parts = append(parts, notePart{from: handoff.Step, text: text})
		}
	}
	return parts
}

func choiceOf(index int, option Option) string {
	return strconv.Itoa(index+1) + ". " + option.Step
}

// choicesOf is what a part may be for: each option, described by the agent it runs and that agent's instructions, every step, or none.
func choicesOf(options []Option) (json.RawMessage, error) {
	choices := map[string]string{
		everyStep: "Context that every step needs, and not work for one step alone.",
		noStep:    "Nothing that any step needs.",
	}
	for index, option := range options {
		described := "The step " + strconv.Quote(option.Step) + ", which runs the agent " + strconv.Quote(option.Agent) + "."
		if option.Instructions != "" {
			described += " That agent's instructions: " + option.Instructions
		}
		choices[choiceOf(index, option)] = described
	}
	return json.Marshal(choices)
}

// routeOf asks the decision model which step one part is for, under the decision's own instructions, and takes an answer it is not sure of, will not give, or gives as something it was not offered, as every step. answered is whether it gave one at all.
func routeOf(ctx context.Context, userDataDir string, deciding Deciding, choices json.RawMessage, part notePart) (choice string, answered bool, err error) {
	asked := "Which step does the run go on to?"
	if part.from != "" {
		asked = "Which step is this part of what the step " + strconv.Quote(part.from) + " handed off for?"
	}
	state, err := json.Marshal(decisionState{Automation: deciding.Automation, Step: deciding.Step, From: part.from, Part: part.text})
	if err != nil {
		return "", false, err
	}
	question := models.Question{Type: models.ChoiceQuestion, Instructions: strings.TrimSpace(deciding.Instructions + "\n\n" + asked), Criteria: choices}
	answers, err := models.Ask(ctx, userDataDir, models.Request{State: state, Questions: map[string]models.Question{routeKey: question}})
	if err != nil {
		return "", false, err
	}
	answer := answers[routeKey]
	if answer.Type != models.ChoiceQuestion {
		return everyStep, false, nil
	}
	offered := answer.Choice == noStep || slices.ContainsFunc(deciding.Options, func(option Option) bool {
		return choiceOf(slices.Index(deciding.Options, option), option) == answer.Choice
	})
	if !offered || answer.Probabilities[answer.Choice] < routedFrom {
		return everyStep, true, nil
	}
	return answer.Choice, true, nil
}

// routed asks of every part, a few at a time, and fails with the first that cannot be asked, asking of no more once one has.
func routed(ctx context.Context, userDataDir string, deciding Deciding, choices json.RawMessage, parts []notePart) (answered bool, err error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var asking sync.WaitGroup
	var mutex sync.Mutex
	atOnce := make(chan struct{}, partsAskedAtOnce)
	for index := range parts {
		asking.Add(1)
		go func() {
			defer asking.Done()
			atOnce <- struct{}{}
			defer func() { <-atOnce }()
			choice, one, failed := routeOf(ctx, userDataDir, deciding, choices, parts[index])
			mutex.Lock()
			defer mutex.Unlock()
			parts[index].choice, answered = choice, answered || one
			if err == nil && failed != nil {
				err = failed
				stop()
			}
		}()
	}
	asking.Wait()
	return answered, err
}

// DecideWith has the decision model set in Settings split what a decision was handed among the options: it asks, of each part of each note, which step the part is for, one of the options, every step or none. The run goes on to each option a part is for, handed those parts along with the ones for every step. When no part is for one option alone, the run goes on to every option if a part is for every step, and to none if each is for no step. A decision handed nothing is asked which step the run goes on to. A model that cannot be asked of a part, or answers of none, fails the decision.
func DecideWith(userDataDir string) Decide {
	return func(ctx context.Context, deciding Deciding) ([]Chosen, error) {
		choices, err := choicesOf(deciding.Options)
		if err != nil {
			return nil, err
		}
		parts := partsOf(deciding.Handoffs)
		if len(parts) == 0 {
			parts = []notePart{{}}
		}
		answered, err := routed(ctx, userDataDir, deciding, choices, parts)
		if err != nil {
			return nil, err
		}
		if !answered {
			return nil, errors.New("The decision model would not say which step the run goes on to.")
		}
		forOne, forEvery := map[string]bool{}, false
		for _, part := range parts {
			forEvery = forEvery || part.choice == everyStep
			forOne[part.choice] = true
		}
		delete(forOne, everyStep)
		delete(forOne, noStep)
		chose := []Chosen{}
		for index, option := range deciding.Options {
			choice := choiceOf(index, option)
			if !forOne[choice] && (len(forOne) > 0 || !forEvery) {
				continue
			}
			handed := []agent.Handoff{}
			for _, part := range parts {
				switch {
				case part.from == "" || (part.choice != choice && part.choice != everyStep):
				case len(handed) > 0 && handed[len(handed)-1].Step == part.from:
					handed[len(handed)-1].Note += "\n\n" + part.text
				default:
					handed = append(handed, agent.Handoff{Step: part.from, Note: part.text})
				}
			}
			chose = append(chose, Chosen{Step: option.Step, Handoffs: handed})
		}
		return chose, nil
	}
}

package automations

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/models"
)

// How probable a choice has to be for the model to count as sure of it.
const sureFrom = 0.5

// The most parts the notes are split into: what follows these goes with the last of them.
const mostParts = 60

// The one question a decision is asked.
const routeQuestion = "for"

// The choices that are no one step's. A step's own choice starts with its number, so neither of these can be taken for one.
const (
	everyStepChoice = "every step"
	noStepChoice    = "no step"
)

// What sets one part of a note apart from the next: a blank line.
var blankLine = regexp.MustCompile(`\n[ \t\r]*\n\s*`)

// A part of a note, as a blank line sets it apart, and the step that handed it off.
type part struct {
	from string
	text string
}

// Returns the notes in parts, in order. The first part of a note is always its own, so nothing is told as another step's.
func partsOf(handoffs []agents.Handoff) []part {
	parts := []part{}
	for _, handed := range handoffs {
		for index, text := range blankLine.Split(strings.TrimSpace(handed.Note), -1) {
			if index > 0 && len(parts) >= mostParts {
				parts[len(parts)-1].text += "\n\n" + text
			} else {
				parts = append(parts, part{from: handed.Step, text: text})
			}
		}
	}

	return parts
}

// Returns the choice that stands for the option at this place.
func (d decision) choiceOf(index int) string {
	return fmt.Sprintf("%d. %s", index+1, d.options[index].step)
}

// Returns what the model chooses among, each choice with what it means.
func (d decision) choices() map[string]string {
	choices := map[string]string{
		everyStepChoice: "Context that every step needs, and not work for one step alone.",
		noStepChoice:    "Nothing that any step needs.",
	}
	for index, option := range d.options {
		if option.agent == "" {
			choices[d.choiceOf(index)] = fmt.Sprintf("The output %q, where the run ends and hands what it is given back to the automation that runs this one.", option.step)
		} else {
			choices[d.choiceOf(index)] = fmt.Sprintf("The step %q, which runs the agent %q. That agent's instructions: %s", option.step, option.agent, option.instructions)
		}
	}

	return choices
}

// Asks which step a part is for, or with no part which step the run goes on to, and returns that and whether the model would say. An answer the model is not sure of, or was not offered, counts as every step.
func (d decision) ask(asked *models.Models, choices map[string]string, about *part) (int, bool, error) {
	// word the question
	state := map[string]string{"automation": d.automation, "step": d.step}
	question := "Which step does the run go on to?"
	if about != nil {
		state["from"], state["part"] = about.from, about.text
		question = fmt.Sprintf("Which step is this part of what the step %q handed off for?", about.from)
	}
	instructions := d.instructions + "\n\n" + question
	stateJSON, _ := json.Marshal(state)
	criteria, _ := json.Marshal(choices)

	// ask it
	answers, err := asked.Decide(models.Decision{State: stateJSON, Questions: map[string]models.Question{
		routeQuestion: {Type: models.KindChoice, Instructions: &instructions, Criteria: criteria},
	}})
	if err != nil {
		return 0, false, err
	}

	// read the answer
	route, said := d.routeOf(answers[routeQuestion])

	return route, said, nil
}

// Returns what an answer says a part is for, and whether the model would say.
func (d decision) routeOf(answer models.Answer) (int, bool) {
	if answer.Type != models.KindChoice || answer.Choice == nil {
		return 0, false
	}
	if probability, offered := answer.Probabilities[*answer.Choice]; !offered || probability < sureFrom {
		return forEveryStep, true
	}
	if *answer.Choice == noStepChoice {
		return forNoStep, true
	}
	for index := range d.options {
		if d.choiceOf(index) == *answer.Choice {
			return index, true
		}
	}

	return forEveryStep, true
}

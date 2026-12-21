package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The most a decision model is sent.
const (
	MostStateBytes = 32_000 // above this it reads in a slower, less accurate mode
	MostChoices    = 255
)

const decideTimeLimit = 20 * time.Second

// The kinds of question, each also the kind of its answer.
const (
	KindBoolean = "boolean"
	KindChoice  = "choice"
	KindScore   = "score"
	KindRefusal = "refusal" // an answer's alone
)

// What the decision model calls a boolean, which it answers with the probability of yes.
const wireBoolean = "noul"

// Questions about a state.
type Decision struct {
	State     json.RawMessage     `json:"state"` // text or any JSON
	Questions map[string]Question `json:"questions"`
}

// The answer to one question. A choice is the model's word, which may be none of those offered.
type Answer struct {
	Type          string             `json:"type"`
	Probability   *float64           `json:"probability,omitempty"` // of yes, to a boolean
	Choice        *string            `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitzero"` // of each option or level, to a choice or a score
}

// An answer as the model writes it.
type wireAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul"`
	Choice        *string            `json:"choice"`
	Score         *float64           `json:"score"`
	Probabilities map[string]float64 `json:"probabilities"`
}

// Asks the decision model, and answers each question by its name.
func (m *Models) Decide(asked Decision) (map[string]Answer, error) {
	// check what is asked
	state, err := decisionState(asked.State)
	if err != nil {
		return nil, err
	}
	questions, err := wireQuestions(asked.Questions)
	if err != nil {
		return nil, err
	}

	// ask the model
	call, err := m.callFor(roleDecision)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"model": call.choice.Model, "state": state, "questions": questions}
	var answered struct {
		Answers map[string]json.RawMessage `json:"answers"`
	}
	if err := m.ask(call, body, decideTimeLimit, &answered); err != nil {
		return nil, err
	}

	// answer each question
	answers := map[string]Answer{}
	for name, question := range asked.Questions {
		answers[name] = question.answer(answered.Answers[name])
	}

	return answers, nil
}

// Returns the state as it is sent, or refuses one missing or too long.
func decisionState(state json.RawMessage) (json.RawMessage, error) {
	if len(state) == 0 || string(state) == "null" {
		return nil, errors.New("a decision needs a state to be about, as text or any JSON")
	}

	var sent bytes.Buffer
	if err := json.Compact(&sent, state); err != nil {
		return nil, err
	}
	if sent.Len() > MostStateBytes {
		return nil, fmt.Errorf("the state is %d bytes, and a decision model is sent at most %d", sent.Len(), MostStateBytes)
	}

	return sent.Bytes(), nil
}

// Returns the answer to the question from what the model wrote. One missing or of another kind counts as a refusal.
func (q Question) answer(written json.RawMessage) Answer {
	var wire wireAnswer
	if json.Unmarshal(written, &wire) != nil {
		return Answer{Type: KindRefusal}
	}
	if wire.Probabilities == nil {
		wire.Probabilities = map[string]float64{}
	}

	switch {
	case q.Type == KindBoolean && wire.Type == wireBoolean && wire.Noul != nil:
		return Answer{Type: KindBoolean, Probability: wire.Noul}
	case q.Type == KindChoice && wire.Type == KindChoice && wire.Choice != nil:
		return Answer{Type: KindChoice, Choice: wire.Choice, Probabilities: wire.Probabilities}
	case q.Type == KindScore && wire.Type == KindScore && wire.Score != nil:
		return Answer{Type: KindScore, Score: wire.Score, Probabilities: wire.Probabilities}
	}

	return Answer{Type: KindRefusal}
}

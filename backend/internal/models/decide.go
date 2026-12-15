package models

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const (
	// Above this Jev reads in a slower, less accurate long-context mode.
	MaxStateBytes = 32000
	MaxChoices    = 255
	decideTimeout = 20 * time.Second

	BooleanQuestion = "boolean"
	ChoiceQuestion  = "choice"
	ScoreQuestion   = "score"
	RefusalAnswer   = "refusal"

	// Jev calls a yes-or-no question a noul and answers it with the probability of yes under that name.
	noulQuestion = "noul"
)

type wireQuestion struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions,omitempty"`
	Criteria     any    `json:"criteria,omitempty"`
}

type wireRequest struct {
	Model     string                  `json:"model"`
	State     json.RawMessage         `json:"state"`
	Questions map[string]wireQuestion `json:"questions"`
}

type wireAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
}

func criteriaOf(name string, question Question) (any, error) {
	switch question.Type {
	case BooleanQuestion:
		var criteria map[string]string
		if len(question.Criteria) > 0 && (json.Unmarshal(question.Criteria, &criteria) != nil || len(criteria) > 2 || (criteria["true"] == "" && criteria["false"] == "")) {
			return nil, apperr.Invalidf("The boolean question %q takes criteria as {\"true\": \"…\", \"false\": \"…\"}.", name)
		}
		if question.Instructions == "" && criteria == nil {
			return nil, apperr.Invalidf("The boolean question %q needs instructions or criteria.", name)
		}
		if criteria == nil {
			return nil, nil
		}
		return criteria, nil
	case ChoiceQuestion:
		var criteria map[string]string
		if json.Unmarshal(question.Criteria, &criteria) != nil || len(criteria) == 0 {
			return nil, apperr.Invalidf("The choice question %q takes criteria as an object from each option to its description.", name)
		}
		if len(criteria) > MaxChoices {
			return nil, apperr.Invalidf("The choice question %q offers %d options, and a decision model takes at most %d.", name, len(criteria), MaxChoices)
		}
		return criteria, nil
	case ScoreQuestion:
		var criteria []string
		if json.Unmarshal(question.Criteria, &criteria) != nil || len(criteria) == 0 {
			return nil, apperr.Invalidf("The score question %q takes criteria as a list of its levels, lowest first.", name)
		}
		return criteria, nil
	}
	return nil, apperr.Invalidf("The question %q has the type %q, which must be %q, %q or %q.", name, question.Type, BooleanQuestion, ChoiceQuestion, ScoreQuestion)
}

func wireOf(model string, request Request) (wireRequest, error) {
	if len(request.State) == 0 || string(request.State) == "null" {
		return wireRequest{}, apperr.Invalidf("brood.decide takes a state, as text or any JSON value.")
	}
	if len(request.State) > MaxStateBytes {
		return wireRequest{}, apperr.Invalidf("The state is %d bytes, and brood.decide sends at most %d.", len(request.State), MaxStateBytes)
	}
	if len(request.Questions) == 0 {
		return wireRequest{}, apperr.Invalidf("brood.decide takes at least one question.")
	}
	questions := map[string]wireQuestion{}
	for name, question := range request.Questions {
		criteria, err := criteriaOf(name, question)
		if err != nil {
			return wireRequest{}, err
		}
		wireType := question.Type
		if wireType == BooleanQuestion {
			wireType = noulQuestion
		}
		questions[name] = wireQuestion{Type: wireType, Instructions: question.Instructions, Criteria: criteria}
	}
	return wireRequest{Model: model, State: request.State, Questions: questions}, nil
}

// answerOf takes an answer missing or of a kind brood does not know as a refusal, as both hosts say to treat a missing one.
func answerOf(question Question, wire wireAnswer, found bool) Answer {
	refused := Answer{Type: RefusalAnswer}
	if !found {
		return refused
	}
	switch {
	case question.Type == BooleanQuestion && wire.Type == noulQuestion && wire.Noul != nil:
		return Answer{Type: BooleanQuestion, Probability: wire.Noul}
	case question.Type == ChoiceQuestion && wire.Type == ChoiceQuestion && wire.Choice != "":
		return Answer{Type: ChoiceQuestion, Choice: wire.Choice, Probabilities: wire.Probabilities}
	case question.Type == ScoreQuestion && wire.Type == ScoreQuestion && wire.Score != nil:
		return Answer{Type: ScoreQuestion, Score: wire.Score, Probabilities: wire.Probabilities}
	}
	return refused
}

// Question is one typed question, in the AI SDK's shapes: a boolean takes optional true and false criteria, a choice an object from option to description, a score its levels lowest first.
type Question struct {
	Type         string          `json:"type"`
	Instructions string          `json:"instructions,omitempty"`
	Criteria     json.RawMessage `json:"criteria,omitempty"`
}

type Request struct {
	State     json.RawMessage     `json:"state"`
	Questions map[string]Question `json:"questions"`
}

// Answer is a boolean's probability of yes, a choice with the probability of each option, a score with each level's, or a refusal.
type Answer struct {
	Type          string             `json:"type"`
	Probability   *float64           `json:"probability,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
}

// Ask sends the questions to the decision model set in Settings, and answers each by its name.
func Ask(ctx context.Context, userDataDir string, request Request) (map[string]Answer, error) {
	wire := func(model, _ string) (any, error) { return wireOf(model, request) }
	answered, err := callHost(ctx, userDataDir, func(saved savedSettings) ModelChoice { return saved.Decision }, decisionsPath, "decision",
		"brood.decide needs a decision model, which is set in Settings.", wire, decideTimeout)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Answers map[string]wireAnswer `json:"answers"`
	}
	if err := json.Unmarshal(answered, &parsed); err != nil {
		return nil, fmt.Errorf("The decision model's answer is not the JSON brood reads: %w", err)
	}
	answers := map[string]Answer{}
	for name, question := range request.Questions {
		wireAnswer, found := parsed.Answers[name]
		answers[name] = answerOf(question, wireAnswer, found)
	}
	return answers, nil
}

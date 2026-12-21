package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// One typed question, in the AI SDK's shapes, which are the model's own but for a boolean's name.
type Question struct {
	Type         string          `json:"type"`
	Instructions *string         `json:"instructions,omitempty"`
	Criteria     json.RawMessage `json:"criteria,omitempty"` // a boolean's {"true", "false"}, either left out; a choice's options, each with what it means; a score's levels, lowest first
}

// What says yes and what says no to a boolean.
type booleanCriteria struct {
	Yes *string `json:"true"`
	No  *string `json:"false"`
}

// Returns the questions as the model reads them, or refuses when one cannot be asked.
func wireQuestions(questions map[string]Question) (map[string]Question, error) {
	if len(questions) == 0 {
		return nil, errors.New("a decision needs a question")
	}

	sent := map[string]Question{}
	for name, question := range questions {
		if string(question.Criteria) == "null" {
			question.Criteria = nil
		}
		if wrong := question.wrong(); wrong != "" {
			return nil, fmt.Errorf("the question %q is %s", name, wrong)
		}
		if question.Type == KindBoolean {
			question.Type = wireBoolean
		}
		sent[name] = question
	}

	return sent, nil
}

// Returns what keeps the question from being asked, or nothing.
func (q Question) wrong() string {
	switch q.Type {
	case KindBoolean:
		return q.wrongBoolean()
	case KindChoice:
		return q.wrongChoice()
	case KindScore:
		return q.wrongScore()
	}

	return fmt.Sprintf("of the type %q, and a question is a %s, a %s or a %s", q.Type, KindBoolean, KindChoice, KindScore)
}

// Returns what keeps a boolean from being asked, or nothing.
func (q Question) wrongBoolean() string {
	var criteria booleanCriteria
	decoder := json.NewDecoder(bytes.NewReader(q.Criteria))
	decoder.DisallowUnknownFields()
	if q.Criteria != nil && decoder.Decode(&criteria) != nil {
		return `a boolean, whose criteria are not {"true", "false"}, each text`
	}
	if q.Instructions == nil && q.Criteria == nil {
		return "a boolean, and needs instructions or criteria"
	}

	return ""
}

// Returns what keeps a choice from being asked, or nothing.
func (q Question) wrongChoice() string {
	var criteria map[string]string
	if q.Criteria != nil && json.Unmarshal(q.Criteria, &criteria) != nil {
		return "a choice, whose criteria are not its options, each with what it means"
	}
	if len(criteria) == 0 {
		return "a choice, and offers nothing to choose"
	}
	if len(criteria) > MostChoices {
		return fmt.Sprintf("a choice of %d, and a decision model takes at most %d", len(criteria), MostChoices)
	}

	return ""
}

// Returns what keeps a score from being asked, or nothing.
func (q Question) wrongScore() string {
	var criteria []string
	if q.Criteria != nil && json.Unmarshal(q.Criteria, &criteria) != nil {
		return "a score, whose criteria are not its levels, each text"
	}
	if len(criteria) == 0 {
		return "a score, and has no levels"
	}

	return ""
}

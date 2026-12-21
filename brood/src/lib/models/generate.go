package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// The most state a reasoning model is sent.
const MostGenerateStateBytes = 200_000

const (
	generateTimeLimit = 120 * time.Second
	mostTokens        = 16_000
	stoppedShort      = "length" // the finish reason of an answer cut off at the most tokens
	generateBrief     = "Answer with one JSON value in the schema given, and nothing else. The user message holds the instructions and, after them, the state they are about, as JSON."
)

// Asks for one JSON value in a schema, written from instructions about a state.
type Generation struct {
	Instructions string          `json:"instructions"`
	State        json.RawMessage `json:"state"` // any JSON, or left out
	Schema       map[string]any  `json:"schema"`
}

// A reasoning model's answer, as a chat completion.
type chatAnswer struct {
	Choices []struct {
		FinishReason *string `json:"finish_reason"`
		Message      struct {
			Content *string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Asks the reasoning model for the value, which is answered as it was written and not checked against the schema.
func (m *Models) Generate(asked Generation) (json.RawMessage, error) {
	// check what is asked
	state, err := generationState(asked)
	if err != nil {
		return nil, err
	}

	// ask the model
	call, err := m.callFor(roleReasoning)
	if err != nil {
		return nil, err
	}
	var answered chatAnswer
	if err := m.ask(call, chatFor(call.choice, asked, state), generateTimeLimit, &answered); err != nil {
		return nil, err
	}

	// take the value out of the answer
	if len(answered.Choices) == 0 {
		return nil, errors.New("the reasoning model answered nothing")
	}
	choice := answered.Choices[0]
	if choice.FinishReason != nil && *choice.FinishReason == stoppedShort {
		return nil, errors.New("the reasoning model stopped before it finished")
	}
	if choice.Message.Content == nil {
		return valueOf("")
	}

	return valueOf(*choice.Message.Content)
}

// Returns the state as it is sent, or refuses a generation that says too little or holds too much.
func generationState(asked Generation) (string, error) {
	// check the instructions and the schema
	if strings.TrimSpace(asked.Instructions) == "" {
		return "", errors.New("a generation needs instructions, saying what to write")
	}
	if asked.Schema == nil {
		return "", errors.New("a generation needs a schema, saying the shape of what to write")
	}

	// write the state on one line
	if len(asked.State) == 0 {
		return "null", nil
	}
	var state bytes.Buffer
	if err := json.Compact(&state, asked.State); err != nil {
		return "", err
	}
	if state.Len() > MostGenerateStateBytes {
		return "", fmt.Errorf("the state is %d bytes, and a reasoning model is sent at most %d", state.Len(), MostGenerateStateBytes)
	}

	return state.String(), nil
}

// Returns the chat a generation is asked as.
func chatFor(choice Choice, asked Generation, state string) map[string]any {
	chat := map[string]any{
		"model": choice.Model,
		"messages": []map[string]string{
			{"role": "system", "content": generateBrief},
			{"role": "user", "content": asked.Instructions + "\n\nState:\n" + state},
		},
		"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "answer", "strict": true, "schema": asked.Schema}},
		"max_tokens":      mostTokens,
	}

	// ask OpenRouter for a provider that keeps to the schema, rather than one that takes it as a hint
	if choice.Host == HostOpenRouter {
		chat["provider"] = map[string]any{"require_parameters": true}
	}

	return chat
}

// Returns the JSON a model wrote, taken out of the fence it may wrap it in, though asked not to.
func valueOf(content string) (json.RawMessage, error) {
	text := strings.TrimSpace(content)

	// take it out of a fence
	if fenced, opens := strings.CutPrefix(text, "```"); opens {
		if _, body, found := strings.Cut(fenced, "\n"); found {
			text = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(body), "`"))
		}
	}

	if !json.Valid([]byte(text)) {
		return nil, errors.New("the reasoning model answered with something that is not JSON")
	}

	return json.RawMessage(text), nil
}

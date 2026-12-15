package models

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const (
	MaxGenerateStateBytes = 200000
	mostGeneratedTokens   = 16000
	generateTimeout       = 120 * time.Second
	stoppedShort          = "length"

	generateBrief = "Answer with one JSON value in the schema given, and nothing else. The user message holds the instructions and, after them, the state they are about, as JSON."
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchemaFormat struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string           `json:"type"`
	JSONSchema jsonSchemaFormat `json:"json_schema"`
}

// routing asks OpenRouter for a provider that keeps to the schema, rather than one that takes it as a hint.
type routing struct {
	RequireParameters bool `json:"require_parameters"`
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
	MaxTokens      int            `json:"max_tokens"`
	Provider       *routing       `json:"provider,omitempty"`
}

type chatAnswer struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func chatOf(model, host string, request GenerateRequest) (chatRequest, error) {
	if strings.TrimSpace(request.Instructions) == "" {
		return chatRequest{}, apperr.Invalidf("brood.generate takes instructions, saying what to write.")
	}
	var schema map[string]any
	if json.Unmarshal(request.Schema, &schema) != nil {
		return chatRequest{}, apperr.Invalidf("brood.generate takes a schema as a JSON Schema object, such as {\"type\": \"object\", …}.")
	}
	state := "null"
	if len(request.State) > 0 {
		state = string(request.State)
	}
	if len(state) > MaxGenerateStateBytes {
		return chatRequest{}, apperr.Invalidf("The state is %d bytes, and brood.generate sends at most %d.", len(state), MaxGenerateStateBytes)
	}
	chat := chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: generateBrief},
			{Role: "user", Content: request.Instructions + "\n\nState:\n" + state},
		},
		ResponseFormat: responseFormat{Type: "json_schema", JSONSchema: jsonSchemaFormat{Name: "answer", Strict: true, Schema: request.Schema}},
		MaxTokens:      mostGeneratedTokens,
	}
	if host == OpenRouterHost {
		chat.Provider = &routing{RequireParameters: true}
	}
	return chat, nil
}

// valueOf takes the JSON out of a fence a model may wrap it in, though asked not to.
func valueOf(content string) (json.RawMessage, error) {
	text := strings.TrimSpace(content)
	if fenced, found := strings.CutPrefix(text, "```"); found {
		_, body, _ := strings.Cut(fenced, "\n")
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body), "```"))
	}
	if !json.Valid([]byte(text)) {
		return nil, fmt.Errorf("The reasoning model answered with something that is not JSON.")
	}
	return json.RawMessage(text), nil
}

// GenerateRequest asks for one JSON value in schema, written from instructions about state; brood does not check the value against the schema.
type GenerateRequest struct {
	Instructions string          `json:"instructions"`
	State        json.RawMessage `json:"state,omitempty"`
	Schema       json.RawMessage `json:"schema"`
}

// Generate asks the reasoning model set in Settings for the value, and answers it as the model wrote it.
func Generate(ctx context.Context, userDataDir string, request GenerateRequest) (json.RawMessage, error) {
	chat := func(model, host string) (any, error) { return chatOf(model, host, request) }
	answered, err := callHost(ctx, userDataDir, func(saved savedSettings) ModelChoice { return saved.Reasoning }, chatPath, "reasoning",
		"brood.generate needs a reasoning model, which is set in Settings.", chat, generateTimeout)
	if err != nil {
		return nil, err
	}
	var parsed chatAnswer
	if err := json.Unmarshal(answered, &parsed); err != nil || len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("The reasoning model's answer is not the JSON brood reads.")
	}
	choice := parsed.Choices[0]
	if choice.FinishReason == stoppedShort {
		return nil, fmt.Errorf("The reasoning model stopped before it finished.")
	}
	return valueOf(choice.Message.Content)
}

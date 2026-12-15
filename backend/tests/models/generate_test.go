package models_test

import (
	. "github.com/SwampPear/brood/backend/internal/models"

	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const bracketSchema = `{"type": "object", "properties": {"holes": {"type": "integer"}}, "required": ["holes"], "additionalProperties": false}`

func generateRequestOf(t *testing.T, instructions string) GenerateRequest {
	t.Helper()
	return GenerateRequest{Instructions: instructions, State: json.RawMessage(`[{"id": "hole2"}]`), Schema: json.RawMessage(bracketSchema)}
}

func chatAnswering(content, finishReason string) string {
	encoded, _ := json.Marshal(content)
	return `{"choices": [{"finish_reason": "` + finishReason + `", "message": {"role": "assistant", "content": ` + string(encoded) + `}}]}`
}

func TestAGenerationAsksForJSONInTheSchemaAndAnswersTheValue(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, chatAnswering(`{"holes": 4}`, "stop"))
	value, err := Generate(context.Background(), keyed(t, endpoint), generateRequestOf(t, "Four holes."))
	if err != nil || string(value) != `{"holes": 4}` {
		t.Fatalf("answered %s, %v", value, err)
	}
	if heard.path != "/api/v1/chat/completions" || heard.authorization != "Bearer sk-test" || heard.body["model"] != DefaultReasoningModel {
		t.Errorf("sent to %s as %q with model %v", heard.path, heard.authorization, heard.body["model"])
	}
	format := heard.body["response_format"].(map[string]any)
	schema := format["json_schema"].(map[string]any)
	if format["type"] != "json_schema" || schema["strict"] != true || schema["schema"].(map[string]any)["type"] != "object" {
		t.Errorf("asked for %v", format)
	}
	messages := heard.body["messages"].([]any)
	user := messages[len(messages)-1].(map[string]any)["content"].(string)
	if !strings.HasPrefix(user, "Four holes.") || !strings.Contains(user, `[{"id": "hole2"}]`) {
		t.Errorf("the instructions and state went as %q", user)
	}
	if heard.body["provider"] != nil {
		t.Error("asked a host other than OpenRouter for OpenRouter's routing")
	}
}

func TestAValueInAFenceIsTakenOutOfIt(t *testing.T) {
	endpoint, _ := playingJev(t, http.StatusOK, chatAnswering("```json\n{\"holes\": 2}\n```", "stop"))
	value, err := Generate(context.Background(), keyed(t, endpoint), generateRequestOf(t, "Two holes."))
	if err != nil || string(value) != `{"holes": 2}` {
		t.Errorf("answered %s, %v", value, err)
	}
}

func TestAnAnswerCutShortOrNotJSONFailsSayingSo(t *testing.T) {
	for want, answered := range map[string]string{
		"The reasoning model stopped before it finished.":               chatAnswering(`{"holes": `, "length"),
		"The reasoning model answered with something that is not JSON.": chatAnswering("Here are four holes.", "stop"),
	} {
		endpoint, _ := playingJev(t, http.StatusOK, answered)
		if _, err := Generate(context.Background(), keyed(t, endpoint), generateRequestOf(t, "Holes.")); err == nil || err.Error() != want {
			t.Errorf("got %v, want %q", err, want)
		}
	}
}

func TestAGenerationThatCannotWorkIsRefusedBeforeItIsSent(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, chatAnswering(`{}`, "stop"))
	userDataDir := keyed(t, endpoint)
	for name, request := range map[string]GenerateRequest{
		"no instructions":     {Schema: json.RawMessage(bracketSchema)},
		"no schema":           {Instructions: "Holes."},
		"a null schema":       {Instructions: "Holes.", Schema: json.RawMessage(`null`)},
		"a schema not object": {Instructions: "Holes.", Schema: json.RawMessage(`"object"`)},
		"a state too long":    {Instructions: "Holes.", Schema: json.RawMessage(bracketSchema), State: json.RawMessage(`"` + strings.Repeat("a", MaxGenerateStateBytes) + `"`)},
	} {
		if _, err := Generate(context.Background(), userDataDir, request); err == nil {
			t.Errorf("%s was sent", name)
		}
	}
	if heard.body != nil {
		t.Error("a refused request went out")
	}
}

func TestWithNoReasoningKeyNothingIsGenerated(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, chatAnswering(`{}`, "stop"))
	userDataDir := keyed(t, endpoint)
	WriteSettings(userDataDir, SettingsChange{Keys: map[string]string{CustomHost: ""}})
	_, err := Generate(context.Background(), userDataDir, generateRequestOf(t, "Holes."))
	if err == nil || err.Error() != "brood.generate needs a key for the Other host, which is set in Settings, under Models." {
		t.Errorf("got %v", err)
	}
	if heard.body != nil {
		t.Error("a call went out with no key")
	}
}

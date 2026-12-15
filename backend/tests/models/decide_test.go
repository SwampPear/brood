package models_test

import (
	. "github.com/SwampPear/brood/backend/internal/models"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type heardCall struct {
	path          string
	authorization string
	body          map[string]any
}

// playingJev answers every call with the answers given, after keeping what it was sent.
func playingJev(t *testing.T, status int, answered string) (string, *heardCall) {
	t.Helper()
	heard := &heardCall{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		heard.path = request.URL.Path
		heard.authorization = request.Header.Get("Authorization")
		body, _ := io.ReadAll(request.Body)
		json.Unmarshal(body, &heard.body)
		writer.WriteHeader(status)
		io.WriteString(writer, answered)
	}))
	t.Cleanup(server.Close)
	return server.URL + "/api/v1", heard
}

// keyed saves a key for the Other host and points it at the stand-in, as a person setting up a proxy would.
func keyed(t *testing.T, baseURL string) string {
	t.Helper()
	userDataDir := t.TempDir()
	custom := ModelChoice{Host: CustomHost, Model: DefaultDecisionModel}
	reasoning := ModelChoice{Host: CustomHost, Model: DefaultReasoningModel}
	if _, err := WriteSettings(userDataDir, SettingsChange{Decision: &custom, Reasoning: &reasoning, Keys: map[string]string{CustomHost: "sk-test"}, CustomBaseURL: &baseURL}); err != nil {
		t.Fatal(err)
	}
	return userDataDir
}

func requestOf(t *testing.T, text string) Request {
	t.Helper()
	var request Request
	if err := json.Unmarshal([]byte(text), &request); err != nil {
		t.Fatal(err)
	}
	return request
}

const findRequest = `{
	"state": [{"id": "hole2", "shape": "cylinder"}, {"id": "slot", "shape": "box"}],
	"questions": {
		"found": {"type": "boolean", "instructions": "Does the drawing hold the big hole?"},
		"target": {"type": "choice", "instructions": "Which is the big hole?", "criteria": {"hole2": "cylinder", "slot": "box"}},
		"size": {"type": "score", "criteria": ["small", "medium", "large"]}
	}
}`

func TestAQuestionGoesToJevInItsShapeAndComesBackInTheSDKs(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, `{"answers": {
		"found": {"type": "noul", "noul": 0.97, "confidence": 0.9},
		"target": {"type": "choice", "choice": "hole2", "probabilities": {"hole2": 0.91, "slot": 0.09}},
		"size": {"type": "score", "score": 1.6, "probabilities": {"0": 0.1, "1": 0.2, "2": 0.7}}
	}}`)
	answers, err := Ask(context.Background(), keyed(t, endpoint), requestOf(t, findRequest))
	if err != nil {
		t.Fatal(err)
	}

	if heard.path != "/api/v1/decisions" || heard.authorization != "Bearer sk-test" || heard.body["model"] != DefaultDecisionModel {
		t.Errorf("sent to %s as %q with model %v", heard.path, heard.authorization, heard.body["model"])
	}
	questions := heard.body["questions"].(map[string]any)
	if found := questions["found"].(map[string]any); found["type"] != "noul" || found["criteria"] != nil {
		t.Errorf("a boolean went as %v, want a noul with no criteria", found)
	}
	if size := questions["size"].(map[string]any); len(size["criteria"].([]any)) != 3 {
		t.Errorf("a score went as %v", size)
	}
	got, _ := json.Marshal(answers)
	want := `{"found":{"type":"boolean","probability":0.97},"size":{"type":"score","score":1.6,"probabilities":{"0":0.1,"1":0.2,"2":0.7}},"target":{"type":"choice","choice":"hole2","probabilities":{"hole2":0.91,"slot":0.09}}}`
	if string(got) != want {
		t.Errorf("answered %s\nwant %s", got, want)
	}
}

func TestARefusalOrAMissingAnswerComesBackAsARefusal(t *testing.T) {
	endpoint, _ := playingJev(t, http.StatusOK, `{"answers": {"found": {"type": "refusal"}}}`)
	answers, err := Ask(context.Background(), keyed(t, endpoint), requestOf(t, findRequest))
	if err != nil {
		t.Fatal(err)
	}
	for name, answer := range answers {
		if answer.Type != RefusalAnswer {
			t.Errorf("%s answered %+v, want a refusal", name, answer)
		}
	}
}

func TestWithNoKeyNothingIsSent(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, `{"answers": {}}`)
	userDataDir := keyed(t, endpoint)
	WriteSettings(userDataDir, SettingsChange{Keys: map[string]string{CustomHost: ""}})
	_, err := Ask(context.Background(), userDataDir, requestOf(t, findRequest))
	if err == nil || err.Error() != "brood.decide needs a key for the Other host, which is set in Settings, under Models." {
		t.Errorf("got %v", err)
	}
	if heard.body != nil {
		t.Error("a call went out with no key")
	}
}

func TestARequestJevWouldReadBadlyIsRefusedBeforeItIsSent(t *testing.T) {
	endpoint, heard := playingJev(t, http.StatusOK, `{"answers": {}}`)
	userDataDir := keyed(t, endpoint)
	criteria := map[string]string{}
	for index := range MaxChoices + 1 {
		criteria[strings.Repeat("x", index+1)] = "an option"
	}
	tooMany, _ := json.Marshal(map[string]any{"state": "s", "questions": map[string]any{"target": map[string]any{"type": "choice", "criteria": criteria}}})
	for name, request := range map[string]string{
		"a state too long":       `{"state": "` + strings.Repeat("a", MaxStateBytes) + `", "questions": {"found": {"type": "boolean", "instructions": "?"}}}`,
		"too many choices":       string(tooMany),
		"no state":               `{"questions": {"found": {"type": "boolean", "instructions": "?"}}}`,
		"no questions":           `{"state": "s", "questions": {}}`,
		"an unknown type":        `{"state": "s", "questions": {"where": {"type": "box", "instructions": "?"}}}`,
		"a choice with no items": `{"state": "s", "questions": {"target": {"type": "choice", "criteria": {}}}}`,
		"a score with no levels": `{"state": "s", "questions": {"size": {"type": "score", "criteria": []}}}`,
		"a bare boolean":         `{"state": "s", "questions": {"found": {"type": "boolean"}}}`,
	} {
		if _, err := Ask(context.Background(), userDataDir, requestOf(t, request)); err == nil {
			t.Errorf("%s was sent", name)
		}
	}
	if heard.body != nil {
		t.Error("a refused request went out")
	}
}

func TestAFailedCallSaysWhatTheHostSaid(t *testing.T) {
	endpoint, _ := playingJev(t, http.StatusUnauthorized, `{"error": {"code": 401, "message": "No auth credentials found"}}`)
	_, err := Ask(context.Background(), keyed(t, endpoint), requestOf(t, findRequest))
	if err == nil || err.Error() != "The decision model answered 401: No auth credentials found" {
		t.Errorf("got %v", err)
	}
}

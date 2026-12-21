package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/SwampPear/brood/brood/src/lib/models"
)

// Three questions, one of each kind, about a state.
const threeQuestions = `{"state":[{"id":"hole2"},{"id":"slot"}],"questions":{
	"found":{"type":"boolean","instructions":"Is there a big hole?"},
	"target":{"type":"choice","instructions":"Which?","criteria":{"hole2":"round","slot":"long"}},
	"size":{"type":"score","criteria":["small","medium","large"]}}}`

// One call a model's host heard.
type heardCall struct {
	path          string
	authorization string
	body          string
}

// A host that answers every call the same, and the calls it heard.
type modelHost struct {
	mutex sync.Mutex
	heard []heardCall
}

// Returns the calls the host heard.
func (h *modelHost) calls() []heardCall {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.heard
}

// Starts a host that answers every call with the status and the answer, and an API whose two models are on it as the Other host, as for a proxy. Returns the API's address, its data folder and the host.
func startAPIWithModels(t *testing.T, status int, answer string) (string, string, *modelHost) {
	t.Helper()
	host := &modelHost{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		host.mutex.Lock()
		host.heard = append(host.heard, heardCall{path: r.URL.Path, authorization: r.Header.Get("Authorization"), body: string(body)})
		host.mutex.Unlock()
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)
	folder := t.TempDir()
	api := startAPI(t, folder)
	change := fmt.Sprintf(`{"decision":{"host":"custom","model":"jev"},"reasoning":{"host":"custom","model":"sonnet"},"keys":{"custom":"sk-test"},"customBaseUrl":"%s/api/v1/"}`, server.URL)
	if code, said := send(t, http.MethodPut, api+"/api/models/settings", change); code != http.StatusOK {
		t.Fatalf("setting the models answered %d %s", code, said)
	}
	return api, folder, host
}

// Reports whether two JSON texts hold the same value.
func sameJSON(t *testing.T, one, other string) bool {
	t.Helper()
	var first, second any
	if err := json.Unmarshal([]byte(one), &first); err != nil {
		t.Fatalf("%s is not JSON", one)
	}
	if err := json.Unmarshal([]byte(other), &second); err != nil {
		t.Fatalf("%s is not JSON", other)
	}
	return reflect.DeepEqual(first, second)
}

// Returns the reason a refusal gives.
func reasonOf(t *testing.T, answer string) string {
	t.Helper()
	var refusal struct{ Error string }
	if err := json.Unmarshal([]byte(answer), &refusal); err != nil || refusal.Error == "" {
		t.Fatalf("%s does not say why", answer)
	}
	return refusal.Error
}

// Returns a chat completion that holds the content.
func chatOf(t *testing.T, content, finishReason string) string {
	t.Helper()
	chat, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": finishReason, "message": map[string]string{"role": "assistant", "content": content}}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(chat)
}

// Returns a generation with the instructions about the state, written as JSON.
func generationOf(t *testing.T, instructions, state string) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"instructions": instructions, "state": json.RawMessage(state), "schema": map[string]string{"type": "object"}})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// Checks that with nothing saved both models are on OpenRouter with no key, and no file is written.
func TestWithNothingSavedBothModelsAreOnOpenRouterWithNoKey(t *testing.T) {
	folder := t.TempDir()
	code, answer := send(t, http.MethodGet, startAPI(t, folder)+"/api/models/settings", "")
	want := `{"hosts":[{"id":"openrouter","hasKey":false},{"id":"gateway","hasKey":false},{"id":"custom","hasKey":false,"baseUrl":""}],
		"decision":{"host":"openrouter","model":"typesafe/jev-1.14"},"reasoning":{"host":"openrouter","model":"anthropic/claude-sonnet-5.5"}}`
	if code != http.StatusOK || !sameJSON(t, answer, want) {
		t.Fatalf("the settings answered %d %s, want %s", code, answer, want)
	}
	if _, err := os.Stat(filepath.Join(folder, models.SettingsFileName)); !os.IsNotExist(err) {
		t.Fatal("reading the settings wrote their file")
	}
}

// Checks a file v0.3 wrote reads the same, and a change that changes nothing keeps it in its form.
func TestAFileTheOldAppWroteReadsTheSameAndIsKeptInItsForm(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, models.SettingsFileName)
	written := `{"keys":{"gateway":"vck","openrouter":"sk-or"},"customBaseUrl":"http://localhost:9","decision":{"host":"gateway","model":"typesafe-ai/jev"},"reasoning":{"host":"openrouter","model":"anthropic/claude-sonnet-5.5"}}`
	if err := os.WriteFile(file, []byte(written), 0o600); err != nil {
		t.Fatal(err)
	}
	api := startAPI(t, folder)
	code, answer := send(t, http.MethodGet, api+"/api/models/settings", "")
	want := `{"hosts":[{"id":"openrouter","hasKey":true},{"id":"gateway","hasKey":true},{"id":"custom","hasKey":false,"baseUrl":"http://localhost:9"}],
		"decision":{"host":"gateway","model":"typesafe-ai/jev"},"reasoning":{"host":"openrouter","model":"anthropic/claude-sonnet-5.5"}}`
	if code != http.StatusOK || !sameJSON(t, answer, want) {
		t.Fatalf("the settings answered %d %s, want %s", code, answer, want)
	}
	if code, answer := send(t, http.MethodPut, api+"/api/models/settings", "{}"); code != http.StatusOK {
		t.Fatalf("a change of nothing answered %d %s", code, answer)
	}
	kept, err := os.ReadFile(file)
	if err != nil || !sameJSON(t, string(kept), written) {
		t.Fatalf("the file holds %s, want %s", kept, written)
	}
}

// Checks a key is saved where only its owner can read it, is never answered, outlives other changes, and is removed when given empty.
func TestAKeyIsKeptForItsOwnerAloneAndNeverShown(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, models.SettingsFileName)
	settings := startAPI(t, folder) + "/api/models/settings"
	code, answer := send(t, http.MethodPut, settings, `{"keys":{"openrouter":" sk-or\n"}}`)
	if code != http.StatusOK || !strings.Contains(answer, `{"id":"openrouter","hasKey":true}`) || strings.Contains(answer, "sk-or") {
		t.Fatalf("saving a key answered %d %s, want that OpenRouter has one and not the key", code, answer)
	}
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the settings file is %v, want one only its owner reads", info)
	}
	if kept, _ := os.ReadFile(file); !strings.Contains(string(kept), `"sk-or"`) {
		t.Fatalf("the file holds %s, want the key trimmed", kept)
	}
	code, answer = send(t, http.MethodPut, settings, `{"reasoning":{"host":"gateway","model":"opus"}}`)
	if code != http.StatusOK || !strings.Contains(answer, `{"id":"openrouter","hasKey":true}`) || !strings.Contains(answer, `"decision":{"host":"openrouter","model":"typesafe/jev-1.14"}`) {
		t.Fatalf("changing the reasoning model answered %d %s, want the key and the decision model kept", code, answer)
	}
	if code, answer := send(t, http.MethodPut, settings, `{"keys":{"openrouter":""}}`); code != http.StatusOK || !strings.Contains(answer, `{"id":"openrouter","hasKey":false}`) {
		t.Fatalf("an empty key answered %d %s, want the key removed", code, answer)
	}
}

// Checks a settings file that does not read is refused by its place, without its words, which could quote a key.
func TestASettingsFileThatDoesNotReadIsRefusedWithoutItsKey(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, models.SettingsFileName)
	if err := os.WriteFile(file, []byte(`{"keys": {"openrouter": "sk-or"}, "decision": "sk-or"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, answer := send(t, http.MethodGet, startAPI(t, folder)+"/api/models/settings", "")
	if code != http.StatusBadRequest || !strings.Contains(answer, "do not read") || !strings.Contains(answer, file) || strings.Contains(answer, "sk-or") {
		t.Fatalf("a broken settings file answered %d %s, want a refusal that names the file and no key", code, answer)
	}
}

// Checks settings that cannot work are refused and nothing is saved, and a base URL on this computer or over https is taken.
func TestSettingsThatCannotWorkAreRefusedAndNothingIsSaved(t *testing.T) {
	folder := t.TempDir()
	settings := startAPI(t, folder) + "/api/models/settings"
	for _, change := range []string{
		`{"decision":{"host":"openrouter","model":" "}}`,
		`{"decision":{"model":"jev"}}`,
		`{"decision":{"host":"elsewhere","model":"jev"}}`,
		`{"keys":{"elsewhere":"sk"}}`,
		`{"customBaseUrl":"file:///etc/passwd"}`,
		`{"customBaseUrl":"openrouter.ai"}`,
		`{"customBaseUrl":"http://proxy.example.com/v1"}`,
		`{"customBaseUrl":"http://localhost.example.com"}`,
	} {
		if code, answer := send(t, http.MethodPut, settings, change); code != http.StatusBadRequest {
			t.Fatalf("the change %s answered %d %s, want 400", change, code, answer)
		}
	}
	if _, err := os.Stat(filepath.Join(folder, models.SettingsFileName)); !os.IsNotExist(err) {
		t.Fatal("a refused change wrote the settings file")
	}
	for _, baseURL := range []string{"http://localhost:1", "http://127.0.0.1:1/v1", "http://[::1]:1", "https://proxy.example.com/v1", ""} {
		if code, answer := send(t, http.MethodPut, settings, jsonOf(t, map[string]string{"customBaseUrl": baseURL})); code != http.StatusOK {
			t.Fatalf("the base URL %q answered %d %s, want 200", baseURL, code, answer)
		}
	}
}

// Checks questions are sent in the model's shape with the key, and their answers come back typed.
func TestQuestionsGoInTheModelsShapeAndComeBackTyped(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusOK, `{"answers":{
		"found":{"type":"noul","noul":0.97,"confidence":0.9},
		"target":{"type":"choice","choice":"hole2","probabilities":{"hole2":0.91,"slot":0.09}},
		"size":{"type":"score","score":1.6}}}`)
	code, answer := send(t, http.MethodPost, api+"/api/decide", threeQuestions)
	want := `{"answers":{
		"found":{"type":"boolean","probability":0.97},
		"target":{"type":"choice","choice":"hole2","probabilities":{"hole2":0.91,"slot":0.09}},
		"size":{"type":"score","score":1.6,"probabilities":{}}}}`
	if code != http.StatusOK || !sameJSON(t, answer, want) {
		t.Fatalf("the decision answered %d %s, want %s", code, answer, want)
	}
	heard := host.calls()
	sent := strings.Replace(strings.Replace(threeQuestions, `"boolean"`, `"noul"`, 1), `{"state"`, `{"model":"jev","state"`, 1)
	if len(heard) != 1 || heard[0].path != "/api/v1/decisions" || heard[0].authorization != "Bearer sk-test" || !sameJSON(t, heard[0].body, sent) {
		t.Fatalf("the host heard %+v, want one call to /api/v1/decisions with the key and %s", heard, sent)
	}
}

// Checks an answer the model left out, refused or gave in another kind is a refusal.
func TestAnAnswerMissingOrOfAnotherKindIsARefusal(t *testing.T) {
	api, _, _ := startAPIWithModels(t, http.StatusOK, `{"answers":{"found":{"type":"refusal"},"target":{"type":"score","score":1.0}}}`)
	code, answer := send(t, http.MethodPost, api+"/api/decide", threeQuestions)
	want := `{"answers":{"found":{"type":"refusal"},"target":{"type":"refusal"},"size":{"type":"refusal"}}}`
	if code != http.StatusOK || !sameJSON(t, answer, want) {
		t.Fatalf("the decision answered %d %s, want %s", code, answer, want)
	}
}

// Checks a decision the model would read badly, or could not read, is refused and never sent.
func TestWhatADecisionModelWouldReadBadlyIsNeverSent(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusOK, `{"answers":{}}`)
	tooMany := map[string]string{}
	for n := 0; n <= models.MostChoices; n++ {
		tooMany[fmt.Sprint(n)] = "x"
	}
	about := func(question string) string { return `{"state":"s","questions":{"q":` + question + `}}` }
	for _, asked := range []string{
		`{"state":"` + strings.Repeat("a", models.MostStateBytes) + `","questions":{"q":{"type":"boolean","instructions":"?"}}}`,
		`{"questions":{"q":{"type":"boolean","instructions":"?"}}}`,
		`{"state":"s","questions":{}}`,
		about(`{"type":"boolean"}`),
		about(`{"type":"boolean","criteria":{"maybe":"x"}}`),
		about(`{"type":"box","instructions":"?"}`),
		about(`{"type":"choice","criteria":{}}`),
		about(`{"type":"choice","criteria":` + jsonOf(t, tooMany) + `}`),
		about(`{"type":"score","criteria":[]}`),
	} {
		if code, answer := send(t, http.MethodPost, api+"/api/decide", asked); code != http.StatusBadRequest {
			t.Fatalf("the decision %.200s answered %d %s, want 400", asked, code, answer)
		}
	}
	if heard := host.calls(); len(heard) != 0 {
		t.Fatalf("the host heard %d calls, want none", len(heard))
	}
}

// Checks a generation asks for JSON in the schema, with the state after the instructions, and answers the value.
func TestAGenerationAsksForJSONInTheSchemaAndAnswersTheValue(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusOK, chatOf(t, `{"holes": 4}`, "stop"))
	code, answer := send(t, http.MethodPost, api+"/api/generate", generationOf(t, "Four holes.", `[{"id": "hole2"}]`))
	if code != http.StatusOK || !sameJSON(t, answer, `{"value":{"holes":4}}`) {
		t.Fatalf("the generation answered %d %s, want the value", code, answer)
	}
	heard := host.calls()
	if len(heard) != 1 || heard[0].path != "/api/v1/chat/completions" {
		t.Fatalf("the host heard %+v, want one call to /api/v1/chat/completions", heard)
	}
	var body struct {
		Model    string
		Messages []struct{ Content string }
		Format   struct {
			Schema struct {
				Schema map[string]string
			} `json:"json_schema"`
		} `json:"response_format"`
		Provider any // which is OpenRouter's own
	}
	if err := json.Unmarshal([]byte(heard[0].body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Model != "sonnet" || len(body.Messages) != 2 || body.Messages[1].Content != "Four holes.\n\nState:\n[{\"id\":\"hole2\"}]" || body.Format.Schema.Schema["type"] != "object" || body.Provider != nil {
		t.Fatalf("the host was sent %s", heard[0].body)
	}
}

// Checks a value is taken out of a fence, and one cut short or not JSON fails.
func TestAValueIsTakenOutOfAFenceAndOneCutShortOrNotJSONFails(t *testing.T) {
	api, _, _ := startAPIWithModels(t, http.StatusOK, chatOf(t, "```json\n{\"holes\": 2}\n```", "stop"))
	if code, answer := send(t, http.MethodPost, api+"/api/generate", generationOf(t, "Holes.", "null")); code != http.StatusOK || !sameJSON(t, answer, `{"value":{"holes":2}}`) {
		t.Fatalf("a fenced value answered %d %s, want the value", code, answer)
	}
	for _, wrong := range []struct{ content, finishReason, reason string }{
		{`{"holes": `, "length", "the reasoning model stopped before it finished"},
		{"Four holes.", "stop", "the reasoning model answered with something that is not JSON"},
	} {
		api, _, _ := startAPIWithModels(t, http.StatusOK, chatOf(t, wrong.content, wrong.finishReason))
		code, answer := send(t, http.MethodPost, api+"/api/generate", generationOf(t, "Holes.", "null"))
		if code != http.StatusBadRequest || reasonOf(t, answer) != wrong.reason {
			t.Fatalf("the content %q answered %d %s, want %q", wrong.content, code, answer, wrong.reason)
		}
	}
}

// Checks a generation with no instructions, no schema or too much state is refused and never sent.
func TestAGenerationThatSaysTooLittleOrHoldsTooMuchIsNeverSent(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusOK, chatOf(t, "{}", "stop"))
	for _, asked := range []string{
		generationOf(t, " ", "null"),
		`{"instructions":"Holes."}`,
		generationOf(t, "Holes.", `"`+strings.Repeat("a", models.MostGenerateStateBytes)+`"`),
	} {
		if code, answer := send(t, http.MethodPost, api+"/api/generate", asked); code != http.StatusBadRequest {
			t.Fatalf("the generation %.200s answered %d %s, want 400", asked, code, answer)
		}
	}
	if heard := host.calls(); len(heard) != 0 {
		t.Fatalf("the host heard %d calls, want none", len(heard))
	}
}

// Checks that with no key nothing is sent, and the refusal says where to set one.
func TestWithNoKeyNothingIsSentAndTheRefusalSaysWhereToSetOne(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusOK, "{}")
	if code, answer := send(t, http.MethodPut, api+"/api/models/settings", `{"keys":{"custom":""}}`); code != http.StatusOK {
		t.Fatalf("removing the key answered %d %s", code, answer)
	}
	for role, asking := range map[string][2]string{"decision": {"/api/decide", threeQuestions}, "reasoning": {"/api/generate", generationOf(t, "Holes.", "null")}} {
		code, answer := send(t, http.MethodPost, api+asking[0], asking[1])
		want := "the " + role + " model needs a key for the Other host, which is set in Profile Settings, under Models"
		if code != http.StatusBadRequest || reasonOf(t, answer) != want {
			t.Fatalf("%s with no key answered %d %s, want %q", asking[0], code, answer, want)
		}
	}
	if heard := host.calls(); len(heard) != 0 {
		t.Fatalf("the host heard %d calls, want none", len(heard))
	}
}

// Checks a host's failure is told in the host's words, and an answer that is not JSON is said to be unread.
func TestAFailureIsToldInTheHostsWords(t *testing.T) {
	for _, failure := range []struct {
		status       int
		answer, said string
	}{
		{http.StatusUnauthorized, `{"error": {"code": 401, "message": "No auth"}}`, "the decision model answered 401: No auth"},
		{http.StatusBadRequest, `{"message": "No such model"}`, "the decision model answered 400: No such model"},
		{http.StatusBadGateway, "down", "the decision model answered 502: down"},
		{http.StatusTooManyRequests, "", "the decision model answered 429: Too Many Requests"},
		{http.StatusOK, "<html>", "the decision model's answer is not one brood reads"},
	} {
		api, _, _ := startAPIWithModels(t, failure.status, failure.answer)
		code, answer := send(t, http.MethodPost, api+"/api/decide", threeQuestions)
		if code != http.StatusBadRequest || reasonOf(t, answer) != failure.said {
			t.Fatalf("a host that answers %d %s was told as %d %s, want %q", failure.status, failure.answer, code, answer, failure.said)
		}
	}
}

// Checks a redirect is told as a failure, and not followed with the key.
func TestARedirectIsNotFollowedWithTheKey(t *testing.T) {
	api, _, host := startAPIWithModels(t, http.StatusTemporaryRedirect, "")
	code, answer := send(t, http.MethodPost, api+"/api/decide", threeQuestions)
	if code != http.StatusBadRequest || !strings.Contains(answer, "307") {
		t.Fatalf("a redirect answered %d %s, want a refusal that says 307", code, answer)
	}
	if heard := host.calls(); len(heard) != 1 {
		t.Fatalf("the host heard %d calls, want one", len(heard))
	}
}

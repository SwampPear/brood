package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/models"
)

type heardDecision struct {
	State struct {
		Automation string `json:"automation"`
		Step       string `json:"step"`
		From       string `json:"from"`
		Part       string `json:"part"`
	} `json:"state"`
	Questions map[string]struct {
		Type         string            `json:"type"`
		Instructions string            `json:"instructions"`
		Criteria     map[string]string `json:"criteria"`
	} `json:"questions"`
}

// A route is what the stand-in says a part is for, and how sure it is; one with no choice is a refusal.
type route struct {
	choice string
	sure   float64
}

type fakeDecisionModel struct {
	mutex sync.Mutex
	heard []heardDecision
}

func (fake *fakeDecisionModel) heardOf(part string) heardDecision {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, heard := range fake.heard {
		if heard.State.Part == part {
			return heard
		}
	}
	return heardDecision{}
}

func (fake *fakeDecisionModel) calls() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.heard)
}

// decisionModel stands in for the decision model's host, answering of each part as routes has it, by the part's text, and refusing any other; it answers the user data directory whose settings point at it.
func decisionModel(tb testing.TB, routes map[string]route) (string, *fakeDecisionModel) {
	tb.Helper()
	fake := &fakeDecisionModel{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		var heard heardDecision
		json.Unmarshal(body, &heard)
		fake.mutex.Lock()
		fake.heard = append(fake.heard, heard)
		fake.mutex.Unlock()
		answer := map[string]any{"type": "refusal"}
		if route, routed := routes[heard.State.Part]; routed && route.choice != "" {
			answer = map[string]any{"type": "choice", "choice": route.choice, "probabilities": map[string]float64{route.choice: route.sure}}
		}
		json.NewEncoder(writer).Encode(map[string]any{"answers": map[string]any{"for": answer}})
	}))
	tb.Cleanup(server.Close)
	userDataDir, baseURL := tb.TempDir(), server.URL+"/api/v1"
	custom := models.ModelChoice{Host: models.CustomHost, Model: models.DefaultDecisionModel}
	if _, err := models.WriteSettings(userDataDir, models.SettingsChange{Decision: &custom, Keys: map[string]string{models.CustomHost: "sk-test"}, CustomBaseURL: &baseURL}); err != nil {
		tb.Fatal(err)
	}
	return userDataDir, fake
}

var routing = Deciding{
	Automation:   "nightly",
	Step:         "route",
	Instructions: "Where does the suggestion go?",
	Handoffs:     []agent.Handoff{{Step: "triage", Note: "A one-line typo fix."}},
	Options:      []Option{{Step: "quick", Agent: "quick-fix", Instructions: "Make the change and open a PR."}, {Step: "plan", Agent: "planner"}, {Step: "again", Agent: "router"}},
}

func stepsOf(chose []Chosen) []string {
	steps := []string{}
	for _, chosen := range chose {
		steps = append(steps, chosen.Step)
	}
	return steps
}

func TestADecisionAsksWhichStepWhatItWasHandedIsForAndGoesOnToThatStepAlone(t *testing.T) {
	userDataDir, fake := decisionModel(t, map[string]route{"A one-line typo fix.": {"1. quick", 0.93}})
	chose, err := DecideWith(userDataDir)(context.Background(), routing)
	if err != nil || len(chose) != 1 || chose[0].Step != "quick" || !slices.Equal(chose[0].Handoffs, routing.Handoffs) {
		t.Fatalf("chose %+v, %v", chose, err)
	}
	heard := fake.heardOf("A one-line typo fix.")
	if heard.State.Automation != "nightly" || heard.State.Step != "route" || heard.State.From != "triage" || fake.calls() != 1 {
		t.Errorf("the model read %+v in %d calls", heard.State, fake.calls())
	}
	asked := heard.Questions["for"]
	if asked.Type != "choice" || asked.Instructions != "Where does the suggestion go?\n\nWhich step is this part of what the step \"triage\" handed off for?" {
		t.Errorf("the model was asked %+v", asked)
	}
	want := map[string]string{
		"1. quick":   `The step "quick", which runs the agent "quick-fix". That agent's instructions: Make the change and open a PR.`,
		"2. plan":    `The step "plan", which runs the agent "planner".`,
		"3. again":   `The step "again", which runs the agent "router".`,
		"every step": "Context that every step needs, and not work for one step alone.",
		"no step":    "Nothing that any step needs.",
	}
	if fmt.Sprint(asked.Criteria) != fmt.Sprint(want) {
		t.Errorf("the model chose among %v", asked.Criteria)
	}
}

func TestADecisionSplitsANoteAmongTheStepsItsPartsAreForAndHandsEachWhatIsForEveryStep(t *testing.T) {
	userDataDir, fake := decisionModel(t, map[string]route{
		"Two suggestions.":                          {"every step", 0.8},
		"1. Rework the settings.\nIt needs a plan.": {"2. plan", 0.9},
		"2. Fix a typo.":                            {"1. quick", 0.7},
		"Thanks for reading.":                       {"no step", 0.9},
		"The linter is not sure.":                   {"3. again", 0.4},
		"Refused.":                                  {},
	})
	split := routing
	split.Handoffs = []agent.Handoff{
		{Step: "triage", Note: "Two suggestions.\n\n1. Rework the settings.\nIt needs a plan.\n \n\n2. Fix a typo.\n\nThanks for reading.\n"},
		{Step: "lint", Note: "The linter is not sure.\n\nRefused."},
	}
	chose, err := DecideWith(userDataDir)(context.Background(), split)
	if err != nil || !slices.Equal(stepsOf(chose), []string{"quick", "plan"}) {
		t.Fatalf("chose %+v, %v", chose, err)
	}
	unsure := agent.Handoff{Step: "lint", Note: "The linter is not sure.\n\nRefused."}
	if want := []agent.Handoff{{Step: "triage", Note: "Two suggestions.\n\n2. Fix a typo."}, unsure}; !slices.Equal(chose[0].Handoffs, want) {
		t.Errorf("quick was handed %+v", chose[0].Handoffs)
	}
	if want := []agent.Handoff{{Step: "triage", Note: "Two suggestions.\n\n1. Rework the settings.\nIt needs a plan."}, unsure}; !slices.Equal(chose[1].Handoffs, want) {
		t.Errorf("plan was handed %+v", chose[1].Handoffs)
	}
	if fake.calls() != 6 || fake.heardOf("Refused.").State.From != "lint" {
		t.Errorf("the model was asked %d times", fake.calls())
	}
}

func TestWhenNoPartIsForOneStepTheRunGoesOnToEveryStepIfAPartIsForEveryStepAndToNoneOtherwise(t *testing.T) {
	userDataDir, _ := decisionModel(t, map[string]route{"A one-line typo fix.": {"1. quick", 0.3}})
	chose, err := DecideWith(userDataDir)(context.Background(), routing)
	if err != nil || !slices.Equal(stepsOf(chose), []string{"quick", "plan", "again"}) || !slices.Equal(chose[2].Handoffs, routing.Handoffs) {
		t.Errorf("a part the model is not sure of chose %+v, %v", chose, err)
	}
	userDataDir, _ = decisionModel(t, map[string]route{"A one-line typo fix.": {"no step", 0.9}})
	if chose, err := DecideWith(userDataDir)(context.Background(), routing); err != nil || len(chose) != 0 {
		t.Errorf("a part for no step chose %+v, %v", chose, err)
	}
}

func TestAnAnswerThatIsNoneOfWhatWasOfferedCountsAsEveryStep(t *testing.T) {
	userDataDir, _ := decisionModel(t, map[string]route{"One.": {"7. nowhere", 0.9}, "Two.": {"quick", 0.9}})
	split := routing
	split.Handoffs = []agent.Handoff{{Step: "triage", Note: "One.\n\nTwo."}}
	chose, err := DecideWith(userDataDir)(context.Background(), split)
	if err != nil || !slices.Equal(stepsOf(chose), []string{"quick", "plan", "again"}) || !slices.Equal(chose[0].Handoffs, split.Handoffs) {
		t.Errorf("chose %+v, %v", chose, err)
	}
}

func TestADecisionHandedNothingIsAskedWhichStepTheRunGoesOnTo(t *testing.T) {
	userDataDir, fake := decisionModel(t, map[string]route{"": {"2. plan", 0.8}})
	unhanded := routing
	unhanded.Handoffs = nil
	chose, err := DecideWith(userDataDir)(context.Background(), unhanded)
	if err != nil || len(chose) != 1 || chose[0].Step != "plan" || len(chose[0].Handoffs) != 0 {
		t.Errorf("chose %+v, %v", chose, err)
	}
	if asked := fake.heardOf("").Questions["for"].Instructions; asked != "Where does the suggestion go?\n\nWhich step does the run go on to?" {
		t.Errorf("the model was asked %q", asked)
	}
}

func TestADecisionTheModelAnswersOfNoPartOrThatHasNoKeyOrIsHandedAPartPastWhatTheModelReadsFails(t *testing.T) {
	userDataDir, _ := decisionModel(t, nil)
	if chose, err := DecideWith(userDataDir)(context.Background(), routing); err == nil || !strings.Contains(err.Error(), "would not say which step the run goes on to") {
		t.Errorf("a refusal chose %v, %v", chose, err)
	}
	if chose, err := DecideWith(t.TempDir())(context.Background(), routing); err == nil || !strings.Contains(err.Error(), "set in Settings") {
		t.Errorf("with no key it chose %v, %v", chose, err)
	}
	long := routing
	long.Handoffs = []agent.Handoff{{Step: "triage", Note: "Short.\n\n" + strings.Repeat("n", models.MaxStateBytes)}}
	if chose, err := DecideWith(userDataDir)(context.Background(), long); err == nil || !strings.Contains(err.Error(), "at most") {
		t.Errorf("a part past what the model reads chose %v, %v", chose, err)
	}
	stopped, stop := context.WithCancel(context.Background())
	stop()
	if chose, err := DecideWith(userDataDir)(stopped, routing); err == nil {
		t.Errorf("a decision stopped before it was asked chose %v", chose)
	}
}

func TestADecisionRoutesAtMost60PartsAndTheRestGoWithTheLast(t *testing.T) {
	routes, parts := map[string]route{}, []string{}
	for index := range 59 {
		part := fmt.Sprintf("Item %02d.", index)
		routes[part], parts = route{"2. plan", 0.9}, append(parts, part)
	}
	routes["Item 59.\n\nItem 60.\n\nItem 61."] = route{"1. quick", 0.9}
	userDataDir, fake := decisionModel(t, routes)
	many := routing
	many.Handoffs = []agent.Handoff{{Step: "triage", Note: strings.Join(append(parts, "Item 59.", "Item 60.", "Item 61."), "\n\n")}}
	chose, err := DecideWith(userDataDir)(context.Background(), many)
	if err != nil || !slices.Equal(stepsOf(chose), []string{"quick", "plan"}) || chose[0].Handoffs[0].Note != "Item 59.\n\nItem 60.\n\nItem 61." || chose[1].Handoffs[0].Note != strings.Join(parts, "\n\n") {
		t.Errorf("chose %v, %v", stepsOf(chose), err)
	}
	if fake.calls() != 60 {
		t.Errorf("the model was asked %d times", fake.calls())
	}
}

func BenchmarkADecisionSplitting20PartsAmong20Options(b *testing.B) {
	deciding, routes, parts := routing, map[string]route{}, []string{}
	deciding.Options = nil
	for index := range 20 {
		step, part := fmt.Sprintf("step %02d", index), fmt.Sprintf("Item %02d.", index)
		deciding.Options, parts = append(deciding.Options, Option{Step: step, Agent: "worker", Instructions: "Do the work."}), append(parts, part)
		routes[part] = route{fmt.Sprintf("%d. %s", index+1, step), 0.9}
	}
	deciding.Handoffs = []agent.Handoff{{Step: "triage", Note: strings.Join(parts, "\n\n")}}
	userDataDir, _ := decisionModel(b, routes)
	decide := DecideWith(userDataDir)
	b.ResetTimer()
	for range b.N {
		if chose, err := decide(context.Background(), deciding); err != nil || len(chose) != 20 {
			b.Fatalf("chose %v, %v", chose, err)
		}
	}
}

package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/inbox"
)

// Reads the questions that wait on the person in a project, oldest first.
func readInbox(t *testing.T, api, project string) []inbox.Question {
	t.Helper()
	status, answer := send(t, http.MethodGet, api+"/api/inbox?project="+url.QueryEscape(project), "")
	if status != http.StatusOK {
		t.Fatalf("the inbox answered %d %s, want 200", status, answer)
	}
	var waiting app.Waiting
	if err := json.Unmarshal([]byte(answer), &waiting); err != nil {
		t.Fatal(err)
	}
	return waiting.Questions
}

// Checks the inbox holds these questions and no other, oldest first, each written as "asker: question".
func wantQuestions(t *testing.T, api, project string, want ...string) {
	t.Helper()
	held := []string{}
	for _, one := range readInbox(t, api, project) {
		held = append(held, one.Asker+": "+one.Question)
	}
	if !slices.Equal(held, want) {
		t.Fatalf("the inbox holds %q, want %q", held, want)
	}
}

// Checks an empty inbox returns arrays for both lists, as the web interface expects.
func TestAnEmptyInboxReturnsEmptyLists(t *testing.T) {
	api, project := startAPIForAgents(t)
	status, answer := send(t, http.MethodGet, api+"/api/inbox?project="+url.QueryEscape(project), "")
	if status != http.StatusOK {
		t.Fatalf("the inbox answered %d %s, want 200", status, answer)
	}
	var waiting app.Waiting
	if err := json.Unmarshal([]byte(answer), &waiting); err != nil {
		t.Fatal(err)
	}
	if waiting.Questions == nil || waiting.Stuck == nil {
		t.Fatalf("the empty inbox has questions=%v and stuck=%v, want two empty lists", waiting.Questions, waiting.Stuck)
	}
}

// Asks the person a question as the agent whose tools are at the URL, and fails if it is refused.
func askPerson(t *testing.T, toolsURL, question string) {
	t.Helper()
	if said, refused := callTool(t, toolsURL, "ask_person", map[string]any{"question": question}); refused || !strings.Contains(said, "Stop now") {
		t.Fatalf("asking %q said %q (refused: %v), want it asked and the agent told to stop", question, said, refused)
	}
}

// Sends the person's answer to a question, and returns the status code.
func answerQuestion(t *testing.T, api, id, answer string) int {
	t.Helper()
	status, _ := send(t, http.MethodPost, api+"/api/inbox/answer", jsonOf(t, map[string]string{"id": id, "answer": answer}))
	return status
}

// Takes a question out of the inbox unanswered, and returns the status code.
func dismissQuestion(t *testing.T, api, id string) int {
	t.Helper()
	status, _ := send(t, http.MethodDelete, api+"/api/inbox?id="+url.QueryEscape(id), "")
	return status
}

// Waits until the page has heard the inbox changed, whatever else it hears.
func wantInboxEvent(t *testing.T, heard <-chan events.Event) {
	t.Helper()
	deadline := time.After(patience)
	for {
		select {
		case event, open := <-heard:
			if !open {
				t.Fatal("the events ended before the page heard of the inbox")
			}
			if event.Type == events.KindInbox {
				return
			}
		case <-deadline:
			t.Fatal("the page never heard the inbox changed")
		}
	}
}

// Checks questions wait oldest first, each under its asker's name, that a second from an agent takes the place of its first, and that a page hears of each.
func TestQuestionsWaitOldestFirstAndASecondReplacesItsAskersFirst(t *testing.T) {
	api, project := startAPIForAgents(t)
	_, first := openAgent(t, api, project, "a")
	_, second := openAgent(t, api, project, "b")
	wantQuestions(t, api, project)
	heard := listenForEvents(t, api)

	askPerson(t, first, " One? ")
	wantInboxEvent(t, heard)
	askPerson(t, second, "Two?")
	wantQuestions(t, api, project, "claude#1: One?", "claude#2: Two?")
	askPerson(t, first, "Three?")
	wantQuestions(t, api, project, "claude#2: Two?", "claude#1: Three?")
	if asked := readInbox(t, api, project)[1]; asked.Session != "a" || asked.ID == "" || asked.AskedAt == 0 {
		t.Fatalf("the question is %+v, want it to name its shell, an id and when it was asked", asked)
	}
}

// Checks a question that says nothing or too much is refused, and that a project brood does not know has no inbox.
func TestAQuestionThatSaysNothingOrTooMuchIsRefused(t *testing.T) {
	api, project := startAPIForAgents(t)
	_, tools := openAgent(t, api, project, "a")
	for _, question := range []string{"  ", strings.Repeat("x", inbox.QuestionBytes+1)} {
		if said, refused := callTool(t, tools, "ask_person", map[string]any{"question": question}); !refused {
			t.Fatalf("a question of %d bytes was taken, and said %q", len(question), said)
		}
	}
	wantQuestions(t, api, project)
	if status, _ := send(t, http.MethodGet, api+"/api/inbox?project="+url.QueryEscape(ownFolder(t)), ""); status != http.StatusNotFound {
		t.Fatalf("the inbox of an unknown project answered %d, want 404", status)
	}
}

// Checks the person's answer reaches the agent that asked as mail and takes the question out, and that an answer that says nothing leaves it.
func TestAnAnswerReachesTheAgentThatAskedAndClearsTheQuestion(t *testing.T) {
	api, project := startAPIForAgents(t)
	_, tools := openAgent(t, api, project, "a")
	askPerson(t, tools, "Drop the old table?")
	id := readInbox(t, api, project)[0].ID
	heard := listenForEvents(t, api)

	if status := answerQuestion(t, api, id, "  "); status != http.StatusBadRequest {
		t.Fatalf("an answer that says nothing answered %d, want 400", status)
	}
	wantQuestions(t, api, project, "claude#1: Drop the old table?")
	if status := answerQuestion(t, api, id, " Yes, drop it. "); status != http.StatusNoContent {
		t.Fatalf("the answer answered %d, want 204", status)
	}
	wantInboxEvent(t, heard)
	wantQuestions(t, api, project)
	if mail, _ := callTool(t, tools, "a2a_inbox", nil); !strings.Contains(mail, "from the person, answering you") || !strings.Contains(mail, "\nYes, drop it.") {
		t.Fatalf("the agent's mail is %q, want the person's answer", mail)
	}
	if status := answerQuestion(t, api, id, "Again."); status != http.StatusNotFound {
		t.Fatalf("a second answer answered %d, want 404", status)
	}
}

// Checks a dismissed question goes without a word to its agent, and that an answer to a question since replaced is refused and never sent.
func TestADismissedQuestionGoesUnansweredAndAStaleAnswerIsRefused(t *testing.T) {
	api, project := startAPIForAgents(t)
	_, tools := openAgent(t, api, project, "a")
	askPerson(t, tools, "One?")
	stale := readInbox(t, api, project)[0].ID
	askPerson(t, tools, "Two?")

	if status := answerQuestion(t, api, stale, "Yes."); status != http.StatusNotFound {
		t.Fatalf("an answer to a replaced question answered %d, want 404", status)
	}
	wantQuestions(t, api, project, "claude#1: Two?")
	if status := dismissQuestion(t, api, readInbox(t, api, project)[0].ID); status != http.StatusNoContent {
		t.Fatalf("dismissing answered %d, want 204", status)
	}
	wantQuestions(t, api, project)
	if mail, _ := callTool(t, tools, "a2a_inbox", nil); mail != "Nothing new." {
		t.Fatalf("the agent's mail is %q, want none", mail)
	}
	if status := dismissQuestion(t, api, stale); status != http.StatusNotFound {
		t.Fatalf("dismissing a question that is gone answered %d, want 404", status)
	}
}

// Checks a question goes with its shell, since nobody is left to hear its answer.
func TestAQuestionGoesWithItsShell(t *testing.T) {
	api, project := startAPIForAgents(t)
	_, first := openAgent(t, api, project, "a")
	_, second := openAgent(t, api, project, "b")
	askPerson(t, first, "One?")
	askPerson(t, second, "Two?")
	if !finishTerminal(t, api, "a") {
		t.Fatal("there was no shell to end")
	}
	wantQuestions(t, api, project, "claude#2: Two?")
}

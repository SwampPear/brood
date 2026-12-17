package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/connector"
	"github.com/SwampPear/brood/backend/internal/connector/github"
)

const (
	githubDisconnected = `[{"id":"github","title":"GitHub","account":""}]`
	githubConnected    = `[{"id":"github","title":"GitHub","account":"tester"}]`
)

// connectorsClient is a client whose GitHub is a fake that takes one token, fake-token.
func connectorsClient(t *testing.T) client {
	t.Helper()
	fake := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer fake-token" {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(writer).Encode(map[string]string{"login": "tester"})
	}))
	t.Cleanup(fake.Close)
	c := newClientWithProfile(t)
	connector.Open(c.userDataDir, nil, github.New(fake.URL))
	t.Cleanup(func() { connector.Open("", nil) })
	return c
}

func (c client) connectors() string {
	return strings.TrimSpace(callFrom(c, "", "GET", "/api/connectors", "").Body.String())
}

func TestAConnectorIsConnectedWithATokenNoAnswerRepeatsAndDisconnected(t *testing.T) {
	c := connectorsClient(t)
	if listed := c.connectors(); listed != githubDisconnected {
		t.Errorf("listed %s", listed)
	}
	connected := callFrom(c, "", "PUT", "/api/connectors/github", `{"token":"fake-token"}`)
	if connected.Code != http.StatusOK || strings.Contains(connected.Body.String(), "fake-token") {
		t.Errorf("connecting answered %d %s", connected.Code, connected.Body.String())
	}
	if listed := c.connectors(); listed != githubConnected {
		t.Errorf("listed %s", listed)
	}
	if info, err := os.Stat(filepath.Join(c.userDataDir, "connectors.json")); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("connectors.json is %v, %v", info, err)
	}
	c.ok("DELETE", "/api/connectors/github", "")
	if listed := c.connectors(); listed != githubDisconnected {
		t.Errorf("listed %s", listed)
	}
}

func TestATokenTheServiceRefusesIsAnsweredWithWhyAndNotSaved(t *testing.T) {
	c := connectorsClient(t)
	status, refused := c.call("PUT", "/api/connectors/github", `{"token":"wrong-token"}`)
	if status != http.StatusBadRequest || refused["error"] != "GitHub does not take this token." {
		t.Errorf("answered %d %v", status, refused)
	}
	if listed := c.connectors(); listed != githubDisconnected {
		t.Errorf("listed %s", listed)
	}
	if status, _ := c.call("PUT", "/api/connectors/missing", `{"token":"fake-token"}`); status != http.StatusNotFound {
		t.Errorf("a connector that is not there answered %d", status)
	}
}

func TestAnAutomationOnGitHubIsSavedAndListedWithANoticeWhileItIsNotConnected(t *testing.T) {
	c := connectorsClient(t)
	c.ok("POST", "/api/projects", c.newProject("p"))
	const review = `{"name":"review","active":true,"nodes":[{"name":"opened","trigger":{"kind":"github","config":{"repo":"o/r","on":"pull_request"}}}]}`
	if status, refused := c.call("POST", "/api/automations", strings.Replace(review, "o/r", "r", 1)); status != http.StatusBadRequest || !strings.Contains(refused["error"].(string), "owner/name") {
		t.Errorf("a malformed trigger answered %d %v", status, refused)
	}
	c.ok("POST", "/api/automations", review)
	expect := func(problem string, notice any) {
		t.Helper()
		listed := c.ok("GET", "/api/automations", "")["automations"].([]any)[0].(map[string]any)
		if listed["problem"] != problem || listed["notice"] != notice {
			t.Errorf("listed %v", listed)
		}
	}
	expect("", `The trigger "opened": GitHub is not connected: connect it in Settings, under Connectors.`)
	c.ok("PUT", "/api/automations", strings.Replace(review, "true", "false", 1))
	c.ok("PUT", "/api/automations", review)
	c.ok("PUT", "/api/connectors/github", `{"token":"fake-token"}`)
	expect("", nil)
}

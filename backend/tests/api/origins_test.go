package api_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func callFrom(c client, origin, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://127.0.0.1:4242"+target, strings.NewReader(body))
	request.Header.Set("Content-Type", "text/plain")
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	return recorder
}

func TestAPageFromAnOriginBroodDoesNotKnowCannotWriteADoc(t *testing.T) {
	for _, origin := range []string{"https://example.com", "null"} {
		c := newClientWithProfile(t)
		c.ok("POST", "/api/projects", c.newProject("handbook"))
		recorder := callFrom(c, origin, "POST", "/api/doc", `{"root":"project","path":"plan.md","kind":"file"}`)
		if recorder.Code != http.StatusForbidden || !strings.Contains(recorder.Body.String(), "This page cannot reach brood.") {
			t.Errorf("%s: got %d %q", origin, recorder.Code, recorder.Body.String())
		}
		if exists(filepath.Join(c.projectsDir, "handbook", "plan.md")) {
			t.Errorf("%s: the doc was written", origin)
		}
	}
}

func TestBroodsOwnPageAndAnAgentCanWriteADoc(t *testing.T) {
	for _, origin := range []string{"http://site.test", ""} {
		c := newClientWithProfile(t)
		c.ok("POST", "/api/projects", c.newProject("handbook"))
		if recorder := callFrom(c, origin, "POST", "/api/doc", `{"root":"project","path":"plan.md","kind":"file"}`); recorder.Code != http.StatusOK {
			t.Errorf("%q: got %d %q", origin, recorder.Code, recorder.Body.String())
		}
		if !exists(filepath.Join(c.projectsDir, "handbook", "plan.md")) {
			t.Errorf("%q: the doc is not on disk", origin)
		}
	}
}

func TestAPageFromAnOriginBroodDoesNotKnowCannotReadTheConfig(t *testing.T) {
	if recorder := callFrom(newClient(t), "https://example.com", "GET", "/api/config", ""); recorder.Code != http.StatusForbidden {
		t.Errorf("got %d %q", recorder.Code, recorder.Body.String())
	}
}

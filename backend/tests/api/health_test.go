package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAnswersOk(t *testing.T) {
	recorder := httptest.NewRecorder()
	Routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != `{"ok":true}` {
		t.Errorf("got %d %q", recorder.Code, recorder.Body.String())
	}
}

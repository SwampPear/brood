package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAnswersOk(t *testing.T) {
	recorder := httptest.NewRecorder()
	newClient(t).handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "{\"ok\":true}\n" {
		t.Errorf("got %d %q", recorder.Code, recorder.Body.String())
	}
}

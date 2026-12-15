package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAnswersOk(t *testing.T) {
	recorder := httptest.NewRecorder()
	newClient(t).handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4242/api/health", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "{\"ok\":true}\n" {
		t.Errorf("got %d %q", recorder.Code, recorder.Body.String())
	}
}

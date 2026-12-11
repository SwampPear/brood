package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/SwampPear/brood/backend/internal/mcp"
)

// inProcess calls the server's own routes without leaving the process, so what the api tool does is what the route does, refusals and all.
func inProcess(handler http.Handler) mcp.Call {
	return func(route string, params map[string]any) (string, error) {
		query := url.Values{}
		for key, value := range params {
			query.Set(key, fmt.Sprint(value))
		}
		target := url.URL{Path: route, RawQuery: query.Encode()}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+target.String(), nil))
		answer := recorder.Body.String()
		if recorder.Code >= http.StatusMultipleChoices {
			var refusal struct {
				Error string `json:"error"`
			}
			if json.Unmarshal(recorder.Body.Bytes(), &refusal) == nil && refusal.Error != "" {
				answer = refusal.Error
			}
			return "", errors.New(answer)
		}
		return answer, nil
	}
}

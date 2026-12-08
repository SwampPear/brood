package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/SwampPear/brood/backend/internal/mcp"
)

func queryValue(value any) string {
	if text, isText := value.(string); isText {
		return text
	}
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

// inProcess calls the server's own routes without leaving the process, so what the api tool does is what the route does, refusals and all.
func inProcess(handler http.Handler) mcp.Call {
	return func(method, route string, params map[string]any) (string, error) {
		target := url.URL{Path: route}
		var body io.Reader
		if method == http.MethodGet || method == http.MethodDelete {
			query := url.Values{}
			for key, value := range params {
				query.Set(key, queryValue(value))
			}
			target.RawQuery = query.Encode()
		} else {
			encoded, err := json.Marshal(params)
			if err != nil {
				return "", err
			}
			body = bytes.NewReader(encoded)
		}
		request := httptest.NewRequest(method, "http://127.0.0.1"+target.String(), body)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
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

package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

type done struct {
	Ok bool `json:"ok"`
}

func statusOf(kind apperr.Kind) int {
	switch kind {
	case apperr.Invalid:
		return http.StatusBadRequest
	case apperr.NotFound:
		return http.StatusNotFound
	case apperr.Taken:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func write(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(body)
}

// An SVG opened on its own is a document that could run script under this server's origin, so nothing in an image may run or load.
func writeImage(writer http.ResponseWriter, content []byte, mimeType string) {
	writer.Header().Set("Content-Type", mimeType)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.WriteHeader(http.StatusOK)
	writer.Write(content)
}

func writeFailure(writer http.ResponseWriter, err error) {
	var refusal *apperr.Error
	if errors.As(err, &refusal) {
		write(writer, statusOf(refusal.Kind), map[string]string{"error": refusal.Message})
		return
	}
	write(writer, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func answer[T any](handle func(request *http.Request) (T, error)) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		body, err := handle(request)
		if err != nil {
			writeFailure(writer, err)
			return
		}
		write(writer, http.StatusOK, body)
	}
}

func decode[T any](request *http.Request) (T, error) {
	var body T
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		return body, apperr.Invalidf("The request body is not the JSON this route takes.")
	}
	return body, nil
}

func withBody[T, R any](handle func(body T) (R, error)) http.HandlerFunc {
	return answer(func(request *http.Request) (R, error) {
		body, err := decode[T](request)
		if err != nil {
			var none R
			return none, err
		}
		return handle(body)
	})
}

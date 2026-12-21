package httpserver

import (
	"errors"
	"fmt"
	"net/http"
)

// An error a route answers with a status of its own. Every other error is answered as a bad request.
type statusError struct {
	status  int
	message string
}

// Returns the message.
func (e statusError) Error() string {
	return e.message
}

// Returns an error for something that does not exist, answered 404.
func NotFound(format string, values ...any) error {
	return statusError{status: http.StatusNotFound, message: fmt.Sprintf(format, values...)}
}

// Returns an error for a name already in use, answered 409.
func Taken(format string, values ...any) error {
	return statusError{status: http.StatusConflict, message: fmt.Sprintf(format, values...)}
}

// Returns the status an error is answered with.
func statusOf(err error) int {
	var known statusError
	if errors.As(err, &known) {
		return known.status
	}

	return http.StatusBadRequest
}

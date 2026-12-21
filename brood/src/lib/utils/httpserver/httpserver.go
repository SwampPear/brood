package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The key a request context keeps its user under.
type userKey struct{}

// Returns an http server for the routes attaching the authenticated user to every request.
func Server[U any](routes http.Handler, userOf func(net.Conn) U) *http.Server {
	return &http.Server{
		Handler: routes,
		ConnContext: func(ctx context.Context, connection net.Conn) context.Context {
			return context.WithValue(ctx, userKey{}, userOf(connection))
		},
	}
}

// Runs the method as the request's user with the request's JSON body, and answers with what it returns as JSON, or with its error. A method that takes or returns nothing uses struct{} there.
func JSON[U, In, Out any](method func(U, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)
		answer(w, r, func(input In) (Out, error) { return method(user, input) })
	}
}

// Does as JSON for a route whose path names what the method acts on, such as /api/profiles/{name}: the method also takes what the path holds for the parameter.
func JSONFor[U, In, Out any](parameter string, method func(U, string, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)
		answer(w, r, func(input In) (Out, error) { return method(user, r.PathValue(parameter), input) })
	}
}

// Runs the method with the request's JSON body and answers with what it returns.
func answer[In, Out any](w http.ResponseWriter, r *http.Request, method func(In) (Out, error)) {
	// read the JSON body, when there is one
	var input In
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		refuse(w, http.StatusBadRequest, fmt.Errorf("the request body is not the JSON this route takes: %w", err))
		return
	}

	// run the method
	output, err := method(input)
	if err != nil {
		refuse(w, statusOf(err), err)
		return
	}

	// answer with nothing
	if _, nothing := any(output).(struct{}); nothing {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// answer with JSON
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(output)
}

// Returns the status an error is answered with.
func statusOf(err error) int {
	switch failure.KindOf(err) {
	case failure.KindNotFound:
		return http.StatusNotFound
	case failure.KindTaken:
		return http.StatusConflict
	case failure.KindInternal:
		return http.StatusInternalServerError
	}

	return http.StatusBadRequest
}

// Answers that the request failed, with the status and the error.
func refuse(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// Serves http on the listener.
func Serve(ctx context.Context, listener net.Listener, server *http.Server) error {
	// shut down when ctx is cancelled
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	// serve until then
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

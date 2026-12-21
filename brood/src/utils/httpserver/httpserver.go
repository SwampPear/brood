// Helpers for an http server whose every request carries the user behind its connection: building it, answering in JSON, taking JSON, and serving until told to stop.

package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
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

// Runs the method.
func JSON[U, T any](method func(U) T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)

		// return JSON
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(method(user))
	}
}

// Runs the method as the request's user with the request's JSON body, and answers with nothing, or with the method's error.
func Action[U, In any](method func(U, In) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)

		// read the JSON body
		var input In
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			refuse(w, fmt.Errorf("the request body is not the JSON this route takes: %w", err))
			return
		}

		// run the method
		if err := method(user, input); err != nil {
			refuse(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// Answers that the request failed, with the error as JSON.
func refuse(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// Serves http on the listener until ctx is cancelled, then shuts the server down.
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

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/auth"
)

// Routes brood's HTTP API to the app.
func handler(a *app.App) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFromContext(r.Context())
		if !ok {
			http.Error(w, "the connection has no user", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a.Status(user))
	})
	return mux
}

// Server builds the HTTP server, attaching userOf's user to every request on a connection.
func Server(a *app.App, userOf func(net.Conn) auth.User) *http.Server {
	return &http.Server{
		Handler: handler(a),
		ConnContext: func(ctx context.Context, connection net.Conn) context.Context {
			return auth.ContextWithUser(ctx, userOf(connection))
		},
	}
}

// Serve serves HTTP on the listener until ctx is cancelled, then shuts the server down.
func Serve(ctx context.Context, listener net.Listener, server *http.Server) error {
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

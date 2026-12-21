package api

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/auth"
)

// Maps each API path to its route.
func routes(a *app.App) http.Handler {
	mux := http.NewServeMux()

	// routes
	mux.HandleFunc("GET /api/status", handle(a.Status))

	return mux
}

// Build HTTP server, attaching userOf's user to every request on a connection.
func Server(a *app.App, userOf func(net.Conn) auth.User) *http.Server {
	return &http.Server{
		Handler: routes(a),
		ConnContext: func(ctx context.Context, connection net.Conn) context.Context {
			return context.WithValue(ctx, userKey{}, userOf(connection))
		},
	}
}

// Serves HTTP on the listener until ctx is cancelled, then shuts the server down.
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

package api

import (
	"encoding/json"
	"net/http"

	"github.com/SwampPear/brood/brood/src/auth"
)

// The key a request context keeps its user under.
type userKey struct{}

// Runs the app method for the connection's user and writes its answer as JSON, refusing a connection with no user.
func handle[T any](method func(auth.User) T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(userKey{}).(auth.User)
		if !ok {
			http.Error(w, "the connection has no user", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(method(user))
	}
}

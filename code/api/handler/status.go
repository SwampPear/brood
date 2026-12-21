package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/SwampPear/brood/code/app"
)

func Status(w http.ResponseWriter, r *http.Request) {
	// ensure user authenticated
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "the connection has no user", http.StatusUnauthorized)
		return
	}

	// prepare response
	w.Header().Set("Content-Type", "application/json")

	// response
	_ = json.NewEncoder(w).Encode(app.Status(user))
}

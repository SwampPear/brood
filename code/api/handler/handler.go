package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/auth"
)

func Handler(a *app.App) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/status", Status)

	return mux
}
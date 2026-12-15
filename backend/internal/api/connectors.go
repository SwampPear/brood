package api

import (
	"net/http"

	"github.com/SwampPear/brood/backend/internal/connector"
)

type connecting struct {
	Token string `json:"token"`
}

// connectorRoutes never answer with a token.
func connectorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/connectors", answer(func(*http.Request) ([]connector.Listed, error) { return connector.List() }))
	mux.HandleFunc("PUT /api/connectors/{id}", answer(func(request *http.Request) (connector.Listed, error) {
		body, err := decode[connecting](request)
		if err != nil {
			return connector.Listed{}, err
		}
		return connector.Connect(request.Context(), request.PathValue("id"), body.Token)
	}))
	mux.HandleFunc("DELETE /api/connectors/{id}", answer(func(request *http.Request) (done, error) {
		return done{Ok: true}, connector.Disconnect(request.PathValue("id"))
	}))
}

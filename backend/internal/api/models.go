package api

import (
	"encoding/json"
	"net/http"

	"github.com/SwampPear/brood/backend/internal/models"
)

type decided struct {
	Answers map[string]models.Answer `json:"answers"`
}

type generated struct {
	Value json.RawMessage `json:"value"`
}

// modelRoutes answer brood's own page alone, behind the origin check every /api route has; the page calls them for an extension holding the decide or generate grant.
func modelRoutes(mux *http.ServeMux, userDataDir string) {
	mux.HandleFunc("POST /api/decide", answer(func(request *http.Request) (decided, error) {
		body, err := decode[models.Request](request)
		if err != nil {
			return decided{}, err
		}
		answers, err := models.Ask(request.Context(), userDataDir, body)
		return decided{Answers: answers}, err
	}))
	mux.HandleFunc("POST /api/generate", answer(func(request *http.Request) (generated, error) {
		body, err := decode[models.GenerateRequest](request)
		if err != nil {
			return generated{}, err
		}
		value, err := models.Generate(request.Context(), userDataDir, body)
		return generated{Value: value}, err
	}))
	mux.HandleFunc("GET /api/models/settings", answer(func(*http.Request) (models.Settings, error) {
		return models.ReadSettings(userDataDir)
	}))
	mux.HandleFunc("PUT /api/models/settings", withBody(func(body models.SettingsChange) (models.Settings, error) {
		return models.WriteSettings(userDataDir, body)
	}))
}

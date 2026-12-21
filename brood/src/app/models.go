package app

import (
	"encoding/json"

	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// What the decision model answered, each answer by its question's name.
type Decided struct {
	Answers map[string]models.Answer `json:"answers"`
}

// What the reasoning model wrote.
type Generated struct {
	Value json.RawMessage `json:"value"`
}

// Returns the models' settings, with no key in them.
func (a *App) ModelSettings(_ users.User, _ struct{}) (models.Settings, error) {
	return a.models.Settings()
}

// Changes the models' settings, and returns them as they then are.
func (a *App) ChangeModelSettings(_ users.User, change models.Change) (models.Settings, error) {
	return a.models.Change(change)
}

// Asks the decision model questions about a state.
func (a *App) Decide(_ users.User, asked models.Decision) (Decided, error) {
	answers, err := a.models.Decide(asked)

	return Decided{Answers: answers}, err
}

// Asks the reasoning model for a JSON value in a schema.
func (a *App) Generate(_ users.User, asked models.Generation) (Generated, error) {
	value, err := a.models.Generate(asked)

	return Generated{Value: value}, err
}

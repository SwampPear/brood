package models

import (
	"net/http"
	"sync"
)

// The settings file's name in the data folder.
const SettingsFileName = "models.json"

// The two models the person sets, asked with keys brood keeps and shows to nobody: a decision model answers typed questions, and a reasoning model writes JSON in a schema.
type Models struct {
	file   string
	mutex  sync.Mutex // held while a change is read, merged and written, so two made at once both land
	client *http.Client
}

// Returns the models set in the settings file.
func New(file string) *Models {
	// a redirect would carry what was sent, and the key, somewhere the person did not choose
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	return &Models{file: file, client: client}
}

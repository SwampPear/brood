package extension

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	broodfs "github.com/SwampPear/brood/backend/internal/utils/fs"
)

const (
	settingsFolder = "extension-settings"

	BooleanSetting = "boolean"
	StringSetting  = "string"
	NumberSetting  = "number"
	ChoiceSetting  = "choice"
)

var settingTypes = []string{BooleanSetting, StringSetting, NumberSetting, ChoiceSetting}

// settingsWrites holds each write to the settings while it reads, merges and writes, so two changes made at once both land.
var settingsWrites sync.Mutex

// SettingOption is one value a choice setting can take, and the words brood shows for it.
type SettingOption struct {
	Value string `json:"value"`
	Title string `json:"title"`
}

// Setting is one value the person sets for an extension, drawn by brood in Settings from its type: a switch, a text field, a whole number between min and max, or one of options.
type Setting struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type"`
	Default     json.RawMessage `json:"default"`
	Options     []SettingOption `json:"options,omitempty"`
	Min         *float64        `json:"min,omitempty"`
	Max         *float64        `json:"max,omitempty"`
}

func assertSetting(setting Setting, seenSettingIDs map[string]bool) error {
	switch {
	case setting.ID == "":
		return apperr.Invalidf("brood.json has a setting with no id.")
	case seenSettingIDs[setting.ID]:
		return apperr.Invalidf("brood.json has two settings with the id %q.", setting.ID)
	case !slices.Contains(settingTypes, setting.Type):
		return apperr.Invalidf("The setting %q has the type %q, which must be one of %q, %q, %q or %q.", setting.ID, setting.Type, BooleanSetting, StringSetting, NumberSetting, ChoiceSetting)
	case setting.Type == NumberSetting && (setting.Min == nil || setting.Max == nil || *setting.Min > *setting.Max):
		return apperr.Invalidf("The number setting %q needs a min and a max, with min no more than max.", setting.ID)
	case setting.Type == ChoiceSetting && len(setting.Options) == 0:
		return apperr.Invalidf("The choice setting %q has no options.", setting.ID)
	}
	seenValues := map[string]bool{}
	for index, option := range setting.Options {
		if option.Value == "" || seenValues[option.Value] {
			return apperr.Invalidf("The choice setting %q has an option with no value, or two with the value %q.", setting.ID, option.Value)
		}
		seenValues[option.Value] = true
		if option.Title == "" {
			setting.Options[index].Title = option.Value
		}
	}
	if setting.Default == nil || !fits(setting, setting.Default) {
		return apperr.Invalidf("The setting %q has the default %s, which is not a %s it can take.", setting.ID, string(setting.Default), setting.Type)
	}
	return nil
}

func fits(setting Setting, value json.RawMessage) bool {
	switch setting.Type {
	case BooleanSetting:
		var flag bool
		return json.Unmarshal(value, &flag) == nil
	case StringSetting:
		var text string
		return json.Unmarshal(value, &text) == nil
	case NumberSetting:
		var number float64
		return json.Unmarshal(value, &number) == nil && number == math.Trunc(number) && number >= *setting.Min && number <= *setting.Max
	case ChoiceSetting:
		var chosen string
		return json.Unmarshal(value, &chosen) == nil && slices.ContainsFunc(setting.Options, func(option SettingOption) bool { return option.Value == chosen })
	}
	return false
}

// A project's extension is that project's own, so two projects can each have one of a name and keep their settings apart.
func settingsFile(userDataDir, source, projectName, name string) (string, error) {
	switch source {
	case BuiltinSource, UserSource:
		return filepath.Join(userDataDir, settingsFolder, source, name+".json"), nil
	case ProjectSource:
		return filepath.Join(userDataDir, settingsFolder, source, projectName, name+".json"), nil
	}
	return "", apperr.NotFoundf("There is no extension source %q.", source)
}

// ReadSettings is every setting the manifest declares, as saved, or its default where nothing that fits was saved; projectName is the project a project's extension is in, and unused for the others.
func ReadSettings(userDataDir, source, projectName string, manifest Manifest) (map[string]json.RawMessage, error) {
	file, err := settingsFile(userDataDir, source, projectName, manifest.Name)
	if err != nil {
		return nil, err
	}
	saved := map[string]json.RawMessage{}
	text, err := os.ReadFile(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	case json.Unmarshal(text, &saved) != nil:
		return nil, apperr.Invalidf("The settings saved for %s, in %s, are not a JSON object.", manifest.Name, file)
	}
	settings := map[string]json.RawMessage{}
	for _, setting := range manifest.Settings {
		settings[setting.ID] = setting.Default
		if value, ok := saved[setting.ID]; ok && fits(setting, value) {
			settings[setting.ID] = value
		}
	}
	return settings, nil
}

// WriteSettings saves the settings changed, each one the manifest declares and of a value it can take, over those saved before.
func WriteSettings(userDataDir, source, projectName string, manifest Manifest, changed map[string]json.RawMessage) error {
	if changed == nil {
		return apperr.Invalidf("An extension's settings are a JSON object, such as {\"units\": \"mm\"}.")
	}
	settingsWrites.Lock()
	defer settingsWrites.Unlock()
	for id, value := range changed {
		index := slices.IndexFunc(manifest.Settings, func(setting Setting) bool { return setting.ID == id })
		if index < 0 {
			return apperr.Invalidf("%s has no setting %q.", manifest.Title, id)
		}
		if !fits(manifest.Settings[index], value) {
			return apperr.Invalidf("The setting %q of %s cannot take %s.", id, manifest.Title, string(value))
		}
	}
	settings, err := ReadSettings(userDataDir, source, projectName, manifest)
	if err != nil {
		return err
	}
	for id, value := range changed {
		settings[id] = value
	}
	file, err := settingsFile(userDataDir, source, projectName, manifest.Name)
	if err != nil {
		return err
	}
	return broodfs.WriteJSON(file, settings)
}

// MoveProjectSettings carries a project's extension settings to its new name, or with to empty removes them, so a project made later under the old name starts with none.
func MoveProjectSettings(userDataDir, from, to string) error {
	settingsWrites.Lock()
	defer settingsWrites.Unlock()
	projects := filepath.Join(userDataDir, settingsFolder, ProjectSource)
	if to == "" {
		return os.RemoveAll(filepath.Join(projects, from))
	}
	if err := os.RemoveAll(filepath.Join(projects, to)); err != nil {
		return err
	}
	err := os.Rename(filepath.Join(projects, from), filepath.Join(projects, to))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

package extension_test

import (
	. "github.com/SwampPear/brood/backend/internal/extension"

	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

const tunedViews = `"views": [{"id": "main", "entry": "index.html", "serves": "project"}]`

func tuned(t *testing.T, settings string) Manifest {
	t.Helper()
	manifest, err := Parse("tuned", []byte(`{"name": "tuned", `+tunedViews+`, "settings": `+settings+`}`))
	if err != nil {
		t.Fatal(err)
	}
	return manifest
}

const everyKind = `[
	{"id": "grid", "title": "Show the grid", "type": "boolean", "default": true},
	{"id": "units", "type": "choice", "options": [{"value": "mm", "title": "Millimetres"}, {"value": "in", "title": "Inches"}], "default": "mm"},
	{"id": "reach", "type": "number", "min": 1, "max": 20, "default": 5},
	{"id": "label", "type": "string", "default": ""}
]`

func raw(values map[string]string) map[string]json.RawMessage {
	settings := map[string]json.RawMessage{}
	for id, value := range values {
		settings[id] = json.RawMessage(value)
	}
	return settings
}

func TestSettingsAreReadFromTheManifestInOrderAndUntitledOnesTakeTheirID(t *testing.T) {
	manifest := tuned(t, everyKind)
	var ids, titles []string
	for _, setting := range manifest.Settings {
		ids, titles = append(ids, setting.ID), append(titles, setting.Title)
	}
	if !reflect.DeepEqual(ids, []string{"grid", "units", "reach", "label"}) || !reflect.DeepEqual(titles, []string{"Show the grid", "units", "reach", "label"}) {
		t.Errorf("parsed %v titled %v", ids, titles)
	}
}

func TestASettingThatCannotBeDrawnIsRefused(t *testing.T) {
	for name, settings := range map[string]string{
		"no id":                       `[{"type": "boolean", "default": true}]`,
		"two of one id":               `[{"id": "a", "type": "boolean", "default": true}, {"id": "a", "type": "string", "default": ""}]`,
		"an unknown type":             `[{"id": "a", "type": "colour", "default": "red"}]`,
		"no default":                  `[{"id": "a", "type": "boolean"}]`,
		"a default of the wrong type": `[{"id": "a", "type": "boolean", "default": "yes"}]`,
		"a number with no max":        `[{"id": "a", "type": "number", "min": 0, "default": 1}]`,
		"a default out of range":      `[{"id": "a", "type": "number", "min": 0, "max": 3, "default": 4}]`,
		"a fractional default":        `[{"id": "a", "type": "number", "min": 0, "max": 3, "default": 1.5}]`,
		"a choice with none":          `[{"id": "a", "type": "choice", "options": [], "default": "x"}]`,
		"a default not offered":       `[{"id": "a", "type": "choice", "options": [{"value": "x"}], "default": "y"}]`,
		"two options of a value":      `[{"id": "a", "type": "choice", "options": [{"value": "x"}, {"value": "x"}], "default": "x"}]`,
	} {
		if _, err := Parse("tuned", []byte(`{"name": "tuned", `+tunedViews+`, "settings": `+settings+`}`)); err == nil {
			t.Errorf("a setting with %s was not refused", name)
		}
	}
}

func TestSettingsReadAsTheirDefaultsUntilSavedAndThenAsSaved(t *testing.T) {
	userDataDir, manifest := t.TempDir(), tuned(t, everyKind)
	settings, err := ReadSettings(userDataDir, UserSource, "", manifest)
	if want := raw(map[string]string{"grid": "true", "units": `"mm"`, "reach": "5", "label": `""`}); err != nil || !reflect.DeepEqual(settings, want) {
		t.Fatalf("read %v, %v before any were saved, want %v", settings, err, want)
	}
	if err := WriteSettings(userDataDir, UserSource, "", manifest, raw(map[string]string{"units": `"in"`, "reach": "20"})); err != nil {
		t.Fatal(err)
	}
	settings, err = ReadSettings(userDataDir, UserSource, "", manifest)
	if want := raw(map[string]string{"grid": "true", "units": `"in"`, "reach": "20", "label": `""`}); err != nil || !reflect.DeepEqual(settings, want) {
		t.Errorf("read %v, %v, want %v", settings, err, want)
	}
}

func TestASavedValueTheManifestNoLongerTakesReadsAsItsDefault(t *testing.T) {
	userDataDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(userDataDir, "extension-settings", "user"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userDataDir, "extension-settings", "user", "tuned.json"), []byte(`{"units": "cm", "reach": 99, "gone": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	settings, err := ReadSettings(userDataDir, UserSource, "", tuned(t, everyKind))
	if want := raw(map[string]string{"grid": "true", "units": `"mm"`, "reach": "5", "label": `""`}); err != nil || !reflect.DeepEqual(settings, want) {
		t.Errorf("read %v, %v, want %v", settings, err, want)
	}
}

func TestEachProjectKeepsItsOwnExtensionsSettings(t *testing.T) {
	userDataDir, manifest := t.TempDir(), tuned(t, everyKind)
	if err := WriteSettings(userDataDir, ProjectSource, "notes", manifest, raw(map[string]string{"units": `"in"`})); err != nil {
		t.Fatal(err)
	}
	for _, read := range []struct{ source, project string }{{ProjectSource, "other"}, {UserSource, ""}, {BuiltinSource, ""}} {
		if settings, err := ReadSettings(userDataDir, read.source, read.project, manifest); err != nil || string(settings["units"]) != `"mm"` {
			t.Errorf("%s %q read %v, %v, want the default", read.source, read.project, settings, err)
		}
	}
}

func TestSettingsTheManifestDoesNotDeclareOrCannotTakeAreRefused(t *testing.T) {
	userDataDir, manifest := t.TempDir(), tuned(t, everyKind)
	for name, changed := range map[string]map[string]json.RawMessage{
		"not an object":      nil,
		"an unknown setting": raw(map[string]string{"colour": `"red"`}),
		"the wrong type":     raw(map[string]string{"grid": `"yes"`}),
		"out of range":       raw(map[string]string{"reach": "21"}),
		"not offered":        raw(map[string]string{"units": `"cm"`}),
	} {
		if err := WriteSettings(userDataDir, UserSource, "", manifest, changed); err == nil {
			t.Errorf("settings with %s were saved", name)
		}
	}
}

func TestAChoiceOptionWithNoTitleIsTitledByItsValue(t *testing.T) {
	manifest := tuned(t, `[{"id": "units", "type": "choice", "options": [{"value": "mm"}, {"value": "in", "title": "Inches"}], "default": "mm"}]`)
	if options := manifest.Settings[0].Options; options[0].Title != "mm" || options[1].Title != "Inches" {
		t.Errorf("titled the options %v", options)
	}
}

func TestSettingsChangedAtOnceAllLand(t *testing.T) {
	userDataDir := t.TempDir()
	manifest := tuned(t, `[{"id": "a", "type": "boolean", "default": false}, {"id": "b", "type": "boolean", "default": false}, {"id": "c", "type": "boolean", "default": false}, {"id": "d", "type": "boolean", "default": false}]`)
	var writes sync.WaitGroup
	for _, id := range []string{"a", "b", "c", "d"} {
		writes.Go(func() {
			if err := WriteSettings(userDataDir, UserSource, "", manifest, raw(map[string]string{id: "true"})); err != nil {
				t.Error(err)
			}
		})
	}
	writes.Wait()
	settings, err := ReadSettings(userDataDir, UserSource, "", manifest)
	if want := raw(map[string]string{"a": "true", "b": "true", "c": "true", "d": "true"}); err != nil || !reflect.DeepEqual(settings, want) {
		t.Errorf("read %v, %v, want %v", settings, err, want)
	}
}

func TestAProjectsSettingsMoveWithItsNameAndGoWhenItIsDeleted(t *testing.T) {
	userDataDir, manifest := t.TempDir(), tuned(t, everyKind)
	if err := WriteSettings(userDataDir, ProjectSource, "notes", manifest, raw(map[string]string{"units": `"in"`})); err != nil {
		t.Fatal(err)
	}
	if err := MoveProjectSettings(userDataDir, "notes", "journal"); err != nil {
		t.Fatal(err)
	}
	if settings, _ := ReadSettings(userDataDir, ProjectSource, "journal", manifest); string(settings["units"]) != `"in"` {
		t.Errorf("after the move read %v", settings)
	}
	if err := MoveProjectSettings(userDataDir, "journal", ""); err != nil {
		t.Fatal(err)
	}
	if settings, _ := ReadSettings(userDataDir, ProjectSource, "journal", manifest); string(settings["units"]) != `"mm"` {
		t.Errorf("after the removal read %v", settings)
	}
	if err := MoveProjectSettings(userDataDir, "never-had-any", "other"); err != nil {
		t.Errorf("moving a project with no settings failed: %v", err)
	}
}

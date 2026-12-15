package extension_test

import (
	. "github.com/SwampPear/brood/backend/internal/extension"

	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const wordCountManifest = `{
  "name": "word-count",
  "title": "Word count",
  "permissions": ["docs:read", "events"],
  "views": [{ "id": "main", "title": "Word count", "icon": "file", "entry": "index.html", "serves": "project" }]
}`

func writeExtension(t *testing.T, parent, name, manifest string) {
	t.Helper()
	dir := filepath.Join(parent, Folder, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if manifest == "" {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBothSourcesAreListedTheUsersFirst(t *testing.T) {
	userDataDir, projectDir := t.TempDir(), t.TempDir()
	writeExtension(t, projectDir, "word-count", wordCountManifest)
	writeExtension(t, userDataDir, "word-count", wordCountManifest)

	listed, err := List(userDataDir, "notes", projectDir)
	if err != nil {
		t.Fatal(err)
	}
	wordCount := Manifest{Name: "word-count", Title: "Word count", Permissions: []string{"docs:read", "events"}, Views: []View{{ID: "main", Title: "Word count", Icon: "file", Entry: "index.html", Serves: "project"}}}
	want := []Listed{
		{Source: "user", Manifest: wordCount, BaseURL: "/extensions/user/word-count/"},
		{Source: "project", Manifest: wordCount, BaseURL: "/extensions/project/notes/word-count/"},
	}
	if !reflect.DeepEqual(listed, want) {
		t.Errorf("listed %+v, want %+v", listed, want)
	}
}

func TestWithNoProjectOpenTheUsersAreListedAlone(t *testing.T) {
	userDataDir := t.TempDir()
	writeExtension(t, userDataDir, "word-count", wordCountManifest)

	listed, err := List(userDataDir, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Source != "user" {
		t.Errorf("listed %+v", listed)
	}
}

func TestAMissingExtensionsFolderListsNothing(t *testing.T) {
	listed, err := List(t.TempDir(), "notes", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if listed == nil || len(listed) != 0 {
		t.Errorf("listed %#v, want an empty list", listed)
	}
}

func TestAMissingTitleTakesTheName(t *testing.T) {
	manifest, err := Parse("bare", []byte(`{"name": "bare", "views": [{"id": "main", "entry": "pages/index.html", "serves": "checkout"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Title != "bare" || manifest.Views[0].Title != "bare" || manifest.Permissions == nil {
		t.Errorf("parsed %+v", manifest)
	}
}

func TestEachRefusalIsItsExtensionsErrorAndTheOthersStillList(t *testing.T) {
	refused := map[string]string{
		"no-manifest":        "",
		"not-json":           `{"name": `,
		"misnamed":           `{"name": "other", "views": [{"id": "main", "entry": "index.html", "serves": "project"}]}`,
		"unknown-permission": `{"name": "unknown-permission", "permissions": ["shell"], "views": [{"id": "main", "entry": "index.html", "serves": "project"}]}`,
		"no-views":           `{"name": "no-views", "views": []}`,
		"view-without-id":    `{"name": "view-without-id", "views": [{"entry": "index.html", "serves": "project"}]}`,
		"view-without-entry": `{"name": "view-without-entry", "views": [{"id": "main", "serves": "project"}]}`,
		"two-views-one-id":   `{"name": "two-views-one-id", "views": [{"id": "main", "entry": "a.html", "serves": "project"}, {"id": "main", "entry": "b.html", "serves": "project"}]}`,
		"absolute-entry":     `{"name": "absolute-entry", "views": [{"id": "main", "entry": "/etc/passwd", "serves": "project"}]}`,
		"climbing-entry":     `{"name": "climbing-entry", "views": [{"id": "main", "entry": "pages/../../config.json", "serves": "project"}]}`,
		"unknown-serves":     `{"name": "unknown-serves", "views": [{"id": "main", "entry": "index.html", "serves": "everywhere"}]}`,
	}
	userDataDir := t.TempDir()
	for name, manifest := range refused {
		writeExtension(t, userDataDir, name, manifest)
	}
	writeExtension(t, userDataDir, "word-count", wordCountManifest)
	writeExtension(t, userDataDir, ".hidden", wordCountManifest)

	listed, err := List(userDataDir, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != len(refused)+1 {
		t.Fatalf("listed %d extensions, want %d: %+v", len(listed), len(refused)+1, listed)
	}
	for _, entry := range listed {
		if entry.Name == "word-count" {
			if entry.Error != "" || len(entry.Views) != 1 {
				t.Errorf("word-count was listed as %+v", entry)
			}
			continue
		}
		if entry.Error == "" {
			t.Errorf("%s was listed with no error", entry.Name)
		}
		want := Listed{Source: "user", Manifest: Manifest{Name: entry.Name, Title: entry.Name, Permissions: []string{}, Views: []View{}}, BaseURL: "/extensions/user/" + entry.Name + "/", Error: entry.Error}
		if !reflect.DeepEqual(entry, want) {
			t.Errorf("listed %+v, want %+v", entry, want)
		}
	}
}

func TestANameTheRuleForNamesRefusesIsRefused(t *testing.T) {
	if _, err := Parse("a:b", []byte(`{"name": "a:b", "views": [{"id": "main", "entry": "index.html", "serves": "project"}]}`)); err == nil {
		t.Error("a name holding a colon was taken")
	}
}

func TestDirFindsAnExtensionInEachSourceAndRefusesOneThatIsNotThere(t *testing.T) {
	userDataDir, projectDir := t.TempDir(), t.TempDir()
	writeExtension(t, userDataDir, "mine", wordCountManifest)
	writeExtension(t, projectDir, "ours", wordCountManifest)

	if dir, err := Dir(userDataDir, projectDir, "user", "mine"); err != nil || dir != filepath.Join(userDataDir, Folder, "mine") {
		t.Errorf("user: %q %v", dir, err)
	}
	if dir, err := Dir(userDataDir, projectDir, "project", "ours"); err != nil || dir != filepath.Join(projectDir, Folder, "ours") {
		t.Errorf("project: %q %v", dir, err)
	}
	for _, missing := range [][2]string{{"user", "ours"}, {"project", "mine"}, {"user", ".."}, {"elsewhere", "mine"}} {
		if _, err := Dir(userDataDir, projectDir, missing[0], missing[1]); err == nil {
			t.Errorf("%s %s was found", missing[0], missing[1])
		}
	}
}

func TestAProjectsExtensionsFolderThatIsALinkIsRefused(t *testing.T) {
	userDataDir, projectDir, elsewhere := t.TempDir(), t.TempDir(), t.TempDir()
	writeExtension(t, elsewhere, "word-count", wordCountManifest)
	if err := os.Symlink(filepath.Join(elsewhere, Folder), filepath.Join(projectDir, Folder)); err != nil {
		t.Fatal(err)
	}
	if _, err := List(userDataDir, "notes", projectDir); err == nil {
		t.Fatal("a linked extensions folder was listed")
	}
	if _, err := Dir(userDataDir, projectDir, ProjectSource, "word-count"); err == nil {
		t.Fatal("an extension was found through a linked extensions folder")
	}
}

const notebookManifest = `{"name": "jupyter", "title": "Jupyter", "permissions": ["file"], "files": [{"extensions": ["ipynb"], "entry": "index.html", "icon": "notebook"}]}`

func TestAFileHandlerAloneMakesAnExtension(t *testing.T) {
	manifest, err := Parse("jupyter", []byte(notebookManifest))
	if err != nil {
		t.Fatal(err)
	}
	want := []FileHandler{{Extensions: []string{"ipynb"}, Entry: "index.html", Icon: "notebook"}}
	if !reflect.DeepEqual(manifest.Files, want) || manifest.Views == nil || len(manifest.Views) != 0 {
		t.Errorf("parsed %+v", manifest)
	}
}

func TestAFileHandlerThatCannotBeServedIsRefused(t *testing.T) {
	refused := map[string]string{
		"no extensions":      `{"name": "x", "permissions": ["file"], "files": [{"extensions": [], "entry": "index.html"}]}`,
		"a dotted one":       `{"name": "x", "permissions": ["file"], "files": [{"extensions": [".ipynb"], "entry": "index.html"}]}`,
		"an upper case one":  `{"name": "x", "permissions": ["file"], "files": [{"extensions": ["IPYNB"], "entry": "index.html"}]}`,
		"no entry":           `{"name": "x", "permissions": ["file"], "files": [{"extensions": ["ipynb"]}]}`,
		"no file permission": `{"name": "x", "files": [{"extensions": ["ipynb"], "entry": "index.html"}]}`,
		"a climbing entry":   `{"name": "x", "permissions": ["file"], "files": [{"extensions": ["ipynb"], "entry": "../index.html"}]}`,
	}
	for name, manifest := range refused {
		if _, err := Parse("x", []byte(manifest)); err == nil {
			t.Errorf("%s was not refused", name)
		}
	}
}

func TestTheBuiltinExtensionsAreTheFoldersOfTheirDirectory(t *testing.T) {
	builtinExtensionsDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(builtinExtensionsDir, "jupyter"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(builtinExtensionsDir, "jupyter", ManifestFile), []byte(notebookManifest), 0o644); err != nil {
		t.Fatal(err)
	}

	listed, err := ListBuiltin(builtinExtensionsDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Source != "builtin" || listed[0].BaseURL != "/extensions/builtin/jupyter/" || listed[0].Error != "" {
		t.Errorf("listed %+v", listed)
	}
	if dir, err := BuiltinDir(builtinExtensionsDir, "jupyter"); err != nil || dir != filepath.Join(builtinExtensionsDir, "jupyter") {
		t.Errorf("found %q, %v", dir, err)
	}
	if _, err := BuiltinDir(builtinExtensionsDir, "missing"); err == nil {
		t.Error("an extension that is not there was found")
	}
}

func TestWithNoBuiltinDirectoryNoneAreListedOrFound(t *testing.T) {
	listed, err := ListBuiltin("")
	if err != nil || listed == nil || len(listed) != 0 {
		t.Errorf("listed %#v, %v", listed, err)
	}
	if _, err := BuiltinDir("", "jupyter"); err == nil {
		t.Error("an extension was found with no directory to find it in")
	}
}

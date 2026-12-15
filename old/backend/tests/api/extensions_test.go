package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const helloManifest = `{"name": "hello", "title": "Hello", "permissions": ["docs:read", "events"], "views": [{"id": "main", "title": "Hello", "icon": "file", "entry": "index.html", "serves": "project"}]}`

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// extensionsClient is a client with the project notes open, the user's extension hello, and the project's extensions hello and broken.
func extensionsClient(t *testing.T) client {
	t.Helper()
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("notes"))
	writeFiles(t, c.userDataDir, map[string]string{
		"config.json":                    "the user's secrets",
		"extensions/hello/brood.json":    helloManifest,
		"extensions/hello/index.html":    "user hello page",
		"extensions/hello/pages/main.js": "export const said = 'hello'",
	})
	writeFiles(t, filepath.Join(c.projectsDir, "notes"), map[string]string{
		"extensions/hello/brood.json":  helloManifest,
		"extensions/hello/index.html":  "project hello page",
		"extensions/broken/brood.json": `{"name": "broken", "views": []}`,
	})
	return c
}

func assertSandboxHeaders(t *testing.T, target string, header http.Header) {
	t.Helper()
	for name, want := range map[string]string{
		"Content-Security-Policy":     "sandbox allow-scripts",
		"Access-Control-Allow-Origin": "null",
		"X-Content-Type-Options":      "nosniff",
		"Cache-Control":               "no-cache",
	} {
		if got := header.Get(name); got != want {
			t.Errorf("%s: %s is %q, want %q", target, name, got, want)
		}
	}
}

func TestTheExtensionsAreListedInTheShapeTheFrontendReads(t *testing.T) {
	c := extensionsClient(t)

	recorder := getFrom(c.handler, "http://127.0.0.1:4242/api/extensions")
	if recorder.Code != http.StatusOK {
		t.Fatalf("answered %d %s", recorder.Code, recorder.Body.String())
	}
	var answered, want any
	json.Unmarshal(recorder.Body.Bytes(), &answered)
	json.Unmarshal([]byte(`{"extensions": [
		{"source": "user", "name": "hello", "title": "Hello", "permissions": ["docs:read", "events"], "views": [{"id": "main", "title": "Hello", "icon": "file", "entry": "index.html", "serves": "project"}], "baseUrl": "/extensions/user/hello/"},
		{"source": "project", "name": "broken", "title": "broken", "permissions": [], "views": [], "baseUrl": "/extensions/project/notes/broken/", "error": "brood.json names no views."},
		{"source": "project", "name": "hello", "title": "Hello", "permissions": ["docs:read", "events"], "views": [{"id": "main", "title": "Hello", "icon": "file", "entry": "index.html", "serves": "project"}], "baseUrl": "/extensions/project/notes/hello/"}
	]}`), &want)
	if !jsonEqual(answered, want) {
		t.Errorf("answered %s", recorder.Body.String())
	}
}

func jsonEqual(left, right any) bool {
	leftText, _ := json.Marshal(left)
	rightText, _ := json.Marshal(right)
	return string(leftText) == string(rightText)
}

func TestWithNoProjectOpenOnlyTheUsersExtensionsAreListed(t *testing.T) {
	c := newClient(t)
	writeFiles(t, c.userDataDir, map[string]string{"extensions/hello/brood.json": helloManifest})

	extensions := c.ok("GET", "/api/extensions", "")["extensions"].([]any)
	if len(extensions) != 1 || extensions[0].(map[string]any)["source"] != "user" {
		t.Errorf("listed %v", extensions)
	}
}

func TestAFileIsServedInItsSandboxFromEachSource(t *testing.T) {
	c := extensionsClient(t)
	for target, want := range map[string]string{
		"/extensions/user/hello/index.html":          "user hello page",
		"/extensions/user/hello/pages/main.js":       "export const said = 'hello'",
		"/extensions/project/notes/hello/index.html": "project hello page",
	} {
		recorder := getFrom(c.handler, "http://127.0.0.1:4242"+target)
		if recorder.Code != http.StatusOK || recorder.Body.String() != want {
			t.Errorf("%s: got %d %q, want %q", target, recorder.Code, recorder.Body.String(), want)
		}
		assertSandboxHeaders(t, target, recorder.Header())
	}
	if contentType := getFrom(c.handler, "http://127.0.0.1:4242/extensions/user/hello/pages/main.js").Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/javascript") {
		t.Errorf("a script was sent as %q", contentType)
	}
}

func assertNoSuchFile(t *testing.T, recorder *httptest.ResponseRecorder, target string) {
	t.Helper()
	if recorder.Code != http.StatusNotFound || strings.TrimSpace(recorder.Body.String()) != `{"error":"There is no such file."}` {
		t.Errorf("%s: got %d %q", target, recorder.Code, recorder.Body.String())
	}
}

func TestAPathThatClimbsOutOfTheExtensionIsNotFound(t *testing.T) {
	c := extensionsClient(t)
	for _, target := range []string{
		"/extensions/user/hello/../../config.json",
		"/extensions/user/hello/..%2F..%2Fconfig.json",
		"/extensions/user/hello/%2E%2E/%2E%2E/config.json",
		"/extensions/user/hello/%2e%2e%2f%2e%2e%2fconfig.json",
		"/extensions/user/hello/pages/../../../config.json",
		"/extensions/user/..%2Fconfig.json/x",
		"/extensions/project/notes/hello/..%2F..%2F..%2F..%2Fconfig.json",
	} {
		recorder := getFrom(c.handler, "http://127.0.0.1:4242"+target)
		assertNoSuchFile(t, recorder, target)
		assertSandboxHeaders(t, target, recorder.Header())
	}
}

func TestALinkThatPointsOutOfTheExtensionIsNotFound(t *testing.T) {
	c := extensionsClient(t)
	if err := os.Symlink(filepath.Join(c.userDataDir, "config.json"), filepath.Join(c.userDataDir, "extensions", "hello", "leak.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(c.userDataDir, filepath.Join(c.userDataDir, "extensions", "hello", "up")); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"/extensions/user/hello/leak.txt", "/extensions/user/hello/up/config.json"} {
		assertNoSuchFile(t, getFrom(c.handler, "http://127.0.0.1:4242"+target), target)
	}
}

func TestAnUnknownExtensionOrFileIsNotFound(t *testing.T) {
	c := extensionsClient(t)
	for _, target := range []string{
		"/extensions/user/nobody/index.html",
		"/extensions/user/hello/nothing.html",
		"/extensions/user/hello/",
		"/extensions/user/hello/pages",
		"/extensions/project/elsewhere/hello/index.html",
		"/extensions/elsewhere/hello/index.html",
		"/extensions/",
	} {
		assertNoSuchFile(t, getFrom(c.handler, "http://127.0.0.1:4242"+target), target)
	}
}

func TestTheSDKIsServedAsJavaScriptInItsSandbox(t *testing.T) {
	c := extensionsClient(t)
	recorder := getFrom(c.handler, "http://127.0.0.1:4242/extensions.js")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "brood") {
		t.Fatalf("answered %d %q", recorder.Code, recorder.Body.String())
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/javascript") {
		t.Errorf("the SDK was sent as %q", contentType)
	}
	assertSandboxHeaders(t, "/extensions.js", recorder.Header())
}

func TestAFileRouteAnswersASandboxedPage(t *testing.T) {
	c := extensionsClient(t)
	for _, target := range []string{"/extensions.js", "/extensions/user/hello/pages/main.js"} {
		request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4242"+target, nil)
		request.Header.Set("Origin", "null")
		request.Header.Set("Sec-Fetch-Site", "cross-site")
		recorder := httptest.NewRecorder()
		c.handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Errorf("%s: answered %d %q", target, recorder.Code, recorder.Body.String())
		}
		assertSandboxHeaders(t, target, recorder.Header())
	}
}

func TestAFileRouteAnswersOnlyToLocalhost(t *testing.T) {
	c := extensionsClient(t)
	if recorder := getFrom(c.handler, "http://attacker.test/extensions/user/hello/index.html"); recorder.Code != http.StatusForbidden {
		t.Errorf("another host was answered %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestABuiltinExtensionIsListedFirstAndItsFilesServedSandboxed(t *testing.T) {
	c := extensionsClient(t)
	c.workspace.BuiltinExtensionsDir = t.TempDir()
	writeFiles(t, c.workspace.BuiltinExtensionsDir, map[string]string{
		"jupyter/brood.json": `{"name": "jupyter", "title": "Jupyter", "permissions": ["file"], "files": [{"extensions": ["ipynb"], "entry": "index.html", "icon": "notebook"}]}`,
		"jupyter/index.html": "notebook page",
	})

	first := c.ok("GET", "/api/extensions", "")["extensions"].([]any)[0]
	var want any
	json.Unmarshal([]byte(`{"source": "builtin", "name": "jupyter", "title": "Jupyter", "permissions": ["file"], "views": [], "files": [{"extensions": ["ipynb"], "entry": "index.html", "icon": "notebook"}], "baseUrl": "/extensions/builtin/jupyter/"}`), &want)
	if !jsonEqual(first, want) {
		t.Errorf("listed first %v", first)
	}

	recorder := getFrom(c.handler, "http://127.0.0.1:4242/extensions/builtin/jupyter/index.html")
	if recorder.Code != http.StatusOK || recorder.Body.String() != "notebook page" {
		t.Errorf("answered %d %s", recorder.Code, recorder.Body.String())
	}
	assertSandboxHeaders(t, "builtin", recorder.Header())
	if recorder := getFrom(c.handler, "http://127.0.0.1:4242/extensions/builtin/missing/index.html"); recorder.Code != http.StatusNotFound {
		t.Errorf("a missing builtin extension answered %d", recorder.Code)
	}
}

const tunedManifest = `{"name": "tuned", "views": [{"id": "main", "entry": "index.html", "serves": "project"}], "settings": [
	{"id": "greeting", "type": "string", "default": "hi"},
	{"id": "count", "type": "number", "min": 0, "max": 9, "default": 1}
]}`

func tunedClient(t *testing.T) client {
	t.Helper()
	c := extensionsClient(t)
	writeFiles(t, c.userDataDir, map[string]string{"extensions/tuned/brood.json": tunedManifest})
	writeFiles(t, filepath.Join(c.projectsDir, "notes"), map[string]string{"extensions/tuned/brood.json": tunedManifest})
	return c
}

func TestAnExtensionsSettingsReadAsTheirDefaultsUntilSavedAndApartForEachSource(t *testing.T) {
	c := tunedClient(t)
	if settings := c.ok("GET", "/api/extensions/settings?source=user&name=tuned", "")["settings"]; !jsonEqual(settings, map[string]any{"count": 1, "greeting": "hi"}) {
		t.Errorf("read %v before any were saved", settings)
	}
	c.ok("PUT", "/api/extensions/settings", `{"source": "user", "name": "tuned", "settings": {"count": 2}}`)
	if settings := c.ok("GET", "/api/extensions/settings?source=user&name=tuned", "")["settings"]; !jsonEqual(settings, map[string]any{"count": 2, "greeting": "hi"}) {
		t.Errorf("read %v back", settings)
	}
	if settings := c.ok("GET", "/api/extensions/settings?source=project&name=tuned", "")["settings"]; !jsonEqual(settings, map[string]any{"count": 1, "greeting": "hi"}) {
		t.Errorf("the project's tuned read the user's settings: %v", settings)
	}
}

func TestSettingsAreRefusedForAnExtensionNotInstalledOrThatItDoesNotDeclare(t *testing.T) {
	c := tunedClient(t)
	c.refused("GET", "/api/extensions/settings?source=user&name=missing", "", http.StatusNotFound)
	c.refused("PUT", "/api/extensions/settings", `{"source": "user", "name": "missing", "settings": {}}`, http.StatusNotFound)
	c.refused("PUT", "/api/extensions/settings", `{"source": "nowhere", "name": "tuned", "settings": {}}`, http.StatusNotFound)
	c.refused("PUT", "/api/extensions/settings", `{"source": "user", "name": "tuned", "settings": [1]}`, http.StatusBadRequest)
	c.refused("PUT", "/api/extensions/settings", `{"source": "user", "name": "tuned"}`, http.StatusBadRequest)
	c.refused("PUT", "/api/extensions/settings", `{"source": "user", "name": "tuned", "settings": {"colour": "red"}}`, http.StatusBadRequest)
	c.refused("PUT", "/api/extensions/settings", `{"source": "user", "name": "tuned", "settings": {"count": 10}}`, http.StatusBadRequest)
}

func TestAProjectsExtensionSettingsFollowItsRenameAndGoWithItsDeletion(t *testing.T) {
	c := tunedClient(t)
	c.ok("PUT", "/api/extensions/settings", `{"source": "project", "name": "tuned", "settings": {"count": 3}}`)
	c.ok("PUT", "/api/projects", `{"from": "notes", "to": "journal"}`)
	if settings := c.ok("GET", "/api/extensions/settings?source=project&name=tuned", "")["settings"]; !jsonEqual(settings, map[string]any{"count": 3, "greeting": "hi"}) {
		t.Errorf("after the rename read %v", settings)
	}

	c.ok("DELETE", "/api/projects?name=journal", "")
	c.ok("POST", "/api/projects", c.newProject("journal"))
	writeFiles(t, filepath.Join(c.projectsDir, "journal"), map[string]string{"extensions/tuned/brood.json": tunedManifest})
	c.ok("POST", "/api/projects/open", `{"name": "journal"}`)
	if settings := c.ok("GET", "/api/extensions/settings?source=project&name=tuned", "")["settings"]; !jsonEqual(settings, map[string]any{"count": 1, "greeting": "hi"}) {
		t.Errorf("a new project under a deleted one's name read %v", settings)
	}
}

func TestAFileSavedAgainWithinTheSameSecondIsServedAfresh(t *testing.T) {
	c := extensionsClient(t)
	target := "http://127.0.0.1:4242/extensions/user/hello/index.html"
	page := filepath.Join(c.userDataDir, "extensions", "hello", "index.html")
	second := time.Now().Truncate(time.Second)
	os.Chtimes(page, second, second.Add(250*time.Millisecond))
	first := getFrom(c.handler, target)
	os.WriteFile(page, []byte("user hello page, again"), 0o644)
	os.Chtimes(page, second, second.Add(750*time.Millisecond))

	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("If-Modified-Since", first.Header().Get("Last-Modified"))
	request.Header.Set("If-None-Match", first.Header().Get("ETag"))
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != "user hello page, again" {
		t.Errorf("got %d %q, want the page saved again", recorder.Code, recorder.Body.String())
	}
}

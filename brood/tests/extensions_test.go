package tests

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The charts extension's manifest, with more in it than brood reads.
const chartsManifest = `{"name":"charts","title":"Charts","files":[{"extensions":["chart"],"entry":"index.html","icon":"workflow"}],"settings":[{"id":"grid","type":"boolean","default":true}]}`

// Writes a file of an extension in a data folder, its path starting with the extension's name.
func writeExtensionFile(t *testing.T, dataFolder, path, text string) {
	t.Helper()
	file := filepath.Join(dataFolder, "extensions", path)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Checks the extensions in the data folder are listed with what they show, and nothing else of their manifests.
func TestTheExtensionsAreListedWithWhatTheyShow(t *testing.T) {
	folder := t.TempDir()
	writeExtensionFile(t, folder, "charts/brood.json", chartsManifest)
	code, answer := send(t, http.MethodGet, startAPI(t, folder)+"/api/extensions", "")
	want := `[{"name":"charts","files":[{"extensions":["chart"],"entry":"index.html"}],"settings":[{"id":"grid","default":true}]}]`
	if code != http.StatusOK || strings.TrimSpace(answer) != want {
		t.Fatalf("the extensions answered %d %s, want %s", code, answer, want)
	}
}

// Checks a data folder with no extensions folder has none, and no file of one.
func TestWithNoFolderThereAreNoExtensions(t *testing.T) {
	api := startAPI(t, t.TempDir())
	if code, answer := send(t, http.MethodGet, api+"/api/extensions", ""); code != http.StatusOK || strings.TrimSpace(answer) != "[]" {
		t.Fatalf("the extensions answered %d %s, want an empty list", code, answer)
	}
	if code, _ := send(t, http.MethodGet, api+"/extensions/charts/index.html", ""); code != http.StatusNotFound {
		t.Fatalf("a file of no extension answered %d, want 404", code)
	}
}

// Checks a manifest that is broken, names no files or names another folder is refused with the manifest's path.
func TestAWrongManifestIsRefusedByName(t *testing.T) {
	for _, manifest := range []string{"{", `{"name":"charts"}`, strings.ReplaceAll(chartsManifest, "charts", "x")} {
		folder := t.TempDir()
		writeExtensionFile(t, folder, "charts/brood.json", manifest)
		code, answer := send(t, http.MethodGet, startAPI(t, folder)+"/api/extensions", "")
		if code != http.StatusInternalServerError || !strings.Contains(answer, filepath.Join("charts", "brood.json")) {
			t.Fatalf("the manifest %s answered %d %s, want a 500 that names it", manifest, code, answer)
		}
	}
}

// Checks an extension's files and the SDK are served so that a page in a sandboxed frame, whose origin is null, loads them.
func TestFilesAndTheSDKAreServedToASandboxedPage(t *testing.T) {
	folder := t.TempDir()
	writeExtensionFile(t, folder, "charts/index.html", "<p>")
	writeExtensionFile(t, folder, "charts/assets/main.js", "1")
	api := startAPI(t, folder)
	for path, mediaType := range map[string]string{
		"/extensions/charts/index.html":     "text/html; charset=utf-8",
		"/extensions/charts/assets/main.js": "text/javascript; charset=utf-8",
		"/extensions.js":                    "text/javascript; charset=utf-8",
	} {
		request, err := http.NewRequest(http.MethodGet, api+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Origin", "null")
		request.Header.Set("Sec-Fetch-Site", "cross-site")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s answered %s, want 200", path, response.Status)
		}
		for name, want := range map[string]string{"Content-Type": mediaType, "Content-Security-Policy": "sandbox allow-scripts", "Access-Control-Allow-Origin": "null"} {
			if got := response.Header.Get(name); got != want {
				t.Fatalf("%s answered with the %s %q, want %q", path, name, got, want)
			}
		}
	}
}

// Checks the SDK is what a page calls brood with.
func TestTheSDKGivesAPageBrood(t *testing.T) {
	code, answer := send(t, http.MethodGet, startAPI(t, t.TempDir())+"/extensions.js", "")
	if code != http.StatusOK || !strings.Contains(answer, "export const brood") {
		t.Fatalf("the SDK answered %d %s, want what exports brood", code, answer)
	}
}

// Checks an extension's files are not answered to a request that names another host.
func TestExtensionFilesAnswerOnlyThisComputer(t *testing.T) {
	for _, path := range []string{"/extensions.js", "/extensions/charts/index.html"} {
		if response := request(t, http.MethodGet, path, "evil.example:4100", nil); response.StatusCode != http.StatusForbidden {
			t.Fatalf("%s for another host was answered %s, want 403", path, response.Status)
		}
	}
}

// Checks a path that leaves the extensions folder, by a link too, is refused.
func TestAPathThatLeavesTheExtensionsIsRefused(t *testing.T) {
	folder := t.TempDir()
	writeExtensionFile(t, folder, "charts/index.html", "<p>")
	if err := os.WriteFile(filepath.Join(folder, "secret"), []byte("no"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(folder, "secret"), filepath.Join(folder, "extensions", "charts", "link")); err != nil {
		t.Fatal(err)
	}
	api := startAPI(t, folder)
	for _, path := range []string{"/extensions/../secret", "/extensions/charts%2F..%2F..%2Fsecret", "/extensions/charts/link", "/extensions/charts"} {
		code, answer := send(t, http.MethodGet, api+path, "")
		if code < 400 || code >= 500 || answer == "no" {
			t.Fatalf("%s answered %d %s, want a refusal", path, code, answer)
		}
	}
}

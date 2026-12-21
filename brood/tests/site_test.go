package tests

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// Writes a file of a site, with the folders above it.
func writeSiteFile(t *testing.T, siteFolder, path, text string) {
	t.Helper()
	file := filepath.Join(siteFolder, path)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Starts a fresh API that serves the site in the folder, or none when the folder is unsaid, and returns its address.
func startAPIWithSite(t *testing.T, siteFolder string) string {
	t.Helper()
	folder := t.TempDir()
	opened, err := state.Open(filepath.Join(folder, state.ConfigFileName))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(nil)
	brood := app.New(auth.UsersFile(filepath.Join(folder, "users")), opened, filepath.Join(folder, "extensions"), filepath.Join(folder, models.SettingsFileName), "http://"+server.Listener.Addr().String())
	server.Config = api.Server(brood, func(net.Conn) users.User { return users.Local() }, nil, siteFolder)
	server.Start()
	t.Cleanup(server.Close)
	t.Cleanup(brood.Close)
	return server.URL
}

// Asks for a path as it is written, following no redirect, and returns the answer and its body.
func askSite(t *testing.T, method, address, path string) (*http.Response, string) {
	t.Helper()
	request, err := http.NewRequest(method, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.URL.Opaque = path
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}

func TestTheSiteIsServedBesideTheAPI(t *testing.T) {
	siteFolder := t.TempDir()
	writeSiteFile(t, siteFolder, "index.html", "home")
	writeSiteFile(t, siteFolder, "_next/static/a.js", "script")
	address := startAPIWithSite(t, siteFolder)
	files := []struct{ path, mediaType, cache, body string }{
		{"/", "text/html; charset=utf-8", "no-cache", "home"},
		{"/_next/static/a.js", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable", "script"},
	}
	for _, file := range files {
		response, body := askSite(t, http.MethodGet, address, file.path)
		if response.StatusCode != http.StatusOK || body != file.body {
			t.Fatalf("%s answered %s %q", file.path, response.Status, body)
		}
		if got := response.Header.Get("Content-Type"); got != file.mediaType {
			t.Fatalf("%s is served as %q, not %q", file.path, got, file.mediaType)
		}
		if got := response.Header.Get("Cache-Control"); got != file.cache {
			t.Fatalf("%s is cached as %q, not %q", file.path, got, file.cache)
		}
		if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s lets a browser guess what it is", file.path)
		}
	}
	if response, body := askSite(t, http.MethodGet, address, "/api/status"); response.StatusCode != http.StatusOK || !strings.Contains(body, `"version"`) {
		t.Fatalf("the api beside the site answered %s %q", response.Status, body)
	}
}

func TestWhatTheSiteDoesNotHoldIsNotFound(t *testing.T) {
	siteFolder := t.TempDir()
	writeSiteFile(t, siteFolder, "index.html", "home")
	address := startAPIWithSite(t, siteFolder)
	for _, path := range []string{"/nothing", "/api/nothing"} {
		if response, _ := askSite(t, http.MethodGet, address, path); response.StatusCode != http.StatusNotFound {
			t.Fatalf("%s answered %s, want 404", path, response.Status)
		}
	}
	if response, _ := askSite(t, http.MethodGet, startAPIWithSite(t, ""), "/"); response.StatusCode != http.StatusNotFound {
		t.Fatalf("a brood with no site answered / with %s, want 404", response.Status)
	}
	if response, _ := askSite(t, http.MethodPost, address, "/"); response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("posting to the site answered %s, want 405", response.Status)
	}
}

func TestAPathThatLeavesTheSiteIsRefused(t *testing.T) {
	folder := t.TempDir()
	siteFolder := filepath.Join(folder, "site")
	writeSiteFile(t, siteFolder, "index.html", "home")
	writeSiteFile(t, folder, "secret", "no")
	if err := os.Symlink(filepath.Join(folder, "secret"), filepath.Join(siteFolder, "link")); err != nil {
		t.Fatal(err)
	}
	address := startAPIWithSite(t, siteFolder)
	for _, path := range []string{"/../secret", "/..%2Fsecret", "//etc/hosts", "/link", "/%2e%2e/secret"} {
		response, body := askSite(t, http.MethodGet, address, path)
		if response.StatusCode < 300 {
			t.Fatalf("%s answered %s %q, and should have been refused", path, response.Status, body)
		}
		if next := response.Header.Get("Location"); response.StatusCode < 400 {
			if response, body := askSite(t, http.MethodGet, address, next); response.StatusCode < 400 {
				t.Fatalf("%s led to %s, which answered %s %q", path, next, response.Status, body)
			}
		}
	}
}

func TestServeDoesNotTakeASiteFlag(t *testing.T) {
	output := brood(t, "", "serve", "--site", t.TempDir())
	if output.succeeded || !strings.Contains(output.stderr, "flag provided but not defined: -site") {
		t.Fatalf("brood serve --site printed %q", output.stderr)
	}
}

func TestBroodStartsTheWebAndApiOnAvailablePortsAndStopsBoth(t *testing.T) {
	useOwnHome(t)
	server, lines := startBroodWithLines(t)
	apiURL := waitForLine(t, lines, "brood's api is at ")
	webURL := waitForLine(t, lines, "brood's web interface is at ")

	response, err := http.Get(webURL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the web interface answered %s, want 200", response.Status)
	}
	request, err := http.NewRequest(http.MethodGet, apiURL+"/api/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Origin", webURL)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Access-Control-Allow-Origin") != webURL {
		t.Fatalf("the api answered %s and allowed %q for the web interface at %s", response.Status, response.Header.Get("Access-Control-Allow-Origin"), webURL)
	}

	// an interrupt to brood alone stops the web interface too, and not just the npm that started it
	if err := server.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the web interface still answers after brood was interrupted", func() bool {
		response, err := http.Get(webURL)
		if err == nil {
			response.Body.Close()
		}
		return err != nil
	})
}

// Checks an interrupt while the web interface is still starting stops brood and the server npm started, even with a request to it left unanswered.
func TestAnInterruptAsTheWebStartsLeavesNothingRunning(t *testing.T) {
	// a web interface that takes a request, says so with its process id, and never answers
	webFolder := t.TempDir()
	writeSiteFile(t, webFolder, "package.json", `{"scripts": {"dev": "node server.js"}}`)
	writeSiteFile(t, webFolder, "server.js", `require("http").createServer(() => console.log("asked " + process.pid)).listen(process.env.PORT, "127.0.0.1")`)
	if err := os.Mkdir(filepath.Join(webFolder, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BROOD_WEB_DIR", webFolder)

	// interrupt brood alone while it waits for the answer
	server, lines := startBroodWithLines(t)
	webProcess, err := strconv.Atoi(waitForLine(t, lines, "asked "))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(webProcess, syscall.SIGKILL) })
	if err := server.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}

	// both are gone
	waitUntil(t, "the web interface still runs after brood was interrupted", func() bool {
		return syscall.Kill(webProcess, 0) == syscall.ESRCH
	})
	waitUntil(t, "brood still runs after it was interrupted", func() bool {
		return server.Process.Signal(syscall.Signal(0)) != nil
	})
}

package tests

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
)

// Listens to brood's events as a page does, until the test ends, and returns them as they come. The channel closes when brood ends the stream.
func listenForEvents(t *testing.T, api string) <-chan events.Event {
	t.Helper()

	// open the stream
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if kind := response.Header.Get("Content-Type"); response.StatusCode != http.StatusOK || kind != "text/event-stream" {
		t.Fatalf("the events answered %d as %q, want 200 as text/event-stream", response.StatusCode, kind)
	}

	// read each event's line
	heard := make(chan events.Event, 64)
	go func() {
		defer close(heard)
		defer response.Body.Close()
		lines := bufio.NewScanner(response.Body)
		for lines.Scan() {
			said, isEvent := strings.CutPrefix(lines.Text(), "data: ")
			var event events.Event
			if isEvent && json.Unmarshal([]byte(said), &event) == nil {
				heard <- event
			}
		}
	}()
	return heard
}

// Waits until the page has heard each of these events, written as "resync" or "tree <root>", and fails if it hears any other, then or in the moment after. An event may come more than once: a change can reach the disk in two bursts.
func wantEvents(t *testing.T, heard <-chan events.Event, want ...string) {
	t.Helper()
	missing := slices.Clone(want)
	wait := 5 * time.Second
	for {
		select {
		case event, open := <-heard:
			said := strings.TrimSpace(string(event.Type) + " " + event.Root)
			if !open || !slices.Contains(want, said) {
				t.Fatalf("the page heard %q (stream open: %v), want only %v", said, open, want)
			}
			missing = slices.DeleteFunc(missing, func(one string) bool { return one == said })
		case <-time.After(wait):
			if len(missing) > 0 {
				t.Fatalf("the page never heard %v", missing)
			}
			return
		}
		if len(missing) == 0 {
			wait = 400 * time.Millisecond
		}
	}
}

// Waits long enough for a change to have been told, and fails if the page heard of anything.
func wantNoEvents(t *testing.T, heard <-chan events.Event) {
	t.Helper()
	select {
	case event := <-heard:
		t.Fatalf("the page heard %+v, want nothing", event)
	case <-time.After(500 * time.Millisecond):
	}
}

// Checks a page hears which root's files changed, when a file is made or deleted there by anything at all.
func TestAPageHearsWhichRootsFilesChanged(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	writeFiles(t, handbook, "new.md")
	wantEvents(t, heard, "tree project")
	writeFiles(t, filepath.Join(handbook, ".repos", "site"), "index.html")
	wantEvents(t, heard, "tree repo:site")
	if err := os.Remove(filepath.Join(handbook, "new.md")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "tree project")
}

// Checks a change is heard in a folder made after the page began to listen, however deep.
func TestAChangeInAFolderMadeSinceIsHeard(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	writeFiles(t, handbook, "deep/er/")
	wantEvents(t, heard, "tree project")
	writeFiles(t, handbook, "deep/er/a.md")
	wantEvents(t, heard, "tree project")
	if err := os.Rename(filepath.Join(handbook, "deep"), filepath.Join(handbook, "moved")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "tree project")
	writeFiles(t, handbook, "moved/er/b.md")
	wantEvents(t, heard, "tree project")
}

// Checks a page hears nothing of a change that leaves every tree as it was: a save, by brood or by another program, and a file git ignores.
func TestAChangeThatLeavesTheTreesAsTheyWereSaysNothing(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code, _ := createRepo(t, api, handbook, map[string]string{"name": "api", "git": "local"}); code != http.StatusOK {
		t.Fatalf("making api answered %d, want 200", code)
	}
	repo := filepath.Join(handbook, ".repos", "api")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("node_modules/\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second) // what making the repo told has been said
	heard := listenForEvents(t, api)
	if code := changeFiles(t, http.MethodPut, api+"/api/files", map[string]string{"root": "project", "path": "notes.md", "text": "# notes\n"}); code != http.StatusNoContent {
		t.Fatalf("saving answered %d, want 204", code)
	}
	if err := os.WriteFile(filepath.Join(handbook, "notes.md"), []byte("again"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, repo, "node_modules/a/index.js", "out.log")
	wantNoEvents(t, heard)
	writeFiles(t, repo, "shown.md")
	wantEvents(t, heard, "tree repo:api")
}

// Checks a page is told to read everything when the roots change: a repo is made or deleted, or a checkout moves to another branch.
func TestAChangeToTheRootsTellsAPageToReadEverything(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	if code, _ := createRepo(t, api, handbook, map[string]string{"name": "api", "git": "local"}); code != http.StatusOK {
		t.Fatalf("making api answered %d, want 200", code)
	}
	wantEvents(t, heard, "resync")
	git(t, filepath.Join(handbook, ".repos", "api"), "checkout", "--quiet", "-b", "other")
	wantEvents(t, heard, "resync")
	if err := os.RemoveAll(filepath.Join(handbook, ".repos", "site")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "resync")
}

// Checks every page is told to read everything when another project is opened, and from then on hears of that project alone.
func TestOpeningAnotherProjectTellsAPageToReadEverything(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	other := makeProject(t, ownFolder(t), "other")
	heard := listenForEvents(t, api)
	openProject(t, api, other)
	wantEvents(t, heard, "resync")
	writeFiles(t, handbook, "unheard.md")
	wantNoEvents(t, heard)
	writeFiles(t, other, "heard.md")
	wantEvents(t, heard, "tree project")
	openProject(t, api, other)
	wantNoEvents(t, heard)
}

// Checks a project deleted while open tells a page to read everything, and so does the one that takes its place.
func TestDeletingTheOpenProjectTellsAPageToReadEverything(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": handbook})); code != http.StatusOK {
		t.Fatalf("deleting answered %d, want 200", code)
	}
	wantEvents(t, heard, "resync")
}

// Checks brood watches the project that was open when it last stopped.
func TestBroodWatchesTheProjectOpenAsItStarts(t *testing.T) {
	data := t.TempDir()
	handbook := makeProject(t, ownFolder(t), "handbook")
	openProject(t, startAPI(t, data), handbook)
	heard := listenForEvents(t, startAPI(t, data))
	writeFiles(t, handbook, "new.md")
	wantEvents(t, heard, "tree project")
}

// Checks brood stops when told to though a page is still listening for events, and ends that page's stream.
func TestBroodStopsThoughAPageListensForEvents(t *testing.T) {
	port := freePort(t)
	api := "http://127.0.0.1:" + port
	server := startBrood(t, func() bool {
		response, err := http.Get(api + "/api/status")
		if err == nil {
			_ = response.Body.Close()
		}
		return err == nil
	}, "serve", "--port", port)
	heard := listenForEvents(t, api)
	if err := server.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case event, open := <-heard:
		if open {
			t.Fatalf("the page heard %+v, want its stream ended", event)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("brood held the page's stream open after it was told to stop")
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.Wait() }()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatalf("brood stopped with %v, want a clean stop", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("brood did not stop")
	}
}

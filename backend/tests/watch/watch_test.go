package watch_test

import (
	. "github.com/SwampPear/brood/backend/internal/watch"

	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	t        *testing.T
	project  string
	checkout string
	heard    <-chan Event
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-c", "user.name=Ada", "-c", "user.email=ada@example.com"}, args...)...)
	command.Dir = dir
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func watching(t *testing.T) fixture {
	t.Helper()
	project := t.TempDir()
	checkout := filepath.Join(project, ".repos", "api")
	os.MkdirAll(checkout, 0o755)
	gitIn(t, checkout, "init", "-b", "main")
	os.WriteFile(filepath.Join(checkout, "README.md"), []byte("# api\n"), 0o644)
	os.WriteFile(filepath.Join(checkout, ".gitignore"), []byte("node_modules/\n"), 0o644)
	os.MkdirAll(filepath.Join(checkout, "node_modules", "left-pad"), 0o755)
	gitIn(t, checkout, "add", "README.md", ".gitignore")
	gitIn(t, checkout, "commit", "-m", "start")

	hub := NewHub()
	heard, stop := hub.Listen()
	t.Cleanup(stop)
	watcher := Start(hub, func() Target {
		return Target{Project: project, Checkouts: map[string]string{"repo:api": checkout}}
	})
	t.Cleanup(watcher.Close)
	// FSEvents can deliver what happened just before the stream started.
	time.Sleep(300 * time.Millisecond)
	drain(heard)
	return fixture{t: t, project: project, checkout: checkout, heard: heard}
}

func drain(heard <-chan Event) {
	for {
		select {
		case <-heard:
		case <-time.After(400 * time.Millisecond):
			return
		}
	}
}

func (f fixture) expect(root string) {
	f.t.Helper()
	select {
	case event := <-f.heard:
		if event.Type != "tree" || event.Root != root {
			f.t.Fatalf("want a tree event for %s, got %v", root, event)
		}
	case <-time.After(3 * time.Second):
		f.t.Fatalf("no event for %s", root)
	}
}

func (f fixture) expectQuiet() {
	f.t.Helper()
	select {
	case event := <-f.heard:
		f.t.Fatalf("want nothing more, got %v", event)
	case <-time.After(500 * time.Millisecond):
	}
}

func TestAWriteNamesTheRootItIsIn(t *testing.T) {
	f := watching(t)
	os.WriteFile(filepath.Join(f.project, "plan.md"), []byte("plan"), 0o644)
	f.expect("project")
	f.expectQuiet()
	os.WriteFile(filepath.Join(f.checkout, "notes.md"), []byte("notes"), 0o644)
	f.expect("repo:api")
	f.expectQuiet()
}

func TestARenameAndADeleteAreHeard(t *testing.T) {
	f := watching(t)
	os.Rename(filepath.Join(f.checkout, "README.md"), filepath.Join(f.checkout, "INTRO.md"))
	f.expect("repo:api")
	drain(f.heard)
	os.Remove(filepath.Join(f.checkout, "INTRO.md"))
	f.expect("repo:api")
}

func TestABurstOfWritesIsOneEvent(t *testing.T) {
	f := watching(t)
	for index := range 20 {
		os.WriteFile(filepath.Join(f.project, "burst.md"), []byte{byte(index)}, 0o644)
	}
	f.expect("project")
	f.expectQuiet()
}

func TestACommitIsHeardThoughNoFileInTheTreeChanged(t *testing.T) {
	f := watching(t)
	gitIn(t, f.checkout, "commit", "--allow-empty", "-m", "nothing")
	f.expect("repo:api")
	f.expectQuiet()
}

func TestAProjectOpenedLaterIsFollowedOnceRefreshed(t *testing.T) {
	project := t.TempDir()
	open := make(chan string, 1)
	current := ""
	hub := NewHub()
	heard, stop := hub.Listen()
	t.Cleanup(stop)
	watcher := Start(hub, func() Target {
		select {
		case current = <-open:
		default:
		}
		return Target{Project: current}
	})
	t.Cleanup(watcher.Close)
	open <- project
	hub.Refresh()
	os.WriteFile(filepath.Join(project, "late.md"), []byte("late"), 0o644)
	fixture{t: t, heard: heard}.expect("project")
}

func TestAWorktreeAddedOrRemovedFromAShellIsHeard(t *testing.T) {
	f := watching(t)
	elsewhere := filepath.Join(t.TempDir(), "feature")
	gitIn(t, f.checkout, "worktree", "add", "-b", "feature", elsewhere)
	f.expect("repo:api")
	drain(f.heard)
	gitIn(t, f.checkout, "worktree", "remove", elsewhere)
	f.expect("repo:api")
}

func TestASteadyStreamOfWritesIsStillHeardWhileItLasts(t *testing.T) {
	f := watching(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for index := range 25 {
			os.WriteFile(filepath.Join(f.project, "stream.md"), []byte{byte(index)}, 0o644)
			time.Sleep(40 * time.Millisecond)
		}
	}()
	heard := 0
	for {
		select {
		case <-f.heard:
			heard++
			continue
		case <-done:
		}
		break
	}
	if heard < 3 {
		t.Errorf("a second of writes was heard %d times before it ended", heard)
	}
}

func TestNothingInAFolderGitIgnoresIsAChange(t *testing.T) {
	f := watching(t)
	os.WriteFile(filepath.Join(f.checkout, "node_modules", "left-pad", "index.js"), []byte("pad"), 0o644)
	os.MkdirAll(filepath.Join(f.checkout, "node_modules", "fresh"), 0o755)
	f.expectQuiet()
	os.WriteFile(filepath.Join(f.checkout, "index.js"), []byte("main"), 0o644)
	f.expect("repo:api")
}

func TestAFolderNewlyIgnoredIsLeftOutOnceGitignoreChanges(t *testing.T) {
	f := watching(t)
	os.WriteFile(filepath.Join(f.checkout, ".gitignore"), []byte("node_modules/\nbuild/\n"), 0o644)
	f.expect("repo:api")
	time.Sleep(300 * time.Millisecond)
	drain(f.heard)
	os.MkdirAll(filepath.Join(f.checkout, "build"), 0o755)
	os.WriteFile(filepath.Join(f.checkout, "build", "out.js"), []byte("out"), 0o644)
	f.expectQuiet()
}

func TestAnIgnoredFolderThatAppearsLaterIsLeftOutToo(t *testing.T) {
	f := watching(t)
	os.MkdirAll(filepath.Join(f.checkout, "web", "node_modules", "react"), 0o755)
	os.WriteFile(filepath.Join(f.checkout, "web", "node_modules", "react", "index.js"), []byte("react"), 0o644)
	time.Sleep(300 * time.Millisecond)
	drain(f.heard)
	os.WriteFile(filepath.Join(f.checkout, "web", "node_modules", "react", "more.js"), []byte("more"), 0o644)
	f.expectQuiet()
}

func TestAHeldEventWaitsForTheFirstPageToListen(t *testing.T) {
	hub := NewHub()
	hub.Hold(Event{Type: "slept", Root: "repo:api", Branches: []string{"old"}})
	heard, stop := hub.Listen()
	defer stop()
	select {
	case event := <-heard:
		if event.Type != "slept" || event.Root != "repo:api" {
			t.Errorf("got %+v", event)
		}
	default:
		t.Fatal("the event held while nobody listened should reach the first listener")
	}
	again, stopAgain := hub.Listen()
	defer stopAgain()
	select {
	case event := <-again:
		t.Errorf("a held event is told once, and %+v was told again", event)
	default:
	}
}

func TestAChangeAsACheckoutIsRenamedForItsNewBranchIsStillHeard(t *testing.T) {
	f := watching(t)
	var mutex sync.Mutex
	root := "repo:api:feature"
	hub := NewHub()
	heard, stop := hub.Listen()
	t.Cleanup(stop)
	watcher := Start(hub, func() Target {
		mutex.Lock()
		defer mutex.Unlock()
		return Target{Project: f.project, Checkouts: map[string]string{root: f.checkout}}
	})
	t.Cleanup(watcher.Close)
	time.Sleep(300 * time.Millisecond)
	drain(heard)

	mutex.Lock()
	root = "repo:api:aside"
	mutex.Unlock()
	gitIn(t, f.checkout, "commit", "--allow-empty", "-m", "switched back")
	hub.Refresh()

	select {
	case event := <-heard:
		if event.Type != "tree" || (event.Root != "repo:api:feature" && event.Root != "repo:api:aside") {
			t.Fatalf("want a tree event for the checkout, got %v", event)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a change made as the checkout's root was renamed was never heard")
	}
}

func watchingExtensions(t *testing.T, folders map[string]string) <-chan Event {
	t.Helper()
	hub := NewHub()
	heard, stop := hub.Listen()
	t.Cleanup(stop)
	watcher := Start(hub, func() Target { return Target{ExtensionFolders: folders} })
	t.Cleanup(watcher.Close)
	time.Sleep(300 * time.Millisecond)
	drain(heard)
	return heard
}

func expectExtension(t *testing.T, heard <-chan Event, source, name string) {
	t.Helper()
	select {
	case event := <-heard:
		if event.Type != "extension" || event.Source != source || event.Name != name {
			t.Fatalf("want an extension event for %s/%s, got %v", source, name, event)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("no event for %s/%s", source, name)
	}
}

func TestAWriteInAnExtensionNamesItsSourceAndName(t *testing.T) {
	user := t.TempDir()
	os.MkdirAll(filepath.Join(user, "hello", "src"), 0o755)
	heard := watchingExtensions(t, map[string]string{"user": user})
	for index := range 5 {
		os.WriteFile(filepath.Join(user, "hello", "src", "page.js"), []byte{byte(index)}, 0o644)
	}
	expectExtension(t, heard, "user", "hello")
	fixture{t: t, heard: heard}.expectQuiet()
}

func TestAnExtensionsFolderMadeLaterIsWatchedOnceItExists(t *testing.T) {
	user := filepath.Join(t.TempDir(), "extensions")
	heard := watchingExtensions(t, map[string]string{"user": user})
	os.MkdirAll(filepath.Join(user, "hello"), 0o755)
	time.Sleep(1500 * time.Millisecond)
	drain(heard)
	os.WriteFile(filepath.Join(user, "hello", "index.html"), []byte("hi"), 0o644)
	expectExtension(t, heard, "user", "hello")
}

func TestAnExtensionInTheProjectIsHeardAsSoonAsItsFolderIsMade(t *testing.T) {
	project := t.TempDir()
	hub := NewHub()
	heard, stop := hub.Listen()
	t.Cleanup(stop)
	watcher := Start(hub, func() Target {
		return Target{Project: project, ExtensionFolders: map[string]string{"project": filepath.Join(project, "extensions")}}
	})
	t.Cleanup(watcher.Close)
	time.Sleep(300 * time.Millisecond)
	drain(heard)
	os.MkdirAll(filepath.Join(project, "extensions", "hello"), 0o755)
	os.WriteFile(filepath.Join(project, "extensions", "hello", "index.html"), []byte("hi"), 0o644)
	for {
		select {
		case event := <-heard:
			if event.Type == "extension" {
				if event.Source != "project" || event.Name != "hello" {
					t.Fatalf("want an extension event for project/hello, got %v", event)
				}
				return
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no event for project/hello")
		}
	}
}

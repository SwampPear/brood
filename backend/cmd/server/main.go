// Command server is the brood backend.
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/api"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/connector"
	"github.com/SwampPear/brood/backend/internal/connector/github"
	"github.com/SwampPear/brood/backend/internal/extension"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const sweepEvery = 6 * time.Hour

var defaultWebOrigins = []string{"http://localhost:3000", "http://127.0.0.1:3000"}

func port() (int, error) {
	raw, ok := os.LookupEnv("BROOD_PORT")
	if !ok {
		return 0, nil
	}
	chosen, err := strconv.Atoi(raw)
	if err != nil || chosen < 1 || chosen > 65535 {
		return 0, fmt.Errorf("BROOD_PORT %q is not a port", raw)
	}
	return chosen, nil
}

func folderFromEnv(name string, fallback func() (string, error)) (string, error) {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return fallback()
	}
	if raw == "" {
		return "", fmt.Errorf("%s is set but empty", name)
	}
	return filepath.Abs(raw)
}

func connectorPollEvery() (time.Duration, error) {
	raw, ok := os.LookupEnv("BROOD_CONNECTOR_POLL_EVERY")
	if !ok {
		return automation.PollEvery, nil
	}
	every, err := time.ParseDuration(raw)
	if err != nil || every <= 0 {
		return 0, fmt.Errorf("BROOD_CONNECTOR_POLL_EVERY %q is not a duration, such as 1m", raw)
	}
	return every, nil
}

func webOrigins() []string {
	raw, ok := os.LookupEnv("BROOD_WEB_ORIGINS")
	if !ok {
		return defaultWebOrigins
	}
	return strings.FieldsFunc(raw, func(r rune) bool { return r == ',' })
}

// extensionFoldersOf is each folder of extensions to watch by its source; an empty one, brood's own when none ship or the project's when none is open, is not watched.
func extensionFoldersOf(userDataDir, builtinExtensionsDir, project string) map[string]string {
	folders := map[string]string{extension.UserSource: filepath.Join(userDataDir, extension.Folder), extension.BuiltinSource: builtinExtensionsDir}
	if project != "" {
		folders[extension.ProjectSource] = filepath.Join(project, extension.Folder)
	}
	return folders
}

func run() error {
	userDataDir, err := folderFromEnv("BROOD_USER_DATA_DIR", config.DefaultUserDataDir)
	if err != nil {
		return err
	}
	userData, err := config.EnsureUserDataDir(userDataDir)
	if err != nil {
		return err
	}
	store, err := config.Open(userData.ConfigFile)
	if err != nil {
		return err
	}
	if store.SetAside != "" {
		fmt.Fprintf(os.Stderr, "brood: %s would not parse, so it was moved to %s and this run starts from the defaults\n", store.File, store.SetAside)
	}
	workspace := app.New(store)
	if err := workspace.PrepareOpenProject(); err != nil {
		fmt.Fprintf(os.Stderr, "brood: the open project was closed: %s\n", err)
	}
	chosen, err := port()
	if err != nil {
		return err
	}
	shells := terminal.NewShells()
	defer shells.Close()
	workspace.WorkingFolders = shells.WorkingFolders
	if workspace.ClaudeStateFile, err = folderFromEnv("BROOD_CLAUDE_STATE_FILE", func() (string, error) { return "", nil }); err != nil {
		return err
	}
	if workspace.BuiltinExtensionsDir, err = folderFromEnv("BROOD_BUILTIN_EXTENSIONS_DIR", func() (string, error) { return "", nil }); err != nil {
		return err
	}
	siteDir, err := folderFromEnv("BROOD_SITE_DIR", func() (string, error) { return "", nil })
	if err != nil {
		return err
	}
	pollEvery, err := connectorPollEvery()
	if err != nil {
		return err
	}
	events := watch.NewHub()
	// The page reads the connectors again whenever it reads the automations, so one event tells it of both.
	connector.Open(userData.Dir, func() { events.Publish(watch.Event{Type: "automations"}) }, github.New(cmp.Or(os.Getenv("BROOD_GITHUB_API_URL"), github.DefaultAPIURL)))
	watcher := watch.Start(events, func() watch.Target {
		project, checkouts := workspace.Watched()
		return watch.Target{Project: project, Checkouts: checkouts, ExtensionFolders: extensionFoldersOf(userData.Dir, workspace.BuiltinExtensionsDir, project)}
	})
	defer watcher.Close()
	broker := a2a.NewBroker(a2a.Hooks{Alive: shells.Holds, NudgesOn: workspace.NudgesOn, Nudge: shells.Nudge})
	server, err := api.Start(api.Options{Port: chosen, WebOrigins: webOrigins(), SiteDir: siteDir, Workspace: workspace, Shells: shells, Broker: broker, Events: events, UserDataDir: userData.Dir})
	if err != nil {
		return err
	}
	fmt.Printf("brood backend on %s — settings in %s\n", server.URL, userData.Dir)
	// The sweep starts only once this server holds its port: a second brood, which cannot, has none of the first one's terminals to see and must not put worktrees to sleep under them.
	stopSweeping := workspace.StartSweeping(sweepEvery, func(root string, result app.SleepResult) {
		events.Hold(watch.Event{Type: "slept", Root: root, Branches: result.Slept, FreedBytes: result.FreedBytes})
	}, func(err error) {
		fmt.Fprintf(os.Stderr, "brood: putting dormant worktrees to sleep: %s\n", err)
	})
	defer stopSweeping()
	defer server.Agents.Stop()
	stopWatching := server.Automations.Watch(api.OpenProject(workspace), pollEvery, func(err error) {
		fmt.Fprintf(os.Stderr, "brood: running automations: %s\n", err)
	})
	defer stopWatching()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	// A second signal ends the process at once, rather than waiting on a sweep that is stuck.
	signal.Stop(stop)
	return server.Close(context.Background())
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
}

package tests

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// The origin of the one site the tests let reach brood.
const site = "http://127.0.0.1:3000"

// Starts a fresh API on the local port, with its data in the folder, and returns its address.
func startAPI(t *testing.T, folder string) string {
	t.Helper()
	return startAPIFor(t, folder, listeners.LocalUser)
}

// Starts a fresh API whose every request is from the user named so, with its data in the folder, and returns its address.
func startAPIAs(t *testing.T, folder, name string) string {
	t.Helper()
	return startAPIFor(t, folder, func(net.Conn) users.User { return users.User{Name: name} })
}

// Starts a fresh API that takes each connection's user from userOf, with its data in the folder, and returns its address.
func startAPIFor(t *testing.T, folder string, userOf func(net.Conn) users.User) string {
	t.Helper()
	opened, err := state.Open(filepath.Join(folder, state.ConfigFileName))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(nil)
	brood := app.New(auth.UsersFile(filepath.Join(folder, "users")), opened, filepath.Join(folder, "extensions"), filepath.Join(folder, models.SettingsFileName), "http://"+server.Listener.Addr().String())
	_ = brood.WatchOpenProject() // as serve does, which goes on without the watch
	server.Config = api.Server(brood, userOf, []string{site}, "")
	server.Start()
	t.Cleanup(server.Close)
	t.Cleanup(brood.Close)
	return server.URL
}

// Asks a fresh API on the local port for its status.
func getStatus(t *testing.T) app.Status {
	t.Helper()
	response, err := http.Get(startAPI(t, t.TempDir()) + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status answered %s", response.Status)
	}
	var status app.Status
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// Checks status reports brood's version.
func TestStatusGivesTheVersion(t *testing.T) {
	if version := getStatus(t).Version; version != app.Version {
		t.Fatalf("version is %q, want %q", version, app.Version)
	}
}

// Checks a request on the local port is from the user logged in on this machine.
func TestTheUserOnThePortIsTheLogin(t *testing.T) {
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	if name := getStatus(t).User; name != account.Username {
		t.Fatalf("user is %q, want %q", name, account.Username)
	}
}

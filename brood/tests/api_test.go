// Tests of the api served in-process: the status route and the user it reports on the local port.

package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/auth"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// Asks a fresh API on the local port for its status.
func getStatus(t *testing.T) app.Status {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	server.Config = api.Server(app.New(auth.UsersFile(filepath.Join(t.TempDir(), "users"))), listeners.LocalUser)
	server.Start()
	defer server.Close()
	response, err := http.Get(server.URL + "/api/status")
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

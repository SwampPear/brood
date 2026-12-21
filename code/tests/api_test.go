package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/user"
	"testing"

	"github.com/SwampPear/brood/code/api"
	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/transport"
)

// getStatus asks a fresh API on the local port for its status.
func getStatus(t *testing.T) app.Status {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	server.Config = api.Server(app.New(), transport.OwnerOfEveryConnection)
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

// TestStatusGivesTheVersion checks status reports brood's version.
func TestStatusGivesTheVersion(t *testing.T) {
	if version := getStatus(t).Version; version != app.Version {
		t.Fatalf("version is %q, want %q", version, app.Version)
	}
}

// TestStatusOnThePortIsTheOwner checks a caller on the local port is the owner, named by their login.
func TestStatusOnThePortIsTheOwner(t *testing.T) {
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	status := getStatus(t)
	if !status.CallerIsOwner || status.Caller != account.Username {
		t.Fatalf("caller is %q (owner: %v), want %q as the owner", status.Caller, status.CallerIsOwner, account.Username)
	}
}

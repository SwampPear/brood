package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/interfaces/httpapi"
)

func getStatus(t *testing.T) app.Status {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	server.Config = httpapi.Server(app.New(), httpapi.OwnerOfEveryConnection)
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

func TestStatusGivesTheVersion(t *testing.T) {
	if version := getStatus(t).Version; version != app.Version {
		t.Fatalf("version is %q, want %q", version, app.Version)
	}
}

func TestStatusOnThePortIsTheOwner(t *testing.T) {
	if caller := getStatus(t).Caller; caller != "owner" {
		t.Fatalf("caller is %q, want owner", caller)
	}
}

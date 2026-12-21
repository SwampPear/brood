// Tests of the command line through the built binary: serve answering on its port, and usage errors.

package tests

import (
	"net/http"
	"strings"
	"testing"
)

// Checks brood serve answers the api on its port.
func TestServeAnswersOnItsPort(t *testing.T) {
	port := freePort(t)
	var response *http.Response
	startBrood(t, func() bool {
		var err error
		response, err = http.Get("http://127.0.0.1:" + port + "/api/status")
		return err == nil
	}, "serve", "--port", port, "--data", t.TempDir())
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("brood serve answered %s", response.Status)
	}
}

// Checks an unknown command fails with the usage.
func TestAnUnknownCommandPrintsUsage(t *testing.T) {
	output := brood(t, "", "fly")
	if output.succeeded || !strings.Contains(output.stderr, "Usage: brood") {
		t.Fatalf("brood fly printed %q", output.stderr)
	}
}

package tests

import (
	"strings"
	"testing"

	"github.com/SwampPear/brood/code/app"
)

func TestStatusReachesARunningBrood(t *testing.T) {
	port := freePort(t)
	startBrood(t, func() bool { return brood(t, "", "status", "--port", port).succeeded }, "serve", "--port", port)

	status := brood(t, "", "status", "--port", port)
	if !status.succeeded || !strings.HasPrefix(status.stdout, app.Version+" up ") {
		t.Fatalf("status printed %q, %q", status.stdout, status.stderr)
	}
}

func TestStatusSaysHowToStartBroodWhenItIsNotRunning(t *testing.T) {
	status := brood(t, "", "status", "--port", freePort(t))
	if status.succeeded || !strings.Contains(status.stderr, "start it with `brood serve`") {
		t.Fatalf("status printed %q", status.stderr)
	}
}

func TestAnUnknownCommandPrintsUsage(t *testing.T) {
	output := brood(t, "", "fly")
	if output.succeeded || !strings.Contains(output.stderr, "Usage: brood") {
		t.Fatalf("brood fly printed %q", output.stderr)
	}
}

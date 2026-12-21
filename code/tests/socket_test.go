package tests

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const statusRequest = "GET /api/status HTTP/1.1\r\nHost: brood\r\nConnection: close\r\n\r\n"

// serveOnSocket starts brood on a socket in a fresh folder and returns its path.
func serveOnSocket(t *testing.T) string {
	t.Helper()
	directory, err := os.MkdirTemp("", "brood")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	socket := filepath.Join(directory, "brood.sock")
	startBrood(t, func() bool {
		connection, err := net.Dial("unix", socket)
		if err == nil {
			_ = connection.Close()
		}
		return err == nil
	}, "serve", "--socket", socket)
	return socket
}

// TestTheBridgeReachesBroodAsTheNamedCaller checks a bridged request is answered as the --as caller.
func TestTheBridgeReachesBroodAsTheNamedCaller(t *testing.T) {
	socket := serveOnSocket(t)
	output := brood(t, statusRequest, "bridge", "--as", "alice", "--socket", socket)
	if !output.succeeded {
		t.Fatalf("bridge failed: %s", output.stderr)
	}
	if !strings.HasPrefix(output.stdout, "HTTP/1.1 200") || !strings.Contains(output.stdout, `"caller":"alice"`) {
		t.Fatalf("bridge answered %q", output.stdout)
	}
}

// TestTheBridgeRefusesANameThatIsNotACallerName checks the bridge refuses an invalid name.
func TestTheBridgeRefusesANameThatIsNotACallerName(t *testing.T) {
	socket := serveOnSocket(t)
	output := brood(t, statusRequest, "bridge", "--as", "alice bob", "--socket", socket)
	if output.succeeded || !strings.Contains(output.stderr, "is not a caller name") {
		t.Fatalf("bridge printed %q", output.stderr)
	}
}

// TestBroodDropsAConnectionThatDoesNotSayWhoIsCalling checks brood answers nothing without an introduction.
func TestBroodDropsAConnectionThatDoesNotSayWhoIsCalling(t *testing.T) {
	socket := serveOnSocket(t)
	connection, err := net.Dial("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if _, err := io.WriteString(connection, statusRequest); err != nil {
		t.Fatal(err)
	}
	response, _ := io.ReadAll(connection)
	if len(response) != 0 {
		t.Fatalf("brood answered %q", response)
	}
}

// TestOnlyTheAccountRunningBroodCanUseTheSocket checks the socket's mode is 600.
func TestOnlyTheAccountRunningBroodCanUseTheSocket(t *testing.T) {
	info, err := os.Stat(serveOnSocket(t))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("the socket's mode is %o, want 600", mode)
	}
}

// TestASecondBroodWillNotTakeASocketInUse checks serve refuses a socket another brood serves on.
func TestASecondBroodWillNotTakeASocketInUse(t *testing.T) {
	socket := serveOnSocket(t)
	output := brood(t, "", "serve", "--socket", socket)
	if output.succeeded || !strings.Contains(output.stderr, "already serving") {
		t.Fatalf("a second serve printed %q", output.stderr)
	}
}

// TestABridgedCallerNamedOwnerIsNotTheOwner checks a bridge cannot become the owner by its name.
func TestABridgedCallerNamedOwnerIsNotTheOwner(t *testing.T) {
	socket := serveOnSocket(t)
	output := brood(t, statusRequest, "bridge", "--as", "owner", "--socket", socket)
	if !output.succeeded {
		t.Fatalf("bridge failed: %s", output.stderr)
	}
	if !strings.Contains(output.stdout, `"caller":"owner","caller_is_owner":false`) {
		t.Fatalf("bridge answered %q", output.stdout)
	}
}

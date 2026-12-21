// What the tests share: building the brood binary once, running it, starting a server, and finding a free port.

package tests

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var binary string

// Builds the brood binary the tests run.
func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "brood-test")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(directory, "brood")
	if output, err := exec.Command("go", "build", "-o", binary, "..").CombinedOutput(); err != nil {
		panic(fmt.Sprintf("could not build brood: %v\n%s", err, output))
	}
	code := m.Run()
	_ = os.RemoveAll(directory)
	os.Exit(code)
}

// What a run of the brood binary printed and whether it succeeded.
type result struct {
	succeeded bool
	stdout    string
	stderr    string
}

// Runs the binary with the arguments and stdin, and returns what it printed.
func brood(t *testing.T, stdin string, arguments ...string) result {
	t.Helper()
	command := exec.Command(binary, arguments...)
	command.Stdin = strings.NewReader(stdin)
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	return result{succeeded: err == nil, stdout: strings.TrimSpace(stdout.String()), stderr: stderr.String()}
}

// Starts a brood server that stops when the test ends, and waits until ready says it answers.
func startBrood(t *testing.T, ready func() bool, arguments ...string) {
	t.Helper()
	server := exec.Command(binary, arguments...)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	for range 100 {
		if ready() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("brood %v did not start", arguments)
}

// Returns a local port nothing is listening on.
func freePort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
}

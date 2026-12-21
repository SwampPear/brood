package tests

import (
	"fmt"
	"io"
	"net"
	"net/http"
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

// Gives the test a home of its own, so the binary it runs keeps its data folder there and not in the person's.
func useOwnHome(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
}

// Sends the JSON body, and returns the status code and what brood answered.
func send(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(answer)
}

// Runs the binary with the arguments and stdin, in a home of the test's own, and returns what it printed.
func brood(t *testing.T, stdin string, arguments ...string) result {
	t.Helper()
	useOwnHome(t)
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

// Starts a brood server that stops when the test ends, waits until ready says it answers, and returns its process. Its data folder is in a home of the test's own.
func startBrood(t *testing.T, ready func() bool, arguments ...string) *exec.Cmd {
	t.Helper()
	useOwnHome(t)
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
			return server
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("brood %v did not start", arguments)
	return nil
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

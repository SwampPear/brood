package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// How long the web interface has to stop when asked, before it is killed.
const webStopPatience = 5 * time.Second

// How long the web interface has to answer once started.
const webStartPatience = 2 * time.Minute

// Starts the frontend on an available port, told where the api is, and waits until it answers, or the context ends.
func startWeb(ctx context.Context, apiURL string, stdout io.Writer) (*exec.Cmd, <-chan error, string, error) {
	folder, err := webFolder()
	if err != nil {
		return nil, nil, "", err
	}
	port, err := availablePort()
	if err != nil {
		return nil, nil, "", err
	}
	if _, err := os.Stat(filepath.Join(folder, "node_modules")); errors.Is(err, os.ErrNotExist) {
		install := exec.CommandContext(ctx, "npm", "install", "--silent")
		install.Dir, install.Stdout, install.Stderr = folder, stdout, stdout
		if err := install.Run(); err != nil {
			return nil, nil, "", fmt.Errorf("brood could not install the web interface packages: %w", err)
		}
	} else if err != nil {
		return nil, nil, "", err
	}

	command := exec.Command("npm", "run", "--silent", "dev")
	command.Dir = folder
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // a group of its own, since npm starts the server as a child that outlives it
	command.Env = withEnvironment(os.Environ(), "PORT", strconv.Itoa(port), "NEXT_PUBLIC_API_URL", apiURL)
	command.Stdout, command.Stderr = stdout, stdout
	if err := command.Start(); err != nil {
		return nil, nil, "", fmt.Errorf("brood could not start the web interface: %w", err)
	}
	ended := make(chan error, 1)
	go func() {
		ended <- command.Wait()
		close(ended)
	}()
	url := "http://127.0.0.1:" + strconv.Itoa(port)
	if err := waitForWeb(ctx, url, ended); err != nil {
		stopWeb(command, ended)
		return nil, nil, "", err
	}

	return command, ended, url, nil
}

// Returns the frontend folder in the checkout this binary came from.
func webFolder() (string, error) {
	if folder := os.Getenv("BROOD_WEB_DIR"); hasWebPackage(folder) {
		return folder, nil
	}

	if _, source, _, ok := runtime.Caller(0); ok {
		folder := filepath.Clean(filepath.Join(filepath.Dir(source), "../../../frontend"))
		if hasWebPackage(folder) {
			return folder, nil
		}
	}

	folder, err := os.Getwd()
	if err == nil {
		for {
			candidate := filepath.Join(folder, "frontend")
			if hasWebPackage(candidate) {
				return candidate, nil
			}
			parent := filepath.Dir(folder)
			if parent == folder {
				break
			}
			folder = parent
		}
	}

	return "", errors.New("brood could not find the frontend folder in its checkout")
}

// Reports whether a folder holds the frontend package file.
func hasWebPackage(folder string) bool {
	info, err := os.Stat(filepath.Join(folder, "package.json"))
	return err == nil && !info.IsDir()
}

// Returns an available local port.
func availablePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()

	return listener.Addr().(*net.TCPAddr).Port, nil
}

// Waits for the web interface to answer, its process to end, or the context to.
func waitForWeb(ctx context.Context, url string, ended <-chan error) error {
	waiting, stop := context.WithTimeout(ctx, webStartPatience)
	defer stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case err := <-ended:
			if err == nil {
				return errors.New("brood's web interface stopped before it answered")
			}
			return fmt.Errorf("brood's web interface stopped before it answered: %w", err)
		case <-waiting.Done():
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.New("brood's web interface did not answer within two minutes")
		case <-ticker.C:
			if webAnswers(waiting, url) {
				return nil
			}
		}
	}
}

// Reports whether the web interface answers without a server error, giving up when the context ends.
func webAnswers(ctx context.Context, url string) bool {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false
	}
	_ = response.Body.Close()

	return response.StatusCode < http.StatusInternalServerError
}

// Stops the web interface with every process it started, even once npm itself has ended, and waits for them to be gone.
func stopWeb(command *exec.Cmd, ended <-chan error) {
	if command == nil || command.Process == nil {
		return
	}

	// ask the group to stop, and see it go
	group := -command.Process.Pid
	_ = syscall.Kill(group, syscall.SIGTERM)
	for deadline := time.Now().Add(webStopPatience); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(group, 0), syscall.ESRCH) {
			<-ended
			return
		}
	}

	// kill what would not
	_ = syscall.Kill(group, syscall.SIGKILL)
	<-ended
}

// Replaces the named values in an environment with these keys and values.
func withEnvironment(environment []string, pairs ...string) []string {
	for i := 0; i+1 < len(pairs); i += 2 {
		prefix := pairs[i] + "="
		environment = removeEnvironment(environment, prefix)
		environment = append(environment, prefix+pairs[i+1])
	}

	return environment
}

// Removes an environment value with this key.
func removeEnvironment(environment []string, prefix string) []string {
	kept := environment[:0]
	for _, one := range environment {
		if !strings.HasPrefix(one, prefix) {
			kept = append(kept, one)
		}
	}

	return kept
}

package cli

import (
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
	"time"
)

// Starts the frontend on an available port, told where the api is, and waits until it answers.
func startWeb(apiURL string, stdout io.Writer) (*exec.Cmd, <-chan error, string, error) {
	folder, err := webFolder()
	if err != nil {
		return nil, nil, "", err
	}
	port, err := availablePort()
	if err != nil {
		return nil, nil, "", err
	}
	if _, err := os.Stat(filepath.Join(folder, "node_modules")); errors.Is(err, os.ErrNotExist) {
		install := exec.Command("npm", "install", "--silent")
		install.Dir, install.Stdout, install.Stderr = folder, stdout, stdout
		if err := install.Run(); err != nil {
			return nil, nil, "", fmt.Errorf("brood could not install the web interface packages: %w", err)
		}
	} else if err != nil {
		return nil, nil, "", err
	}

	command := exec.Command("npm", "run", "--silent", "dev")
	command.Dir = folder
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
	if err := waitForWeb(url, ended); err != nil {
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

// Waits for the web interface to answer, or its process to end.
func waitForWeb(url string, ended <-chan error) error {
	deadline := time.NewTimer(2 * time.Minute)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case err := <-ended:
			if err == nil {
				return errors.New("brood's web interface stopped before it answered")
			}
			return fmt.Errorf("brood's web interface stopped before it answered: %w", err)
		case <-deadline.C:
			return errors.New("brood's web interface did not answer within two minutes")
		case <-ticker.C:
			response, err := http.Get(url)
			if err != nil {
				continue
			}
			_ = response.Body.Close()
			if response.StatusCode < http.StatusInternalServerError {
				return nil
			}
		}
	}
}

// Stops the web interface, and waits for its process to end.
func stopWeb(command *exec.Cmd, ended <-chan error) {
	if command == nil || command.Process == nil {
		return
	}
	_ = command.Process.Kill()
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

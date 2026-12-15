// Command brood runs the backend and the site together and shows the site's link.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/SwampPear/brood/cli/internal/launch"
	"github.com/SwampPear/brood/cli/internal/screen"
)

var repoRoot string

const startupTimeout = 3 * time.Minute

func run() error {
	if repoRoot == "" {
		return errors.New("this binary does not know where the brood repo is: install it with make install from cli/")
	}
	log, err := os.CreateTemp("", "brood-*.log")
	if err != nil {
		return err
	}
	defer log.Close()
	fmt.Print(screen.Starting())

	install := exec.Command("make", "frontend/node_modules", "builtin-extensions")
	install.Dir = repoRoot
	install.Stdout = log
	install.Stderr = log
	if err := install.Run(); err != nil {
		return failed(log.Name(), fmt.Errorf("installing the site's packages and building brood's own extensions failed: %w", err))
	}

	apiPort, err := launch.FreePort()
	if err != nil {
		return err
	}
	webPort, err := launch.FreePort()
	if err != nil {
		return err
	}
	siteURL := fmt.Sprintf("http://127.0.0.1:%d", webPort)
	backendURL := fmt.Sprintf("http://127.0.0.1:%d", apiPort)

	backend, err := launch.Start("backend", filepath.Join(repoRoot, "backend"), append(os.Environ(),
		fmt.Sprintf("BROOD_PORT=%d", apiPort),
		fmt.Sprintf("BROOD_WEB_ORIGINS=%s,http://localhost:%d", siteURL, webPort),
		"BROOD_BUILTIN_EXTENSIONS_DIR="+filepath.Join(repoRoot, "extensions", "dist"),
	), log, "go", "run", "./cmd/server")
	if err != nil {
		return err
	}
	defer backend.Stop()
	site, err := launch.Start("site", filepath.Join(repoRoot, "frontend"), append(os.Environ(),
		fmt.Sprintf("PORT=%d", webPort),
		"NEXT_PUBLIC_API_URL="+backendURL,
	), log, "npm", "run", "--silent", "dev")
	if err != nil {
		return err
	}
	defer site.Stop()

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	ready := make(chan error, 1)
	go func() {
		waiting, cancelWaiting := context.WithTimeout(stop, startupTimeout)
		defer cancelWaiting()
		if err := launch.WaitUntilAnswers(waiting, backendURL+"/api/health"); err != nil {
			ready <- err
			return
		}
		ready <- launch.WaitUntilAnswers(waiting, siteURL)
	}()

	for {
		select {
		case err := <-ready:
			if stop.Err() != nil {
				return nil
			}
			if err != nil {
				return failed(log.Name(), err)
			}
			fmt.Print(screen.Ready(siteURL))
		case err := <-backend.Exited():
			return failed(log.Name(), fmt.Errorf("the backend stopped: %v", err))
		case err := <-site.Exited():
			return failed(log.Name(), fmt.Errorf("the site stopped: %v", err))
		case <-stop.Done():
			return nil
		}
	}
}

func failed(logFile string, cause error) error {
	if text, err := os.ReadFile(logFile); err == nil {
		lines := strings.Split(strings.TrimRight(string(text), "\n"), "\n")
		fmt.Fprintln(os.Stderr, strings.Join(lines[max(0, len(lines)-40):], "\n"))
	}
	return fmt.Errorf("%w (the whole log is in %s)", cause, logFile)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
}

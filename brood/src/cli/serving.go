package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// Serves the api on every listener until one fails or brood is interrupted, then stops the rest, closes brood and the web interface, and returns the first error.
func serveAll(brood *app.App, listeners []listeners.Listener, origins []string, web *exec.Cmd, webEnded <-chan error) error {
	// stop on an interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// close brood when the serving is to stop, or a page still listening for events would hold it open
	closed := make(chan struct{})
	go func() {
		<-ctx.Done()
		brood.Close()
		close(closed)
	}()

	// serve the api on each listener
	results := make(chan error, len(listeners))
	for _, listener := range listeners {
		go func() {
			results <- httpserver.Serve(ctx, listener, api.Server(brood, listener.UserOf, origins, ""))
		}()
	}

	// wait for them all, stopping the rest when one fails
	var first error
	serving := len(listeners)
	webRunning := web != nil
	for serving > 0 {
		select {
		case err := <-results:
			serving--
			if err != nil && first == nil {
				first = err
				stop()
			}
		case err := <-webEnded:
			webRunning = false
			webEnded = nil
			if first == nil {
				if err == nil {
					first = errors.New("brood's web interface stopped")
				} else {
					first = fmt.Errorf("brood's web interface stopped: %w", err)
				}
				stop()
			}
		}
	}

	// wait for brood to close, or a shell would be left running
	stop()
	<-closed
	if webRunning {
		stopWeb(web, webEnded)
	}

	return first
}

// Closes every listener after startup has failed.
func closeListeners(listeners []listeners.Listener) {
	for _, listener := range listeners {
		_ = listener.Close()
	}
}

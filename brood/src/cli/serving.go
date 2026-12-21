package cli

import (
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// Serves the api on every listener until one fails or the context ends, which an interrupt does, then stops the rest, closes brood and the web interface, and returns the first error.
func serveAll(interrupted context.Context, brood *app.App, listeners []listeners.Listener, origins []string, web *exec.Cmd, webEnded <-chan error) error {
	ctx, stop := context.WithCancel(interrupted)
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
	webFailed := webEnded
	for serving > 0 {
		select {
		case err := <-results:
			serving--
			if err != nil && first == nil {
				first = err
				stop()
			}
		case err := <-webFailed:
			webFailed = nil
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

	// stop the web interface, and wait for brood to close, or a shell would be left running
	stop()
	stopWeb(web, webEnded)
	<-closed

	return first
}

// Closes every listener after startup has failed.
func closeListeners(listeners []listeners.Listener) {
	for _, listener := range listeners {
		_ = listener.Close()
	}
}

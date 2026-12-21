package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/SwampPear/brood/brood/src/api"
	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// The data folder's name in the user config folder, and the names of the files brood keeps in it.
const (
	dataFolderName = "brood"
	usersFileName  = "users"
	hostKeyName    = "ssh_host_ed25519_key"
	extensionsName = "extensions"
)

// Runs brood on the local port, and over SSH with --ssh, until interrupted or one of them fails.
func serve(arguments []string, stdout io.Writer) error {
	// read flags, reporting errors without printing Go's default usage
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", listeners.DefaultPort, "")
	sshAddress := flags.String("ssh", "", "")
	origins := flags.String("origins", "", "")
	site := flags.String("site", "", "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	pages, err := pagesOf(*origins, *site, *port)
	if err != nil {
		return err
	}

	// find the users file and host key
	folder, err := dataFolder()
	if err != nil {
		return err
	}
	usersFile := auth.UsersFile(filepath.Join(folder, usersFileName))
	hostKeyPath := filepath.Join(folder, hostKeyName)

	// open the state
	broodState, err := openState(folder, stdout)
	if err != nil {
		return err
	}

	// listen
	url := "http://" + listeners.PortAddress(*port)
	listeners, err := listen(*port, *sshAddress, hostKeyPath, usersFile, stdout)
	if err != nil {
		return err
	}

	// watch the open project, without which brood still serves
	brood := app.New(usersFile, broodState, filepath.Join(folder, extensionsName), filepath.Join(folder, models.SettingsFileName), url)
	if err := brood.WatchOpenProject(); err != nil {
		fmt.Fprintf(stdout, "brood could not watch the open project, so its pages will not hear of changes there: %v\n", err)
	}

	return serveAll(brood, listeners, pages, *site)
}

// Returns the origins whose pages brood answers: those in the comma separated list, and brood's own under both names of this machine when it serves the site in the folder, which must hold a built one.
func pagesOf(list, siteFolder string, port int) ([]string, error) {
	origins := originsIn(list)
	if siteFolder == "" {
		return origins, nil
	}
	if info, err := os.Stat(filepath.Join(siteFolder, httpserver.SiteHomePage)); err != nil || info.IsDir() {
		return nil, fmt.Errorf("--site %s holds no built site: it has no %s", siteFolder, httpserver.SiteHomePage)
	}

	return append(origins, "http://"+listeners.PortAddress(port), fmt.Sprintf("http://localhost:%d", port)), nil
}

// Opens brood's state in the folder, and says so when it had to move a config file it could not read aside.
func openState(folder string, stdout io.Writer) (*state.State, error) {
	opened, err := state.Open(filepath.Join(folder, state.ConfigFileName))
	if err != nil {
		return nil, fmt.Errorf("brood could not read its config: %w", err)
	}
	if opened.SetAside != "" {
		fmt.Fprintf(stdout, "brood could not read its config, so it starts on the defaults: the old file is now %s\n", opened.SetAside)
	}

	return opened, nil
}

// Returns the folder for the users file, host key and config, which is brood in the user config folder, creating it if needed.
func dataFolder() (string, error) {
	// find it
	config, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("brood could not find a folder for its data: %w", err)
	}
	folder := filepath.Join(config, dataFolderName)

	// create it
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}

	return folder, nil
}

// Listens on the local port, and for SSH at the address when there is one, and says where.
func listen(port int, sshAddress, hostKeyPath string, usersFile auth.UsersFile, stdout io.Writer) ([]listeners.Listener, error) {
	// listen on the local port
	local, err := listeners.OnPort(port)
	if err != nil {
		return nil, fmt.Errorf("brood could not serve on %s: %w", listeners.PortAddress(port), err)
	}
	fmt.Fprintf(stdout, "brood is listening on http://%s\n", listeners.PortAddress(port))
	if sshAddress == "" {
		return []listeners.Listener{local}, nil
	}

	// listen for SSH too
	remote, err := listeners.OnSSH(sshAddress, hostKeyPath, usersFile)
	if err != nil {
		_ = local.Close()
		return nil, fmt.Errorf("brood could not serve SSH on %s: %w", sshAddress, err)
	}
	fmt.Fprintf(stdout, "brood is listening for SSH on %s\n", sshAddress)

	return []listeners.Listener{local, remote}, nil
}

// Returns the origins in a comma separated list.
func originsIn(list string) []string {
	var origins []string
	for _, origin := range strings.Split(list, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}

	return origins
}

// Serves the api on every listener until one fails or brood is interrupted, then stops the rest, closes brood and returns the first error.
func serveAll(brood *app.App, listeners []listeners.Listener, origins []string, siteFolder string) error {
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
			results <- httpserver.Serve(ctx, listener, api.Server(brood, listener.UserOf, origins, siteFolder))
		}()
	}

	// wait for them all, stopping the rest when one fails
	var first error
	for range listeners {
		if err := <-results; err != nil && first == nil {
			first = err
			stop()
		}
	}

	// wait for brood to close, or a shell would be left running
	stop()
	<-closed

	return first
}

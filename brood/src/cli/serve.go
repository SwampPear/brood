package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/auth"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/listeners"
)

// The data folder's name in the user config folder, and the names of the files brood keeps in it.
const (
	dataFolderName = "brood"
	usersFileName  = "users"
	hostKeyName    = "ssh_host_ed25519_key"
	extensionsName = "extensions"
)

// Runs brood's api and, unless it is headless, its web interface on an available port, until interrupted or one of them fails.
func serve(arguments []string, headless bool, stdout io.Writer) error {
	// read flags, reporting errors without printing Go's default usage
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", 0, "")
	sshAddress := flags.String("ssh", "", "")
	origins := flags.String("origins", "", "")
	headlessFlag := flags.Bool("headless", false, "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	headless = headless || *headlessFlag

	// stop on an interrupt, from before the web interface starts, or one that comes as it does would leave it running
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
	ways, apiPort, err := listen(*port, *sshAddress, hostKeyPath, usersFile, stdout)
	if err != nil {
		return err
	}
	url := "http://" + listeners.PortAddress(apiPort)

	// watch the open project, without which brood still serves
	brood := app.New(usersFile, broodState, filepath.Join(folder, extensionsName), filepath.Join(folder, models.SettingsFileName), url)
	if err := brood.WatchOpenProject(); err != nil {
		fmt.Fprintf(stdout, "brood could not watch the open project, so its pages will not hear of changes there: %v\n", err)
	}

	allowed := originsIn(*origins)
	var web *exec.Cmd
	var webEnded <-chan error
	if !headless {
		web, webEnded, url, err = startWeb(ctx, url, stdout)
		if err != nil {
			brood.Close()
			closeListeners(ways)
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		allowed = append(allowed, url, strings.Replace(url, "127.0.0.1", "localhost", 1))
		fmt.Fprintf(stdout, "brood's web interface is at %s\n", url)
	}

	return serveAll(ctx, brood, ways, allowed, web, webEnded)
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
	if folder := os.Getenv("BROOD_USER_DATA_DIR"); folder != "" {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return "", err
		}
		return folder, nil
	}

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
func listen(port int, sshAddress, hostKeyPath string, usersFile auth.UsersFile, stdout io.Writer) ([]listeners.Listener, int, error) {
	// listen on the local port
	local, err := listeners.OnPort(port)
	if err != nil {
		return nil, 0, fmt.Errorf("brood could not serve on %s: %w", listeners.PortAddress(port), err)
	}
	actualPort := local.Addr().(*net.TCPAddr).Port
	fmt.Fprintf(stdout, "brood's api is at http://%s\n", listeners.PortAddress(actualPort))
	if sshAddress == "" {
		return []listeners.Listener{local}, actualPort, nil
	}

	// listen for SSH too
	remote, err := listeners.OnSSH(sshAddress, hostKeyPath, usersFile)
	if err != nil {
		_ = local.Close()
		return nil, 0, fmt.Errorf("brood could not serve SSH on %s: %w", sshAddress, err)
	}
	fmt.Fprintf(stdout, "brood is listening for SSH on %s\n", sshAddress)

	return []listeners.Listener{local, remote}, actualPort, nil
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

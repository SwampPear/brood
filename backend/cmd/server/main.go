// Command server is the brood backend.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/SwampPear/brood/backend/internal/api"
	"github.com/SwampPear/brood/backend/internal/settings"
)

func port() (int, error) {
	raw, ok := os.LookupEnv("BROOD_PORT")
	if !ok {
		return 0, nil
	}
	chosen, err := strconv.Atoi(raw)
	if err != nil || chosen < 1 || chosen > 65535 {
		return 0, fmt.Errorf("BROOD_PORT %q is not a port", raw)
	}
	return chosen, nil
}

func userDataDirRoot() (string, error) {
	raw, ok := os.LookupEnv("BROOD_USER_DATA_DIR")
	if !ok {
		return settings.DefaultUserDataDirRoot()
	}
	if raw == "" {
		return "", fmt.Errorf("BROOD_USER_DATA_DIR is set but empty")
	}
	return raw, nil
}

func main() {
	root, err := userDataDirRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
	userData, err := settings.Ensure(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
	fmt.Printf("brood settings in %s\n", userData.Root)

	chosen, err := port()
	if err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
	server, err := api.Start(api.Options{Port: chosen})
	if err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
	fmt.Printf("brood backend on %s\n", server.URL)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	if err := server.Close(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "brood:", err)
		os.Exit(1)
	}
}

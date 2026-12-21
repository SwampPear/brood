package app

var Version = "0.3.3"

// An instance of brood.
type App struct {
	Version string
}

// Spawns a brood instance.
func New() *App {
	return &App{Version: Version}
}

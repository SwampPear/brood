package app

import (
	"time"

	"github.com/SwampPear/brood/code/auth"
)

var Version = "0.1.0"

type Status struct {
	Version       string `json:"version"`
	UptimeSeconds uint64 `json:"uptime_seconds"`
	Caller        string `json:"caller"`
}

type App struct {
	startedAt time.Time
}

func New() *App {
	return &App{startedAt: time.Now()}
}

func (a *App) Status(caller auth.Caller) Status {
	return Status{
		Version:       Version,
		UptimeSeconds: uint64(time.Since(a.startedAt).Seconds()),
		Caller:        caller.Name(),
	}
}

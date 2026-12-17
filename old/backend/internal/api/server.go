package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const DefaultPort = 4242

type Options struct {
	Port        int
	WebOrigins  []string
	SiteDir     string
	Workspace   *app.Workspace
	Shells      *terminal.Shells
	Broker      *a2a.Broker
	Events      *watch.Hub
	UserDataDir string
}

type Server struct {
	URL         string
	Agents      *agent.Runner
	Automations *automation.Runner
	http        *http.Server
}

func Start(options Options) (*Server, error) {
	port := options.Port
	if port == 0 {
		port = DefaultPort
	}
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	PublishTerminalStates(options.Shells, options.Events)
	requests, cancelRequests := context.WithCancel(context.Background())
	url := "http://" + listener.Addr().String()
	agents := NewAgents(options.Workspace, options.Shells, options.Broker, options.Events, url)
	automations := NewAutomations(agents, options.Events, options.UserDataDir)
	webOrigins := options.WebOrigins
	if options.SiteDir != "" {
		webOrigins = append(slices.Clone(webOrigins), url, fmt.Sprintf("http://localhost:%d", listener.Addr().(*net.TCPAddr).Port))
	}
	handler := Routes(options.Workspace, options.Shells, options.Events, options.Broker, agents, automations, webOrigins, options.UserDataDir)
	if options.SiteDir != "" {
		handler = ServingSite(options.SiteDir, handler)
	}
	server := &Server{
		URL:         url,
		Agents:      agents,
		Automations: automations,
		http: &http.Server{
			Handler:     handler,
			BaseContext: func(net.Listener) context.Context { return requests },
		},
	}
	// Shutting down cancels every request still open, so one waiting on a folder dialog nobody answers cannot hold the server up.
	server.http.RegisterOnShutdown(cancelRequests)
	go func() {
		if err := server.http.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()
	return server, nil
}

func (server *Server) Close(ctx context.Context) error {
	return server.http.Shutdown(ctx)
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/procedure"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const DefaultPort = 4242

type Options struct {
	Port       int
	WebOrigins []string
	SiteDir    string
	Workspace  *app.Workspace
	Shells     *terminal.Shells
	Broker     *a2a.Broker
	Events     *watch.Hub
}

type Server struct {
	URL         string
	Automations *automation.Runner
	Procedures  *procedure.Runner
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
	automations := NewAutomations(options.Workspace, options.Shells, options.Broker, options.Events, url)
	procedures := NewProcedures(automations, options.Events)
	webOrigins := options.WebOrigins
	if options.SiteDir != "" {
		webOrigins = append(slices.Clone(webOrigins), url, fmt.Sprintf("http://localhost:%d", listener.Addr().(*net.TCPAddr).Port))
	}
	handler := Routes(options.Workspace, options.Shells, options.Events, options.Broker, automations, procedures, webOrigins)
	if options.SiteDir != "" {
		handler = ServingSite(options.SiteDir, handler)
	}
	server := &Server{
		URL:         url,
		Automations: automations,
		Procedures:  procedures,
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

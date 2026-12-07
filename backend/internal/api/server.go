package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
)

const DefaultPort = 4242

type Options struct {
	Port int
}

type Server struct {
	URL  string
	http *http.Server
}

func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		fmt.Fprint(writer, `{"ok":true}`)
	})
	return mux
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
	server := &Server{
		URL:  "http://" + listener.Addr().String(),
		http: &http.Server{Handler: Routes()},
	}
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

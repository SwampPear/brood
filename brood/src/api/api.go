package api

import (
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// Returns brood's api server.
func Server(a *app.App, userOf func(net.Conn) users.User) *http.Server {
	routes := http.NewServeMux()

	// routes
	routes.Handle("GET /api/status", httpserver.JSON(a.Status))
	routes.Handle("GET /api/config", httpserver.JSON(a.Config))
	routes.Handle("POST /api/users", httpserver.JSON(a.AddUser))
	routes.Handle("DELETE /api/users", httpserver.JSON(a.RemoveUser))

	return httpserver.Server(routes, userOf)
}

package api

import (
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/users"
	"github.com/SwampPear/brood/brood/src/utils/httpserver"
)

// Returns brood's api server.
func Server(a *app.App, userOf func(net.Conn) users.User) *http.Server {
	routes := http.NewServeMux()

	// routes
	routes.Handle("GET /api/status", httpserver.JSON(a.Status))
	routes.Handle("POST /api/users", httpserver.Action(a.AddUser))
	routes.Handle("DELETE /api/users", httpserver.Action(a.RemoveUser))

	return httpserver.Server(routes, userOf)
}

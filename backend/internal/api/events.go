package api

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/watch"
)

// eventsSocket sends each change the hub hears, {type: "tree", root} or {type: "terminal", session, state}, until the page goes away. The page sends nothing.
func eventsSocket(hub *watch.Hub, webOrigins []string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if !slices.Contains(webOrigins, request.Header.Get("Origin")) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This origin cannot follow changes."})
			return
		}
		socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		heard, stop := hub.Listen()
		defer stop()
		ctx := socket.CloseRead(request.Context())
		for {
			select {
			case <-ctx.Done():
				socket.Close(websocket.StatusGoingAway, "")
				return
			case event, open := <-heard:
				if !open {
					socket.Close(websocket.StatusTryAgainLater, "fell behind")
					return
				}
				body, _ := json.Marshal(event)
				if socket.Write(ctx, websocket.MessageText, body) != nil {
					return
				}
			}
		}
	}
}

package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
)

type said struct {
	Said string `json:"said"`
}

type greeting struct {
	Model string `json:"model"`
}

type sending struct {
	To     string `json:"to"`
	Text   string `json:"text"`
	Thread string `json:"thread"`
}

type raising struct {
	Title    string   `json:"title"`
	Position string   `json:"position"`
	Parties  []string `json:"parties"`
	About    []string `json:"about"`
}

type positioning struct {
	Dispute string `json:"dispute"`
	Text    string `json:"text"`
}

// a2aRoutes are the a2a tools as routes, for an agent on a line the profile wrote, which has no MCP tools; each answers as the card its token names. Mother's own tools stay MCP's, since mother runs on its default line.
func a2aRoutes(mux *http.ServeMux, workspace *app.Workspace, broker *a2a.Broker) {
	seatOf := func(request *http.Request) a2a.Seat { return broker.As(request.PathValue("token")) }
	route := func(pattern string, handle http.HandlerFunc) {
		mux.Handle(pattern, onlyAgents(workspace, broker, handle))
	}
	saying := func(answer string, err error) (said, error) { return said{Said: answer}, err }

	route("POST /a2a/{token}/{project}/hello", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body greeting) (said, error) { return saying(seatOf(request).Hello(body.Model)) })(writer, request)
	})
	route("GET /a2a/{token}/{project}/whoami", answer(func(request *http.Request) (said, error) { return saying(seatOf(request).Whoami()) }))
	route("GET /a2a/{token}/{project}/agents", answer(func(request *http.Request) (said, error) { return saying(seatOf(request).Agents()) }))
	route("POST /a2a/{token}/{project}/send", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body sending) (said, error) { return saying(seatOf(request).Send(body.To, body.Text, body.Thread)) })(writer, request)
	})
	route("GET /a2a/{token}/{project}/inbox", answer(func(request *http.Request) (said, error) {
		wait, _ := strconv.Atoi(request.URL.Query().Get("wait_seconds"))
		return saying(seatOf(request).Inbox(request.Context(), time.Duration(wait)*time.Second))
	}))
	route("GET /a2a/{token}/{project}/disputes", answer(func(request *http.Request) (said, error) {
		return saying(seatOf(request).Disputes(request.URL.Query().Get("state")))
	}))
	route("POST /a2a/{token}/{project}/disputes", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body raising) (said, error) {
			return saying(seatOf(request).RaiseDispute(body.Title, body.Position, body.Parties, body.About))
		})(writer, request)
	})
	route("POST /a2a/{token}/{project}/positions", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body positioning) (said, error) {
			return saying(seatOf(request).AddPosition(body.Dispute, body.Text))
		})(writer, request)
	})
}

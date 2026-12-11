package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/mcp"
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

type handingOff struct {
	Note   string   `json:"note"`
	Failed bool     `json:"failed"`
	Next   []string `json:"next"`
}

// handOffOf ends the run of the shell a token names on its agent's word: an automation's shell is filed under its run's session.
func handOffOf(broker *a2a.Broker, automations *automation.Runner) mcp.HandOff {
	return func(token string, said automation.HandingOff) (string, error) {
		card, live := broker.Card(token)
		if !live {
			return "", apperr.NotFoundf("This shell is gone.")
		}
		if err := automations.HandOff(card.ID, said); err != nil {
			return "", err
		}
		return "Handed off. Your run is over, and brood is closing this terminal.", nil
	}
}

type askingPerson struct {
	Question string `json:"question"`
}

// askPersonOf puts a question from the agent of the shell a token names to the person, through the run that started it.
func askPersonOf(broker *a2a.Broker, automations *automation.Runner) mcp.AskPerson {
	return func(token, question string) (string, error) {
		card, live := broker.Card(token)
		if !live {
			return "", apperr.NotFoundf("This shell is gone.")
		}
		if err := automations.Ask(card.ID, question); err != nil {
			return "", err
		}
		return "Asked: your question is in the person's inbox, and your run waits for them. Stop now. Brood types a line starting [brood a2a] into your terminal when they answer, and the answer is in your inbox; if you run as a program brood cannot type to, wait on your inbox instead.", nil
	}
}

// a2aRoutes are the a2a tools as routes, for an agent on a line the profile wrote, which has no MCP tools; each answers as the card its token names. Mother's own tools stay MCP's, since mother runs on its default line.
func a2aRoutes(mux *http.ServeMux, workspace *app.Workspace, broker *a2a.Broker, handOff mcp.HandOff, askPerson mcp.AskPerson) {
	seatOf := func(request *http.Request) a2a.Seat { return broker.As(request.PathValue("token")) }
	route := func(pattern string, handle http.HandlerFunc) {
		mux.Handle(pattern, onlyTerminalAgents(workspace, broker, handle))
	}
	saying := func(answer string, err error) (said, error) { return said{Said: answer}, err }

	route("POST /a2a/{token}/{project}/hello", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body greeting) (said, error) { return saying(seatOf(request).Hello(body.Model)) })(writer, request)
	})
	route("GET /a2a/{token}/{project}/whoami", answer(func(request *http.Request) (said, error) { return saying(seatOf(request).Whoami()) }))
	route("GET /a2a/{token}/{project}/agents", answer(func(request *http.Request) (said, error) { return saying(seatOf(request).TerminalAgents()) }))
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
	route("POST /a2a/{token}/{project}/handoff", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body handingOff) (said, error) {
			return saying(handOff(request.PathValue("token"), automation.HandingOff{Note: body.Note, Failed: body.Failed, Next: body.Next}))
		})(writer, request)
	})
	route("POST /a2a/{token}/{project}/ask", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body askingPerson) (said, error) {
			return saying(askPerson(request.PathValue("token"), body.Question))
		})(writer, request)
	})
	route("POST /a2a/{token}/{project}/positions", func(writer http.ResponseWriter, request *http.Request) {
		withBody(func(body positioning) (said, error) {
			return saying(seatOf(request).AddPosition(body.Dispute, body.Text))
		})(writer, request)
	})
}

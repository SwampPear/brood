package api

import (
	"fmt"
	"net/http"
	"os"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/watch"
)

// NewAutomations runs automations' steps through the agents' runner and their decisions through the decision model set in Settings, and tells the events socket whenever an automation run changes.
func NewAutomations(agents *agent.Runner, events *watch.Hub, userDataDir string) *automation.Runner {
	return automation.NewRunner(agents, automation.DecideWith(userDataDir),
		func() { events.Publish(watch.Event{Type: "automations"}) },
		func(err error) { fmt.Fprintf(os.Stderr, "brood: automations: %s\n", err) },
		nil)
}

type automationsView struct {
	Automations []automation.Automation `json:"automations"`
	Runs        []automation.Run        `json:"runs"`
}

type answering struct {
	Automation string `json:"automation"`
	Node       string `json:"node"`
	// Question is the question answered, as the step asked it, or empty for an agent that stopped to wait without asking.
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func automationRoutes(mux *http.ServeMux, workspace *app.Workspace, broker *a2a.Broker, runner *automation.Runner) {
	mux.HandleFunc("GET /api/automations", answer(func(*http.Request) (automationsView, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automationsView{}, err
		}
		automations, err := automation.List(dir)
		if err != nil {
			return automationsView{}, err
		}
		for index := range automations {
			automations[index].Notice = automation.NoticeOf(automations[index])
		}
		runs, err := runner.Runs(dir)
		return automationsView{Automations: automations, Runs: runs}, err
	}))
	mux.HandleFunc("POST /api/automations", withBody(func(body automation.Automation) (automation.Automation, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Automation{}, err
		}
		return automation.Create(dir, body)
	}))
	mux.HandleFunc("PUT /api/automations", withBody(func(body automation.Automation) (automation.Automation, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Automation{}, err
		}
		return automation.Write(dir, body)
	}))
	mux.HandleFunc("DELETE /api/automations", answer(func(request *http.Request) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, automation.Delete(dir, request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("POST /api/automations/rename", withBody(func(body renaming) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Rename(dir, body.From, body.To)
	}))
	mux.HandleFunc("POST /api/automations/run", withBody(func(body named) (automation.Run, error) {
		project, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Run{}, err
		}
		return runner.Run(project, dir, body.Name, agent.ManualEvent, nil)
	}))
	mux.HandleFunc("POST /api/automations/stop", withBody(func(body named) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Stop(dir, body.Name)
	}))
	mux.HandleFunc("POST /api/automations/answer", withBody(func(body answering) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Answer(dir, body.Automation, body.Node, body.Question, body.Answer, func(session string) error {
			return broker.Tell(dir, session, body.Answer, body.Question != "")
		})
	}))
}

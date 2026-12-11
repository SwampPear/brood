package api

import (
	"fmt"
	"net/http"
	"os"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/procedure"
	"github.com/SwampPear/brood/backend/internal/watch"
)

// NewProcedures runs procedures' steps through the automations' runner, arms their triggers beside the automations', and tells the events socket whenever a procedure run changes.
func NewProcedures(automations *automation.Runner, events *watch.Hub) *procedure.Runner {
	return procedure.NewRunner(automations,
		func() { events.Publish(watch.Event{Type: "procedures"}) },
		func(err error) { fmt.Fprintf(os.Stderr, "brood: procedures: %s\n", err) },
		nil)
}

type proceduresView struct {
	Procedures []procedure.Procedure `json:"procedures"`
	Runs       []procedure.Run       `json:"runs"`
}

type answering struct {
	Procedure string `json:"procedure"`
	Node      string `json:"node"`
	// Question is the question answered, as the step asked it, or empty for an agent that stopped to wait without asking.
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func procedureRoutes(mux *http.ServeMux, workspace *app.Workspace, broker *a2a.Broker, runner *procedure.Runner) {
	mux.HandleFunc("GET /api/procedures", answer(func(*http.Request) (proceduresView, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return proceduresView{}, err
		}
		procedures, err := procedure.List(dir)
		if err != nil {
			return proceduresView{}, err
		}
		runs, err := runner.Runs(dir)
		return proceduresView{Procedures: procedures, Runs: runs}, err
	}))
	mux.HandleFunc("POST /api/procedures", withBody(func(body procedure.Procedure) (procedure.Procedure, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return procedure.Procedure{}, err
		}
		return procedure.Create(dir, body)
	}))
	mux.HandleFunc("PUT /api/procedures", withBody(func(body procedure.Procedure) (procedure.Procedure, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return procedure.Procedure{}, err
		}
		return procedure.Write(dir, body)
	}))
	mux.HandleFunc("DELETE /api/procedures", answer(func(request *http.Request) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, procedure.Delete(dir, request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("POST /api/procedures/rename", withBody(func(body renaming) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Rename(dir, body.From, body.To)
	}))
	mux.HandleFunc("POST /api/procedures/run", withBody(func(body named) (procedure.Run, error) {
		project, dir, err := openProjectOf(workspace)
		if err != nil {
			return procedure.Run{}, err
		}
		return runner.Run(project, dir, body.Name, automation.ManualEvent, nil)
	}))
	mux.HandleFunc("POST /api/procedures/stop", withBody(func(body named) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Stop(dir, body.Name)
	}))
	mux.HandleFunc("POST /api/procedures/answer", withBody(func(body answering) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Answer(dir, body.Procedure, body.Node, body.Question, body.Answer, func(session string) error {
			return broker.Tell(dir, session, body.Answer, body.Question != "")
		})
	}))
}

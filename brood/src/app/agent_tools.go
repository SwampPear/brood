package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/a2a"
	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/brief"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// The name agents know brood's MCP server by.
const toolServerName = "brood"

// Brood's tools for the agents it opens.
var agentTools = []httpserver.Tool{
	{
		Name:        "api",
		Description: "Reads the app's state, for what the brief told you once it has gone stale: /api/config (what is open), /api/projects (every project and its folder) or /api/terminal-agents (the agents a terminal opens as).",
		Arguments:   []httpserver.ToolArgument{{Name: "route", Type: "string", Description: "one of /api/config, /api/projects and /api/terminal-agents"}},
	},
	{
		Name:        "a2a_hello",
		Description: "Say the model you run on as you start, so the other agents see it in your name.",
		Arguments:   []httpserver.ToolArgument{{Name: "model", Type: "string", Description: "the model you run on, such as claude-opus-5-5 or gpt-5-codex"}},
	},
	{
		Name:        "a2a_whoami",
		Description: "Your name and card among the agents brood runs in this project.",
	},
	{
		Name:        "a2a_agents",
		Description: "Every agent brood is running in this project: its name, which holds the model it runs on, and its card id. Use a name or id to send to one.",
	},
	{
		Name:        "a2a_send",
		Description: "Send a message to another agent by its name or card id, or to all. Coordinate this way before touching something another agent owns. Answer a message with its thread.",
		Arguments: []httpserver.ToolArgument{
			{Name: "to", Type: "string", Description: "an agent's name or card id from a2a_agents, or all"},
			{Name: "text", Type: "string", Description: "the message"},
			{Name: "thread", Type: "string", Description: "the thread this answers, from the message you are answering; unsaid opens a new one", Optional: true},
		},
	},
	{
		Name:        "a2a_inbox",
		Description: "Your unread messages, oldest first; reading them empties the inbox. Read it when a line starting [brood a2a] appears in your terminal, and, since no line comes with your nudges off, when you start a task, before you touch shared code and when you finish a step. With wait_seconds, waits that long for something when nothing is unread.",
		Arguments:   []httpserver.ToolArgument{{Name: "wait_seconds", Type: "integer", Description: "how long to wait for something when nothing is unread, up to 45; unsaid answers at once", Optional: true}},
	},
	{
		Name:        "ask_person",
		Description: "Ask the person a question you cannot go on without an answer to, such as leave for something destructive or a choice the files do not settle. It goes to their inbox in the app, in place of any question of yours still there. Stop once you have called it: their answer comes as mail in your inbox, however long they take.",
		Arguments:   []httpserver.ToolArgument{{Name: "question", Type: "string", Description: "what you need the person to decide, with what they need to know to decide it"}},
	},
	{
		Name:        "hand_off",
		Description: "Only when you run one of the project's agents: end your run once your work is done, with a note of what you did and what whoever comes next needs. Say failed when you could not do the work. Brood closes your terminal once you have called it.",
		Arguments: []httpserver.ToolArgument{
			{Name: "note", Type: "string", Description: "what you did, and what whoever comes next needs"},
			{Name: "failed", Type: "boolean", Description: "true when you could not do the work; unsaid is false", Optional: true},
		},
	},
}

// What an agent calls a tool with: each tool reads its own arguments.
type toolArguments struct {
	Route       string `json:"route"`
	Model       string `json:"model"`
	To          string `json:"to"`
	Text        string `json:"text"`
	Thread      string `json:"thread"`
	WaitSeconds uint64 `json:"wait_seconds"`
	Question    string `json:"question"`
	Note        string `json:"note"`
	Failed      bool   `json:"failed"`
}

// An agent calling brood's tools, by the seat its shell's token names.
type agentCaller struct {
	app  *App
	seat a2a.Seat
}

// Returns brood's tools for the agent whose shell was born with the token.
func (a *App) AgentTools(token string) (httpserver.Tools, error) {
	seat, seated := a.broker.Seat(token)
	if !seated {
		return httpserver.Tools{}, failure.NotFound("there are no tools here")
	}
	caller := agentCaller{app: a, seat: seat}

	return httpserver.Tools{Server: toolServerName, Version: Version, Offered: agentTools, Call: caller.call}, nil
}

// Runs one of the tools for the agent, and returns what it says.
func (c agentCaller) call(ctx context.Context, tool string, arguments json.RawMessage) (string, error) {
	// read the arguments
	var given toolArguments
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &given); err != nil {
			return "", fmt.Errorf("the arguments are not what %s takes: %w", tool, err)
		}
	}

	// run the tool
	switch tool {
	case "api":
		return c.readState(given.Route)
	case "a2a_hello":
		return c.seat.Hello(given.Model)
	case "a2a_whoami":
		return c.seat.Whoami()
	case "a2a_agents":
		return c.seat.Agents()
	case "a2a_send":
		return c.seat.Send(given.To, given.Text, given.Thread)
	case "a2a_inbox":
		return c.seat.Inbox(ctx, time.Duration(given.WaitSeconds)*time.Second)
	case "ask_person":
		return c.askPerson(given.Question)
	case "hand_off":
		return c.handOff(agents.HandOff{Note: given.Note, Failed: given.Failed})
	}

	return "", failure.NotFound("brood has no tool %s", tool)
}

// Returns what one of the routes an agent may read answers, as JSON, as the user who opened the agent's shell sees it.
func (c agentCaller) readState(route string) (string, error) {
	// read the state
	user, err := c.seat.User()
	if err != nil {
		return "", err
	}
	var state any
	switch route {
	case "/api/config":
		state = configFor(users.User{Name: user}, c.app.state.Config())
	case "/api/projects":
		state = projectsOf(c.app.state.Config())
	case "/api/terminal-agents":
		state = terminal.Agents
	default:
		routes := []string{}
		for _, known := range brief.StateRoutes {
			routes = append(routes, known.Route)
		}

		return "", fmt.Errorf("%s is not a route you can read: these are %s", route, strings.Join(routes, ", "))
	}

	// write it as JSON
	written, err := json.Marshal(state)
	if err != nil {
		return "", failure.Internal("brood could not write its state: %v", err)
	}

	return string(written), nil
}

// Returns what a new shell is born with to reach brood's tools: where they are, and that as the config Claude Code takes. The token in it is the shell's own.
func toolsEnvironment(url, token string) []string {
	// a map of strings always marshals
	toolsURL := url + "/mcp/" + token
	config, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{toolServerName: map[string]string{"type": "http", "url": toolsURL}}})

	return []string{"BROOD_MCP_URL=" + toolsURL, "BROOD_MCP_CONFIG=" + string(config)}
}

// Files a new shell's card under its token. A shell whose line takes brood's tools from the environment is one of the project's agents, and any other is one the agents do not see.
func (a *App) fileCard(token, session string, user users.User, opening terminal.Opening) {
	agent := ""
	if strings.Contains(opening.Command, "BROOD_MCP_") {
		agent = opening.Agent
	}
	a.broker.File(token, session, user.Name, agent)
}

// Reports whether the open profile of a user has a terminal agent's nudges on, as they are unless the profile switched them off.
func (a *App) nudgesOn(user, agent string) bool {
	config := a.state.Config()
	open := config.OpenProfileOf(user)
	for _, profile := range config.Profiles {
		if off, kept := profile.Nudges[agent]; kept && open != nil && profile.Name == *open {
			return off
		}
	}

	return true
}

// Package mcp serves brood's documents and routes to the agents brood launches, as MCP tools over streamable HTTP.
package mcp

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/file"
)

// Call reaches one of the server's own routes in process: GET and DELETE carry params in the query string, POST and PUT as a JSON body. It answers the body, or an error saying why the route refused.
type Call func(method, route string, params map[string]any) (string, error)

const (
	// largestAnswer is how much of a document or an answer is worth handing a model whole.
	largestAnswer = 60_000
	mostMatches   = 40
	mostEntries   = 400
)

type rooted struct {
	Root string `json:"root" jsonschema:"which root: project for the project's own notes, or repo:<name>; list_tree shows them"`
	Path string `json:"path" jsonschema:"the document's path inside the root"`
}

type listing struct {
	Root string `json:"root,omitempty" jsonschema:"only this root, project or repo:<name>; unsaid is every root"`
}

type searching struct {
	Query string `json:"query" jsonschema:"the text to look for, matched without case"`
	Root  string `json:"root,omitempty" jsonschema:"only this root, project or repo:<name>; unsaid is every root"`
}

type editing struct {
	rooted
	Find    string `json:"find" jsonschema:"the text to replace, exactly as it appears, once"`
	Replace string `json:"replace" jsonschema:"what goes in its place"`
}

type writing struct {
	rooted
	Text string `json:"text" jsonschema:"the whole document"`
}

type moving struct {
	Root string `json:"root" jsonschema:"which root: project or repo:<name>"`
	From string `json:"from" jsonschema:"the path it has now"`
	To   string `json:"to" jsonschema:"the path it moves to"`
}

type calling struct {
	Method string         `json:"method" jsonschema:"GET, POST, PUT or DELETE"`
	Route  string         `json:"route" jsonschema:"the route, such as /api/config"`
	Params map[string]any `json:"params,omitempty" jsonschema:"every parameter the route takes; where each goes on the wire is decided for you"`
}

type nothing struct{}

type greeting struct {
	Model string `json:"model" jsonschema:"the model you run on, such as claude-opus-5-5 or gpt-5-codex"`
}

type sending struct {
	To     string `json:"to" jsonschema:"an agent's name or card id from a2a_agents, or all"`
	Text   string `json:"text" jsonschema:"the message"`
	Thread string `json:"thread,omitempty" jsonschema:"the thread this answers, from the message you are answering; unsaid opens a new one"`
}

type waiting struct {
	WaitSeconds int `json:"wait_seconds,omitempty" jsonschema:"how long to wait for something when nothing is unread, up to 45; unsaid answers at once"`
}

type handingOff struct {
	Note   string   `json:"note" jsonschema:"what you did, and what whoever comes next needs to know"`
	Failed bool     `json:"failed,omitempty" jsonschema:"true when you could not do the work, so the steps after yours are not started"`
	Next   []string `json:"next,omitempty" jsonschema:"only when options in $BROOD_EVENT names steps to choose among: the steps that continue, any of them or none"`
}

type asking struct {
	Question string `json:"question" jsonschema:"what you need the person to decide, with what they need to know to decide it"`
}

func said(text string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}
}

func cut(text string) string {
	if len(text) <= largestAnswer {
		return text
	}
	end := largestAnswer
	for !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end] + "\n\n[…cut after " + strconv.Itoa(end) + " of " + strconv.Itoa(len(text)) + " bytes]"
}

func tool[In any](server *sdk.Server, name, description string, run func(In) (string, error)) {
	sdk.AddTool(server, &sdk.Tool{Name: name, Description: description}, func(_ context.Context, _ *sdk.CallToolRequest, input In) (*sdk.CallToolResult, any, error) {
		text, err := run(input)
		if err != nil {
			return nil, nil, err
		}
		return said(text), nil, nil
	})
}

func waitingTool(server *sdk.Server, name, description string, run func(context.Context, waiting) (string, error)) {
	sdk.AddTool(server, &sdk.Tool{Name: name, Description: description}, func(ctx context.Context, _ *sdk.CallToolRequest, input waiting) (*sdk.CallToolResult, any, error) {
		text, err := run(ctx, input)
		if err != nil {
			return nil, nil, err
		}
		return said(text), nil, nil
	})
}

// NewServer is the MCP server for one project, the one the agent's shell opened in: the document tools reach its repos however the app moves, api reaches the allowed routes through call, the a2a tools reach the other agents as the seat's card, handOff ends the run that started the agent, and askPerson puts its question to the person.
func NewServer(project string, docs app.Docs, call Call, seat a2a.Seat, handOff func(said agent.HandingOff) (string, error), askPerson func(question string) (string, error)) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "brood", Version: "1"}, nil)

	tool(server, "list_tree", "The files and folders of project "+project+": its own notes under the project root, where it keeps any, and each repo's under repo:<name>. Start here when you do not already know what a root holds.", func(input listing) (string, error) {
		trees, err := docs.Tree()
		if err != nil {
			return "", err
		}
		lines := []string{}
		for _, repo := range trees {
			if input.Root != "" && repo.Root != input.Root {
				continue
			}
			lines = append(lines, repo.Root)
			for _, entry := range file.Flatten(repo.Entries) {
				lines = append(lines, "  "+entry.Path)
			}
		}
		if input.Root != "" && len(lines) == 0 {
			return "", fmt.Errorf("there is no repo %s in %s", input.Root, project)
		}
		if len(lines) == 0 {
			return "(" + project + " has no repos)", nil
		}
		if len(lines) > mostEntries {
			return strings.Join(lines[:mostEntries], "\n") + "\n[…and " + strconv.Itoa(len(lines)-mostEntries) + " more]", nil
		}
		return strings.Join(lines, "\n"), nil
	})

	tool(server, "read_doc", "A document's text as it is on disk, whole. One too long to hand over whole is refused, so a document is never written back with its end missing.", func(input rooted) (string, error) {
		text, err := docs.ReadDoc(input.Root, input.Path)
		if err == nil && len(text) > largestAnswer {
			return "", fmt.Errorf("%s is %d bytes, more than read_doc hands over (%d); find what you need with search_docs and change it with edit_doc", input.Path, len(text), largestAnswer)
		}
		return text, err
	})

	tool(server, "search_docs", "Which documents in the repos mention something, with the lines they mention it on, up to 40.", func(input searching) (string, error) {
		matches, err := docs.SearchDocs(input.Root, input.Query, mostMatches)
		if err != nil {
			return "", err
		}
		if len(matches) == 0 {
			return "nothing mentions " + input.Query, nil
		}
		lines := make([]string, 0, len(matches))
		for _, match := range matches {
			lines = append(lines, fmt.Sprintf("%s %s:%d: %s", match.Root, match.Path, match.Line, cut(match.Text)))
		}
		return strings.Join(lines, "\n"), nil
	})

	tool(server, "edit_doc", "Replace one exact stretch of a document. find has to appear exactly once, so include enough around it to be sure. Prefer this to write_doc for a change to part of a document.", func(input editing) (string, error) {
		text, err := docs.ReadDoc(input.Root, input.Path)
		if err != nil {
			return "", err
		}
		switch hits := strings.Count(text, input.Find); {
		case input.Find == "" || hits == 0:
			return "", fmt.Errorf("that text is not in %s", input.Path)
		case hits > 1:
			return "", fmt.Errorf("that text is in %s %d times; include more of what is around it", input.Path, hits)
		}
		if err := docs.WriteDoc(input.Root, input.Path, strings.Replace(text, input.Find, input.Replace, 1)); err != nil {
			return "", err
		}
		return "edited " + input.Path, nil
	})

	tool(server, "write_doc", "Write a whole document, replacing whatever was there and making the folders on the way. Read it first unless you are making it.", func(input writing) (string, error) {
		return "wrote " + input.Path, docs.WriteDoc(input.Root, input.Path, input.Text)
	})

	tool(server, "move_doc", "Move or rename a document or a folder inside its repo.", func(input moving) (string, error) {
		return "moved " + input.From + " to " + input.To, docs.MoveDoc(input.Root, input.From, input.To)
	})

	tool(server, "delete_doc", "Take a document, or a folder with everything in it, off disk. There is no undo but git.", func(input rooted) (string, error) {
		return "deleted " + input.Path, docs.DeleteDoc(input.Root, input.Path)
	})

	tool(server, "api", "The routes the app lets an agent call, for the state the brief told you about once it has gone stale: "+strings.Join(Allowed, ", ")+". Put every parameter in params.", func(input calling) (string, error) {
		if err := assertAllowed(input.Method, input.Route); err != nil {
			return "", err
		}
		answer, err := call(input.Method, input.Route, input.Params)
		return cut(answer), err
	})

	tool(server, "a2a_hello", "Say the model you run on as you start, so the other agents see it in your name.", func(input greeting) (string, error) { return seat.Hello(input.Model) })
	tool(server, "a2a_whoami", "Your name and card among the agents brood runs in this project.", func(nothing) (string, error) { return seat.Whoami() })
	tool(server, "a2a_agents", "Every agent brood is running in this project: its name, which holds the model it runs on, and its card id. Use a name or id to send to one.", func(nothing) (string, error) { return seat.TerminalAgents() })
	tool(server, "a2a_send", "Send a message to another agent by its name or card id, or to all. Coordinate this way before touching something another agent owns. Answer a message with its thread.", func(input sending) (string, error) {
		return seat.Send(input.To, input.Text, input.Thread)
	})
	waitingTool(server, "a2a_inbox", "Your unread messages, oldest first; reading them empties the inbox. Read it when a line starting [brood a2a] appears in your terminal, and, since no line comes with your nudges off, when you start a task, before you touch shared code and when you finish a step. With wait_seconds, waits that long for something when nothing is unread.", func(ctx context.Context, input waiting) (string, error) {
		return seat.Inbox(ctx, time.Duration(input.WaitSeconds)*time.Second)
	})
	tool(server, "hand_off", "Only when you run one of the project's agents: end your run once your work is done, with a note of what you did and what whoever comes next needs. In an automation the steps after yours start at once and are handed the note. Say failed when you could not do the work, so they are not started. When options in $BROOD_EVENT names steps to choose among, say in next which of them continue, any or none: the rest are not started. Brood closes your terminal once you have called it.", func(input handingOff) (string, error) {
		return handOff(agent.HandingOff{Note: input.Note, Failed: input.Failed, Next: input.Next})
	})
	tool(server, "ask_person", "Only when an automation started you: ask the person a question you cannot go on without an answer to, such as leave for something destructive or a choice the files do not settle. It goes to their inbox in the app and your run waits, however long they take. Stop once you have called it: their answer comes as mail in your inbox.", func(input asking) (string, error) {
		return askPerson(input.Question)
	})

	return server
}

// ToolNames are the tools NewServer registers, for the brief to name.
var ToolNames = []string{
	"list_tree", "read_doc", "search_docs", "edit_doc", "write_doc", "move_doc", "delete_doc", "api",
	"a2a_hello", "a2a_whoami", "a2a_agents", "a2a_send", "a2a_inbox", "hand_off", "ask_person",
}

// HandOff ends the run of the shell a token names on its agent's word, answering what the agent is told.
type HandOff func(token string, said agent.HandingOff) (string, error)

// AskPerson puts a question from the agent of the shell a token names to the person, answering what the agent is told.
type AskPerson func(token, question string) (string, error)

// Handler serves a server per project named in the request's path over streamable HTTP, as the card its token names. Stateless, because every tool is one request and one answer, so there is no session to keep.
func Handler(workspace *app.Workspace, broker *a2a.Broker, call Call, handOff HandOff, askPerson AskPerson) http.Handler {
	return sdk.NewStreamableHTTPHandler(func(request *http.Request) *sdk.Server {
		project := request.PathValue("project")
		docs, err := workspace.DocsOf(project)
		if err != nil {
			return nil
		}
		token := request.PathValue("token")
		return NewServer(project, docs, call, broker.As(token), func(said agent.HandingOff) (string, error) { return handOff(token, said) }, func(question string) (string, error) { return askPerson(token, question) })
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

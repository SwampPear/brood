// Package brief is what an agent opened in a brood terminal is told about where it stands, before anybody tells it anything else.
package brief

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/SwampPear/brood/backend/internal/catalog"
)

// Surface is how the agent reaches the app: over HTTP from a shell, or through brood's MCP tools.
type Surface string

const (
	Terminal Surface = "terminal"
	Agent    Surface = "agent"
)

type Place struct {
	Name string
	Path string
}

type State struct {
	Surface Surface
	API     string
	// Home is the user's home folder, written as ~ wherever a path starts with it.
	Home     string
	Profile  string
	Project  *Place
	Repos    []Place
	Skills   []catalog.Entry
	Personas []catalog.Entry
	Cwd      string
	// Tools and ToolRoutes are what the MCP server offers, so the agent surface names exactly what is there.
	Tools      []string
	ToolRoutes []string
}

type Route struct {
	Method string
	Path   string
	Takes  string
	Does   string
}

// StateRoutes are the routes the terminal surface names; a test holds each to a route the server registers.
var StateRoutes = []Route{
	{"GET", "/api/config", "", "what is open: the profile, the project, the projects opened lately"},
	{"GET", "/api/projects", "", "every project, and where its folder is"},
	{"GET", "/api/agents", "", "the agents a terminal opens as, and the line each runs by default"},
}

const opening = "You are running in a terminal inside brood, an app for reading and writing a folder of markdown. The .md files on disk are the source of truth, so edit the files directly rather than reaching for a database or an API. Someone may have the app open beside you, and its sidebar shows the repos' files as they stand on disk."

const wrapping = "Write each paragraph as one long line and leave the wrapping to the editor, which wraps to its own width. Never hard-wrap prose at a column width: the breaks land in the file as stray newlines. Take existing hard-wrapped paragraphs back to one line as you edit them."

const here = "## Here\n\nNever commit or push in a repo unless you were asked to. Never edit brood's config.json by hand: brood's routes are how it changes."

// MuseClosing ends the brief Muse is given as its opening message, since Muse has no system prompt to put it in and would otherwise start working on the brief itself.
const MuseClosing = "That is the whole brief, given as your first message because this agent has no system prompt to hold it. Read it, say nothing about it, and wait for the person to tell you what they want."

const mark = "   ← you are here"

func Write(state State) string {
	return join([]string{
		opening + "\n\n" + wrapping,
		where(state),
		trees(state),
		skills(state),
		personas(state),
		asking(state),
		here,
	})
}

func (state State) tilde(path string) string {
	if state.Home != "" && (path == state.Home || strings.HasPrefix(path, state.Home+string(filepath.Separator))) {
		return "~" + strings.TrimPrefix(path, state.Home)
	}
	return path
}

func where(state State) string {
	profile, project := "none yet", "none is open yet"
	if state.Profile != "" {
		profile = state.Profile
	}
	if state.Project != nil {
		project = state.Project.Name + " — " + state.tilde(state.Project.Path)
	}
	return section("Where you are", [][2]string{{"profile", profile}, {"project", project}, {"cwd", state.tilde(state.Cwd)}})
}

func (state State) marked(path string) string {
	if path == state.Cwd {
		return state.tilde(path) + mark
	}
	return state.tilde(path)
}

func trees(state State) string {
	if state.Project == nil {
		return ""
	}
	rows := [][2]string{{"project", state.marked(state.Project.Path)}}
	for _, repo := range state.Repos {
		rows = append(rows, [2]string{"repo " + repo.Name, state.marked(repo.Path)})
	}
	return section("The trees", rows) + "\n\nThe project is the notes. A repo is a code repository those notes are about, kept as a folder inside the project; there are as many as the notes cover, and all of them are open at once. The sidebar shows the repos; the notes outside them are yours to read and edit on disk."
}

func listed(entries []catalog.Entry) [][2]string {
	rows := make([][2]string, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, [2]string{entry.Name, entry.Description})
	}
	return rows
}

func skills(state State) string {
	if state.Project == nil || len(state.Skills) == 0 {
		return ""
	}
	return "## Skills\n\nReusable workflows this project carries, filed under " + state.tilde(filepath.Join(state.Project.Path, catalog.SkillsDir)) + ", one folder per skill with its scripts beside a SKILL.md. The line here is only the trigger: read a skill's SKILL.md in full before running it, and take what it needs, credentials and endpoints, from the environment, never from a file.\n\n" + table(listed(state.Skills))
}

func personas(state State) string {
	if state.Project == nil || len(state.Personas) == 0 {
		return ""
	}
	return "## Personas\n\nThe voices this project carries, for an agent to wear, each a PERSONA.md under " + state.tilde(filepath.Join(state.Project.Path, catalog.PersonasDir)) + ":\n\n" + table(listed(state.Personas))
}

const git = "A repo's repository is yours, and git is how you commit in one. Reading is git's as well: log, diff, status, blame, and anything else no route covers."

func routeTable(routes []Route) string {
	takes := 0
	for _, route := range routes {
		takes = max(takes, len(route.Takes))
	}
	rows := make([][2]string, 0, len(routes))
	for _, route := range routes {
		rows = append(rows, [2]string{fmt.Sprintf("%-6s %s", route.Method, route.Path), fmt.Sprintf("%-*s%s", takes+2, route.Takes, route.Does)})
	}
	return table(rows)
}

func quoted(names []string) string {
	said := make([]string, 0, len(names))
	for _, name := range names {
		said = append(said, "`"+name+"`")
	}
	return strings.Join(said, ", ")
}

func asking(state State) string {
	if state.Surface == Agent {
		return "## Asking the app\n\nBrood's own tools reach you over MCP, as the server named `brood`, and work on this project's repos whichever project the app has open: " + quoted(state.Tools) + ". A change made through them shows in the sidebar while this project is open there. A document tool takes a root, 'repo:<name>'. The project's own notes are not in a repo: edit those on disk with your own file tools.\n\nThe `api` tool calls the routes the app lets an agent reach, for the state above once it has gone stale under you: " + quoted(state.ToolRoutes) + ". Any other route is refused with that list.\n\n" + git
	}
	return "## Asking the app\n\nRead and write documents on disk, in the repos and in the notes alike; the sidebar shows what the repos hold as it changes.\n\nThe app's backend is at " + state.API + ": loopback, JSON, and a failure comes back as {\"error\": \"...\"}. It tells you the state above once that has gone stale under you, and it answers for the project open in the app, which may not be this one.\n\n" + routeTable(StateRoutes) + "\n\n" + git + "\n\n  curl -s '" + state.API + "/api/config'"
}

func section(title string, rows [][2]string) string {
	return "## " + title + "\n\n" + table(rows)
}

func table(rows [][2]string) string {
	width := 0
	for _, row := range rows {
		width = max(width, utf8.RuneCountInString(row[0]))
	}
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, "  "+row[0]+strings.Repeat(" ", width+2-utf8.RuneCountInString(row[0]))+row[1])
	}
	return strings.Join(lines, "\n")
}

func join(parts []string) string {
	held := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			held = append(held, part)
		}
	}
	return strings.Join(held, "\n\n")
}

// TOMLString is the brief as a TOML basic string, for Codex's -c flag, which parses its value as TOML. JSON's string escapes are a subset of TOML's, so a JSON string with HTML escaping off is one, once DEL, which JSON leaves bare and TOML refuses, is escaped too.
func TOMLString(text string) string {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	encoder.Encode(text)
	return strings.ReplaceAll(strings.TrimSuffix(encoded.String(), "\n"), "\x7f", `\u007f`)
}

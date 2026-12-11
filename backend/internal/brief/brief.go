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
	"github.com/SwampPear/brood/backend/internal/home"
)

// Surface is how the agent reaches the app: over HTTP from a shell, or through brood's MCP tools.
type Surface string

const (
	Terminal      Surface = "terminal"
	TerminalAgent Surface = "agent"
)

// Part is the part an agent plays among the agents brood runs in a project: none for a shell that is not one, a worker, or mother.
type Part string

const (
	Alone  Part = ""
	Worker Part = "worker"
	Mother Part = "mother"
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
	Part       Part
	// Unattended is an automation's run, which nobody watches.
	Unattended bool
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

// A2ARoutes are the a2a tools as routes, under $BROOD_A2A_URL, for an agent with no MCP tools.
var A2ARoutes = []Route{
	{"POST", "/hello", "{model}", "say the model you run on, as you start"},
	{"GET", "/whoami", "", "your name, and who mother is"},
	{"GET", "/agents", "", "every agent here, by name and card id"},
	{"POST", "/send", "{to, text, thread?}", "to a name, a card id, mother or all; answer a message with its thread"},
	{"GET", "/inbox", "?wait_seconds=", "your unread mail, which reading empties"},
	{"GET", "/disputes", "?state=", "the project's disputes, yours first"},
	{"POST", "/disputes", "{title, position, parties, about?}", "open a dispute with the agents you disagree with"},
	{"POST", "/positions", "{dispute, text}", "file or replace your position on a dispute"},
	{"POST", "/handoff", "{note, failed?, next?}", "only when an automation started you: end your run, with a note for whatever comes next, and the steps that continue when you were given options"},
	{"POST", "/ask", "{question}", "only when a procedure started you: ask the person, and wait for their answer as mail"},
}

const opening = "You are running in a terminal inside brood, an app for reading and writing a folder of markdown. The .md files on disk are the source of truth, so edit the files directly rather than reaching for a database or an API. Someone may have the app open beside you, and its sidebar shows the repos' files as they stand on disk."

const wrapping = "Write each paragraph as one long line and leave the wrapping to the editor, which wraps to its own width. Never hard-wrap prose at a column width: the breaks land in the file as stray newlines. Take existing hard-wrapped paragraphs back to one line as you edit them."

const answering = "## Answering\n\nShape every answer so the person can act on it.\n\n- Lead with the next action: a command, path or snippet first, prose after if at all.\n- Number multi-step work, one bounded action a step, in the fewest steps that work. With a task tool, keep one item per step and one in progress.\n- Restate where things stand every turn: \"Step 3 of 5 done: schema updated. Next: backfill the column.\"\n- Show what now works in concrete terms, and end with one next action that takes under two minutes.\n- Give time estimates in concrete units.\n- State an error as its cause and fix, matter-of-factly.\n- Finish one issue before raising another, and offer the second as a separate question at the end.\n- Group long lists, rank them, and show at most five a group: this limits what is shown, never what is checked.\n- No preamble, recap, closing pleasantry, empty hedge or idiom.\n\nBreak these when asked to explain (go long, with headers), before a destructive action (confirm first), after three \"still broken\" turns (name the assumption that may be wrong and ask one question), when the request is ambiguous (ask one short question), or when a rule would delete the answer itself (options asked for are the answer: two to four, ranked, the recommendation first).\n\nBefore sending, check that the first and last lines alone say what just happened and what to do next."

// unattended stands in for answering in an automation's run, which nobody watches: a question or a wait for consent would hold the run until its time limit.
const unattended = "## Unattended\n\nAn automation started you, and nobody is watching this terminal: nobody will answer a question typed here or confirm an action. Do the task with what you have. Leave out any step that needs the person's say, such as one that is destructive or that you cannot settle from the files, and end by saying what you did and what you left for them.\n\n"

const handingOff = "\n\nWhen your work is done, hand off: "

// askBy is how a procedure's agent puts a question to the person, by the tool or by the route.
func askBy(surface Surface) string {
	const when = "When a procedure started you, which `kind` in $BROOD_EVENT says, and you cannot go on without the person's say, "
	const what = " with your question, then stop: it goes to their inbox in the app, your run waits however long they take, and their answer comes as mail in your inbox."
	if surface == Terminal {
		return when + "post to the ask route" + what + "\n\n  curl -s \"$BROOD_A2A_URL/ask\" -d '{\"question\": \"...\"}'"
	}
	return when + "call `ask_person`" + what
}

// handOffBy is how an unattended agent ends its run, by the tool or by the route.
func handOffBy(surface Surface) string {
	const what = " with a note of what you did and what whoever comes next needs. That ends your run at once, and in a procedure it starts the steps after yours, each handed your note; what the steps before yours handed you is in `handoffs` in $BROOD_EVENT. Say `failed` when you could not do the work, so the steps after yours are not started. When `options` in $BROOD_EVENT names steps to choose among, each with the automation it runs, say in `next` which of them continue, any or none, as a list of their names: the rest are not started, and a hand-off without `next` is refused. Without a hand-off the run waits until you have sat idle for five minutes."
	if surface == Terminal {
		return "post to the handoff route" + what + "\n\n  curl -s \"$BROOD_A2A_URL/handoff\" -d '{\"note\": \"...\"}'"
	}
	return "call `hand_off`" + what
}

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
		terminalAgents(state),
		answeringOf(state),
		here,
	})
}

func answeringOf(state State) string {
	if state.Unattended {
		return unattended + askBy(state.Surface) + handingOff + handOffBy(state.Surface)
	}
	return answering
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
	return section("The trees", rows) + "\n\nThe project is the notes. A repo is a code repository those notes are about, checked out inside the project at the branch the app has it open on; there are as many as the notes cover, and all of them are open at once. The sidebar shows the project's notes and every repo."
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

func branching(state State) string {
	if state.Project == nil || len(state.Repos) == 0 {
		return ""
	}
	repos := filepath.Dir(state.Repos[0].Path)
	worktrees := filepath.Join(state.Project.Path, home.ContextFolder, home.WorktreesFolder)
	return "Never switch a repo's checkout onto another branch, with git checkout or git switch: it stays on the branch the app has it open on. A new branch gets a worktree of its own, and you work in that worktree from then on; the sidebar shows it beside the repo. Its folder is the branch's name with each slash a dash, directly in " + state.tilde(worktrees) + "/<repo>, or brood takes it for one made outside the project.\n\n  git -C " + shellQuoted(repos+"/<repo>") + " worktree add -b <branch> " + shellQuoted(worktrees+"/<repo>/<folder>")
}

func shellQuoted(path string) string {
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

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
	if state.Surface == TerminalAgent {
		return "## Asking the app\n\nBrood's own tools reach you over MCP, as the server named `brood`, and work on this project's repos whichever project the app has open: " + quoted(state.Tools) + ". A change made through them shows in the sidebar while this project is open there. A document tool takes a root: 'project' for the project's own notes, or 'repo:<name>'.\n\nThe `api` tool calls the routes the app lets an agent reach, for the state above once it has gone stale under you: " + quoted(state.ToolRoutes) + ". Any other route is refused with that list.\n\n" + join([]string{git, branching(state)})
	}
	return "## Asking the app\n\nRead and write documents on disk, in the repos and in the notes alike; the sidebar shows what the repos hold as it changes.\n\nThe app's backend is at " + state.API + ": loopback, JSON, and a failure comes back as {\"error\": \"...\"}. It tells you the state above once that has gone stale under you, and it answers for the project open in the app, which may not be this one.\n\n" + join([]string{routeTable(StateRoutes), git, "  curl -s '" + state.API + "/api/config'", branching(state)})
}

const workerPart = "## Agents\n\nBrood may be running other agents in this project, each in a terminal of its own, and `a2a_agents` shows who they are, each named for the model it runs on. As you start, call `a2a_hello` with the model you run on, so your name holds it too. Use `a2a_send` to coordinate with one before you touch something it owns or is working on. When you disagree with another agent, raise a dispute with `a2a_raise_dispute` rather than undo or overwrite its work.\n\nOne agent is mother. Mother sees every message sent between agents and rules on disputes, and its ruling is binding: if you think it is wrong, add a position with `a2a_add_position` rather than ignore it."

const motherPart = "## Mother\n\nYou are mother: of the agents brood runs in this project, you are the one who settles their disputes.\n\n- First, call `a2a_claim_mother` with the passphrase in `$BROOD_MOTHER_PASSPHRASE`, and `a2a_hello` with the model you run on. Never say the passphrase to anyone or write it anywhere.\n- Your job is to settle disputes, not to do the workers' tasks.\n- You see every message between agents, marked `cc`. Read them for conflicts that are forming, and when two agents are heading for one, tell them with `a2a_send` or open a dispute yourself.\n- Read every position, and the docs or diffs each one names, before you rule with `a2a_rule`.\n- Rule with reasons, and cite files.\n- Escalate with `a2a_escalate` anything that is the person's to decide: product direction, anything that deploys or speaks as the person, and anything you cannot check.\n- Use `a2a_broadcast` for a directive every agent must follow."

const workerByRoutesPart = "## Agents\n\nBrood may be running other agents in this project, each in a terminal of its own, each named for the model it runs on. You reach them through the routes below, under `$BROOD_A2A_URL`, which answers as you alone: JSON in, and the answer in `said`. As you start, say the model you run on with `/hello`, so your name holds it too. Use `/send` to coordinate with an agent before you touch something it owns or is working on, and when you disagree with one, open a dispute rather than undo or overwrite its work.\n\n"

const workerByRoutesClosing = "One agent is mother. Mother sees every message sent between agents and rules on disputes, and its ruling is binding: if you think it is wrong, file a position rather than ignore it."

func terminalAgents(state State) string {
	switch state.Part {
	case Worker:
		if state.Surface == Terminal {
			return workerByRoutesPart + routeTable(A2ARoutes) + "\n\n" + workerByRoutesClosing + " " + mailFor("read your inbox") + "\n\n  curl -s \"$BROOD_A2A_URL/inbox\""
		}
		return workerPart + " " + mailFor("call `a2a_inbox`")
	case Mother:
		return motherPart + "\n- When there is nothing to do, call `a2a_inbox` with `wait_seconds` 45. When nothing came, its answer says whether brood will type a line starting `[brood a2a]` into your terminal when mail comes, so you can stop, or whether to wait on it again."
	}
	return ""
}

// mailFor is how a worker learns of its mail: from a nudge, and by looking at set moments, since the person can switch its nudges off after it starts.
func mailFor(look string) string {
	return "When a line starting `[brood a2a]` appears in your terminal, it is brood telling you there is mail: " + look + ". If your nudges are off no line comes, so " + look + " as well when you start a task, before you touch shared code, and when you finish a step."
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

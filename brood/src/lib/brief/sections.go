package brief

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/project"
)

const opening = "You are running in a terminal inside brood, an app for reading and writing a folder of markdown. The .md files on disk are the source of truth, so edit the files directly rather than reaching for a database or an API. Someone may have the app open beside you, and its sidebar shows the project's files as they stand on disk.\n\nWrite each paragraph as one long line and leave the wrapping to the editor, which wraps to its own width. Never hard-wrap prose at a column width: the breaks land in the file as stray newlines. Take existing hard-wrapped paragraphs back to one line as you edit them."

const treesTold = "The project is the notes. A repo is a code repository those notes are about, checked out inside the project; there are as many as the notes cover, and all of them are open at once. The sidebar shows the project's notes and every repo."

const gitTold = "A repo's repository is yours, and git is how you read its history and commit in it."

const agents = "## Agents\n\nBrood may be running other agents in this project, each in a terminal of its own, and `a2a_agents` shows who they are, each named for the model it runs on. As you start, call `a2a_hello` with the model you run on, so your name holds it too. Use `a2a_send` to coordinate with one before you touch something it owns or is working on, and when you disagree with one, tell it rather than undo or overwrite its work. When a line starting `[brood a2a]` appears in your terminal, it is brood telling you there is mail: call `a2a_inbox`. If your nudges are off no line comes, so call `a2a_inbox` as well when you start a task, before you touch shared code, and when you finish a step."

const askingThePerson = "When you cannot go on without the person's say and they may not be watching this terminal, call `ask_person` with your question, then stop: it goes to their inbox in the app, and their answer comes as mail in your inbox."

const answering = `## Answering

Shape every answer so the person can act on it.

- Lead with the next action: a command, path or snippet first, prose after if at all.
- Number multi-step work, one bounded action a step, in the fewest steps that work. With a task tool, keep one item per step and one in progress.
- Restate where things stand every turn: "Step 3 of 5 done: schema updated. Next: backfill the column."
- Show what now works in concrete terms, and end with one next action that takes under two minutes.
- Give time estimates in concrete units.
- State an error as its cause and fix, matter-of-factly.
- Finish one issue before raising another, and offer the second as a separate question at the end.
- Group long lists, rank them, and show at most five a group: this limits what is shown, never what is checked.
- No preamble, recap, closing pleasantry, empty hedge or idiom.

Break these when asked to explain (go long, with headers), before a destructive action (confirm first), after three "still broken" turns (name the assumption that may be wrong and ask one question), when the request is ambiguous (ask one short question), or when a rule would delete the answer itself (options asked for are the answer: two to four, ranked, the recommendation first).

Before sending, check that the first and last lines alone say what just happened and what to do next.`

const unattended = "## Unattended\n\nYou are running one of the project's agents, and nobody is watching this terminal: nobody will answer a question typed here or confirm an action. Do the task with what you have. Leave out any step that needs the person's say and that you cannot ask for, such as one that is destructive, and end by saying what you did and what you left for them."

const handingOff = "When your work is done, call `hand_off` with a note of what you did and what whoever comes next needs. That ends your run at once. Say `failed` when you could not do the work. Without it the run waits until you have sat idle for five minutes. While a question of yours is in the person's inbox your run waits however long they take."

const here = "## Here\n\nNever commit or push in a repo unless you were asked to. Never edit brood's config.json by hand: the app is how it changes."

// A route an agent may read for the state the brief opened with.
type StateRoute struct {
	Route string
	Tells string // what it tells the agent
}

// Every route an agent may read for that state.
var StateRoutes = []StateRoute{
	{Route: "/api/config", Tells: "what is open: the profile, the project, the projects opened lately"},
	{Route: "/api/projects", Tells: "every project, and where its folder is"},
	{Route: "/api/terminal-agents", Tells: "the agents a terminal opens as, and the line each runs by default"},
}

// Says which profile and project are open, and where the shell starts.
func (b Brief) place() string {
	profile := b.Profile
	if profile == "" {
		profile = "none yet"
	}
	rows := [][2]string{
		{"profile", profile},
		{"project", filepath.Base(b.Project) + " — " + b.tilde(b.Project)},
		{"cwd", b.tilde(b.Folder)},
	}

	return "## Where you are\n\n" + table(rows)
}

// Says where the notes and each repo are, and which of them the shell starts in.
func (b Brief) trees() string {
	rows := [][2]string{}
	for _, root := range b.roots {
		name := "repo " + root.Label
		if root.Name == project.ProjectRoot {
			name = "project"
		}
		folder := b.tilde(root.Folder)
		if root.Folder == b.Folder {
			folder += "   ← you are here"
		}
		rows = append(rows, [2]string{name, folder})
	}

	return "## The trees\n\n" + table(rows) + "\n\n" + treesTold
}

// Lists the skills the project carries, or says nothing when it carries none.
func (b Brief) skillsCarried() string {
	if len(b.skills) == 0 {
		return ""
	}

	return fmt.Sprintf("## Skills\n\nReusable workflows this project carries, filed under %s, one folder per skill with its scripts beside a SKILL.md. The line here is only the trigger: read a skill's SKILL.md in full before running it, and take what it needs, credentials and endpoints, from the environment, never from a file.\n\n%s", b.tilde(filepath.Join(b.Project, SkillsFolder)), listed(b.skills))
}

// Lists the personas the project carries, or says nothing when it carries none.
func (b Brief) personasCarried() string {
	if len(b.personas) == 0 {
		return ""
	}

	return fmt.Sprintf("## Personas\n\nThe voices this project carries, for an agent to wear, each a PERSONA.md under %s:\n\n%s", b.tilde(filepath.Join(b.Project, PersonasFolder)), listed(b.personas))
}

// Returns what the project carries as a table of names and descriptions.
func listed(carried []Carried) string {
	rows := [][2]string{}
	for _, one := range carried {
		rows = append(rows, [2]string{one.Name, one.Description})
	}

	return table(rows)
}

// Says how to answer the person, or for a run nobody watches that nobody will answer it, and how to end it through brood's tools.
func (b Brief) answering() string {
	if !b.Unattended {
		return answering
	}
	if b.Surface == OverMCP {
		return unattended + "\n\n" + handingOff
	}

	return unattended
}

// Says how to read brood's state once it has gone stale, the way the surface reaches it.
func (b Brief) asking() string {
	if b.Surface == OverMCP {
		routes := []string{}
		for _, route := range StateRoutes {
			routes = append(routes, "`"+route.Route+"`")
		}

		return fmt.Sprintf("## Asking the app\n\nBrood's own tools reach you over MCP, as the server named `brood`. Its `api` tool reads the state above once it has gone stale under you, from one of these routes: %s. Read and write documents on disk, in the repos and in the notes alike; the sidebar shows what is there as it changes.", strings.Join(routes, ", "))
	}

	rows := [][2]string{}
	for _, route := range StateRoutes {
		rows = append(rows, [2]string{"GET " + route.Route, route.Tells})
	}

	return fmt.Sprintf("## Asking the app\n\nRead and write documents on disk, in the repos and in the notes alike; the sidebar shows what is there as it changes.\n\nThe app's daemon is at %s: loopback, JSON, and a failure comes back as {\"error\": \"...\"}. It tells you the state above once that has gone stale under you.\n\n%s\n\n  curl -s '%s/api/config'", b.URL, table(rows), b.URL)
}

// Says how to work on a branch without moving a repo's checkout, or nothing when the project has no repo.
func (b Brief) branching() string {
	if len(b.roots) < 2 {
		return ""
	}
	worktrees := filepath.Join(b.Project, project.ContextFolder, project.WorktreesFolder)

	return fmt.Sprintf("%s\n\nNever switch a repo's checkout onto another branch, with git checkout or git switch: the person has it open. A new branch gets a worktree of its own, and you work in that worktree from then on. Its folder is the branch's name with each slash a dash, directly in %s/<repo>.\n\n  git -C %s worktree add -b <branch> %s", gitTold, b.tilde(worktrees), shellQuoted(filepath.Join(b.Project, project.ReposFolder, "<repo>")), shellQuoted(filepath.Join(worktrees, "<repo>", "<folder>")))
}

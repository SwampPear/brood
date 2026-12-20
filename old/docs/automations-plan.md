# Plan: automations, and the decision and reasoning models

**Status: every decision is taken. All seven steps are built.** Port automations: a markdown file in a project's `automations/` folder whose frontmatter is a graph of triggers and the agents they run, each step told what the ones before it handed off. Port with them the two models the person sets in Settings: the decision model, which chooses where a run goes on to, and the reasoning model, which writes JSON for extensions. The old code is `old/backend/internal/{automation,models}`, `old/backend/internal/api/{automations,models}.go`, the `automations` folders under `old/frontend/src/{components,hooks,utils}`, and `ModelsPanel.tsx`, `ModelDialog.tsx` and `ModelHosts.ts`.

## Where this starts

- Most of what a step needs is here already. `agent/runner.rs` runs an agent in a shell with no page, takes its `hand_off` note, times it out and logs it. `inbox/` takes its questions. `agent/triggers.rs` polls GitHub. An automation is a graph over those.
- Three automations are in use in the brood project, and they set the order of work. `Refactor` is run by hand. `PR Review` starts on a pull request and is a chain of three. `Suggestions` is run by hand and has a decision that splits its work between two steps. None uses a schedule.
- Those three files must work as they are. The old app reads the same folder, so nothing in the format changes, and the one key added, `layout:`, is for the page alone.
- The worktrees plan is being built in this checkout and edits `watcher.rs` and `project.rs`, which step 1 here also edits. Its step 1 is committed first.

## Principles

- **Carry the behavior, not the shape.** The old runner was a set of callbacks under one lock. Here one task owns a run, as one task follows each agent's run.
- **The file is the one record of an automation.** The page edits its text through the same save as any file, so there are no routes to save, make, rename or delete one.
- **A step is an ordinary agent's run.** It has the same shell, limits, inbox and log entry, and nothing in those knows about automations.
- **One thing starts things.** Triggers live in automations alone (decision 1).

## Decisions

1. **Triggers move from agents to automations, and `onPullRequest` and `onIssue` go.** Taken. The GitHub plan left this choice for now. Two places for a trigger means two pages to look in to learn why something started. `triggers.rs` is kept and pointed at automations; the two keys, the agent's `notice` and step 3 of the GitHub plan (the fields on the agent's page) are dropped. No agent in the brood project has either key. The cost: starting one agent on a pull request takes an automation of two nodes. The alternative is to keep both, and poll for both.
2. **Decisions are ported with the decision model, and the reasoning model comes with it.** Taken. Both work as they do in the old app: the same three hosts (OpenRouter, the Vercel AI Gateway, and Other with a base URL), the same defaults, the same `models.json`, and the same panel. No automation asks the reasoning model; extensions do, through `brood.generate`, so `brood.decide` and `brood.generate` come too. In the old app an extension needed a permission for each, which the person granted. Only brood's own extensions are ported, so here neither asks; the permissions come back with extensions of a person's own.
3. **Three new dependencies, and a fourth with the models.** Taken.
   - `serde-saphyr` 3 in the daemon, to read the nested YAML. `serde_yaml` is archived and `serde_yml` is deprecated. The three files in use read the same through it.
   - `yaml` 2 in the frontend. It edits one part of a document and keeps the comments and layout of the rest, which the page needs to change only what was changed.
   - `@xyflow/react` 13 in the frontend, for the diagram, as in the old app.
   - `reqwest` 0.13 in the daemon, at step 5, to call the hosts.
4. **A step that names an agent that is missing or cannot run is a problem with the automation.** Taken, and new: the old app found out only when the run reached that step, which can be an hour in. The cost: renaming an agent stops the automations that name it until they are changed, and each says so.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `automation.go`: parsing, and what makes a file unable to run (loops, unknown nodes, fan-out) | **Port** as `automation/file.rs` | The rules are right. |
| `automation.go`: write, format, create, delete; `Rename` in the runner | **Drop** | The general file routes do it. A renamed automation's past runs stay under its old name, as an agent's do, and one on a schedule counts as never run, so it runs at the next check. |
| `runner.go`: `settle`, `startedBy`, `withHandoffsOf`, `outcomeOf` | **Port** as `automation/graph.rs` | Plain functions over a run, with most of the old tests. |
| `runner.go`: `flight`, `advance`, `Told`, the lock | **Replace** with one task per run | It waits on its steps and on being stopped. |
| `Answer`, and a step's `question` and `answer` | **Drop** | The inbox answers any agent by its shell. |
| `BROOD_EVENT` | **Replace** with sections at the end of the task | As the GitHub plan did. |
| `clock.go`: `every` | **Port** into the triggers' loop | One loop, which looks at schedules before it polls, so a schedule due goes first. |
| `connectors.go` | **Move** `agent/triggers.rs` to `automation/triggers.rs` | Decision 1. |
| `keepingSchedules` | **Replace** by keeping the last 50 runs of each automation | A busy automation then cannot push out the run another's schedule counts from. |
| `.brood/automations/runs.json` | **Port** as `run-log.json` beside it | The old app writes its own form in the same projects. Past runs are not carried over. |
| `automation/decide.go` | **Port** as `automation/decide.rs` | Decision 2. |
| `models/{settings,call,decide,generate}.go` and their routes | **Port** as `models/` and `api/models.rs` | Decision 2. |
| `ModelsPanel.tsx`, `ModelDialog.tsx`, `ModelHosts.ts` | **Port** into Profile Settings | Its words also name automations now, which ask the decision model. |
| `decide` and `generate` in `ExtensionMethods.ts` and the SDK | **Port**, without their permissions | Decision 2. |
| `AutomationDiagram.tsx`, `ScheduleField.tsx`, `GitHubRepoField.tsx`, `AutomationGraph.ts`, `Schedule.ts`, `GitHubTrigger.ts` | **Port** | The page the person knows. |
| `AutomationTerminalAgents.tsx`, `AutomationDecision.tsx` | **Replace** with a list of the run's steps under the diagram | Each has its outcome, its note and Open terminal, which opens the same tab an agent's run does. The cost, as with agents: a step's screen is gone once it ends. |
| `useFileDraft`, and the changed-elsewhere notice | **Replace** with `useDocText` | Every other file is edited through it. |

## Daemon

1. **`automation/file.rs`** reads `automations/*.md` into `Automation { name, active, nodes, problem }`, with the nodes in the file's order. `Trigger` is an enum: `Manual`, `Every(Duration)`, `GitHub { repo, on }`. A duration is written as Go writes one (`1h30m`) and is a minute or more. The problem is worked out with the project's agents, for fan-out and decision 4.
2. **`automation/graph.rs`** holds the rules of a run:
   - A step waits for every node it comes after. It starts if one of them ended and let it go on.
   - A step after one that failed, timed out or was interrupted is skipped, and so is everything after it. A branch apart from it carries on.
   - A trigger that did not fire is skipped, so Run, which fires all of them, starts every branch.
3. **`automation/runner.rs`**: `run(project, name, fired, subject)` writes the run to the log and spawns its task. The task settles the graph, starts what is ready, logs, then waits for the next step to end or for a stop. A stop skips what has not started and ends the shells of what has.
   - An automation runs once at a time. One logged as `running` by a daemon that has stopped is read as `interrupted`, its unstarted steps as skipped. It is not resumed.
   - It follows a project's rename and lets its runs go when the project is deleted, as `agent::Runner` does.
   - Two steps that run the same agent at once clash, since an agent runs once at a time: the second fails and says so, as before.
4. **`agent::Runner::run`** also answers a `oneshot` that gives the run once it has ended, which the route for agents ignores. `started_by: Option<String>` becomes `Cause { started_by, handoffs }`. `command_for` writes `## What started this run` (`PR Review, step fix, after review`), then each note under `### What review handed off`. What GitHub opened is the trigger's note, so the first step reads its number and link there.
5. **`automation/triggers.rs`** is the loop in `agent/triggers.rs`, with active automations in place of agents.
   - A trigger is known by its project, automation, node and settings. What was opened waits while the automation, or the agent of a step right after the trigger, is running.
   - A schedule is due its interval after the automation's last run that GitHub did not start, with the old 30 seconds of slack. One that has never run is due at once. Times missed while brood was off are made up with one run.
   - `$BROOD_GITHUB_POLL_SECONDS` stays.
6. **Routes**, in `api/automations.rs`: `GET /api/automations?project=` answers each automation's name, `active`, `problem` and `notice`, and the runs; `POST /api/automations/run {project, name}` starts one; `DELETE /api/automations/run?project=&name=` stops it.
7. **`Event` gains `Automations`**, published when a run moves on, a notice changes, or the watcher hears a file in `automations/`.
8. **`models/`** has `settings.rs`, `call.rs`, `decide.rs` and `generate.rs`.
   - `models.json` stays in the user data folder in the form the old app writes, so a key saved there works here. It is written readable by its owner alone.
   - A key is sent to its host and nowhere else. A page is told only whether one is saved. A base URL has to be `https://`, except on this computer.
   - The limits are as they were: a decision reads 32,000 bytes and has 20 seconds; a generation reads 200,000 and has 120 seconds.
   - The routes keep their old names: `GET` and `PUT /api/models/settings`, `POST /api/decide` and `POST /api/generate`.
9. **`automation/decide.rs`** splits each note at its blank lines, asks the decision model which step each part is for, and hands each chosen step its parts and those for every step. A stop drops the request. An agent's file takes `type: decision` in place of a terminal agent, and one cannot be run by hand.

## Frontend

1. **`utils/automations/AutomationFile.ts`** reads the nodes out of the file's text and answers the text with one change made: a node added, changed, renamed or removed, a link made or cut, `active` switched. Text it cannot read is shown as text, with the daemon's problem over it.
2. **The sidebar** lists the automations under the agents, with New Automation, and dims those that are not active. This is the second list of its kind, so `AgentsTree.tsx` and the helpers in `Agents.ts` become one `NamedFilesTree` that both use.
3. **`AutomationView.tsx`** is the page for a file directly in `automations/`, which `DocView` picks as it picks `AgentView`. It has the name, Active, Run or Stop, Show as text and Delete, then the problem or notice, the diagram, and the latest run's steps.
4. **The diagram** is drawn on the canvas charts are drawn on, `frontend/src/canvas`, so both select, move, join, name, copy, delete and undo alike. `AutomationModel.ts` is what that canvas asks of an automation's file. Nodes are laid out from their links until one is moved, whose place is then written under `layout:`, a key neither daemon reads and the old app drops when it saves the file. Each node is edited on its card, outcomes are shown as colors, and an add button offers Agent, Schedule, Manual, Pull Request and Issue. GitHub is always offered, since there is no connection to make first. A repo is written when it is left or Enter is pressed, so a name half typed is not polled.

## Order of work, one commit each

1. Files, the graph, the runner and the routes, run by hand. **`Refactor` runs from its route.**
2. Triggers, with the agent's keys taken out. **`PR Review` starts on a pull request.**
3. The list and the page, showing the diagram and the run, with Run, Stop and Active. **Both can be used from the app.**
4. Editing on the diagram. **An automation can be made in the app.**
5. The models: `models/`, its routes, and Models in Profile Settings. **Both models and their keys are set in the app.**
6. Decisions: `type: decision`, `automation/decide.rs`, and the run's `chose` and `handed`, shown among its steps. The agent's page offers Decision Model beside the terminal agents. **`Suggestions` runs.**
7. `brood.decide` and `brood.generate` in the SDK and the bridge, with `extensions/README.md`. **An extension can ask both models.**

Step 5 depends on none of the others, so it can be built first or beside them.

Each is reviewed against `.agents/review.md` in a fresh session. The work can stop after any of them.

## Before step 2 is used

- **Both apps would start `PR Review` on the same pull request.** Each daemon polls for the project it has open, and both read `active` from the same file. From step 2 on, keep the brood project open in one of them at a time.
- `agents/Refactor Suggestion.md` reads past notes from `.brood/automations/runs.json`. It has to be told of `run-log.json` as well. That file is the person's, so it is theirs to change or to ask for.

## Tests

- **`daemon/tests/automation.rs`**, from `automation_test.go` and `runner_test.go`: the three files in use read as their graphs; each way a file cannot run, and its words; branches run together and a step after two waits for both; a failed step skips what follows it and not a branch apart; stopping; a missing agent; a run left by a stopped daemon; a note reaches the next step's task.
- **`daemon/tests/triggers.rs`** changes on purpose, from agents to automations. Added: an inactive automation is not polled; what comes while the first agent is busy waits; a schedule is due, is passed over while its automation runs, goes before what waits, and counts past the runs GitHub started.
- **`daemon/tests/agent.rs`**: the tests of `onPullRequest` and `onIssue` go with the keys, on purpose.
- **`daemon/tests/models.rs`**, from the three files in `old/backend/tests/models`, against a local server: each request and answer in its host's shape; a refusal; a fence taken off; an answer cut short; no key, so nothing is sent; a failure in the host's words; a key kept for its owner alone and never shown; a `models.json` the old app wrote reads the same.
- **`daemon/tests/decide.rs`**, from `decide_test.go`, against the same server: a note is split among the steps its parts are for; an answer that was not offered, or is unsure, counts as every step; no key fails the step and says where to set one.
- **`frontend/tests/utils/`**: `AutomationGraph` and `Schedule` come over; each edit to a file changes only its own lines and keeps a comment.
- **`tests/automations/automations.e2e.ts`**, from the old file of that name: one built on the page is saved and runs its steps in order; Stop; a node renamed keeps its links; a schedule edited on its node; a change made elsewhere shows; a file that cannot run says why; a step's terminal opens; a decision starts only what it chose.
- **`tests/automations/github.e2e.ts`**: a pull request opened after the first poll starts the automation, whose first task has the link and not the title. The fake `gh` the GitHub plan describes is added to `tests/fixtures/brood.ts`.
- **`tests/settings/models.e2e.ts`** and **`tests/extensions/modelCalls.e2e.ts`**, from the old files of those names.
- No test starts a real agent, reaches GitHub or asks a real model.

Run one end-to-end file at a time while working, and the whole suite once after step 4 and once after step 7.

## Later

Resuming a run after a restart; running a step in a worktree; a step that waits for the person's approval; schedules at a time of day; which automation a question in the inbox came from; and a decision's reasoning shown on the page.

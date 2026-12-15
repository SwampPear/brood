# Plan: GitHub starts an agent

**Status: built, then changed by the automations plan: the triggers are an automation's, `onPullRequest` and `onIssue` are gone, and step 3 is dropped.** Port the old GitHub connector: a new pull request or issue in a repo starts a run. The old code is `old/backend/internal/connector/`, `old/backend/internal/automation/connectors.go`, `old/backend/internal/api/connectors.go`, and `ConnectorsPanel.tsx`, `GitHubTrigger.ts` and `GitHubRepoField.tsx` in `old/frontend/src`. The same code on `main` is identical.

## Where this starts

- In the old app GitHub could start only an automation, and automations are not ported. Agents and their runs are, so here GitHub starts an agent (decision 1).
- The agent's page is uncommitted in this worktree, and this plan edits the same files (`runner.rs`, `AgentFile.ts`, `AgentView.tsx`). That work is committed first.
- The old connector only read from GitHub. It opened no pull requests and wrote no comments, and neither does this. Cloning a remote in New Repo is git, and belongs to the port of repos.

## Principles

- **Carry the behavior, not the shape.** The `Connector` interface, its registry and its generic routes served one service. A second service can bring them back.
- **The agent's file is the one record of what starts it.** Nothing is saved anywhere else.
- **An agent is told a number and a link, never a title, branch or body.** Those are written by whoever opened the pull request, and the default lines run agents with no permission prompts.

## Decisions, each taken as recommended

1. **GitHub starts an agent directly, rather than waiting for automations.** Recommended, as the inbox did not wait for them either. Two flat keys in the agent's frontmatter, each a repo, and a file may have both:

   ```
   ---
   terminalAgent: claude
   onPullRequest: SwampPear/brood
   onIssue: SwampPear/brood
   ---
   ```

   `utils/frontmatter.rs` already reads these, so no YAML library is needed. The cost: when automations arrive, a trigger can live in two places, and we choose then whether these keys stay. The alternative is to port automations first (the old runner, file format, clock and editor) and GitHub after.
2. **Reach GitHub through the `gh` CLI, rather than a pasted token.** Recommended. It removes the token file, the three connector routes, the settings panel, and the HTTP and TLS crates the daemon would otherwise need. An agent that reviews a pull request can use the same login. The cost: `gh` must be installed and signed in on the machine, and brood sees every repo that login can read. The alternative is the old form: a token pasted in Settings and kept in `connectors.json`, readable by the person alone.
3. **Only an owner, member or collaborator of the repo can start a run.** Recommended, and new: the old app let anybody. On a public repo a stranger can open a pull request, and the agent it starts reads that text with permission prompts off. GitHub lists each author's `author_association`, so this is one field. The cost: pull requests from outside contributors and bots such as Dependabot start nothing.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `github.go`: the lists, paging, and the highest number seen as the cursor | **Port** as `daemon/src/github.rs` | Pull requests and issues share one count, so a number is after another or it is not, whatever the clocks say. |
| `github.go`: HTTP and the token | **Replace** with `gh api` | Decision 2. |
| `connector.go`, `connectors.json`, `/api/connectors`, `ConnectorsPanel.tsx`, `useConnectors.ts` | **Drop** | Decision 2. `gh auth login` in a terminal tab is the connection. |
| `automation/connectors.go`: poll each minute, look each 5 seconds, a first poll only marks the place, what is new waits while the agent runs | **Port** as `daemon/src/agent/triggers.rs` | The behavior is right. |
| The same file: following a rename, and keeping the place of a file with a problem | **Drop** | Either starts over, as a trigger just written does. The cost: what was opened before the next first poll, or was still waiting, starts nothing. |
| The same file: a schedule due goes first | **Later** | It comes with schedules. |
| `BROOD_EVENT` | **Replace** with a section at the end of the task | Every terminal agent already reads its task. |
| `NoticeOf`: why the latest poll failed | **Port** as `notice` on an agent | `problem` means the file cannot run, and this one still can, by hand. |
| `GitHubTrigger.ts`, `TriggerActions.ts`, `GitHubRepoField.tsx` | **Replace** with two fields on the agent's page | There is no menu or graph to put a trigger in. |

## Daemon

1. **`github.rs`**, one file as `a2a.rs` is. `GitHub { program }` runs `gh api --hostname github.com` through `tokio::process`, a feature of a crate already here, with `kill_on_drop` and a 30-second limit.
   - `opened_since(repo, Opened::PullRequest | Opened::Issue, highest)` answers the numbers opened since, oldest first, and the new highest. It reads only `number`, `pull_request` and `author_association`.
   - Each failure is worded by brood, and what GitHub wrote is left out: `gh` is not installed; nobody is signed in (exit status 4), so run `gh auth login`; the login was refused (`HTTP 401` on stderr); there is no such repo that the login can read (`HTTP 404`); any other status, by its number; no status at all, GitHub could not be reached.
2. **`agent/file.rs`** gains `on_pull_request` and `on_issue`, both `Option<String>`. A value that is not `owner/name` is the file's `problem`, and the message about an unknown key names the new ones.
3. **`agent/triggers.rs`** holds `(project, agent, opened, repo) → { highest, waiting, polled_at, failure }` in memory.
   - Each look reads the open project's agents, polls the triggers that are due, reads the agents again, and starts a run on the first thing waiting for each trigger. An agent already running refuses it, so it waits. The second read means a trigger removed during a slow poll starts nothing.
   - A place whose trigger is gone is dropped, and so is every place of a project that is no longer open.
   - A start refused as `Taken` stays waiting. Any other refusal is let go: the runner has already logged it as a failed run, and trying again every five seconds would fill the log.
   - A `failure` that changes publishes `Event::Agents`. The notice is the first failure of an agent's two triggers, and names the repo.
   - The loop stops with the events hub. A start under way is seen through before the shells are closed, so none is left running.
4. **`Run` gains `started_by: Option<String>`**, such as `SwampPear/brood#17 — https://github.com/SwampPear/brood/pull/17`, and none for a run by hand. `command_for` puts it under the instructions as `## What started this run`. Runs already in `run-log.json` read as none.
5. **`api/agents.rs`**: the body of `run` becomes `start(state, project, name, started_by)`, which the route and the triggers both call. `GET /api/agents` adds `notice` to each agent. No route is added.
6. **`main.rs`** spawns the loop. `$BROOD_GITHUB_POLL_SECONDS` sets the time between polls, 60 by default, so the end-to-end tests do not wait a minute. It is a whole number of 1 or more, and anything else stops the daemon from starting.

## Frontend

1. **`types/Agent.ts`**: `notice` on `Agent` and `startedBy` on `AgentRun`.
2. **`utils/agents/AgentFile.ts`**: the two keys join `Key` and `readAgentText`, with one `withRepo(text, key, repo)`. An empty repo removes the line, as an empty model does.
3. **`components/agents/GitHubFields.tsx`**, under the instructions: `New pull request in` and `New issue in`, two optional `TextField`s with the placeholder `owner/name`. Each is written when it is left or Enter is pressed, since the page saves as you type and a name half typed would be polled.
4. **`AgentView.tsx`** shows `notice` where it shows `problem`, with Run still enabled, and what started the last run beside its summary.

## Order of work, one commit each

1. `github.rs` and its tests. Nothing calls it yet.
2. The two keys, `started_by`, `start` and the triggers, with `daemon/README.md`. **A file written by hand is started by GitHub here.**
3. The fields, the notice and what started the last run, with the end-to-end tests. **It can be set up from the app here.**

Each is reviewed against `.agents/review.md` in a fresh session.

## Tests

- **`daemon/tests/github.rs`**, from `github_test.go`, with a script standing in for `gh`: each thing opened is answered once, oldest first; a second page is read; pull requests among the issues are passed over; an outsider's is passed over and still moves the highest number on; each failure has its own words, with nothing GitHub wrote in them.
- **`daemon/tests/triggers.rs`**, from `connectors_test.go`, less what was dropped: a first poll starts nothing; two opened together start two runs, one after the other; what came while polls failed starts once one works; a trigger removed during a poll starts nothing; a start that fails is not tried again; a project that is not open is not polled.
- **`daemon/tests/agent.rs`**: the keys are read, a bad repo is a problem, the task ends with what started it, and an old log still reads.
- **`frontend/tests/utils/agentFile.test.ts`**: setting and clearing a repo changes only its line.
- **`tests/agents/github.e2e.ts`**: a repo typed on the page is written to the file; a pull request opened after that starts the agent, whose task has the link and not the title; being signed out shows on the page and goes once signed in.
- **No test reaches GitHub.** `tests/fixtures/brood.ts` puts a fake `gh` first on every daemon's PATH, beside the fake folder dialog, so the person's own login is never used.

Run one end-to-end file at a time while working, and the whole suite once after step 3.

## Later

Other things to start on, such as a comment, a review or a failed check; opening a pull request from the app; a mark in the sidebar for an agent whose trigger is failing; picking a repo from the project's own remotes; and GitHub Enterprise.

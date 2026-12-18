# Running an Automation

A run starts when a trigger fires, or when you select ***Run*** on the automation's page. Each step's agent works unattended in a terminal of its own, hands off a note, and the run moves on.

## Run It by Hand

Open the automation and select ***Run***. Running by hand fires every trigger at once, active or not. An automation runs once at a time, so ***Run*** turns into ***Stop*** while it goes.

## Watch a Run

Each node on the canvas shows how the latest run went: running, ended, failed, or dimmed when it was skipped or not chosen. Select ***Terminal Agents*** to see one tab per step that has started, with its live terminal, any error, and the note it handed off. A decision's tab shows which steps it chose and why.

A step that is stuck in its terminal, such as at a login prompt, is listed in your [inbox](../workflow/agents-working-together.md).

## How Steps Pass Work On

1. A step waits until every node before it is done.
2. It receives the notes those steps handed off, under the heading `## What started this run`, after its own instructions.
3. When it finishes, it hands off a note of its own for the steps after it.

A step is skipped when a step before it did not end well, and not chosen when a decision before it sent the run elsewhere.

## Schedules and GitHub

A schedule runs at most once a minute. One that has never run starts at once, and runs missed while brood was off count as one.

A GitHub trigger checks its repo every minute. It starts runs only for pull requests or issues opened while brood is running, and hands the first step the item's number and link.

## Stop a Run

Select ***Stop***. Running steps end, and steps that have not started are skipped.

## Run History

The automation's page shows how its last run went, when it started, and how long it took. brood keeps the latest 50 runs of each automation in `.brood/automations/run-log.json`.

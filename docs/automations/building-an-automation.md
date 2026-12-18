# Building an Automation

An automation chains [agent files](../workflow/agent-files.md) into a run: a trigger starts it, and each step is an agent that picks up the note the step before it handed off. You build one on a canvas, and brood saves it as a markdown file in the project's `automations/` folder.

![The Software Factory automation: a GitHub issue trigger, then triage, a fix-or-feature decision, planning, implementation, review and a pull request](../images/automation-software-factory.png)

## Create an Automation

Select **+** beside ***Automations*** in the sidebar. brood makes `automations/Untitled.md` and opens its canvas. Rename it from the title at the top of the page.

## Add Nodes

Select ***Add Node*** on the canvas and pick what to add:

| Node | What it does |
|---|---|
| ***Trigger → Manual*** | Starts the run when you select ***Run***. |
| ***Trigger → Schedule*** | Starts the run every so many minutes, hours or days. |
| ***Trigger → GitHub → Pull Request*** | Starts the run when a pull request opens in a repo, written as `owner/name`. |
| ***Trigger → GitHub → Issue*** | Starts the run when an issue opens in a repo. |
| ***Trigger → Input*** | Starts the run when another automation runs this one as a step. |
| ***Agent*** | A step that runs one of the project's agents. |
| ***Automation*** | A step that runs another automation, one with an Input trigger and an Output. |
| ***Output*** | Hands the run's notes back to the automation that ran this one. |

Double-click a node's name to rename it.

## Connect Nodes

Drag from a node's right handle to the next node's left handle. A step runs once every node before it is done, and receives the notes they handed off. Each node goes on to one node only, unless it is a decision.

## Decisions

A decision is a step that routes the run. It reads the notes it is handed, splits them into parts, and asks the decision model which of the steps after it each part is for. The run goes on only to the steps it chose, each with its own parts.

To make one, create an agent and select ***Terminal Agent → Decision Model*** on its page. Its instructions say how to choose among the steps after it. A decision goes on only to agent steps and the output.

Decisions need a decision model, set in ***Profile Settings → Models*** with your own API key for OpenRouter, Vercel AI Gateway or another host. The key is billed to your account.

## Turn It On

Triggers start an automation only while its ***Active*** switch is on, and only in the open project. An inactive automation is dimmed in the sidebar, and you can still run it by hand.

# Agents Working Together

Agents in the same project can find each other, send each other messages, and ask you questions. They do it through brood's own tools, which every agent gets when it starts.

## Names

Each agent is named for the model it runs on and a number, such as `claude-opus-5-5#2`. An agent that has not said its model yet goes by its agent's id, such as `claude#2`.

## Messages

An agent can list the project's other agents, send a message to one of them or to all, and read its own inbox. With nudges on, brood types a line into an agent's terminal when mail arrives, once the agent has gone quiet:

```text
[brood a2a] There is mail for you. Read your inbox.
```

brood nudges each agent at most once every 30 seconds. Turn nudges off for an agent in ***Profile Settings → Terminal Agents***.

## Your Inbox

When an agent needs your say, it asks you, and the question lands in your inbox: the button at the right end of the top bar, which shows a dot while anything is waiting. Each question shows who asked it. Type your answer and select ***Send***, and it reaches the agent as mail. Select ***Dismiss*** to drop it, or ***Open terminal*** to go to the agent.

The inbox also lists [agent runs](agent-files.md) stuck in their terminal, such as at a login prompt or a question about trusting the folder. Select ***Open terminal*** to answer it there.

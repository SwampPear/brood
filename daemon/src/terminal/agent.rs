//! The terminal agents: programs a terminal can open as.

/// A program a terminal can open as. Whatever else it needs, a config folder or a model, is said in its command.
#[derive(Debug, Clone, PartialEq, Eq, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Agent {
    pub id: &'static str,
    pub default_command: &'static str,
    /// The models an agent is offered for this terminal agent, each as its --model takes it. A file may name one that is not listed.
    pub models: &'static [&'static str],
}

/// Every terminal agent, in the order they are offered. Each runs its default command until a profile writes its own. A default line hands its agent brood's brief and MCP tools from the shell's environment, the way that agent takes them: Muse has no system prompt, so its brief is its first message.
pub const AGENTS: &[Agent] = &[
    Agent {
        id: "claude",
        default_command: r#"claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF""#,
        models: &["fable", "opus", "sonnet", "haiku"],
    },
    Agent {
        id: "muse",
        default_command: r#"muse --yolo -c mcpServers.brood.url="\"$BROOD_MCP_URL\"" "$BROOD_BRIEF_MUSE""#,
        models: &[],
    },
    Agent {
        id: "codex",
        default_command: r#"codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML""#,
        models: &[],
    },
];

/// The terminal agent with that id, if there is one.
pub fn agent_by_id(id: &str) -> Option<&'static Agent> {
    AGENTS.iter().find(|agent| agent.id == id)
}

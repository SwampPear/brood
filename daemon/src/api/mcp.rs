//! Brood's tools for the agents it opens, as an MCP server each reaches by the token its shell was born with.

use super::{projects::projects_of, AppState};
use crate::a2a::Seat;
use crate::context::STATE_ROUTES;
use crate::terminal::AGENTS;
use crate::utils::error::{self, Error};
use axum::{
    body::Body,
    extract::{Path, Request, State},
    response::{IntoResponse, Response},
};
use rmcp::{
    handler::server::wrapper::Parameters,
    model::{Implementation, ServerCapabilities, ServerConfig},
    schemars,
    transport::streamable_http_server::{
        session::never::NeverSessionManager, StreamableHttpServerConfig, StreamableHttpService,
    },
    ServerHandler,
};
use serde::Deserialize;
use serde_json::json;
use std::sync::Arc;
use std::time::Duration;

/// What a tool answers: what it says, or why it refused.
type Said = Result<String, String>;

#[derive(Deserialize, schemars::JsonSchema)]
#[schemars(crate = "rmcp::schemars")]
struct Reading {
    /// one of /api/config, /api/projects and /api/terminal-agents
    route: String,
}

#[derive(Deserialize, schemars::JsonSchema)]
#[schemars(crate = "rmcp::schemars")]
struct Greeting {
    /// the model you run on, such as claude-opus-5-5 or gpt-5-codex
    model: String,
}

#[derive(Deserialize, schemars::JsonSchema)]
#[schemars(crate = "rmcp::schemars")]
struct Sending {
    /// an agent's name or card id from a2a_agents, or all
    to: String,
    /// the message
    text: String,
    /// the thread this answers, from the message you are answering; unsaid opens a new one
    thread: Option<String>,
}

#[derive(Deserialize, schemars::JsonSchema)]
#[schemars(crate = "rmcp::schemars")]
struct Waiting {
    /// how long to wait for something when nothing is unread, up to 45; unsaid answers at once
    wait_seconds: Option<u64>,
}

struct Tools {
    state: AppState,
    seat: Seat,
}

fn said(answer: error::Result<String>) -> Said {
    answer.map_err(|refusal| refusal.to_string())
}

#[rmcp::tool_router]
impl Tools {
    #[rmcp::tool(
        description = "Reads the app's state, for what the brief told you once it has gone stale: /api/config (what is open), /api/projects (every project and its folder) or /api/terminal-agents (the agents a terminal opens as)."
    )]
    fn api(&self, Parameters(reading): Parameters<Reading>) -> Said {
        let config = self.state.store.config();
        match reading.route.as_str() {
            "/api/config" => Ok(json!(config).to_string()),
            "/api/projects" => Ok(json!(projects_of(&config)).to_string()),
            "/api/terminal-agents" => Ok(json!(AGENTS).to_string()),
            other => {
                let routes: Vec<_> = STATE_ROUTES.iter().map(|(route, _)| *route).collect();
                Err(format!(
                    "{other} is not a route you can read. These are: {}",
                    routes.join(", ")
                ))
            }
        }
    }

    #[rmcp::tool(
        description = "Say the model you run on as you start, so the other agents see it in your name."
    )]
    fn a2a_hello(&self, Parameters(greeting): Parameters<Greeting>) -> Said {
        said(self.seat.hello(&greeting.model))
    }

    #[rmcp::tool(description = "Your name and card among the agents brood runs in this project.")]
    fn a2a_whoami(&self) -> Said {
        said(self.seat.whoami())
    }

    #[rmcp::tool(
        description = "Every agent brood is running in this project: its name, which holds the model it runs on, and its card id. Use a name or id to send to one."
    )]
    fn a2a_agents(&self) -> Said {
        said(self.seat.agents())
    }

    #[rmcp::tool(
        description = "Send a message to another agent by its name or card id, or to all. Coordinate this way before touching something another agent owns. Answer a message with its thread."
    )]
    fn a2a_send(&self, Parameters(sending): Parameters<Sending>) -> Said {
        said(
            self.seat
                .send(&sending.to, &sending.text, sending.thread.as_deref()),
        )
    }

    #[rmcp::tool(
        description = "Your unread messages, oldest first; reading them empties the inbox. Read it when a line starting [brood a2a] appears in your terminal, and, since no line comes with your nudges off, when you start a task, before you touch shared code and when you finish a step. With wait_seconds, waits that long for something when nothing is unread."
    )]
    async fn a2a_inbox(&self, Parameters(waiting): Parameters<Waiting>) -> Said {
        let wait = Duration::from_secs(waiting.wait_seconds.unwrap_or(0));
        said(self.seat.inbox(wait).await)
    }
}

#[rmcp::tool_handler]
impl ServerHandler for Tools {
    fn get_info(&self) -> ServerConfig {
        ServerConfig::new(ServerCapabilities::builder().enable_tools().build())
            .with_server_info(Implementation::new("brood", env!("CARGO_PKG_VERSION")))
    }
}

/// Answers the agent whose shell was born with the token. No page gets in: a page always sends an Origin, and an agent never does.
pub async fn serve(
    State(state): State<AppState>,
    Path(token): Path<String>,
    request: Request,
) -> Response {
    let Some(seat) = state.broker.seat(&token) else {
        return Error::NotFound("There are no tools here.".into()).into_response();
    };
    let tools = move || {
        Ok(Tools {
            state: state.clone(),
            seat: seat.clone(),
        })
    };
    let config = StreamableHttpServerConfig::default()
        .with_legacy_session_mode(false)
        .with_json_response(true)
        .enforce_origin_validation();
    StreamableHttpService::new(tools, Arc::new(NeverSessionManager::default()), config)
        .handle(request)
        .await
        .map(Body::new)
}

use super::AppState;
use crate::config::Config;
use crate::context::{as_first_message, as_toml_string, Brief, Surface};
use crate::project::{assert_project, root_dir, PROJECT_ROOT};
use crate::terminal::{agent_by_id, Agent, Attached, Departure, Listed, Opening, Size, AGENTS};
use crate::utils::error::{Error, Result};
use axum::{
    extract::{
        ws::{CloseFrame, Message, WebSocket, WebSocketUpgrade},
        Query, Request, State,
    },
    http::{header, HeaderValue, StatusCode},
    middleware::Next,
    response::{IntoResponse, Response},
    Json,
};
use futures_util::{stream::SplitSink, SinkExt, StreamExt};
use serde::{Deserialize, Serialize};
use serde_json::json;
use std::collections::BTreeMap;
use std::path::Path;
use std::sync::Arc;
use std::time::Duration;
use uuid::Uuid;

/// Close codes in the application range tell the page not to reconnect; any other, as from a daemon stopping, asks it to come back.
const CLOSE_EXITED: u16 = 1000;
const CLOSE_STOPPING: u16 = 1001;
const CLOSE_TAKEN: u16 = 4000;
const CLOSE_ENDED: u16 = 4001;
const CLOSE_REFUSED: u16 = 4004;

/// RFC 6455 caps a close frame's reason at 123 bytes, and a socket closed with a longer one is dropped without its code.
const CLOSE_REASON_BYTES: usize = 123;

/// How long a page has to answer a close before its socket is dropped.
const CLOSE_WITHIN: Duration = Duration::from_secs(1);

#[derive(Default, Deserialize)]
pub struct Asked {
    pub session: String,
    pub project: String, // Its folder.
    pub root: Option<String>,
    pub agent: Option<String>,
    #[serde(default)]
    pub resume_only: bool, // Refuses rather than opening a new shell when the session has none, as for a run that is over.
    #[serde(default)]
    pub cols: u16,
    #[serde(default)]
    pub rows: u16,
    #[serde(default)]
    pub dark: bool,
}

#[derive(Deserialize)]
#[serde(tag = "type", rename_all = "lowercase")]
enum FromPage {
    Input { data: String },
    Resize { cols: u16, rows: u16 },
}

#[derive(Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
enum ToPage {
    Ready { resumed: bool }, // First on every connection; `resumed` is false for a new shell, the first or one standing in for a shell that is gone.
    Output { data: String },
    Exit { code: u32 },
}

impl From<ToPage> for Message {
    fn from(frame: ToPage) -> Message {
        Message::text(json!(frame).to_string())
    }
}

fn closing(code: u16, reason: &str) -> Message {
    Message::Close(Some(CloseFrame {
        code,
        reason: reason[..reason.floor_char_boundary(CLOSE_REASON_BYTES)].into(),
    }))
}

/// What a new shell is born with: the brief in each form an agent takes it, and where brood's tools are.
fn environment(url: &str, token: &str, brief: &Brief) -> BTreeMap<String, String> {
    let unattended = brief.unattended;
    let brief = brief.write();
    let mcp_url = format!("{url}/mcp/{token}");
    let mcp_config = json!({ "mcpServers": { "brood": { "type": "http", "url": mcp_url } } });
    [
        ("BROOD_BRIEF_TOML", as_toml_string(&brief)),
        (
            "BROOD_BRIEF_MUSE",
            // A run's task follows its brief, so it is not told to wait for one.
            if unattended {
                brief.clone()
            } else {
                as_first_message(&brief)
            },
        ),
        ("BROOD_BRIEF", brief),
        ("BROOD_MCP_CONFIG", mcp_config.to_string()),
        ("BROOD_MCP_URL", mcp_url),
    ]
    .map(|(name, value)| (name.to_owned(), value))
    .into()
}

/// A new shell, and what its card is filed under once it is running.
pub struct NewShell {
    pub opening: Opening,
    pub token: String,
    pub card: Option<String>, // The terminal agent the others see it as, and none for a shell they do not.
}

/// The folder of a project brood knows, refused when it is not one.
pub fn known_project<'a>(config: &Config, folder: &'a str) -> Result<&'a Path> {
    if !config.project_folders.iter().any(|one| one == folder) {
        return Err(Error::NotFound(format!("There is no project at {folder}.")));
    }
    let project = Path::new(folder);
    assert_project(project)?;
    Ok(project)
}

/// Where a new shell starts and what it runs: in the folder of a root of a project brood knows, as the open profile's line for its agent. A line that takes brood's tools from the environment makes it one of the project's agents.
pub fn new_shell(state: &AppState, asked: &Asked, unattended: bool) -> Result<NewShell> {
    let config = state.store.config();
    let project = known_project(&config, &asked.project)?;
    let dir = root_dir(project, asked.root.as_deref().unwrap_or(PROJECT_ROOT))?;
    let command = match &asked.agent {
        None => None,
        Some(id) => {
            let agent = agent_by_id(id).ok_or_else(|| {
                Error::NotFound(format!("There is no terminal agent named {id}."))
            })?;
            let written = config
                .profile_open()
                .and_then(|profile| profile.terminal_agent_commands.get(id));
            Some(
                written
                    .map_or(agent.default_command, String::as_str)
                    .to_owned(),
            )
        }
    };
    let connected = command
        .as_ref()
        .is_some_and(|line| line.contains("BROOD_MCP_"));
    let surface = if connected {
        Surface::Mcp
    } else {
        Surface::Http
    };
    let token = Uuid::new_v4().to_string();
    let mut brief = Brief::of(surface, &state.url, config.profile.clone(), project, &dir)?;
    brief.unattended = unattended;
    let opening = Opening {
        project: asked.project.clone(),
        env: environment(&state.url, &token, &brief),
        dir,
        agent: asked.agent.clone(),
        command,
        dark: asked.dark,
    };
    Ok(NewShell {
        opening,
        token,
        card: asked.agent.clone().filter(|_| connected),
    })
}

/// Shows the page what the shell had said and then all it says, and closes the socket with why that ended.
async fn show(mut page: SplitSink<WebSocket, Message>, mut attached: Attached) {
    let ready = ToPage::Ready {
        resumed: attached.resumed,
    };
    let missed = ToPage::Output {
        data: attached.missed,
    };
    for frame in [ready, missed] {
        if page.send(frame.into()).await.is_err() {
            return;
        }
    }
    while let Some(data) = attached.output.recv().await {
        if page.send(ToPage::Output { data }.into()).await.is_err() {
            return;
        }
    }
    let code = match attached.departed.await {
        Err(_) => return, // The page left.
        Ok(Departure::Taken) => CLOSE_TAKEN,
        Ok(Departure::Ended) => CLOSE_ENDED,
        Ok(Departure::Stopping) => CLOSE_STOPPING,
        Ok(Departure::Exited(code)) => {
            let _ = page.send(ToPage::Exit { code }.into()).await;
            CLOSE_EXITED
        }
    };
    let _ = page.send(closing(code, "")).await;
}

/// Hands a page the shell it asked for. One already running answers whatever became of its project and its agent since; only a new one needs them.
fn attach(state: &AppState, asked: &Asked) -> Result<Attached> {
    let size = Size {
        cols: asked.cols,
        rows: asked.rows,
    };
    if asked.resume_only || state.shells.holds(&asked.session) {
        return state.shells.attach(&asked.session, size, None);
    }
    let new = new_shell(state, asked, false)?;
    let attached = state
        .shells
        .attach(&asked.session, size, Some(new.opening))?;
    if !attached.resumed {
        state
            .broker
            .file(&new.token, &asked.session, new.card.as_deref());
    }
    Ok(attached)
}

async fn serve(state: AppState, asked: Asked, mut socket: WebSocket) {
    let session = asked.session.clone();
    let opener = state.clone();
    let attached = match super::blocking(move || attach(&opener, &asked)).await {
        Ok(attached) => attached,
        Err(refusal) => {
            let _ = socket
                .send(closing(CLOSE_REFUSED, &refusal.to_string()))
                .await;
            return;
        }
    };
    let watcher = attached.watcher;
    let (page, mut typed) = socket.split();
    // Apart from the reading, since a program that is not reading what is typed may be waiting for what it says to be shown.
    let mut showing = tokio::spawn(show(page, attached));
    let reading = async {
        while let Some(Ok(message)) = typed.next().await {
            let Message::Text(text) = message else {
                continue;
            };
            let (shells, session) = (state.shells.clone(), session.clone());
            match serde_json::from_str(&text) {
                Ok(FromPage::Input { data }) => {
                    let _ =
                        tokio::task::spawn_blocking(move || shells.write(&session, &data)).await;
                }
                Ok(FromPage::Resize { cols, rows }) => shells.resize(&session, Size { cols, rows }),
                Err(_) => {}
            }
        }
    };
    tokio::pin!(reading);
    tokio::select! {
        _ = &mut reading => {}
        _ = &mut showing => {
            let _ = tokio::time::timeout(CLOSE_WITHIN, reading).await;
        }
    }
    state.shells.detach(&session, watcher);
}

/// Lets in only a page on a listed origin: CORS does not cover a WebSocket, and without this any page the person visits could open a shell.
pub async fn only_listed_origins(
    State(origins): State<Arc<Vec<HeaderValue>>>,
    request: Request,
    next: Next,
) -> Response {
    let listed = request
        .headers()
        .get(header::ORIGIN)
        .is_some_and(|origin| origins.contains(origin));
    if listed {
        next.run(request).await
    } else {
        let refusal = json!({ "error": "This origin cannot open a terminal." });
        (StatusCode::FORBIDDEN, Json(refusal)).into_response()
    }
}

/// Attaches a page to the shell its session names, which is opened when there is none. Closing the socket only detaches.
pub async fn socket(
    State(state): State<AppState>,
    Query(asked): Query<Asked>,
    upgrade: WebSocketUpgrade,
) -> Response {
    upgrade.on_upgrade(move |socket| serve(state, asked, socket))
}

pub async fn list(State(state): State<AppState>) -> Json<Vec<Listed>> {
    Json(state.shells.list())
}

#[derive(Deserialize)]
pub struct Finish {
    session: String,
}

#[derive(Serialize)]
pub struct Finished {
    closed: bool,
}

/// Ends a shell, and answers whether there was one.
pub async fn finish(
    State(state): State<AppState>,
    Query(body): Query<Finish>,
) -> Result<Json<Finished>> {
    let closed = super::blocking(move || Ok(state.shells.finish(&body.session))).await?;
    Ok(Json(Finished { closed }))
}

pub async fn agents() -> Json<&'static [Agent]> {
    Json(AGENTS)
}

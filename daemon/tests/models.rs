use axum::body::Bytes;
use axum::http::{header::AUTHORIZATION, HeaderMap, StatusCode, Uri};
use axum::Router;
use brood_daemon::models::{
    Answer, Change, Generate, Host, ModelChoice, Models, MOST_CHOICES, MOST_GENERATE_STATE_BYTES,
    MOST_STATE_BYTES,
};
use serde_json::{json, Value};
use std::collections::BTreeMap;
use std::os::unix::fs::PermissionsExt;
use std::sync::{Arc, Mutex};
use tempfile::TempDir;

struct Heard {
    path: String,
    authorization: String,
    body: Value,
}

/// A host that answers every call the same, and the models pointed at it as the Other host, as for a proxy.
struct Stage {
    models: Models,
    heard: Arc<Mutex<Vec<Heard>>>,
    _dir: TempDir,
}

impl Stage {
    async fn answering(status: StatusCode, answer: impl ToString) -> Stage {
        let (heard, answer) = (Arc::new(Mutex::new(vec![])), answer.to_string());
        let hearing = heard.clone();
        let host = Router::new().fallback(
            move |uri: Uri, headers: HeaderMap, body: Bytes| async move {
                hearing.lock().unwrap().push(Heard {
                    path: uri.path().to_owned(),
                    authorization: headers[AUTHORIZATION].to_str().unwrap().to_owned(),
                    body: serde_json::from_slice(&body).unwrap(),
                });
                (status, [("location", "/elsewhere")], answer)
            },
        );
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let address = listener.local_addr().unwrap();
        tokio::spawn(async move { axum::serve(listener, host).await });
        let dir = tempfile::tempdir().unwrap();
        let models = Models::new(dir.path());
        models
            .change(Change {
                decision: Some(choice(Host::Custom, "jev")),
                reasoning: Some(choice(Host::Custom, "sonnet")),
                keys: [(Host::Custom, "sk-test".into())].into(),
                custom_base_url: Some(format!("http://{address}/api/v1/")),
            })
            .unwrap();
        Stage {
            models,
            heard,
            _dir: dir,
        }
    }

    async fn decide(&self, asked: Value) -> Result<BTreeMap<String, Answer>, String> {
        let asked = serde_json::from_value(asked).map_err(|e| e.to_string())?;
        self.models.decide(asked).await.map_err(|e| e.to_string())
    }

    async fn generate(&self, instructions: &str, state: Value) -> Result<Value, String> {
        let asked = Generate {
            instructions: instructions.into(),
            state,
            schema: json!({"type": "object"}).as_object().unwrap().clone(),
        };
        self.models.generate(asked).await.map_err(|e| e.to_string())
    }

    fn calls(&self) -> usize {
        self.heard.lock().unwrap().len()
    }
}

fn choice(host: Host, model: &str) -> ModelChoice {
    ModelChoice {
        host,
        model: model.into(),
    }
}

fn questions() -> Value {
    json!({
        "state": [{"id": "hole2"}, {"id": "slot"}],
        "questions": {
            "found": {"type": "boolean", "instructions": "Is there a big hole?"},
            "target": {"type": "choice", "instructions": "Which?", "criteria": {"hole2": "round", "slot": "long"}},
            "size": {"type": "score", "criteria": ["small", "medium", "large"]},
        },
    })
}

fn chat(content: &str, finish_reason: &str) -> Value {
    json!({"choices": [{"finish_reason": finish_reason, "message": {"role": "assistant", "content": content}}]})
}

#[test]
fn with_nothing_saved_both_are_on_open_router_with_no_key() {
    let dir = tempfile::tempdir().unwrap();
    let settings = serde_json::to_value(Models::new(dir.path()).settings().unwrap()).unwrap();
    assert_eq!(
        settings,
        json!({
            "hosts": [{"id": "openrouter", "hasKey": false}, {"id": "gateway", "hasKey": false}, {"id": "custom", "hasKey": false, "baseUrl": ""}],
            "decision": {"host": "openrouter", "model": "typesafe/jev-1.14"},
            "reasoning": {"host": "openrouter", "model": "anthropic/claude-sonnet-5.5"},
        })
    );
    assert!(!dir.path().join("models.json").exists());
}

#[test]
fn a_file_the_old_app_wrote_reads_the_same_and_is_kept_in_its_form() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("models.json");
    let written = json!({
        "keys": {"gateway": "vck", "openrouter": "sk-or"},
        "customBaseUrl": "http://localhost:9",
        "decision": {"host": "gateway", "model": "typesafe-ai/jev"},
        "reasoning": {"host": "openrouter", "model": "anthropic/claude-sonnet-5.5"},
    });
    std::fs::write(&file, written.to_string()).unwrap();
    let models = Models::new(dir.path());
    let settings = models.settings().unwrap();
    assert_eq!(settings.decision, choice(Host::Gateway, "typesafe-ai/jev"));
    assert!(settings.hosts[0].has_key && settings.hosts[1].has_key && !settings.hosts[2].has_key);

    models.change(Change::default()).unwrap();
    let kept: Value = serde_json::from_slice(&std::fs::read(&file).unwrap()).unwrap();
    assert_eq!(kept, written);
}

#[test]
fn a_key_is_kept_for_its_owner_alone_and_never_shown() {
    let dir = tempfile::tempdir().unwrap();
    let models = Models::new(dir.path());
    let key = |key: &str| Change {
        keys: [(Host::OpenRouter, key.into())].into(),
        ..Change::default()
    };
    let settings = models.change(key(" sk-or\n")).unwrap();
    assert!(settings.hosts[0].has_key);
    assert!(!serde_json::to_string(&settings).unwrap().contains("sk-or"));
    let file = dir.path().join("models.json");
    let mode = std::fs::metadata(&file).unwrap().permissions().mode();
    assert_eq!(mode & 0o777, 0o600);
    assert!(std::fs::read_to_string(&file)
        .unwrap()
        .contains("\"sk-or\""));

    let changed = models
        .change(Change {
            reasoning: Some(choice(Host::Gateway, "opus")),
            ..Change::default()
        })
        .unwrap();
    assert!(changed.hosts[0].has_key);
    assert_eq!(changed.decision, settings.decision);
    assert!(!models.change(key("")).unwrap().hosts[0].has_key);

    std::fs::write(
        &file,
        r#"{"keys": {"openrouter": "sk-or"}, "decision": "sk-or"}"#,
    )
    .unwrap();
    let refusal = models.settings().unwrap_err().to_string();
    assert!(refusal.contains("do not read") && !refusal.contains("sk-or"));
}

#[test]
fn settings_that_cannot_work_are_refused_and_nothing_is_saved() {
    let dir = tempfile::tempdir().unwrap();
    let models = Models::new(dir.path());
    let at = |base_url: &str| Change {
        custom_base_url: Some(base_url.into()),
        ..Change::default()
    };
    let no_model = Change {
        decision: Some(choice(Host::OpenRouter, " ")),
        ..Change::default()
    };
    for change in [
        no_model,
        at("file:///etc/passwd"),
        at("openrouter.ai"),
        at("http://proxy.example.com/v1"),
        at("http://localhost.example.com"),
    ] {
        assert!(models.change(change).is_err());
    }
    assert!(!dir.path().join("models.json").exists());
    for here in [
        "http://localhost:1",
        "http://127.0.0.1:1/v1",
        "http://[::1]:1",
        "https://proxy.example.com/v1",
        "",
    ] {
        models.change(at(here)).unwrap();
    }
}

#[tokio::test]
async fn questions_go_in_the_models_shape_and_come_back_typed() {
    let stage = Stage::answering(
        StatusCode::OK,
        json!({"answers": {
            "found": {"type": "noul", "noul": 0.97, "confidence": 0.9},
            "target": {"type": "choice", "choice": "hole2", "probabilities": {"hole2": 0.91, "slot": 0.09}},
            "size": {"type": "score", "score": 1.6},
        }}),
    )
    .await;
    let answers = stage.decide(questions()).await.unwrap();
    assert_eq!(
        serde_json::to_value(answers).unwrap(),
        json!({
            "found": {"type": "boolean", "probability": 0.97},
            "target": {"type": "choice", "choice": "hole2", "probabilities": {"hole2": 0.91, "slot": 0.09}},
            "size": {"type": "score", "score": 1.6, "probabilities": {}},
        })
    );
    let heard = stage.heard.lock().unwrap();
    assert_eq!(heard[0].path, "/api/v1/decisions");
    assert_eq!(heard[0].authorization, "Bearer sk-test");
    let mut sent = questions();
    sent["questions"]["found"]["type"] = json!("noul");
    sent["model"] = json!("jev");
    assert_eq!(heard[0].body, sent);
}

#[tokio::test]
async fn an_answer_missing_or_not_offered_is_a_refusal() {
    let stage = Stage::answering(
        StatusCode::OK,
        json!({"answers": {"found": {"type": "refusal"}, "target": {"type": "choice", "choice": "nut"}}}),
    )
    .await;
    let answers = stage.decide(questions()).await.unwrap();
    assert_eq!(answers.len(), 3);
    assert!(answers.values().all(|answer| *answer == Answer::Refusal));
}

#[tokio::test]
async fn what_a_decision_model_would_read_badly_is_never_sent() {
    let stage = Stage::answering(StatusCode::OK, json!({"answers": {}})).await;
    let too_many: BTreeMap<String, &str> =
        (0..=MOST_CHOICES).map(|n| (n.to_string(), "x")).collect();
    let about = |question: Value| json!({"state": "s", "questions": {"q": question}});
    for asked in [
        json!({"state": "a".repeat(MOST_STATE_BYTES), "questions": {"q": {"type": "boolean", "instructions": "?"}}}),
        json!({"questions": {"q": {"type": "boolean", "instructions": "?"}}}),
        json!({"state": "s", "questions": {}}),
        about(json!({"type": "boolean"})),
        about(json!({"type": "box", "instructions": "?"})),
        about(json!({"type": "choice", "criteria": {}})),
        about(json!({"type": "choice", "criteria": too_many})),
        about(json!({"type": "score", "criteria": []})),
    ] {
        assert!(
            stage.decide(asked.clone()).await.is_err(),
            "{asked} was sent"
        );
    }
    assert_eq!(stage.calls(), 0);
}

#[tokio::test]
async fn a_generation_asks_for_json_in_the_schema_and_answers_the_value() {
    let stage = Stage::answering(StatusCode::OK, chat("{\"holes\": 4}", "stop")).await;
    let value = stage
        .generate("Four holes.", json!([{"id": "hole2"}]))
        .await;
    assert_eq!(value.unwrap(), json!({"holes": 4}));
    let heard = stage.heard.lock().unwrap();
    let body = &heard[0].body;
    assert_eq!(heard[0].path, "/api/v1/chat/completions");
    assert_eq!(body["model"], "sonnet");
    assert_eq!(
        body["response_format"]["json_schema"]["schema"]["type"],
        "object"
    );
    assert_eq!(
        body["messages"][1]["content"],
        "Four holes.\n\nState:\n[{\"id\":\"hole2\"}]"
    );
    assert!(body.get("provider").is_none()); // Which is OpenRouter's own.
}

#[tokio::test]
async fn a_value_is_taken_out_of_a_fence_and_one_cut_short_or_not_json_fails() {
    for (content, finish_reason, expected) in [
        (
            "```json\n{\"holes\": 2}\n```",
            "stop",
            Ok(json!({"holes": 2})),
        ),
        (
            "{\"holes\": ",
            "length",
            Err("The reasoning model stopped before it finished."),
        ),
        (
            "Four holes.",
            "stop",
            Err("The reasoning model answered with something that is not JSON."),
        ),
    ] {
        let stage = Stage::answering(StatusCode::OK, chat(content, finish_reason)).await;
        let value = stage.generate("Holes.", Value::Null).await;
        assert_eq!(value, expected.map_err(str::to_owned));
    }
}

#[tokio::test]
async fn a_generation_with_no_instructions_or_too_much_state_is_never_sent() {
    let stage = Stage::answering(StatusCode::OK, chat("{}", "stop")).await;
    assert!(stage.generate(" ", Value::Null).await.is_err());
    let long = json!("a".repeat(MOST_GENERATE_STATE_BYTES));
    assert!(stage.generate("Holes.", long).await.is_err());
    assert_eq!(stage.calls(), 0);
}

#[tokio::test]
async fn with_no_key_nothing_is_sent_and_the_refusal_says_where_to_set_one() {
    let stage = Stage::answering(StatusCode::OK, "{}").await;
    stage
        .models
        .change(Change {
            keys: [(Host::Custom, String::new())].into(),
            ..Change::default()
        })
        .unwrap();
    let needs = |role: &str| {
        format!("The {role} model needs a key for the Other host, which is set in Profile Settings, under Models.")
    };
    assert_eq!(
        stage.decide(questions()).await.unwrap_err(),
        needs("decision")
    );
    assert_eq!(
        stage.generate("Holes.", Value::Null).await.unwrap_err(),
        needs("reasoning")
    );
    assert_eq!(stage.calls(), 0);
}

#[tokio::test]
async fn a_failure_is_told_in_the_hosts_words() {
    for (status, answer, said) in [
        (
            StatusCode::UNAUTHORIZED,
            r#"{"error": {"code": 401, "message": "No auth"}}"#,
            "401: No auth",
        ),
        (
            StatusCode::BAD_REQUEST,
            r#"{"message": "No such model"}"#,
            "400: No such model",
        ),
        (StatusCode::BAD_GATEWAY, "down", "502: down"),
        (StatusCode::TOO_MANY_REQUESTS, "", "429: Too Many Requests"),
    ] {
        let stage = Stage::answering(status, answer).await;
        let refusal = stage.decide(questions()).await.unwrap_err();
        assert_eq!(refusal, format!("The decision model answered {said}"));
    }
    let stage = Stage::answering(StatusCode::OK, "<html>").await;
    let refusal = stage.decide(questions()).await.unwrap_err();
    assert_eq!(
        refusal,
        "The decision model's answer is not one brood reads."
    );
}

#[tokio::test]
async fn a_redirect_is_not_followed_with_the_key() {
    let stage = Stage::answering(StatusCode::TEMPORARY_REDIRECT, "").await;
    let refusal = stage.decide(questions()).await.unwrap_err();
    assert!(refusal.contains("307"), "{refusal}");
    assert_eq!(stage.calls(), 1);
}

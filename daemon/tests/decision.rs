mod common;

use brood_daemon::agent::Handoff;
use brood_daemon::automation::{Chosen, Decision, Runs, StepOption};
use brood_daemon::models::{Models, MOST_STATE_BYTES};
use brood_daemon::utils::error::Result;
use common::{decision_host, Route};
use serde_json::{json, Value};
use std::sync::{Arc, Mutex};
use Route::{Refused, To};

const TYPO: &str = "A one-line typo fix.";

/// A decision among three steps, whose host answers as it is told.
struct Stage {
    models: Models,
    heard: Arc<Mutex<Vec<Value>>>,
    _dir: tempfile::TempDir,
}

impl Stage {
    async fn routing(routes: &[(&str, Route)]) -> Stage {
        let dir = tempfile::tempdir().unwrap();
        let models = Models::new(dir.path());
        Stage {
            heard: decision_host(&models, routes).await,
            models,
            _dir: dir,
        }
    }

    async fn decide(&self, handoffs: &[Handoff]) -> Result<Vec<Chosen>> {
        let option = |step: &str, agent: &str| StepOption {
            step: step.into(),
            runs: Runs::Agent {
                agent: agent.into(),
                instructions: format!("Do what {agent} does."),
            },
        };
        let decision = Decision {
            automation: "nightly".into(),
            step: "route".into(),
            instructions: "Where does it go?".into(),
            options: vec![
                option("quick", "fixer"),
                option("plan", "planner"),
                option("again", "router"),
            ],
        };
        decision.decide(&self.models, handoffs).await
    }
}

fn handed(step: &str, note: &str) -> Handoff {
    Handoff {
        step: step.into(),
        note: note.into(),
    }
}

fn names(chose: &[Chosen]) -> Vec<&str> {
    chose.iter().map(|one| one.step.as_str()).collect()
}

#[tokio::test]
async fn it_asks_which_step_a_note_is_for_and_goes_on_to_that_one_alone() {
    let stage = Stage::routing(&[(TYPO, To("1. quick", 0.93))]).await;
    let chose = stage.decide(&[handed("triage", TYPO)]).await.unwrap();
    assert_eq!(names(&chose), ["quick"]);
    assert_eq!(chose[0].handed, [handed("triage", TYPO)]);
    let heard = stage.heard.lock().unwrap();
    assert_eq!(heard.len(), 1);
    assert_eq!(
        heard[0]["state"],
        json!({"automation": "nightly", "step": "route", "from": "triage", "part": TYPO})
    );
    assert_eq!(
        heard[0]["questions"]["for"],
        json!({
            "type": "choice",
            "instructions": "Where does it go?\n\nWhich step is this part of what the step \"triage\" handed off for?",
            "criteria": {
                "1. quick": "The step \"quick\", which runs the agent \"fixer\". That agent's instructions: Do what fixer does.",
                "2. plan": "The step \"plan\", which runs the agent \"planner\". That agent's instructions: Do what planner does.",
                "3. again": "The step \"again\", which runs the agent \"router\". That agent's instructions: Do what router does.",
                "every step": "Context that every step needs, and not work for one step alone.",
                "no step": "Nothing that any step needs.",
            },
        })
    );
}

#[tokio::test]
async fn it_splits_notes_among_the_steps_their_parts_are_for() {
    let stage = Stage::routing(&[
        ("Two suggestions.", To("every step", 0.8)),
        ("1. Rework it.\nIt needs a plan.", To("2. plan", 0.9)),
        ("2. Fix a typo.", To("1. quick", 0.7)),
        ("Thanks for reading.", To("no step", 0.9)),
        ("The linter is not sure.", To("3. again", 0.4)),
        ("Refused.", Refused),
    ])
    .await;
    let chose = stage
        .decide(&[
            handed("triage", "Two suggestions.\n\n1. Rework it.\nIt needs a plan.\n \n\n2. Fix a typo.\n\nThanks for reading.\n"),
            handed("lint", "The linter is not sure.\n\nRefused."),
        ])
        .await
        .unwrap();
    assert_eq!(names(&chose), ["quick", "plan"]);
    let unsure = handed("lint", "The linter is not sure.\n\nRefused.");
    assert_eq!(
        chose[0].handed,
        [
            handed("triage", "Two suggestions.\n\n2. Fix a typo."),
            unsure.clone()
        ]
    );
    assert_eq!(
        chose[1].handed,
        [
            handed(
                "triage",
                "Two suggestions.\n\n1. Rework it.\nIt needs a plan."
            ),
            unsure
        ]
    );
}

#[tokio::test]
async fn with_no_part_for_one_step_it_goes_on_to_all_or_to_none() {
    for (route, expected) in [
        (To("1. quick", 0.3), vec!["quick", "plan", "again"]),
        (To("7. nowhere", 0.9), vec!["quick", "plan", "again"]),
        (To("no step", 0.9), vec![]),
    ] {
        let stage = Stage::routing(&[(TYPO, route)]).await;
        let chose = stage.decide(&[handed("triage", TYPO)]).await.unwrap();
        assert_eq!(names(&chose), expected);
    }
}

#[tokio::test]
async fn handed_nothing_it_asks_which_step_the_run_goes_on_to() {
    let stage = Stage::routing(&[("", To("2. plan", 0.8))]).await;
    let chose = stage.decide(&[]).await.unwrap();
    assert_eq!(names(&chose), ["plan"]);
    assert!(chose[0].handed.is_empty());
    let asked = &stage.heard.lock().unwrap()[0]["questions"]["for"]["instructions"];
    assert_eq!(
        asked,
        "Where does it go?\n\nWhich step does the run go on to?"
    );
}

#[tokio::test]
async fn one_refused_outright_or_handed_too_much_fails() {
    let stage = Stage::routing(&[(TYPO, Refused)]).await;
    let refusal = stage.decide(&[handed("triage", TYPO)]).await.unwrap_err();
    assert!(refusal.to_string().contains("would not say"), "{refusal}");
    let long = handed("triage", &"n".repeat(MOST_STATE_BYTES));
    let refusal = stage.decide(&[long]).await.unwrap_err();
    assert!(refusal.to_string().contains("at most"), "{refusal}");
}

#[tokio::test]
async fn it_asks_of_sixty_parts_and_the_rest_go_with_the_last() {
    let parts: Vec<String> = (1..=62).map(|index| format!("Item {index}.")).collect();
    let last = parts[59..].join("\n\n");
    let mut routes: Vec<(&str, Route)> = parts[..59]
        .iter()
        .map(|part| (part.as_str(), To("2. plan", 0.9)))
        .collect();
    routes.push((&last, To("1. quick", 0.9)));
    let stage = Stage::routing(&routes).await;
    let chose = stage
        .decide(&[handed("triage", &parts.join("\n\n"))])
        .await
        .unwrap();
    assert_eq!(chose[0].handed[0].note, last);
    assert_eq!(chose[1].handed[0].note, parts[..59].join("\n\n"));
    assert_eq!(stage.heard.lock().unwrap().len(), 60);
}

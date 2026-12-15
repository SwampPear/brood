//! What terminal agents have asked the person, kept until it is answered or dismissed, or its shell ends.

use crate::events::{Event, Events};
use crate::terminal::Shells;
use crate::utils::error::{Error, Result};
use serde::Serialize;
use std::sync::{Arc, Mutex};
use std::time::{SystemTime, UNIX_EPOCH};
use uuid::Uuid;

/// The most bytes a question holds, as a hand-off's note does: more belongs in a file that it names.
pub const QUESTION_BYTES: usize = 8 * 1024;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Question {
    pub id: String,
    pub session: String,
    pub asker: String, // The agent's name as it was when it asked.
    pub question: String,
    pub asked_at: u64, // Milliseconds since 1970.
}

pub struct Inbox {
    shells: Arc<Shells>,
    events: Arc<Events>,
    questions: Mutex<Vec<Question>>,
}

impl Inbox {
    pub fn new(shells: Arc<Shells>, events: Arc<Events>) -> Inbox {
        Inbox {
            shells,
            events,
            questions: Mutex::new(vec![]),
        }
    }

    /// Puts a shell's question to the person, in place of the last one it asked.
    pub fn ask(&self, session: &str, asker: &str, question: &str) -> Result<()> {
        let question = question.trim();
        if question.is_empty() {
            return Err(Error::Invalid(
                "Say in question what you need the person to decide.".into(),
            ));
        }
        if question.len() > QUESTION_BYTES {
            return Err(Error::Invalid(format!("A question is at most {QUESTION_BYTES} bytes and this one is {}: write the rest to a file and name it in the question.", question.len())));
        }
        let asked = Question {
            id: Uuid::new_v4().to_string(),
            session: session.to_owned(),
            asker: asker.to_owned(),
            question: question.to_owned(),
            asked_at: SystemTime::now()
                .duration_since(UNIX_EPOCH)
                .map_or(0, |since| since.as_millis() as u64),
        };
        let mut questions = self.questions.lock().unwrap();
        questions.retain(|one| one.session != session);
        questions.push(asked);
        self.events.publish(Event::Inbox);
        Ok(())
    }

    /// Every question still open, oldest first. One whose shell has ended has nobody left to hear its answer.
    pub fn open(&self) -> Vec<Question> {
        let mut questions = self.questions.lock().unwrap();
        questions.retain(|one| self.shells.holds(&one.session));
        questions.clone()
    }

    pub fn is_asking(&self, session: &str) -> bool {
        self.questions
            .lock()
            .unwrap()
            .iter()
            .any(|one| one.session == session)
    }

    /// Takes a question out of the inbox once `settle` has dealt with it; one no longer open, as after the agent asked another, is refused.
    pub fn settle(&self, id: &str, settle: impl FnOnce(&Question) -> Result<()>) -> Result<()> {
        let question = self
            .open()
            .into_iter()
            .find(|one| one.id == id)
            .ok_or_else(|| Error::NotFound("That question is no longer open.".into()))?;
        settle(&question)?;
        self.questions.lock().unwrap().retain(|one| one.id != id);
        self.events.publish(Event::Inbox);
        Ok(())
    }
}

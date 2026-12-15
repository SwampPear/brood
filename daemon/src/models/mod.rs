//! The two models the person sets, asked with keys brood keeps and shows to nobody: a decision model answers typed questions, and a reasoning model writes JSON in a schema.

mod call;
mod decide;
mod generate;
mod settings;

pub use decide::{Answer, BooleanCriteria, Decide, Question, MOST_CHOICES, MOST_STATE_BYTES};
pub use generate::{Generate, MOST_GENERATE_STATE_BYTES};
pub use settings::{Change, Host, HostShown, ModelChoice, Settings};

use std::path::{Path, PathBuf};
use std::sync::Mutex;

pub struct Models {
    file: PathBuf,
    writing: Mutex<()>, // Held while a change is read, merged and written, so two made at once both land.
    client: reqwest::Client,
}

impl Models {
    /// Those set in `models.json` in the user data directory.
    pub fn new(user_data_dir: &Path) -> Models {
        Models {
            file: user_data_dir.join("models.json"),
            writing: Mutex::new(()),
            // A redirect would carry what was sent, and the key, somewhere the person did not choose.
            client: reqwest::Client::builder()
                .redirect(reqwest::redirect::Policy::none())
                .build()
                .expect("a client with no settings of its own to be wrong"),
        }
    }
}

//! The app's own state, kept in the user data directory: its profiles and which is open, the project folders it has opened and which is open, and what each repo's settings set.

mod store;
mod types;
mod user_data;

pub use store::Store;
pub use types::*;
pub use user_data::*;

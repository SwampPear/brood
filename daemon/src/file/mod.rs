//! A folder's files as the sidebar draws them: a sorted tree, confined to the folder.

mod select;
mod tree;

pub use select::select_folder;
pub use tree::{read_root, read_tree, Entry, Kind, ReadOptions};

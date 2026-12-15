//! A folder's files as the sidebar draws them: a sorted tree, confined to the folder.

mod tree;

pub use tree::{read_root, read_tree, Entry, Kind, ReadOptions};

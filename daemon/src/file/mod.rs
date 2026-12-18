//! A folder's files as the sidebar draws them: a sorted tree, confined to the folder.

mod doc;
mod select;
mod tree;

pub use doc::{
    create_folder, create_text, delete_file, delete_folder, move_file, read_text, resolve,
    write_text, MAX_TEXT_BYTES,
};
pub use select::select_folder;
pub use tree::{read_root, read_tree, Entry, Kind, ReadOptions};

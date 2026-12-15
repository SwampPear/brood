use std::path::{Path, PathBuf};

pub fn default_user_data_dir() -> std::io::Result<PathBuf> {
    let home = || {
        std::env::var_os("HOME")
            .filter(|home| !home.is_empty())
            .map(PathBuf::from)
            .ok_or_else(|| std::io::Error::other("neither $XDG_CONFIG_HOME nor $HOME is set"))
    };
    let config_dir = if cfg!(target_os = "macos") {
        home()?.join("Library/Application Support")
    } else {
        match std::env::var_os("XDG_CONFIG_HOME").filter(|dir| !dir.is_empty()) {
            Some(dir) => PathBuf::from(dir),
            None => home()?.join(".config"),
        }
    };
    Ok(config_dir.join("brood"))
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct UserDataDir {
    pub dir: PathBuf,
    pub settings_file: PathBuf,
    pub config_file: PathBuf,
}

pub fn ensure_user_data_dir(dir: impl AsRef<Path>) -> std::io::Result<UserDataDir> {
    let dir = std::path::absolute(dir)?;
    let user_dir = dir.join("User");
    std::fs::create_dir_all(&user_dir)?;
    let user_data = UserDataDir {
        settings_file: user_dir.join("settings.json"),
        config_file: dir.join("config.json"),
        dir,
    };
    match std::fs::OpenOptions::new()
        .write(true)
        .create_new(true)
        .open(&user_data.settings_file)
    {
        Ok(mut file) => std::io::Write::write_all(&mut file, b"{}\n")?,
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {}
        Err(e) => return Err(e),
    }
    Ok(user_data)
}

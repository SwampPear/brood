use std::path::{Path, PathBuf};

const USER_FOLDER: &str = "User";

/// Where the user data directory is: `$BROOD_USER_DATA_DIR`, or `brood` in the OS's config directory.
pub fn default_user_data_dir() -> std::io::Result<PathBuf> {
    if let Some(dir) = std::env::var_os("BROOD_USER_DATA_DIR").filter(|dir| !dir.is_empty()) {
        return Ok(PathBuf::from(dir));
    }
    let home = || {
        std::env::var_os("HOME")
            .filter(|home| !home.is_empty())
            .map(PathBuf::from)
            .ok_or_else(|| std::io::Error::other("$HOME is not set"))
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

/// The user data directory, absolute, holding User/settings.json and config.json.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct UserDataDir {
    pub dir: PathBuf,
}

impl UserDataDir {
    pub fn settings_file(&self) -> PathBuf {
        self.dir.join(USER_FOLDER).join("settings.json")
    }

    pub fn config_file(&self) -> PathBuf {
        self.dir.join("config.json")
    }
}

/// Makes the directory and an empty settings.json, which is never overwritten once there.
pub fn ensure_user_data_dir(dir: impl AsRef<Path>) -> std::io::Result<UserDataDir> {
    let user_data = UserDataDir {
        dir: std::path::absolute(dir)?,
    };
    std::fs::create_dir_all(user_data.dir.join(USER_FOLDER))?;
    match std::fs::OpenOptions::new()
        .write(true)
        .create_new(true)
        .open(user_data.settings_file())
    {
        Ok(mut file) => std::io::Write::write_all(&mut file, b"{}\n")?,
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {}
        Err(e) => return Err(e),
    }
    Ok(user_data)
}

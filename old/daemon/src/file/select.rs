use crate::utils::error::{Error, Result};
use std::process::Command;

const PROMPT: &str = "Choose a folder";

// `activate` brings the dialog in front of the browser that asked for it.
const APPLE_SCRIPT: &str = r#"on run argv
	activate
	POSIX path of (choose folder with prompt "Choose a folder" default location (POSIX file (item 1 of argv)))
end run"#;

struct Dialog {
    program: &'static str,
    args: Vec<String>,
    cancelled: fn(code: Option<i32>, stderr: &str) -> bool,
}

/// -128 is AppleScript's error number for a dialog closed with Cancel.
fn apple_script_cancelled(_: Option<i32>, stderr: &str) -> bool {
    stderr.contains("(-128)")
}

fn exited_with_one(code: Option<i32>, _: &str) -> bool {
    code == Some(1)
}

fn dialogs_for(os: &str, start_in: &str) -> Vec<Dialog> {
    if os == "macos" {
        return vec![Dialog {
            program: "osascript",
            args: vec!["-e".into(), APPLE_SCRIPT.into(), start_in.into()],
            cancelled: apple_script_cancelled,
        }];
    }
    vec![
        Dialog {
            program: "zenity",
            args: vec![
                "--file-selection".into(),
                "--directory".into(),
                format!("--title={PROMPT}"),
                format!("--filename={start_in}/"),
            ],
            cancelled: exited_with_one,
        },
        Dialog {
            program: "kdialog",
            args: vec![
                "--title".into(),
                PROMPT.into(),
                "--getexistingdirectory".into(),
                start_in.into(),
            ],
            cancelled: exited_with_one,
        },
    ]
}

/// Opens the platform's folder dialog at `start_in` and answers the folder chosen, or None when it is cancelled.
pub fn select_folder(start_in: &str) -> Result<Option<String>> {
    // zenity exits 1 both when cancelled and when it cannot open a display, so a session with no display is refused before the two can be confused.
    if std::env::consts::OS != "macos"
        && std::env::var_os("DISPLAY").is_none()
        && std::env::var_os("WAYLAND_DISPLAY").is_none()
    {
        return Err(Error::Invalid("Choosing a folder needs a desktop session, and neither DISPLAY nor WAYLAND_DISPLAY is set.".into()));
    }
    let mut missing = vec![];
    for dialog in dialogs_for(std::env::consts::OS, start_in) {
        match Command::new(dialog.program).args(&dialog.args).output() {
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => missing.push(dialog.program),
            Err(e) => return Err(e.into()),
            Ok(output) if output.status.success() => {
                let chosen = String::from_utf8_lossy(&output.stdout).into_owned();
                // Only the line ending is the program's: spaces at the end belong to the folder's name.
                return Ok(Some(
                    chosen.strip_suffix('\n').unwrap_or(&chosen).to_string(),
                ));
            }
            Ok(output) => {
                let stderr = String::from_utf8_lossy(&output.stderr);
                if (dialog.cancelled)(output.status.code(), &stderr) {
                    return Ok(None);
                }
                return Err(Error::Invalid(stderr.trim().to_string()));
            }
        }
    }
    Err(Error::Invalid(format!(
        "Choosing a folder needs {}.",
        missing.join(" or ")
    )))
}

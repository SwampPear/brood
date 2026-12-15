//! brood runs the daemon and the site together and shows the site's link.

mod launch;
mod screen;

use launch::Process;
use std::path::Path;
use std::process::Command;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::Duration;

const REPO_ROOT: &str = env!("BROOD_REPO_ROOT");
const STARTUP_TIMEOUT: Duration = Duration::from_secs(180);

static STOPPED: AtomicBool = AtomicBool::new(false);

extern "C" fn on_signal(_: libc::c_int) {
    STOPPED.store(true, Ordering::SeqCst);
}

fn stopped() -> bool {
    STOPPED.load(Ordering::SeqCst)
}

fn run() -> Result<(), String> {
    // SAFETY: the handler only stores to an atomic.
    unsafe {
        for signal in [libc::SIGINT, libc::SIGTERM, libc::SIGHUP] {
            libc::signal(
                signal,
                on_signal as extern "C" fn(libc::c_int) as libc::sighandler_t,
            );
        }
    }
    let log_path = std::env::temp_dir().join(format!("brood-{}.log", std::process::id()));
    let log = std::fs::File::create(&log_path).map_err(|e| e.to_string())?;
    print!("{}", screen::starting());

    let frontend = format!("{REPO_ROOT}/frontend");
    if !Path::new(&frontend).join("node_modules").exists() {
        let status = Command::new("npm")
            .args(["install", "--silent"])
            .current_dir(&frontend)
            .stdout(log.try_clone().map_err(|e| e.to_string())?)
            .stderr(log.try_clone().map_err(|e| e.to_string())?)
            .status()
            .map_err(|e| e.to_string())?;
        if !status.success() {
            return Err(failed(&log_path, "installing the site's packages failed"));
        }
    }

    let api_port = launch::free_port().map_err(|e| e.to_string())?;
    let web_port = launch::free_port().map_err(|e| e.to_string())?;
    let site_url = format!("http://127.0.0.1:{web_port}");
    let daemon_address = format!("127.0.0.1:{api_port}");

    let mut daemon = Process::start(
        "daemon",
        &format!("{REPO_ROOT}/daemon"),
        &[("BROOD_PORT".into(), api_port.to_string())],
        &log,
        "cargo",
        &["run", "--quiet"],
    )?;
    let mut site = match Process::start(
        "site",
        &frontend,
        &[
            ("PORT".into(), web_port.to_string()),
            (
                "NEXT_PUBLIC_API_URL".into(),
                format!("http://{daemon_address}"),
            ),
        ],
        &log,
        "npm",
        &["run", "--silent", "dev"],
    ) {
        Ok(site) => site,
        Err(err) => {
            daemon.stop();
            return Err(err);
        }
    };

    let result = watch(
        &mut daemon,
        &mut site,
        &daemon_address,
        &format!("127.0.0.1:{web_port}"),
        &site_url,
        &log_path,
    );
    daemon.stop();
    site.stop();
    result
}

fn watch(
    daemon: &mut Process,
    site: &mut Process,
    daemon_address: &str,
    site_address: &str,
    site_url: &str,
    log_path: &Path,
) -> Result<(), String> {
    let started = std::time::Instant::now();
    let mut shown = false;
    while !stopped() {
        for (name, process) in [("daemon", &mut *daemon), ("site", &mut *site)] {
            if let Some(how) = process.exited() {
                return Err(failed(log_path, &format!("the {name} stopped: {how}")));
            }
        }
        if !shown
            && launch::answers(daemon_address, "/api/health")
            && launch::answers(site_address, "/")
        {
            print!("{}", screen::ready(site_url));
            shown = true;
        }
        if !shown && started.elapsed() > STARTUP_TIMEOUT {
            return Err(failed(
                log_path,
                "the daemon and site did not answer in time",
            ));
        }
        std::thread::sleep(Duration::from_millis(250));
    }
    Ok(())
}

fn failed(log_path: &Path, cause: &str) -> String {
    if let Ok(text) = std::fs::read_to_string(log_path) {
        let lines: Vec<&str> = text.trim_end().lines().collect();
        eprintln!("{}", lines[lines.len().saturating_sub(40)..].join("\n"));
    }
    format!("{cause} (the whole log is in {})", log_path.display())
}

fn main() {
    if let Err(err) = run() {
        eprintln!("brood: {err}");
        std::process::exit(1);
    }
}

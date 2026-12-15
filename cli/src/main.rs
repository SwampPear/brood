//! brood runs the daemon and the site together and shows the site's link.

mod launch;
mod screen;

use launch::{Process, Result};
use std::fs::File;
use std::path::Path;
use std::process::Command;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::{Duration, Instant};

const REPO_ROOT: &str = env!("BROOD_REPO_ROOT");
const STARTUP_TIMEOUT: Duration = Duration::from_secs(180);

static STOPPED: AtomicBool = AtomicBool::new(false);

extern "C" fn on_signal(_: libc::c_int) {
    STOPPED.store(true, Ordering::SeqCst);
}

fn stopped() -> bool {
    STOPPED.load(Ordering::SeqCst)
}

/// Where the daemon and the site listen, and the link shown for the site.
struct Urls {
    daemon_address: String,
    site_address: String,
    site_url: String,
    api_port: u16,
    web_port: u16,
}

impl Urls {
    fn new() -> Result<Urls> {
        let api_port = launch::free_port()?;
        let web_port = launch::free_port()?;
        Ok(Urls {
            daemon_address: format!("127.0.0.1:{api_port}"),
            site_address: format!("127.0.0.1:{web_port}"),
            site_url: format!("http://127.0.0.1:{web_port}"),
            api_port,
            web_port,
        })
    }
}

fn install_site_packages(frontend: &Path, log: &File, log_path: &Path) -> Result<()> {
    if frontend.join("node_modules").exists() {
        return Ok(());
    }
    let status = Command::new("npm")
        .args(["install", "--silent"])
        .current_dir(frontend)
        .stdout(log.try_clone()?)
        .stderr(log.try_clone()?)
        .status()?;
    if status.success() {
        Ok(())
    } else {
        Err(failed(log_path, "installing the site's packages failed").into())
    }
}

/// Starts the daemon, then the site; if the site will not start the daemon is stopped as it goes out of scope.
fn start_services(frontend: &Path, urls: &Urls, log: &File) -> Result<(Process, Process)> {
    let daemon = Process::start(
        "daemon",
        &format!("{REPO_ROOT}/daemon"),
        &[
            ("BROOD_PORT".into(), urls.api_port.to_string()),
            ("BROOD_WEB_ORIGINS".into(), urls.site_url.clone()),
        ],
        log,
        "cargo",
        &["run", "--quiet"],
    )?;
    let site = Process::start(
        "site",
        &frontend.to_string_lossy(),
        &[
            ("PORT".into(), urls.web_port.to_string()),
            (
                "NEXT_PUBLIC_API_URL".into(),
                format!("http://{}", urls.daemon_address),
            ),
        ],
        log,
        "npm",
        &["run", "--silent", "dev"],
    )?;
    Ok((daemon, site))
}

fn run() -> Result<()> {
    unsafe {
        // SAFETY: the handler only stores to an atomic.
        for signal in [libc::SIGINT, libc::SIGTERM, libc::SIGHUP] {
            libc::signal(
                signal,
                on_signal as extern "C" fn(libc::c_int) as libc::sighandler_t,
            );
        }
    }
    let frontend = Path::new(REPO_ROOT).join("frontend");
    if !frontend.is_dir() {
        return Err(format!(
            "this build of brood was made from {REPO_ROOT}, which no longer has a frontend folder; build it again from the checkout you use"
        )
        .into());
    }
    let log_path = std::env::temp_dir().join(format!("brood-{}.log", std::process::id()));
    let log = File::create(&log_path)?;
    print!("{}", screen::starting());

    install_site_packages(&frontend, &log, &log_path)?;
    let urls = Urls::new()?;
    let (mut daemon, mut site) = start_services(&frontend, &urls, &log)?; // Both stop when they go out of scope, however this returns.
    watch(&mut daemon, &mut site, &urls, &log_path)
}

fn watch(daemon: &mut Process, site: &mut Process, urls: &Urls, log_path: &Path) -> Result<()> {
    let started = Instant::now();
    let mut shown = false;
    while !stopped() {
        for (name, process) in [("daemon", &mut *daemon), ("site", &mut *site)] {
            if let Some(how) = process.exited() {
                return Err(failed(log_path, &format!("the {name} stopped: {how}")).into());
            }
        }
        if !shown
            && launch::healthy(&urls.daemon_address, "/api/health")
            && launch::answers(&urls.site_address, "/")
        {
            print!("{}", screen::ready(&urls.site_url));
            shown = true;
        }
        if !shown && started.elapsed() > STARTUP_TIMEOUT {
            return Err(failed(log_path, "the daemon and site did not answer in time").into());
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

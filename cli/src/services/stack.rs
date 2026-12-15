//! What brood runs: the daemon and the site, and the site's packages.

use super::{free_port, Probe, Service};
use crate::session::Log;
use crate::Result;
use std::path::{Path, PathBuf};
use std::process::Command;

/// The checkout this binary was built from, baked in by build.rs.
pub const REPO_ROOT: &str = env!("BROOD_REPO_ROOT");

/// The service whose link is shown once everything answers.
pub const SHOWN: &str = "site";

pub fn frontend() -> Result<PathBuf> {
    let frontend = Path::new(REPO_ROOT).join("frontend");
    if frontend.is_dir() {
        Ok(frontend)
    } else {
        Err(format!(
            "this build of brood was made from {REPO_ROOT}, which no longer has a frontend folder; build it again from the checkout you use"
        )
        .into())
    }
}

/// The daemon and the site, each on a port asked of the OS and told where the other is.
pub fn services(frontend: &Path) -> Result<Vec<Service>> {
    let api_port = free_port()?;
    let web_port = free_port()?;
    let mut daemon = Service {
        name: "daemon",
        dir: Path::new(REPO_ROOT).join("daemon"),
        command: "cargo",
        args: &["run", "--quiet"],
        env: vec![("BROOD_PORT", api_port.to_string())],
        port: api_port,
        probe: Probe::Healthy("/api/health"),
    };
    let mut site = Service {
        name: "site",
        dir: frontend.to_path_buf(),
        command: "npm",
        args: &["run", "--silent", "dev"],
        env: vec![("PORT", web_port.to_string())],
        port: web_port,
        probe: Probe::Answers("/"),
    };
    daemon.env.push(("BROOD_WEB_ORIGINS", site.url()));
    site.env.push(("NEXT_PUBLIC_API_URL", daemon.url()));
    Ok(vec![daemon, site])
}

pub fn install_site_packages(frontend: &Path, log: &Log) -> Result<()> {
    if frontend.join("node_modules").exists() {
        return Ok(());
    }
    let status = Command::new("npm")
        .args(["install", "--silent"])
        .current_dir(frontend)
        .stdout(log.file.try_clone()?)
        .stderr(log.file.try_clone()?)
        .status()?;
    if status.success() {
        Ok(())
    } else {
        Err(log.failed("installing the site's packages failed").into())
    }
}

//! brood runs the daemon and the site together and shows the site's link.

mod services;
mod session;

use services::{process::Process, stack};
use session::{screen, watch, Log};

pub type Result<T> = std::result::Result<T, Box<dyn std::error::Error>>;

fn run() -> Result<()> {
    watch::stop_on_signals();
    let frontend = stack::frontend()?;
    let log = Log::create()?;
    print!("{}", screen::starting());

    stack::install_site_packages(&frontend, &log)?;
    stack::build_extensions(&log)?;
    // Starting in order: if one will not start, those already started stop as they go out of scope, and all stop however this returns.
    let mut processes = stack::services(&frontend)?
        .into_iter()
        .map(|service| Process::start(service, &log.file))
        .collect::<Result<Vec<_>>>()?;
    watch::watch(&mut processes, &log)
}

fn main() {
    if let Err(err) = run() {
        eprintln!("brood: {err}");
        std::process::exit(1);
    }
}

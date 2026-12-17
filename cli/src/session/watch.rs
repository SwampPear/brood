//! Runs until a signal or a service stops, showing the link once every service answers.

use super::{screen, Log};
use crate::services::{process::Process, stack};
use crate::Result;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::{Duration, Instant};

const STARTUP_TIMEOUT: Duration = Duration::from_secs(180);

static STOPPED: AtomicBool = AtomicBool::new(false);

extern "C" fn on_signal(_: libc::c_int) {
    STOPPED.store(true, Ordering::SeqCst);
}

/// Makes Ctrl-C, a hangup and a termination end `watch` instead of the process.
pub fn stop_on_signals() {
    unsafe {
        // SAFETY: the handler only stores to an atomic.
        for signal in [libc::SIGINT, libc::SIGTERM, libc::SIGHUP] {
            libc::signal(
                signal,
                on_signal as extern "C" fn(libc::c_int) as libc::sighandler_t,
            );
        }
    }
}

pub fn watch(processes: &mut [Process], log: &Log) -> Result<()> {
    let started = Instant::now();
    let mut shown = false;
    while !STOPPED.load(Ordering::SeqCst) {
        for process in processes.iter_mut() {
            if let Some(how) = process.exited() {
                let name = process.service.name;
                return Err(log.failed(&format!("the {name} stopped: {how}")).into());
            }
        }
        if !shown && processes.iter().all(Process::ready) {
            if let Some(link) = processes.iter().find(|p| p.service.name == stack::SHOWN) {
                print!("{}", screen::ready(&link.service.url()));
            }
            shown = true;
        }
        if !shown && started.elapsed() > STARTUP_TIMEOUT {
            return Err(log.failed("the services did not answer in time").into());
        }
        std::thread::sleep(Duration::from_millis(250));
    }
    Ok(())
}

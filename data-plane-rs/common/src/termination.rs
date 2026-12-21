//! Exiting on SIGTERM and SIGINT.
//!
//! In a container the process is PID 1, and the kernel drops a signal sent to PID 1 unless it
//! has a handler for it: without one, `docker stop` and a pod's deletion wait out the grace
//! period (10 s and 30 s) and then kill it.

use std::future::Future;
use std::io;

use tokio::signal::unix::{Signal, SignalKind, signal};

/// The termination signals, listened to from [`listen`](Self::listen) on.
pub struct Termination {
    terminate: Signal,
    interrupt: Signal,
}

impl Termination {
    /// Installs the handlers. Call it first thing in `main`: a signal that arrives before is lost.
    pub fn listen() -> io::Result<Self> {
        Ok(Self {
            terminate: signal(SignalKind::terminate())?,
            interrupt: signal(SignalKind::interrupt())?,
        })
    }

    /// Returns once SIGTERM or SIGINT arrives.
    pub async fn wait(mut self) {
        tokio::select! {
            _ = self.terminate.recv() => eprintln!("SIGTERM received, exiting"),
            _ = self.interrupt.recv() => eprintln!("SIGINT received, exiting"),
        }
    }

    /// Runs `work` until it completes, or until a termination signal arrives: then `None`.
    pub async fn or_terminated<T>(self, work: impl Future<Output = T>) -> Option<T> {
        tokio::select! {
            result = work => Some(result),
            () = self.wait() => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn completed_work_is_returned() {
        let termination = Termination::listen().unwrap();
        assert_eq!(termination.or_terminated(async { 42 }).await, Some(42));
    }

    #[tokio::test]
    async fn sigterm_stops_the_work() {
        let termination = Termination::listen().unwrap();
        // Delivered to this process; its handler is installed, so it does not kill it.
        let pid = std::process::id().to_string();
        std::process::Command::new("kill")
            .args(["-TERM", &pid])
            .status()
            .unwrap();
        let work = std::future::pending::<()>();
        assert_eq!(termination.or_terminated(work).await, None);
    }
}

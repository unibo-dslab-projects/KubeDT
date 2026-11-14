//! Deployments of `n` identical Digital Twins, on compose or on Kubernetes.

mod compose;
pub mod k8s;
pub mod monolith;

use std::collections::{BTreeSet, HashMap};
use std::time::{Duration, Instant};

use anyhow::{Result, bail};

use crate::Provider;
use crate::bench::Context;
use crate::report::RunMetrics;

/// Port the MQTT broker listens on.
pub const BROKER_PORT: u16 = 1883;

/// Port the Digital Twin's WebSocket listens on, in its container and on its
/// k8s Service. Fixed by the data plane (`digitaltwin/.../Main.kt`) and the
/// operator (`digitalTwinPort`), so it is not configurable here.
pub const DT_PORT: u16 = 1234;

/// A machine's cumulative busy CPU time: the host on compose, a node on k8s.
#[derive(Debug, Clone, PartialEq, serde::Serialize, serde::Deserialize)]
pub struct NodeCpu {
    pub node: String,
    /// CPU seconds spent not idle, by every process on the machine.
    pub busy_s: f64,
    /// CPUs of the machine.
    pub cores: f64,
    /// When the counter was read (Unix seconds, by the machine's own clock).
    pub at: f64,
}

/// Service name -> ClusterIP, filled in as the Services appear.
pub type ServiceAddresses = tokio::sync::watch::Receiver<HashMap<String, String>>;

/// Where the harness reaches the broker and each Digital Twin.
pub struct Endpoints {
    pub broker: (String, u16),
    /// Host and port of the measured Digital Twin of group `i`.
    pub dts: Vec<(String, u16)>,
    /// When set (k8s), the hosts in `dts` are Service names, to be connected to
    /// through their ClusterIP once the Service exists rather than resolved by
    /// DNS: looking a name up before its Service exists makes the cluster DNS
    /// cache the NXDOMAIN answer, delaying the first connection by its TTL.
    pub addresses: Option<ServiceAddresses>,
}

pub enum Deployment {
    Compose(compose::Compose),
    K8s(k8s::K8s),
}

impl Deployment {
    pub async fn prepare(ctx: &Context, n: usize) -> Result<Self> {
        if n == 0 {
            bail!("the number of Digital Twins must be at least 1");
        }
        Ok(match ctx.opts.provider {
            Provider::Compose => {
                Deployment::Compose(compose::Compose::prepare(ctx, n, ctx.profile()).await?)
            }
            Provider::K8s => Deployment::K8s(k8s::K8s::prepare(&ctx.opts, n, ctx.profile())?),
        })
    }

    /// Short description for progress messages.
    pub fn describe(&self) -> String {
        match self {
            Deployment::Compose(c) => format!("compose file {}", c.compose_file.display()),
            Deployment::K8s(k) => format!("namespace {}", k.namespace),
        }
    }

    /// Images to pull before the first run (compose only: on Kubernetes the
    /// images must already be available to the nodes).
    pub fn images(&self) -> Result<BTreeSet<String>> {
        match self {
            Deployment::Compose(c) => c.images(),
            Deployment::K8s(_) => Ok(BTreeSet::new()),
        }
    }

    /// Known before `up`: names and ports are deterministic.
    pub fn endpoints(&self) -> Endpoints {
        match self {
            Deployment::Compose(c) => c.endpoints(),
            Deployment::K8s(k) => k.endpoints(),
        }
    }

    /// Brings up what a run needs but is not under test, before the clock
    /// starts: the broker the Sources read from (and on k8s the namespace).
    pub async fn setup(&self) -> Result<()> {
        match self {
            Deployment::Compose(c) => c.setup().await,
            Deployment::K8s(k) => k.setup().await,
        }
    }

    pub async fn up(&self) -> Result<()> {
        match self {
            Deployment::Compose(c) => c.up().await,
            Deployment::K8s(k) => k.up().await,
        }
    }

    pub async fn down(&self) -> Result<()> {
        match self {
            Deployment::Compose(c) => c.down().await,
            Deployment::K8s(k) => k.down().await,
        }
    }

    /// One memory sample: `(container, bytes)`.
    pub async fn memory(&self) -> Result<Vec<(String, f64)>> {
        match self {
            Deployment::Compose(c) => c.memory().await,
            Deployment::K8s(k) => k.memory().await,
        }
    }

    /// Cumulative CPU seconds of every container (cgroup `cpu.stat` `usage_usec`, read
    /// live), named as in [`Self::memory`].
    pub async fn cpu(&self) -> Result<Vec<(String, f64)>> {
        match self {
            Deployment::Compose(c) => c.cpu().await,
            Deployment::K8s(k) => k.cpu().await,
        }
    }

    /// Busy CPU time of every machine the deployment runs on: the host itself on compose
    /// (the engine runs locally), every node on k8s. Includes everything else on them
    /// (the harness, the external broker): what saturates is the machine.
    pub async fn node_cpu(&self) -> Result<Vec<NodeCpu>> {
        match self {
            Deployment::Compose(_) => Ok(vec![host_cpu()?]),
            Deployment::K8s(k) => k.node_cpu().await,
        }
    }

    /// The machines set aside for the harness (k8s, cordoned nodes): not part of the
    /// system under test.
    pub fn harness_nodes(&self) -> &[String] {
        match self {
            Deployment::Compose(_) => &[],
            Deployment::K8s(k) => &k.harness_nodes,
        }
    }

    /// Convergence as seen by the control plane (resource status), when the
    /// provider has one. Waits until every resource is reported available.
    pub async fn control_plane(&self, t0: Instant, timeout: Duration) -> Result<RunMetrics> {
        match self {
            Deployment::Compose(_) => Ok(Vec::new()),
            Deployment::K8s(k) => k.control_plane(t0, timeout).await,
        }
    }
}

/// Clock ticks per second of `/proc/stat`: `USER_HZ`, 100 on every Linux architecture
/// the harness runs on.
const USER_HZ: f64 = 100.0;

/// The host's busy CPU time, from `/proc/stat`.
pub fn host_cpu() -> Result<NodeCpu> {
    let stat = std::fs::read_to_string("/proc/stat")?;
    let at = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)?
        .as_secs_f64();
    let mut node = parse_proc_stat(&stat)?;
    node.at = at;
    Ok(node)
}

/// The aggregate `cpu` line of `/proc/stat` (`user nice system idle iowait irq softirq
/// steal guest guest_nice`, in ticks; guest time is already part of user time): busy is
/// everything but idle and iowait. Cores are the `cpu<N>` lines.
fn parse_proc_stat(stat: &str) -> Result<NodeCpu> {
    let line = stat
        .lines()
        .find(|l| l.starts_with("cpu "))
        .ok_or_else(|| anyhow::anyhow!("no aggregate cpu line in /proc/stat"))?;
    let ticks: Vec<f64> = line
        .split_whitespace()
        .skip(1)
        .map(str::parse)
        .collect::<std::result::Result<_, _>>()?;
    if ticks.len() < 8 {
        bail!("short cpu line in /proc/stat: {line:?}");
    }
    let busy: f64 = ticks[..8]
        .iter()
        .enumerate()
        .filter(|(i, _)| *i != 3 && *i != 4)
        .map(|(_, t)| t)
        .sum();
    let cores = stat
        .lines()
        .filter(|l| l.starts_with("cpu") && l.as_bytes().get(3).is_some_and(u8::is_ascii_digit))
        .count();
    Ok(NodeCpu {
        node: "host".to_string(),
        busy_s: busy / USER_HZ,
        cores: cores as f64,
        at: 0.0,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn proc_stat() {
        let stat = "cpu  100 5 50 1000 20 3 2 10 0 0\n\
                    cpu0 50 2 25 500 10 1 1 5 0 0\n\
                    cpu1 50 3 25 500 10 2 1 5 0 0\n\
                    intr 12345\n";
        let n = parse_proc_stat(stat).unwrap();
        assert_eq!(n.cores, 2.0);
        assert!((n.busy_s - 1.7).abs() < 1e-9);
        assert!(host_cpu().unwrap().cores >= 1.0);
    }
}

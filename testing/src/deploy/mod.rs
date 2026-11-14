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

/// A container's cumulative CPU time.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct CpuReading {
    /// CPU seconds since the container started.
    pub seconds: f64,
    /// When the counter was last updated (Unix seconds), if the source says: the
    /// kubelet refreshes its stats every ~10-15s, so a reading can be older than the
    /// request. `None` means read live (cgroup files on compose).
    pub at: Option<f64>,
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

    /// Cumulative CPU time of every container, named as in [`Self::memory`].
    pub async fn cpu(&self) -> Result<Vec<(String, CpuReading)>> {
        match self {
            Deployment::Compose(c) => c.cpu().await,
            Deployment::K8s(k) => k.cpu().await,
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

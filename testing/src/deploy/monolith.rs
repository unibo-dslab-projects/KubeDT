//! The single-process baseline (`baseline/monolith`) in place of KubeDT's Sources, evaluators and
//! Digital Twins. It reads from the same benchmark broker and serves DT `i`'s `/events` on port
//! `--host-port-base + i`, so the harness reaches it as it would a KubeDT Digital Twin.

use anyhow::{Result, bail};

use crate::GlobalOpts;
use crate::profile::Profile;

/// Service (compose) and Deployment/Service (k8s) name; also the memory role.
pub const NAME: &str = "monolith";

/// Port the monolith serves DT `i` on, inside its container and on its Service.
pub fn dt_port(opts: &GlobalOpts, i: usize) -> u16 {
    opts.host_port_base + i as u16
}

/// Fails if `n` DTs do not fit in the port space above `--host-port-base`.
pub fn check_ports(opts: &GlobalOpts, n: usize) -> Result<()> {
    let last = opts.host_port_base as usize + n - 1;
    if last > u16::MAX as usize {
        bail!(
            "--host-port-base {} is too high for {n} DTs",
            opts.host_port_base
        );
    }
    Ok(())
}

/// The monolith's configuration (`broker` is `host[:port]`): `n` groups shaped by `profile`, as
/// the harness deploys them for KubeDT (`testing/src/manifests.rs`).
pub fn environment(
    opts: &GlobalOpts,
    n: usize,
    broker: &str,
    profile: &Profile,
) -> Vec<(&'static str, String)> {
    vec![
        ("MONOLITH_DTS", n.to_string()),
        ("MONOLITH_BROKER", broker.to_string()),
        ("MONOLITH_PROFILE", profile.to_string()),
        ("MONOLITH_PORT_BASE", opts.host_port_base.to_string()),
    ]
}

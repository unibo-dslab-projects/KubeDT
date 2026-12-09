//! CPU readings on a k8s node, taken the same way as on compose: the containers' cgroup v2
//! `cpu.stat` (`usage_usec`) and the machine's `/proc/stat`, read live.
//!
//! The launcher runs this harness's image on every node as a DaemonSet ([`DAEMONSET`]) that
//! mounts the host's cgroup tree; the in-cluster harness runs `cpu-read` in each of its pods
//! (`kubectl exec`) and matches the cgroups to the containers by container ID.

use std::collections::BTreeMap;
use std::path::Path;

use anyhow::{Context, Result};
use serde::{Deserialize, Serialize};

use crate::deploy::NodeCpu;

/// Name (and `app` label) of the DaemonSet, in the harness's namespace.
pub const DAEMONSET: &str = "kubedt-bench-cpu";
/// Where the DaemonSet mounts the host's `/sys/fs/cgroup`.
pub const CGROUP_MOUNT: &str = "/host/cgroup";

/// What `cpu-read` prints.
#[derive(Debug, Serialize, Deserialize)]
pub struct NodeReading {
    pub node: NodeCpu,
    /// CPU seconds of every pod container cgroup, by path relative to the cgroup root.
    pub cgroups: BTreeMap<String, f64>,
}

/// Waits forever: the DaemonSet's pods only exist to be `exec`ed into.
pub async fn idle() -> Result<()> {
    std::future::pending::<()>().await;
    Ok(())
}

/// Prints the node's [`NodeReading`] as JSON.
pub fn read(cgroup_root: &Path) -> Result<()> {
    let mut node = crate::deploy::host_cpu()?;
    node.node = std::env::var("NODE_NAME").unwrap_or_else(|_| "?".to_string());
    let mut cgroups = BTreeMap::new();
    walk(cgroup_root, cgroup_root, false, &mut cgroups)?;
    println!("{}", serde_json::to_string(&NodeReading { node, cgroups })?);
    Ok(())
}

/// Every cgroup below a `kubepods` one that has a `cpu.stat`. Cgroups vanish while
/// containers stop: those are skipped.
fn walk(root: &Path, dir: &Path, in_kubepods: bool, out: &mut BTreeMap<String, f64>) -> Result<()> {
    let Ok(entries) = std::fs::read_dir(dir) else {
        return Ok(());
    };
    for entry in entries.flatten() {
        if !entry.file_type().is_ok_and(|t| t.is_dir()) {
            continue;
        }
        let path = entry.path();
        let kubepods = in_kubepods || entry.file_name().to_string_lossy().contains("kubepods");
        if kubepods && let Ok(seconds) = crate::engine::read_cpu_stat(&path.join("cpu.stat")) {
            let rel = path.strip_prefix(root).context("cgroup outside the root")?;
            out.insert(rel.to_string_lossy().into_owned(), seconds);
        }
        walk(root, &path, kubepods, out)?;
    }
    Ok(())
}

/// The container ID in a cgroup's directory name: the last run of 64 hex digits
/// (`cri-containerd-<id>.scope` with the systemd driver, `<id>` with cgroupfs).
pub fn container_id(cgroup: &str) -> Option<&str> {
    let name = cgroup.rsplit('/').next()?;
    let bytes = name.as_bytes();
    let mut end = bytes.len();
    while end >= 64 {
        let start = end - 64;
        if bytes[start..end].iter().all(u8::is_ascii_hexdigit)
            && (start == 0 || !bytes[start - 1].is_ascii_hexdigit())
            && (end == bytes.len() || !bytes[end].is_ascii_hexdigit())
        {
            return Some(&name[start..end]);
        }
        end -= 1;
    }
    None
}

/// The DaemonSet, in `namespace`, running `image`.
pub fn daemonset(namespace: &str, image: &str, pull_policy: &str) -> serde_json::Value {
    serde_json::json!({
        "apiVersion": "apps/v1",
        "kind": "DaemonSet",
        "metadata": { "name": DAEMONSET, "namespace": namespace },
        "spec": {
            "selector": { "matchLabels": { "app": DAEMONSET } },
            "template": {
                "metadata": { "labels": { "app": DAEMONSET } },
                "spec": {
                    // Every node, control plane included.
                    "tolerations": [{ "operator": "Exists" }],
                    "terminationGracePeriodSeconds": 1,
                    "containers": [{
                        "name": "reader",
                        "image": image,
                        "imagePullPolicy": pull_policy,
                        "args": ["cpu-agent"],
                        "env": [{
                            "name": "NODE_NAME",
                            "valueFrom": { "fieldRef": { "fieldPath": "spec.nodeName" } }
                        }],
                        "resources": { "requests": { "cpu": "10m", "memory": "16Mi" } },
                        "volumeMounts": [{
                            "name": "cgroup",
                            "mountPath": CGROUP_MOUNT,
                            "readOnly": true
                        }]
                    }],
                    "volumes": [{
                        "name": "cgroup",
                        "hostPath": { "path": "/sys/fs/cgroup", "type": "Directory" }
                    }]
                }
            }
        }
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn container_ids() {
        let id = "0123456789abcdef".repeat(4);
        assert_eq!(
            container_id(&format!(
                "kubepods.slice/kubepods-besteffort.slice/kubepods-besteffort-pod1_2.slice/cri-containerd-{id}.scope"
            )),
            Some(id.as_str())
        );
        assert_eq!(
            container_id(&format!("kubepods/burstable/pod1-2/{id}")),
            Some(id.as_str())
        );
        assert_eq!(
            container_id("kubepods.slice/kubepods-besteffort.slice"),
            None
        );
    }

    #[test]
    fn walks_kubepods_only() {
        let root = std::env::temp_dir().join(format!("kubedt-cgroup-{}", std::process::id()));
        let id = "a".repeat(64);
        let pod = root.join("kubepods.slice/pod1");
        std::fs::create_dir_all(pod.join(&id)).unwrap();
        std::fs::create_dir_all(root.join("system.slice")).unwrap();
        std::fs::write(pod.join(&id).join("cpu.stat"), "usage_usec 1500000\n").unwrap();
        std::fs::write(root.join("system.slice/cpu.stat"), "usage_usec 1\n").unwrap();
        let mut out = BTreeMap::new();
        walk(&root, &root, false, &mut out).unwrap();
        std::fs::remove_dir_all(&root).unwrap();
        assert_eq!(
            out.into_iter().collect::<Vec<_>>(),
            vec![(format!("kubepods.slice/pod1/{id}"), 1.5)]
        );
    }
}

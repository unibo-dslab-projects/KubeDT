//! CPU time used by the deployment in a window: the delta of every container's cumulative
//! CPU time (its cgroup v2 `cpu.stat` `usage_usec`, read live on compose and k8s alike)
//! between two snapshots, summed by role; and how busy the machines were.

use std::collections::{BTreeMap, HashMap};

use super::memory::{ROLES, role};

use crate::deploy::{Deployment, NodeCpu};
use crate::report::RunMetrics;

/// Cumulative CPU seconds by container.
pub type Snapshot = HashMap<String, f64>;

/// A snapshot, or `None` if the reading failed (reported, but not fatal to the run).
pub async fn snapshot(dep: &Deployment) -> Option<Snapshot> {
    match dep.cpu().await {
        Ok(s) => Some(s.into_iter().collect()),
        Err(e) => {
            eprintln!("warning: skipping a CPU snapshot: {e:#}");
            None
        }
    }
}

/// CPU seconds used between `start` and `end`, as `cpu_<window>_*` metrics: per role, and
/// `cpu_<window>_sut_s` for the system under test (everything but the benchmark's own
/// broker). A container missing from `start` was created in between, so all of its
/// usage counts. One whose counter went backwards was restarted: it is left out.
/// With `elapsed_s`, also the average number of cores the system under test used.
pub fn delta(
    window: &str,
    start: &Snapshot,
    end: &Snapshot,
    elapsed_s: Option<f64>,
    external_broker_service: &str,
    broker_service: &str,
) -> RunMetrics {
    let mut by_role: BTreeMap<&str, f64> = BTreeMap::new();
    for (container, now) in end {
        let used = now - start.get(container).copied().unwrap_or(0.0);
        if used < 0.0 {
            eprintln!("warning: CPU counter of {container} went backwards (restarted?): left out");
            continue;
        }
        *by_role
            .entry(role(container, external_broker_service, broker_service))
            .or_default() += used;
    }
    let sut: f64 = by_role
        .iter()
        .filter(|(r, _)| **r != "external_broker")
        .map(|(_, s)| s)
        .sum();
    let mut metrics = vec![(format!("cpu_{window}_sut_s"), sut)];
    if let Some(elapsed) = elapsed_s.filter(|e| *e > 0.0) {
        metrics.push((format!("cpu_{window}_sut_cores"), sut / elapsed));
    }
    for r in ROLES {
        if let Some(s) = by_role.get(r) {
            metrics.push((format!("cpu_{window}_{r}_s"), *s));
        }
    }
    metrics
}

/// Every machine's busy CPU time, or `None` if the reading failed (reported).
pub async fn node_snapshot(dep: &Deployment) -> Option<Vec<NodeCpu>> {
    match dep.node_cpu().await {
        Ok(nodes) => Some(nodes),
        Err(e) => {
            eprintln!("warning: skipping a node CPU snapshot: {e:#}");
            None
        }
    }
}

/// How busy the machines were between two snapshots, as a fraction of their CPUs:
/// `node_cpu_util_max` (the busiest machine, which is what saturates first) and
/// `node_cpu_util_mean`. A node whose counter
/// was read twice at the same time is left out; with none left, there are no metrics.
///
/// The nodes set aside for the harness (`harness`) are left out of both and reported as
/// `harness_node_cpu_util` (the busiest of them): a busy harness makes the measurement
/// unreliable.
pub fn node_utilization(start: &[NodeCpu], end: &[NodeCpu], harness: &[String]) -> RunMetrics {
    let mut utils = Vec::new();
    let mut harness_util: Option<f64> = None;
    for now in end {
        let Some(before) = start.iter().find(|b| b.node == now.node) else {
            continue;
        };
        let span = now.at - before.at;
        if span <= 0.0 || now.cores <= 0.0 {
            eprintln!(
                "warning: CPU counter of node {} read twice at the same time: left out",
                now.node
            );
            continue;
        }
        let util = (now.busy_s - before.busy_s) / span / now.cores;
        if harness.contains(&now.node) {
            harness_util = Some(harness_util.map_or(util, |h| h.max(util)));
        } else {
            utils.push(util);
        }
    }
    let mut metrics = Vec::new();
    if !utils.is_empty() {
        metrics.extend([
            (
                "node_cpu_util_max".to_string(),
                utils.iter().copied().fold(f64::MIN, f64::max),
            ),
            (
                "node_cpu_util_mean".to_string(),
                utils.iter().sum::<f64>() / utils.len() as f64,
            ),
        ]);
    }
    if let Some(u) = harness_util {
        metrics.push(("harness_node_cpu_util".to_string(), u));
    }
    metrics
}

#[cfg(test)]
mod tests {
    use super::*;

    fn snap(pairs: &[(&str, f64)]) -> Snapshot {
        pairs.iter().map(|(k, v)| (k.to_string(), *v)).collect()
    }

    #[test]
    fn deltas_by_role() {
        let start = snap(&[
            ("p-broker-1", 1.0),
            ("p-bdt-0-digitaltwin-1", 2.0),
            ("p-gone-1", 5.0),
        ]);
        let end = snap(&[
            ("p-broker-1", 1.5),
            ("p-bdt-0-digitaltwin-1", 3.0),
            // Created in between.
            ("p-bdt-0-value-1a2b3c-evaluator-1", 0.25),
            ("p-bsrc-0-source-1", 0.75),
            // Restarted.
            ("p-vernemq-1", 0.1),
        ]);
        let start = {
            let mut s = start;
            s.insert("p-vernemq-1".into(), 4.0);
            s
        };
        let m: BTreeMap<_, _> = delta("test", &start, &end, Some(2.0), "broker", "vernemq")
            .into_iter()
            .collect();
        assert_eq!(m["cpu_test_sut_s"], 2.0);
        assert_eq!(m["cpu_test_sut_cores"], 1.0);
        assert_eq!(m["cpu_test_digitaltwin_s"], 1.0);
        assert_eq!(m["cpu_test_evaluator_s"], 0.25);
        assert_eq!(m["cpu_test_source_s"], 0.75);
        assert_eq!(m["cpu_test_external_broker_s"], 0.5);
        assert!(!m.contains_key("cpu_test_broker_s"));
    }

    #[test]
    fn utilization_of_the_busiest_node() {
        let node = |name: &str, busy_s, at| NodeCpu {
            node: name.to_string(),
            busy_s,
            cores: 4.0,
            at,
        };
        let start = [
            node("a", 10.0, 100.0),
            node("b", 0.0, 100.0),
            node("c", 0.0, 100.0),
        ];
        // a: 36 CPU-s over 10s on 4 cores; b: 8; c: not refreshed.
        let end = [
            node("a", 46.0, 110.0),
            node("b", 8.0, 110.0),
            node("c", 5.0, 100.0),
        ];
        let m: BTreeMap<_, _> = node_utilization(&start, &end, &[]).into_iter().collect();
        assert!((m["node_cpu_util_max"] - 0.9).abs() < 1e-9);
        assert!((m["node_cpu_util_mean"] - 0.55).abs() < 1e-9);
        assert!(!m.contains_key("harness_node_cpu_util"));
        // The harness runs on a.
        let m: BTreeMap<_, _> = node_utilization(&start, &end, &["a".to_string()])
            .into_iter()
            .collect();
        assert!((m["node_cpu_util_max"] - 0.2).abs() < 1e-9);
        assert!((m["harness_node_cpu_util"] - 0.9).abs() < 1e-9);
        assert!(node_utilization(&start, &start, &[]).is_empty());
    }
}

//! CPU time used by the deployment in a window: the delta of every container's cumulative
//! CPU time between two snapshots, summed by role. On compose the counter is the cgroup's
//! `cpu.stat` `usage_usec`, read live; on k8s the kubelet Summary API's
//! `usageCoreNanoSeconds`, which lags by up to its refresh interval (see [`delta`]).

use std::collections::{BTreeMap, HashMap};

use super::memory::{ROLES, role};
use crate::deploy::{CpuReading, Deployment};
use crate::report::RunMetrics;

/// Cumulative CPU time by container.
pub type Snapshot = HashMap<String, CpuReading>;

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
///
/// When both readings carry the time their counter was refreshed (k8s), the delta covers
/// that interval rather than the harness's window, which can be shifted by up to the
/// kubelet's refresh period: with `elapsed_s`, it is turned into the container's average
/// rate over that interval and scaled to the window. A counter not refreshed in between
/// gives no rate, so its raw delta is kept (and reported).
pub fn delta(
    window: &str,
    start: &Snapshot,
    end: &Snapshot,
    elapsed_s: Option<f64>,
    external_broker_service: &str,
    broker_service: &str,
) -> RunMetrics {
    let mut by_role: BTreeMap<&str, f64> = BTreeMap::new();
    let mut stale = 0;
    for (container, now) in end {
        let before = start.get(container);
        let used = now.seconds - before.map_or(0.0, |b| b.seconds);
        if used < 0.0 {
            eprintln!("warning: CPU counter of {container} went backwards (restarted?): left out");
            continue;
        }
        let used = match (elapsed_s, before.and_then(|b| b.at), now.at) {
            (Some(elapsed), Some(t0), Some(t1)) if t1 > t0 => used / (t1 - t0) * elapsed,
            (Some(_), Some(_), Some(_)) => {
                stale += 1;
                used
            }
            _ => used,
        };
        *by_role
            .entry(role(container, external_broker_service, broker_service))
            .or_default() += used;
    }
    if stale > 0 {
        eprintln!(
            "warning: {stale} CPU counters were not refreshed during the {window} window: raw deltas kept"
        );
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

#[cfg(test)]
mod tests {
    use super::*;

    fn snap(pairs: &[(&str, f64)]) -> Snapshot {
        pairs
            .iter()
            .map(|(k, v)| {
                (
                    k.to_string(),
                    CpuReading {
                        seconds: *v,
                        at: None,
                    },
                )
            })
            .collect()
    }

    #[test]
    fn refresh_times_rescale_to_the_window() {
        let at = |seconds, t| CpuReading {
            seconds,
            at: Some(t),
        };
        let start: Snapshot = [
            ("bdt-0-x/digitaltwin".to_string(), at(10.0, 100.0)),
            ("bsrc-0-x/source".to_string(), at(5.0, 100.0)),
        ]
        .into();
        // The DT used 4s over 20s of kubelet time (0.2 cores): 6s over a 30s window.
        // The Source's counter was not refreshed: its raw delta (0) is kept.
        let end: Snapshot = [
            ("bdt-0-x/digitaltwin".to_string(), at(14.0, 120.0)),
            ("bsrc-0-x/source".to_string(), at(5.0, 100.0)),
        ]
        .into();
        let m: BTreeMap<_, _> = delta("test", &start, &end, Some(30.0), "broker", "vernemq")
            .into_iter()
            .collect();
        assert!((m["cpu_test_digitaltwin_s"] - 6.0).abs() < 1e-9);
        assert_eq!(m["cpu_test_source_s"], 0.0);
        assert!((m["cpu_test_sut_cores"] - 0.2).abs() < 1e-9);
        // Without a window (startup), the raw delta.
        let m: BTreeMap<_, _> = delta("startup", &start, &end, None, "broker", "vernemq")
            .into_iter()
            .collect();
        assert_eq!(m["cpu_startup_digitaltwin_s"], 4.0);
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
            s.insert(
                "p-vernemq-1".into(),
                CpuReading {
                    seconds: 4.0,
                    at: None,
                },
            );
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
}

use std::collections::BTreeMap;
use std::time::Duration;

use anyhow::Result;
use serde_json::json;
use tokio::time::{Instant, MissedTickBehavior, interval};

use super::{Context, load, repeat};
use crate::MemoryArgs;
use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report, RunMetrics};
use crate::stats::mean;

const MB: f64 = 1024.0 * 1024.0;
/// `external_broker` is the benchmark's own mosquitto (test infrastructure); `broker`
/// is the broker KubeDT uses internally, part of the system under test.
pub const ROLES: [&str; 8] = [
    "monolith",
    "digitaltwin",
    "evaluator",
    "source",
    "broker",
    "external_broker",
    "operator",
    "other",
];

/// Samples the memory of every container while the DTs are under load.
pub async fn run(ctx: &Context, args: &MemoryArgs) -> Result<Report> {
    let duration = Duration::from_secs(args.duration);
    let every = Duration::from_secs(args.interval.max(1));
    let grace = Duration::from_secs(args.grace);

    let mut configs = Vec::new();
    for (i, &n) in args.dts.iter().enumerate() {
        let last = i + 1 == args.dts.len();
        let runs = repeat(ctx, n, last, async |dep: &Deployment, fleet: &mut Fleet| {
            let ((samples, failed), load) = tokio::join!(
                sample(dep, every, duration),
                load::run(fleet, args.rate, duration, grace),
            );
            let mut metrics = summarize(
                &samples,
                &ctx.opts.external_broker_service,
                &ctx.opts.broker_service,
            );
            metrics.push(("samples_failed".to_string(), failed as f64));
            // Keep only the traffic counters of the load, not its latencies.
            metrics.extend(load?.into_iter().filter(|(k, _)| {
                matches!(
                    k.as_str(),
                    "sent" | "received" | "lost" | "intermediate" | "other_events"
                )
            }));
            Ok(metrics)
        })
        .await?;
        configs.push(ConfigResult::new(format!("dts={n}"), runs));
    }

    Ok(Report {
        test: "memory".into(),
        parameters: json!({
            "dts": args.dts,
            "rate_per_dt_msg_s": args.rate,
            "duration_s": args.duration,
            "interval_s": args.interval,
            "grace_s": args.grace,
            "runs": ctx.opts.runs,
        }),
        configs,
    })
}

type Sample = Vec<(String, f64)>;

/// Samples every `every` for `duration`. A sample that fails (e.g. a container
/// exited between listing and measuring) is skipped and counted, rather than
/// aborting the run. Returns the samples and the number of failed ones.
async fn sample(dep: &Deployment, every: Duration, duration: Duration) -> (Vec<Sample>, usize) {
    let end = Instant::now() + duration;
    let mut tick = interval(every);
    tick.set_missed_tick_behavior(MissedTickBehavior::Skip);
    let mut samples = Vec::new();
    let mut failed = 0;
    while Instant::now() < end {
        tick.tick().await;
        match dep.memory().await {
            Ok(s) => samples.push(s),
            Err(e) => {
                eprintln!("warning: skipping a memory sample: {e:#}");
                failed += 1;
            }
        }
    }
    (samples, failed)
}

/// Classifies a sample by the resource it belongs to. On compose, names look
/// like `<project>-<service>-<replica>` (Compose v2) or
/// `<project>_<service>_<replica>` (Compose v1), with services named by `dtc` after the
/// resource (`bdt-<i>-...`); on k8s like `<pod>/<container>`, with pods named
/// after the resource, and the operator's pods prefixed with `operator:`.
/// KubeDT's internal broker is its own role on both providers: on k8s it runs in
/// the operator's namespace, so it is matched before the `operator:` prefix.
pub fn role(container: &str, external_broker_service: &str, broker_service: &str) -> &'static str {
    let name = container.strip_prefix("operator:").unwrap_or(container);
    // `service` as a whole component of the name, separated by `-` or `_`.
    let is = |service: &str| {
        ["-", "_"].iter().any(|after| {
            name.starts_with(&format!("{service}{after}"))
                || ["-", "_"]
                    .iter()
                    .any(|before| name.contains(&format!("{before}{service}{after}")))
        })
    };
    if is("monolith") {
        "monolith"
    } else if is(broker_service) {
        "broker"
    } else if container.starts_with("operator:") {
        "operator"
    } else if is("evaluator") {
        // An expression property's workload: `<twin>-<property>-<hash>-evaluator`.
        "evaluator"
    } else if is("bdt") {
        "digitaltwin"
    } else if is("bsrc") {
        "source"
    } else if is(external_broker_service) {
        "external_broker"
    } else {
        "other"
    }
}

fn summarize(
    samples: &[Sample],
    external_broker_service: &str,
    broker_service: &str,
) -> RunMetrics {
    let mut totals = Vec::new();
    // role -> (per-sample role total, per-sample container count)
    let mut by_role: BTreeMap<&str, (Vec<f64>, Vec<f64>)> = BTreeMap::new();
    for s in samples {
        totals.push(s.iter().map(|(_, b)| b).sum::<f64>() / MB);
        let mut sums: BTreeMap<&str, (f64, f64)> = BTreeMap::new();
        for (name, bytes) in s {
            let e = sums
                .entry(role(name, external_broker_service, broker_service))
                .or_default();
            e.0 += bytes / MB;
            e.1 += 1.0;
        }
        for (r, (sum, count)) in sums {
            let e = by_role.entry(r).or_default();
            e.0.push(sum);
            e.1.push(count);
        }
    }

    let mut metrics = vec![
        ("samples".to_string(), samples.len() as f64),
        ("total_mib_mean".to_string(), mean(&totals)),
        (
            "total_mib_max".to_string(),
            totals.iter().copied().fold(f64::NAN, f64::max),
        ),
    ];
    for r in ROLES {
        let Some((sums, counts)) = by_role.get(r) else {
            continue;
        };
        let per_container: Vec<f64> = sums.iter().zip(counts).map(|(s, c)| s / c).collect();
        metrics.push((format!("{r}_total_mib_mean"), mean(sums)));
        metrics.push((format!("{r}_per_container_mib_mean"), mean(&per_container)));
    }
    metrics
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn roles_under_compose_v1_names() {
        let role = |c| role(c, "external-broker", "vernemq");
        assert_eq!(role("kubedt-bench-10_bdt-3-digitaltwin_1"), "digitaltwin");
        assert_eq!(role("kubedt-bench-10_bsrc-3-source_1"), "source");
        assert_eq!(role("kubedt-bench-10_external-broker_1"), "external_broker");
        assert_eq!(role("kubedt-bench-10_vernemq_1"), "broker");
        assert_eq!(role("kubedt-bench-10_something-else_1"), "other");
        assert_eq!(role("kubedt-bench-10_monolith_1"), "monolith");
        assert_eq!(
            role("kubedt-bench-10_bdt-3-value-1a2b3c-evaluator_1"),
            "evaluator"
        );
        assert_eq!(role("kubedt-bench-10_bdt-3-l0-digitaltwin_1"), "digitaltwin");
        assert_eq!(role("monolith-5d8b-xyz/monolith"), "monolith");
    }

    #[test]
    fn roles_and_summary() {
        assert_eq!(
            role("kubedt-bench-10-bdt-3-digitaltwin-1", "broker", "vernemq"),
            "digitaltwin"
        );
        assert_eq!(
            role("kubedt-bench-10-bsrc-3-source-1", "broker", "vernemq"),
            "source"
        );
        assert_eq!(
            role("kubedt-bench-10-broker-1", "broker", "vernemq"),
            "external_broker"
        );
        assert_eq!(
            role("bdt-3-7f9c-abcde/digitaltwin", "broker", "vernemq"),
            "digitaltwin"
        );
        assert_eq!(
            role(
                "kubedt-bench-10-bdt-3-step1-1a2b3c-evaluator-1",
                "broker",
                "vernemq"
            ),
            "evaluator"
        );
        assert_eq!(
            role(
                "bdt-3-value-1a2b3c-evaluator-7f9c-abcde/evaluator",
                "broker",
                "vernemq"
            ),
            "evaluator"
        );
        assert_eq!(
            role("bsrc-3-deployment-7f9c-abcde/source", "broker", "vernemq"),
            "source"
        );
        assert_eq!(
            role("broker-5d8b-xyz/mosquitto", "broker", "vernemq"),
            "external_broker"
        );
        assert_eq!(
            role(
                "operator:k8s-controller-manager-1/manager",
                "broker",
                "vernemq"
            ),
            "operator"
        );
        // KubeDT's internal broker: dtc's compose service, and the operator-managed pod on k8s.
        assert_eq!(
            role("kubedt-bench-10-vernemq-1", "broker", "vernemq"),
            "broker"
        );
        assert_eq!(
            role("operator:vernemq-7f9c-abcde/vernemq", "broker", "vernemq"),
            "broker"
        );

        let s = vec![
            ("p-bdt-0-digitaltwin-1".to_string(), 10.0 * MB),
            ("p-bdt-1-digitaltwin-1".to_string(), 20.0 * MB),
            ("p-broker-1".to_string(), 5.0 * MB),
            ("p-vernemq-1".to_string(), 40.0 * MB),
        ];
        let m: BTreeMap<_, _> = summarize(&[s], "broker", "vernemq").into_iter().collect();
        assert_eq!(m["total_mib_mean"], 75.0);
        assert_eq!(m["digitaltwin_total_mib_mean"], 30.0);
        assert_eq!(m["digitaltwin_per_container_mib_mean"], 15.0);
        assert_eq!(m["external_broker_per_container_mib_mean"], 5.0);
        assert_eq!(m["broker_total_mib_mean"], 40.0);
    }
}

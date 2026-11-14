//! The number of Digital Twins that saturates the CPU: closed-loop clients, one per DT
//! ([`latency::closed_loop`]), on deployments of growing size until the busiest machine's
//! CPU utilization reaches `--threshold`; first doubling the DTs, then a binary search
//! between the largest size that did not saturate and the smallest that did.

use std::collections::BTreeMap;
use std::time::Duration;

use anyhow::{Result, bail};
use serde_json::json;

use super::latency::{self, ClosedLoop};
use super::{Context, repeat};
use crate::SaturationArgs;
use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report, RunMetrics};

/// The metric the search decides on.
const UTILIZATION: &str = "node_cpu_util_max";

/// One deployment size tried.
struct Probe {
    dts: usize,
    runs: Vec<RunMetrics>,
    /// Mean of [`UTILIZATION`] across runs.
    utilization: Option<f64>,
    saturated: bool,
    /// Why the deployment failed, if it did: counted as saturated.
    error: Option<String>,
}

pub async fn run(ctx: &Context, args: &SaturationArgs) -> Result<Report> {
    if !(args.threshold > 0.0 && args.threshold <= 1.0) {
        bail!("--threshold must be in (0, 1]");
    }
    if args.start_dts == 0 || args.max_dts < args.start_dts {
        bail!("need 1 <= --start-dts <= --max-dts");
    }
    if args.precision < 0.0 {
        bail!("--precision must not be negative");
    }
    let params = ClosedLoop {
        warmup: args.warmup,
        duration: Duration::from_secs(args.duration),
        timeout: Duration::from_millis(args.timeout_ms),
    };

    let mut probes: BTreeMap<usize, Probe> = BTreeMap::new();
    let mut order = Vec::new();
    // Largest size known not to saturate (0: none tried), smallest known to.
    let mut lo = 0;
    let mut hi = None;

    let mut n = args.start_dts;
    loop {
        let p = probe(ctx, args, &params, n).await?;
        let saturated = p.saturated;
        order.push(n);
        probes.insert(n, p);
        if saturated {
            hi = Some(n);
            break;
        }
        lo = n;
        if n >= args.max_dts {
            break;
        }
        n = (n * 2).min(args.max_dts);
    }
    if let Some(mut h) = hi {
        while h - lo > resolution(lo, args.precision) {
            let mid = lo + (h - lo) / 2;
            let p = probe(ctx, args, &params, mid).await?;
            let saturated = p.saturated;
            order.push(mid);
            probes.insert(mid, p);
            if saturated {
                h = mid;
            } else {
                lo = mid;
            }
        }
        hi = Some(h);
    }

    match hi {
        Some(h) => eprintln!(
            "[saturation] saturated at {h} DTs (largest unsaturated: {lo}, threshold {})",
            args.threshold
        ),
        None => eprintln!(
            "[saturation] not saturated up to --max-dts {} (threshold {})",
            args.max_dts, args.threshold
        ),
    }

    let tried: Vec<_> = order
        .iter()
        .map(|n| {
            let p = &probes[n];
            json!({
                "dts": p.dts,
                UTILIZATION: p.utilization,
                "saturated": p.saturated,
                "error": p.error,
            })
        })
        .collect();
    let configs = probes
        .into_values()
        .filter(|p| !p.runs.is_empty())
        .map(|p| ConfigResult::new(format!("dts={}", p.dts), p.runs))
        .collect();
    Ok(Report {
        test: "latency saturation".into(),
        parameters: json!({
            "threshold": args.threshold,
            "start_dts": args.start_dts,
            "max_dts": args.max_dts,
            "precision": args.precision,
            "duration_s": args.duration,
            "warmup": args.warmup,
            "timeout_ms": args.timeout_ms,
            "runs": ctx.opts.runs,
            "saturating_dts": hi,
            "max_unsaturated_dts": (lo > 0).then_some(lo),
            "probes": tried,
        }),
        configs,
    })
}

/// How close the binary search gets: within `precision` of the bound, at least 1 DT.
fn resolution(lo: usize, precision: f64) -> usize {
    ((lo as f64 * precision).ceil() as usize).max(1)
}

/// Runs the closed loop on `n` DTs `--runs` times.
async fn probe(
    ctx: &Context,
    args: &SaturationArgs,
    params: &ClosedLoop,
    n: usize,
) -> Result<Probe> {
    eprintln!("[saturation] trying {n} DTs");
    let res = repeat(
        ctx,
        n,
        false,
        async |dep: &Deployment, fleet: &mut Fleet| latency::closed_loop(dep, fleet, params).await,
    )
    .await;
    let runs = match res {
        Ok(runs) => runs,
        Err(e) if ctx.shutting_down() => return Err(e),
        // E.g. not converging: the cluster cannot take this many.
        Err(e) => {
            eprintln!("warning: {n} DTs failed, counted as saturated: {e:#}");
            return Ok(Probe {
                dts: n,
                runs: Vec::new(),
                utilization: None,
                saturated: true,
                error: Some(format!("{e:#}")),
            });
        }
    };
    let values: Vec<f64> = runs
        .iter()
        .filter_map(|r| r.iter().find(|(k, _)| k == UTILIZATION).map(|(_, v)| *v))
        .collect();
    if values.is_empty() {
        bail!("no {UTILIZATION} for {n} DTs: the machines' CPU could not be read");
    }
    let utilization = values.iter().sum::<f64>() / values.len() as f64;
    let harness: Vec<f64> = runs
        .iter()
        .filter_map(|r| {
            r.iter()
                .find(|(k, _)| k == "harness_node_cpu_util")
                .map(|(_, v)| *v)
        })
        .collect();
    if let Some(h) = harness.iter().copied().reduce(f64::max)
        && h >= args.threshold
    {
        eprintln!(
            "warning: the harness's node was {:.0}% busy with {n} DTs: the harness itself may \
             be the bottleneck",
            h * 100.0
        );
    }
    let saturated = utilization >= args.threshold;
    eprintln!(
        "[saturation] {n} DTs: {UTILIZATION} = {utilization:.3}{}",
        if saturated { " (saturated)" } else { "" }
    );
    Ok(Probe {
        dts: n,
        runs,
        utilization: Some(utilization),
        saturated,
        error: None,
    })
}

#[cfg(test)]
mod tests {
    use super::resolution;

    #[test]
    fn resolutions() {
        assert_eq!(resolution(0, 0.1), 1);
        assert_eq!(resolution(64, 0.1), 7);
        assert_eq!(resolution(64, 0.0), 1);
    }
}

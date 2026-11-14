use std::future::Future;
use std::pin::Pin;
use std::time::{Duration, Instant, SystemTime, UNIX_EPOCH};

use anyhow::{Result, bail};
use serde_json::json;
use tokio::time::{MissedTickBehavior, interval, sleep_until};

use super::{Context, cpu, load, repeat};
use crate::deploy::{Deployment, NodeCpu};
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report, RunMetrics};
use crate::stats::describe;
use crate::{ScaleArgs, ThroughputArgs};

/// One DT, one closed-loop client: publish a value, wait for it on the WebSocket, repeat.
pub async fn throughput(ctx: &Context, args: &ThroughputArgs) -> Result<Report> {
    let params = ClosedLoop {
        warmup: args.warmup,
        duration: Duration::from_secs(args.duration),
        timeout: Duration::from_millis(args.timeout_ms),
    };
    let runs = repeat(ctx, 1, true, async |dep: &Deployment, fleet: &mut Fleet| {
        closed_loop(dep, fleet, &params).await
    })
    .await?;

    Ok(Report {
        test: "latency throughput".into(),
        parameters: json!({
            "duration_s": args.duration,
            "warmup": args.warmup,
            "timeout_ms": args.timeout_ms,
            "runs": ctx.opts.runs,
        }),
        configs: vec![ConfigResult::new("dts=1", runs)],
    })
}

/// Parameters of [`closed_loop`].
pub struct ClosedLoop {
    /// Round trips (or timeouts) every client completes before the measurement starts.
    pub warmup: usize,
    pub duration: Duration,
    /// A value not back within this time is counted as lost, and the client moves on.
    pub timeout: Duration,
}

/// Most a measurement waits for every node's CPU counter to be refreshed after it started
/// (the kubelet refreshes every ~10-15s; on compose the counter is read live).
const SETTLE_MAX_WAIT: Duration = Duration::from_secs(30);

/// One closed-loop client per DT, all at once: each publishes a value to its DT's group,
/// waits for it on that DT's WebSocket (or for the timeout), and publishes the next. A
/// client has at most one value in flight and its replies come only from its own DT, so
/// the deliveries, routed by DT, never need telling apart.
///
/// After every client has done `warmup` round trips, measures for `duration`: the
/// round trips sent and completed inside the window, their latency, and how busy the
/// machines were (`node_cpu_util_*`, over the part of the window both node CPU readings
/// cover: on k8s, the first one is taken once every kubelet has refreshed after the
/// window opened). The load keeps running until the last reading is taken.
pub async fn closed_loop(
    dep: &Deployment,
    fleet: &mut Fleet,
    params: &ClosedLoop,
) -> Result<RunMetrics> {
    type Snapshot<'a> = Pin<Box<dyn Future<Output = Option<Vec<NodeCpu>>> + 'a>>;
    enum Ev {
        Delivery(crate::fleet::Delivery),
        Check,
        End,
        StartSnapshot(Option<Vec<NodeCpu>>),
        EndSnapshot(Option<Vec<NodeCpu>>),
    }

    let n = fleet.len();
    // The value each client is waiting for, and when it was sent.
    let mut outstanding: Vec<(i64, Instant)> = Vec::with_capacity(n);
    for dt in 0..n {
        outstanding.push((fleet.send(dt).await?, Instant::now()));
    }
    let mut attempts = vec![0usize; n];
    let mut warm = if params.warmup == 0 { n } else { 0 };

    // The measurement window, once every client has warmed up.
    let mut window: Option<(Instant, Instant)> = None;
    let mut counters_before = Vec::new();
    let mut start_snapshot: Option<Snapshot> = None;
    let mut end_snapshot: Option<Snapshot> = None;
    let mut nodes_start: Option<Vec<NodeCpu>> = None;
    let nodes_end: Option<Vec<NodeCpu>>;

    let mut latencies_ms = Vec::new();
    let mut per_dt = vec![0u64; n];
    let mut lost = 0u64;
    let mut check = interval(
        (params.timeout / 10).clamp(Duration::from_millis(10), Duration::from_millis(500)),
    );
    check.set_missed_tick_behavior(MissedTickBehavior::Delay);

    loop {
        if window.is_none() && warm == n {
            let start = Instant::now();
            window = Some((start, start + params.duration));
            counters_before = fleet.counters();
            start_snapshot = Some(Box::pin(settled_snapshot(dep, unix_now())));
        }
        let end_at = window.map_or_else(|| Instant::now() + params.duration, |w| w.1);
        let ev = tokio::select! {
            d = fleet.deliveries.recv() => match d {
                Some(d) => Ev::Delivery(d),
                None => bail!("WebSocket readers stopped"),
            },
            _ = check.tick() => Ev::Check,
            _ = sleep_until(end_at.into()),
                if window.is_some() && start_snapshot.is_none() && end_snapshot.is_none() => Ev::End,
            s = async { start_snapshot.as_mut().unwrap().await }, if start_snapshot.is_some() =>
                Ev::StartSnapshot(s),
            s = async { end_snapshot.as_mut().unwrap().await }, if end_snapshot.is_some() =>
                Ev::EndSnapshot(s),
        };
        // Clients whose round trip is over: (dt, completed in time).
        let mut finished: Vec<(usize, bool)> = Vec::new();
        match ev {
            Ev::Delivery(d) => {
                let (value, sent) = outstanding[d.dt];
                // The fleet only delivers values it is waiting for: one per DT.
                if d.value != value {
                    continue;
                }
                if let Some((start, end)) = window
                    && sent >= start
                    && d.received <= end
                {
                    latencies_ms.push(d.latency.as_secs_f64() * 1e3);
                    per_dt[d.dt] += 1;
                }
                finished.push((d.dt, true));
            }
            Ev::Check => {
                for (dt, &(value, sent)) in outstanding.iter().enumerate() {
                    if sent.elapsed() >= params.timeout {
                        fleet.forget(dt, value);
                        if let Some((start, end)) = window
                            && sent >= start
                            && sent + params.timeout <= end
                        {
                            lost += 1;
                        }
                        finished.push((dt, false));
                    }
                }
            }
            Ev::End => end_snapshot = Some(Box::pin(cpu::node_snapshot(dep))),
            Ev::StartSnapshot(s) => {
                nodes_start = s;
                start_snapshot = None;
            }
            Ev::EndSnapshot(s) => {
                nodes_end = s;
                break;
            }
        }
        for (dt, _) in finished {
            attempts[dt] += 1;
            if attempts[dt] == params.warmup {
                warm += 1;
            }
            outstanding[dt] = (fleet.send(dt).await?, Instant::now());
        }
    }
    for (dt, &(value, _)) in outstanding.iter().enumerate() {
        fleet.forget(dt, value);
    }

    let elapsed = params.duration.as_secs_f64();
    let received = latencies_ms.len();
    let mut metrics = vec![
        ("clients".to_string(), n as f64),
        ("received".to_string(), received as f64),
        ("lost".to_string(), lost as f64),
    ];
    for ((name, after), (_, before)) in fleet.counters().into_iter().zip(counters_before) {
        metrics.push((name, after - before));
    }
    metrics.push(("throughput_msg_s".to_string(), received as f64 / elapsed));
    if n > 1 {
        let mut rates: Vec<f64> = per_dt.iter().map(|&c| c as f64 / elapsed).collect();
        describe("client_throughput_msg_s", &mut rates, &mut metrics);
    }
    describe("latency_ms", &mut latencies_ms, &mut metrics);
    if let (Some(a), Some(b)) = (&nodes_start, &nodes_end) {
        metrics.extend(cpu::node_utilization(a, b, dep.harness_nodes()));
    }
    Ok(metrics)
}

fn unix_now() -> f64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0.0, |d| d.as_secs_f64())
}

/// A node CPU snapshot whose every counter was refreshed at or after `since` (Unix
/// seconds), so it does not reach back before the load started; after
/// [`SETTLE_MAX_WAIT`], whatever the last reading was.
async fn settled_snapshot(dep: &Deployment, since: f64) -> Option<Vec<NodeCpu>> {
    let give_up = Instant::now() + SETTLE_MAX_WAIT;
    loop {
        let nodes = cpu::node_snapshot(dep).await?;
        if nodes.iter().all(|node| node.at >= since) {
            return Some(nodes);
        }
        if Instant::now() >= give_up {
            eprintln!("warning: node CPU counters not refreshed within {SETTLE_MAX_WAIT:?}");
            return Some(nodes);
        }
        tokio::time::sleep(Duration::from_secs(1)).await;
    }
}

/// N identical DTs, each receiving `--rate` messages per second (for every rate given).
pub async fn scale(ctx: &Context, args: &ScaleArgs) -> Result<Report> {
    let duration = Duration::from_secs(args.duration);
    let grace = Duration::from_secs(args.grace);
    if args.rate.is_empty() {
        bail!("--rate needs at least one value");
    }
    let several_rates = args.rate.len() > 1;

    let mut configs = Vec::new();
    for (r, &rate) in args.rate.iter().enumerate() {
        for (i, &n) in args.dts.iter().enumerate() {
            let last = r + 1 == args.rate.len() && i + 1 == args.dts.len();
            let runs = repeat(ctx, n, last, async |_: &Deployment, fleet: &mut Fleet| {
                load::run(fleet, rate, duration, grace).await
            })
            .await?;
            let label = if several_rates {
                format!("rate={rate},dts={n}")
            } else {
                format!("dts={n}")
            };
            configs.push(ConfigResult::new(label, runs));
        }
    }

    let rate = if several_rates {
        json!(args.rate)
    } else {
        json!(args.rate[0])
    };
    Ok(Report {
        test: "latency scale".into(),
        parameters: json!({
            "dts": args.dts,
            "rate_per_dt_msg_s": rate,
            "duration_s": args.duration,
            "grace_s": args.grace,
            "runs": ctx.opts.runs,
        }),
        configs,
    })
}

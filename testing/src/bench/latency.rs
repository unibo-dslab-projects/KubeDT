use std::time::{Duration, Instant};

use anyhow::{Result, bail};
use serde_json::json;

use super::{Context, load, repeat};
use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report};
use crate::stats::describe;
use crate::{ScaleArgs, ThroughputArgs};

/// One DT, one Source: publish a value, wait for it on the WebSocket, repeat.
pub async fn throughput(ctx: &Context, args: &ThroughputArgs) -> Result<Report> {
    let duration = Duration::from_secs(args.duration);
    let timeout = Duration::from_millis(args.timeout_ms);

    let runs = repeat(ctx, 1, true, async |_: &Deployment, fleet: &mut Fleet| {
        for _ in 0..args.warmup {
            round_trip(fleet, timeout).await?;
        }
        fleet.reset();

        let mut latencies_ms = Vec::new();
        let mut lost = 0u64;
        let start = Instant::now();
        while start.elapsed() < duration {
            match round_trip(fleet, timeout).await? {
                Some(l) => latencies_ms.push(l.as_secs_f64() * 1e3),
                None => lost += 1,
            }
        }
        let elapsed = start.elapsed().as_secs_f64();

        let received = latencies_ms.len();
        let mut metrics = vec![
            ("received".to_string(), received as f64),
            ("lost".to_string(), lost as f64),
            ("unexpected".to_string(), fleet.unexpected() as f64),
            ("throughput_msg_s".to_string(), received as f64 / elapsed),
        ];
        describe("latency_ms", &mut latencies_ms, &mut metrics);
        Ok(metrics)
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

/// Sends one value to DT 0 and waits for it. `None` if it times out.
async fn round_trip(fleet: &mut Fleet, timeout: Duration) -> Result<Option<Duration>> {
    let value = fleet.send(0).await?;
    let deadline = tokio::time::Instant::now() + timeout;
    loop {
        match tokio::time::timeout_at(deadline, fleet.deliveries.recv()).await {
            Ok(Some(d)) if d.value == value => return Ok(Some(d.latency)),
            // A value that previously timed out and arrived late.
            Ok(Some(_)) => continue,
            Ok(None) => bail!("WebSocket readers stopped"),
            Err(_) => {
                fleet.forget(0, value);
                return Ok(None);
            }
        }
    }
}

/// N identical DTs, each receiving `--rate` messages per second.
pub async fn scale(ctx: &Context, args: &ScaleArgs) -> Result<Report> {
    let duration = Duration::from_secs(args.duration);
    let grace = Duration::from_secs(args.grace);

    let mut configs = Vec::new();
    for (i, &n) in args.dts.iter().enumerate() {
        let last = i + 1 == args.dts.len();
        let runs = repeat(ctx, n, last, async |_: &Deployment, fleet: &mut Fleet| {
            load::run(fleet, args.rate, duration, grace).await
        })
        .await?;
        configs.push(ConfigResult::new(format!("dts={n}"), runs));
    }

    Ok(Report {
        test: "latency scale".into(),
        parameters: json!({
            "dts": args.dts,
            "rate_per_dt_msg_s": args.rate,
            "duration_s": args.duration,
            "grace_s": args.grace,
            "runs": ctx.opts.runs,
        }),
        configs,
    })
}

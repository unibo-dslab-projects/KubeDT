use std::time::{Duration, Instant};

use anyhow::Result;
use tokio::time::{MissedTickBehavior, interval, sleep_until};

use crate::fleet::Fleet;
use crate::report::RunMetrics;
use crate::stats::describe;

/// Sends `rate` messages per second to every DT for `duration`, spread evenly
/// (round robin), then waits up to `grace` for the remaining deliveries.
pub async fn run(
    fleet: &mut Fleet,
    rate: f64,
    duration: Duration,
    grace: Duration,
) -> Result<RunMetrics> {
    let n = fleet.len();
    let start = Instant::now();
    let end = start + duration;
    let mut latencies_ms = Vec::new();
    let mut sent = 0u64;

    if rate <= 0.0 {
        sleep_until(end.into()).await;
    } else {
        let mut tick = interval(Duration::from_secs_f64(1.0 / (rate * n as f64)));
        tick.set_missed_tick_behavior(MissedTickBehavior::Burst);
        let mut sending = true;
        let mut stop_at = end + grace;
        enum Ev {
            Tick,
            Delivery(Duration),
            Done,
        }
        loop {
            let ev = tokio::select! {
                _ = tick.tick(), if sending => Ev::Tick,
                Some(d) = fleet.deliveries.recv() => Ev::Delivery(d.latency),
                _ = sleep_until(stop_at.into()), if !sending => Ev::Done,
            };
            match ev {
                Ev::Tick if Instant::now() >= end => {
                    sending = false;
                    stop_at = Instant::now() + grace;
                }
                Ev::Tick => {
                    fleet.send(sent as usize % n).await?;
                    sent += 1;
                }
                Ev::Delivery(l) => latencies_ms.push(l.as_secs_f64() * 1e3),
                Ev::Done => break,
            }
            if !sending && latencies_ms.len() as u64 >= sent {
                break;
            }
        }
    }

    let received = latencies_ms.len() as u64;
    let mut metrics = vec![
        ("sent".to_string(), sent as f64),
        ("received".to_string(), received as f64),
        ("lost".to_string(), sent.saturating_sub(received) as f64),
        ("unexpected".to_string(), fleet.unexpected() as f64),
        (
            "send_rate_msg_s".to_string(),
            sent as f64 / duration.as_secs_f64(),
        ),
    ];
    if sent > 0 {
        describe("latency_ms", &mut latencies_ms, &mut metrics);
    }
    Ok(metrics)
}

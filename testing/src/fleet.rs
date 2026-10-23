//! Client side of a deployment: one MQTT publisher towards the broker and one
//! WebSocket connection per Digital Twin.
//!
//! Every value sent is a unique integer published on the input topic of the
//! DT's Source. A value received on DT `i`'s WebSocket is matched against the
//! values sent to DT `i`; anything else (duplicates, values meant for other
//! DTs, late values after a timeout) is counted as unexpected.

use std::collections::HashMap;
use std::sync::atomic::{AtomicI64, AtomicU64, Ordering};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

use anyhow::Result;
use futures_util::StreamExt;
use rumqttc::{AsyncClient, MqttOptions, QoS};
use tokio::sync::mpsc;
use tokio::task::JoinHandle;
use tokio_tungstenite::tungstenite::Message;

use crate::GlobalOpts;
use crate::deploy::{Endpoints, ServiceAddresses};
use crate::manifests::input_topic;

/// WebSocket endpoint of the Digital Twin streaming its events.
const WS_PATH: &str = "/events";
/// Longest a connection attempt to a DT's WebSocket may take before it is retried. On k8s
/// a Service's ClusterIP is known before every node routes it, and the SYNs sent meanwhile
/// are dropped: without a bound, the attempt hangs for the kernel's SYN retries (~2 min).
const CONNECT_TIMEOUT: Duration = Duration::from_secs(2);

pub struct Delivery {
    pub dt: usize,
    pub value: i64,
    pub latency: Duration,
    pub received: Instant,
}

#[derive(Default)]
struct Shared {
    pending: Mutex<HashMap<(usize, i64), Instant>>,
    unexpected: AtomicU64,
}

pub struct Fleet {
    mqtt: AsyncClient,
    topics: Vec<String>,
    shared: Arc<Shared>,
    next_value: AtomicI64,
    /// Index of a DT whose WebSocket has just (re)connected.
    pub connected: mpsc::UnboundedReceiver<usize>,
    pub deliveries: mpsc::UnboundedReceiver<Delivery>,
    tasks: Vec<JoinHandle<()>>,
}

impl Fleet {
    /// Starts connecting to the broker and to every DT. Connections are
    /// retried until they succeed, so this can be called before deploying.
    pub fn start(opts: &GlobalOpts, endpoints: &Endpoints, run: usize) -> Fleet {
        let n = endpoints.dts.len();
        let client_id = format!("dsddt-bench-{}-{n}-{run}", std::process::id());
        let (broker_host, broker_port) = &endpoints.broker;
        let mut mqtt_opts = MqttOptions::new(client_id, broker_host, *broker_port);
        mqtt_opts.set_keep_alive(Duration::from_secs(30));
        mqtt_opts.set_inflight(1000);
        let (mqtt, mut eventloop) = AsyncClient::new(mqtt_opts, 100_000);

        let mut tasks = vec![tokio::spawn(async move {
            loop {
                if eventloop.poll().await.is_err() {
                    // Broker not up yet or connection lost: rumqttc reconnects on the next poll.
                    tokio::time::sleep(Duration::from_millis(100)).await;
                }
            }
        })];

        let shared = Arc::new(Shared::default());
        let (connected_tx, connected) = mpsc::unbounded_channel();
        let (deliveries_tx, deliveries) = mpsc::unbounded_channel();
        let retry = Duration::from_millis(opts.connect_retry_ms);
        for (dt, (host, port)) in endpoints.dts.iter().enumerate() {
            tasks.push(tokio::spawn(read_ws(
                dt,
                host.clone(),
                *port,
                endpoints.addresses.clone(),
                retry,
                shared.clone(),
                connected_tx.clone(),
                deliveries_tx.clone(),
            )));
        }

        Fleet {
            mqtt,
            topics: (0..n).map(input_topic).collect(),
            shared,
            next_value: AtomicI64::new(1),
            connected,
            deliveries,
            tasks,
        }
    }

    pub fn len(&self) -> usize {
        self.topics.len()
    }

    /// Publishes a fresh value to DT `dt`'s Source and returns it.
    pub async fn send(&self, dt: usize) -> Result<i64> {
        let value = self.next_value.fetch_add(1, Ordering::Relaxed);
        self.shared
            .pending
            .lock()
            .unwrap()
            .insert((dt, value), Instant::now());
        self.mqtt
            .publish(&self.topics[dt], QoS::AtLeastOnce, false, value.to_string())
            .await?;
        Ok(value)
    }

    /// Stops waiting for `value` on DT `dt`; a late arrival counts as unexpected.
    pub fn forget(&self, dt: usize, value: i64) {
        self.shared.pending.lock().unwrap().remove(&(dt, value));
    }

    pub fn unexpected(&self) -> u64 {
        self.shared.unexpected.load(Ordering::Relaxed)
    }

    /// Forgets everything sent so far and discards queued deliveries.
    pub fn reset(&mut self) {
        self.shared.pending.lock().unwrap().clear();
        self.shared.unexpected.store(0, Ordering::Relaxed);
        while self.deliveries.try_recv().is_ok() {}
        while self.connected.try_recv().is_ok() {}
    }
}

impl Drop for Fleet {
    fn drop(&mut self) {
        for t in &self.tasks {
            t.abort();
        }
    }
}

async fn read_ws(
    dt: usize,
    host: String,
    port: u16,
    mut addresses: Option<ServiceAddresses>,
    retry: Duration,
    shared: Arc<Shared>,
    connected: mpsc::UnboundedSender<usize>,
    deliveries: mpsc::UnboundedSender<Delivery>,
) {
    let mut was_connected = false;
    loop {
        let host = match addresses.as_mut() {
            // Connect to the ClusterIP once the Service exists (see `Endpoints::addresses`).
            Some(rx) => match rx.wait_for(|m| m.contains_key(&host)).await {
                Ok(m) => m[&host].clone(),
                // The watch is gone: the deployment is being torn down.
                Err(_) => return,
            },
            None => host.clone(),
        };
        let host = if host.contains(':') {
            format!("[{host}]")
        } else {
            host
        };
        let url = format!("ws://{host}:{port}{WS_PATH}");
        let attempt = tokio::time::timeout(
            CONNECT_TIMEOUT,
            tokio_tungstenite::connect_async(url.as_str()),
        );
        let mut ws = match attempt.await {
            Ok(Ok((ws, _))) => ws,
            Ok(Err(_)) | Err(_) => {
                tokio::time::sleep(retry).await;
                continue;
            }
        };
        if was_connected {
            eprintln!("warning: WebSocket of DT {dt} reconnected");
        }
        was_connected = true;
        let _ = connected.send(dt);

        while let Some(msg) = ws.next().await {
            let received = Instant::now();
            let text = match msg {
                Ok(Message::Text(t)) => t.to_string(),
                Ok(Message::Binary(b)) => String::from_utf8_lossy(&b).into_owned(),
                Ok(Message::Close(_)) | Err(_) => break,
                Ok(_) => continue,
            };
            let Some(value) = parse_value(&text) else {
                shared.unexpected.fetch_add(1, Ordering::Relaxed);
                continue;
            };
            let sent = shared.pending.lock().unwrap().remove(&(dt, value));
            match sent {
                Some(sent) => {
                    let _ = deliveries.send(Delivery {
                        dt,
                        value,
                        latency: received - sent,
                        received,
                    });
                }
                None => {
                    shared.unexpected.fetch_add(1, Ordering::Relaxed);
                }
            }
        }
        // The DT closed the connection: wait before reconnecting, as after a
        // failed attempt, instead of retrying in a tight loop.
        tokio::time::sleep(retry).await;
    }
}

/// Extracts the integer value from a DT event (`{"property": .., "value": 42}`).
fn parse_value(text: &str) -> Option<i64> {
    let json: serde_json::Value = serde_json::from_str(text).ok()?;
    json.get("value").and_then(|v| v.as_i64()).or(json.as_i64())
}

#[cfg(test)]
mod tests {
    use super::parse_value;

    #[test]
    fn parses_events() {
        assert_eq!(parse_value(r#"{"property":"x","value":42}"#), Some(42));
        assert_eq!(parse_value("7"), Some(7));
        assert_eq!(parse_value(r#"{"property":"x","value":null}"#), None);
        assert_eq!(parse_value("garbage"), None);
    }
}

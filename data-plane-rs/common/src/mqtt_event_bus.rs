//! `MqttEventBus.kt`: an MQTT 5 client with the session, flow-control, retry and exit behaviour
//! of the Kotlin one (HiveMQ client), on rumqttc.
//!
//! - The first connection must succeed, or the process exits (and Kubernetes or compose
//!   restarts it). After that, a lost connection is retried with a backoff of 1 s doubling up
//!   to 30 s, keeping the session (`clean_start = false`, expiry 300 s) so the broker queues
//!   QoS 1 messages meanwhile; subscriptions are sent again if the broker dropped the session.
//! - Everything is QoS 1. A SUBSCRIBE or PUBLISH refused as not authorized is sent again with
//!   the same backoff (VerneMQ refuses everything until its auth plugins are loaded); once the
//!   delay would reach 30 s the process exits.
//! - Messages of [`MqttEventBus::events`] are acknowledged only after the consumer took them,
//!   and the broker sends at most 1024 unacknowledged ones (receive maximum).
//!
//! rumqttc reports which packet id it gave a PUBLISH or SUBSCRIBE only as an event of its
//! event loop, in the order of the requests: callers wait in a FIFO until their request gets
//! its id, then by id until the broker acknowledges it.

use std::collections::{HashMap, VecDeque};
use std::fmt;
use std::future::Future;
use std::pin::Pin;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use rumqttc::NetworkOptions;
use rumqttc::Outgoing;
use rumqttc::Transport;
use rumqttc::v5::mqttbytes::QoS;
use rumqttc::v5::mqttbytes::v5::{Packet, PubAckReason, Publish, SubscribeReasonCode};
use rumqttc::v5::{
    AsyncClient, ConnectionError, Event, EventLoop, MqttOptions, Request, StateError,
};
use tokio::sync::{mpsc, oneshot};

const SESSION_EXPIRY_SECONDS: u32 = 300;
const RECONNECT_INITIAL_DELAY_MS: u64 = 1_000;
const RECONNECT_MAX_DELAY_MS: u64 = 30_000;
/// Unacknowledged QoS 1 messages the broker may send this client before waiting for acknowledgements.
const INBOUND_WINDOW: u16 = 1024;
/// PUBLISHes this client sends before waiting for acknowledgements. rumqttc allocates its
/// table of unacknowledged PUBLISHes for this many up front, and the default (65,535, as the
/// broker's receive maximum when it sets none) costs about 10 MiB per connection.
const OUTBOUND_WINDOW: u16 = 1024;
/// The largest packet MQTT allows: the HiveMQ client accepts any size by default.
const MAX_PACKET_SIZE: u32 = 268_435_455;
/// Requests rumqttc buffers before its event loop takes them.
const REQUEST_CHANNEL_CAPACITY: usize = 64;

/// Delay before the attempt following `attempts` failed ones: 1 s doubling up to 30 s.
pub fn backoff_ms(attempts: u32) -> u64 {
    (RECONNECT_INITIAL_DELAY_MS << attempts.min(5)).min(RECONNECT_MAX_DELAY_MS)
}

#[derive(Debug, Clone, PartialEq)]
pub enum BusError {
    /// The broker refused the request as not authorized.
    NotAuthorized(String),
    /// The broker refused the request for another reason, or the client could not send it.
    Rejected(String),
    /// The connection dropped before the broker acknowledged the request, and the request
    /// was not kept for the next session.
    ConnectionLost,
    /// The client was disconnected.
    Closed,
    /// The broker kept refusing the request until the retry delay reached its maximum.
    RetriesExhausted { what: String, cause: Box<BusError> },
}

impl fmt::Display for BusError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            BusError::NotAuthorized(reason) | BusError::Rejected(reason) => write!(f, "{reason}"),
            BusError::ConnectionLost => write!(
                f,
                "the connection was lost before the broker acknowledged it"
            ),
            BusError::Closed => write!(f, "the client is disconnected"),
            BusError::RetriesExhausted { what, cause } => {
                write!(f, "Broker kept refusing {what} ({cause})")
            }
        }
    }
}

impl std::error::Error for BusError {}

/// Whether the broker refused a SUBSCRIBE or PUBLISH as not authorized.
pub fn is_not_authorized(error: &BusError) -> bool {
    matches!(error, BusError::NotAuthorized(_))
}

type BoxFuture<T> = Pin<Box<dyn Future<Output = T> + Send>>;

/// Runs `send` again, after `delay_ms(attempts)`, for as long as it fails with an error
/// `should_retry` accepts. Once the next delay would reach `max_delay_ms` it fails with
/// [`BusError::RetriesExhausted`] instead. `send` gets the number of the attempt.
pub async fn retrying<T>(
    what: &str,
    should_retry: impl Fn(&BusError) -> bool,
    delay_ms: impl Fn(u32) -> u64,
    max_delay_ms: u64,
    mut send: impl FnMut(u32) -> BoxFuture<Result<T, BusError>>,
) -> Result<T, BusError> {
    let mut attempts = 0;
    loop {
        let error = match send(attempts).await {
            Ok(value) => return Ok(value),
            Err(error) => error,
        };
        let delay = delay_ms(attempts);
        if !should_retry(&error) {
            return Err(error);
        }
        if delay >= max_delay_ms {
            return Err(BusError::RetriesExhausted {
                what: what.to_string(),
                cause: Box::new(error),
            });
        }
        eprintln!("Broker refused {what} ({error}); retrying in {delay}ms");
        tokio::time::sleep(Duration::from_millis(delay)).await;
        attempts += 1;
    }
}

/// Exits when the broker kept refusing: the subscription or the message would be lost for good,
/// so the process dies and Kubernetes (or compose) restarts it, as when the first connect fails.
fn exit_if_exhausted(error: &BusError) {
    if let BusError::RetriesExhausted { .. } = error {
        eprintln!("{error}; exiting");
        std::process::exit(1);
    }
}

type Waiter = oneshot::Sender<Result<(), BusError>>;

enum Sink {
    /// [`MqttEventBus::events`]: the consumer acknowledges.
    Stream(mpsc::UnboundedSender<Arc<Delivery>>),
    /// [`MqttEventBus::listen`]: acknowledged once the handler returns.
    Handler(Arc<dyn Fn(&[u8]) + Send + Sync>),
}

/// A message handed to every subscription it matches, as the HiveMQ client does: it is
/// acknowledged once the last of them is done with it.
struct Delivery {
    publish: Publish,
    remaining: std::sync::atomic::AtomicUsize,
    client: AsyncClient,
}

impl Delivery {
    async fn done(&self) {
        if self
            .remaining
            .fetch_sub(1, std::sync::atomic::Ordering::AcqRel)
            == 1
        {
            let _ = self.client.ack(&self.publish).await;
        }
    }
}

struct Route {
    filter: String,
    sink: Sink,
}

#[derive(Default)]
struct State {
    /// PUBLISH requests sent to rumqttc that have no packet id yet, in order.
    publishes_queued: VecDeque<Waiter>,
    publishes_in_flight: HashMap<u16, Waiter>,
    subscribes_queued: VecDeque<Waiter>,
    subscribes_in_flight: HashMap<u16, Waiter>,
    routes: Vec<Route>,
    disconnecting: bool,
    disconnected: Vec<oneshot::Sender<()>>,
}

struct Inner {
    client: AsyncClient,
    /// Makes queuing a waiter and sending its request one step, so both orders agree.
    order: tokio::sync::Mutex<()>,
    state: Mutex<State>,
}

impl Inner {
    async fn send_publish(
        &self,
        topic: &str,
        payload: Vec<u8>,
    ) -> oneshot::Receiver<Result<(), BusError>> {
        let (tx, rx) = oneshot::channel();
        let _order = self.order.lock().await;
        self.state.lock().unwrap().publishes_queued.push_back(tx);
        if let Err(e) = self
            .client
            .publish(topic, QoS::AtLeastOnce, false, payload)
            .await
        {
            let waiter = self.state.lock().unwrap().publishes_queued.pop_back();
            let error = if matches!(e, rumqttc::v5::ClientError::Request(_)) {
                BusError::Rejected(format!("invalid topic '{topic}'"))
            } else {
                BusError::Closed
            };
            if let Some(waiter) = waiter {
                let _ = waiter.send(Err(error));
            }
        }
        rx
    }

    async fn send_subscribe(&self, filter: &str) -> oneshot::Receiver<Result<(), BusError>> {
        let (tx, rx) = oneshot::channel();
        let _order = self.order.lock().await;
        self.state.lock().unwrap().subscribes_queued.push_back(tx);
        if let Err(e) = self.client.subscribe(filter, QoS::AtLeastOnce).await {
            let waiter = self.state.lock().unwrap().subscribes_queued.pop_back();
            let error = if matches!(e, rumqttc::v5::ClientError::Request(_)) {
                BusError::Rejected(format!("invalid topic filter '{filter}'"))
            } else {
                BusError::Closed
            };
            if let Some(waiter) = waiter {
                let _ = waiter.send(Err(error));
            }
        }
        rx
    }

    /// Sends a SUBSCRIBE until the broker grants it: a refused one is otherwise silent, and the
    /// subscriber would never receive anything. The process exits if the broker keeps refusing it.
    fn subscribe(self: &Arc<Self>, filter: String) {
        let inner = self.clone();
        tokio::spawn(async move {
            let what = format!("SUBSCRIBE to {filter}");
            // A SUBSCRIBE in flight when the connection drops is lost: send it again.
            let should_retry =
                |e: &BusError| is_not_authorized(e) || *e == BusError::ConnectionLost;
            let result = retrying(
                &what,
                should_retry,
                backoff_ms,
                RECONNECT_MAX_DELAY_MS,
                |_| {
                    let inner = inner.clone();
                    let filter = filter.clone();
                    Box::pin(async move {
                        inner
                            .send_subscribe(&filter)
                            .await
                            .await
                            .unwrap_or(Err(BusError::Closed))
                    })
                },
            )
            .await;
            if let Err(error) = result {
                exit_if_exhausted(&error);
                eprintln!("Failed to subscribe to {filter}: {error}");
            }
        });
    }
}

/// A handle on a PUBLISH: resolves once the broker acknowledged it, or with the error that
/// was already logged.
pub type PublishHandle = tokio::task::JoinHandle<Result<(), BusError>>;

#[derive(Clone)]
pub struct MqttEventBus {
    inner: Arc<Inner>,
}

impl MqttEventBus {
    /// Connects to `host:port`, returning once the broker accepted the connection. If it
    /// cannot be reached, the process exits.
    pub async fn connect(
        host: &str,
        port: u16,
        username: Option<&str>,
        password: Option<&str>,
        tls: bool,
    ) -> Self {
        let mut options = MqttOptions::new(uuid::Uuid::new_v4().to_string(), host, port);
        // Keep the session across short outages, so the broker queues QoS 1 messages meanwhile.
        options
            .set_clean_start(false)
            .set_session_expiry_interval(Some(SESSION_EXPIRY_SECONDS))
            .set_receive_maximum(Some(INBOUND_WINDOW))
            .set_max_packet_size(Some(MAX_PACKET_SIZE))
            .set_outgoing_inflight_upper_limit(OUTBOUND_WINDOW)
            .set_manual_acks(true);
        if let Some(username) = username.filter(|u| !u.is_empty()) {
            options.set_credentials(username, password.unwrap_or_default());
        }
        if tls {
            options.set_transport(Transport::tls_with_default_config());
        }
        let (client, mut eventloop) = AsyncClient::new(options, REQUEST_CHANNEL_CAPACITY);
        // Without TCP_NODELAY, a PUBLISH written right after a PUBACK (an evaluator's result,
        // after it acknowledged the input) waits for the broker's delayed ACK of the PUBACK:
        // about 40 ms per hop on Linux. Netty, under the Kotlin data plane, sets it by default.
        let mut network = NetworkOptions::new();
        network.set_tcp_nodelay(true);
        eventloop.options.set_network_options(network);
        let inner = Arc::new(Inner {
            client,
            order: tokio::sync::Mutex::new(()),
            state: Mutex::default(),
        });
        let (connected_tx, connected_rx) = oneshot::channel();
        tokio::spawn(run_event_loop(
            inner.clone(),
            eventloop,
            format!("{host}:{port}"),
            connected_tx,
        ));
        // The event loop exits the process if the first connection fails.
        let _ = connected_rx.await;
        MqttEventBus { inner }
    }

    /// Calls `handler` with every message on `topic`, acknowledging it once `handler` returns.
    pub fn listen(&self, topic: &str, handler: impl Fn(&[u8]) + Send + Sync + 'static) {
        self.add_route(topic, Sink::Handler(Arc::new(handler)));
        self.inner.subscribe(topic.to_string());
    }

    /// Messages on `topic`, without loss: each one is acknowledged only after the consumer has
    /// taken it (asked for the next one), so the broker never has more than 1024 QoS 1
    /// messages in flight to this client and queues the rest. The channel is unbounded so it
    /// never rejects a message; only QoS 0 messages, which the broker sends regardless, can
    /// make it grow past the window.
    pub fn events(&self, topic: &str) -> EventStream {
        let (tx, rx) = mpsc::unbounded_channel();
        self.add_route(topic, Sink::Stream(tx));
        self.inner.subscribe(topic.to_string());
        EventStream {
            rx,
            unacknowledged: None,
        }
    }

    fn add_route(&self, filter: &str, sink: Sink) {
        self.inner.state.lock().unwrap().routes.push(Route {
            filter: filter.to_string(),
            sink,
        });
    }

    /// Publishes at QoS 1. The message is handed to the client before this returns, so
    /// messages go out in the order of the calls. The returned handle resolves once the broker
    /// acknowledges the message, or with an error (logged) if it is rejected or cannot be sent.
    /// A message refused as not authorized is sent again with a backoff; the process exits if
    /// the broker keeps refusing it.
    pub async fn publish(&self, topic: &str, message: Vec<u8>) -> PublishHandle {
        let first = self.inner.send_publish(topic, message.clone()).await;
        let inner = self.inner.clone();
        let topic = topic.to_string();
        tokio::spawn(async move {
            let what = format!("PUBLISH to {topic}");
            let mut first = Some(first);
            let result = retrying(
                &what,
                is_not_authorized,
                backoff_ms,
                RECONNECT_MAX_DELAY_MS,
                |_| {
                    let first = first.take();
                    let inner = inner.clone();
                    let topic = topic.clone();
                    let message = message.clone();
                    Box::pin(async move {
                        let ack = match first {
                            Some(ack) => ack,
                            None => inner.send_publish(&topic, message).await,
                        };
                        ack.await.unwrap_or(Err(BusError::Closed))
                    })
                },
            )
            .await;
            if let Err(error) = &result {
                exit_if_exhausted(error);
                eprintln!("Failed to publish to {topic}: {error}");
            }
            result
        })
    }

    /// Returns once the DISCONNECT has been sent.
    pub async fn disconnect(&self) {
        let (tx, rx) = oneshot::channel();
        {
            let mut state = self.inner.state.lock().unwrap();
            state.disconnecting = true;
            state.disconnected.push(tx);
        }
        if self.inner.client.disconnect().await.is_ok() {
            let _ = rx.await;
        }
    }
}

/// The messages of one subscription; see [`MqttEventBus::events`].
pub struct EventStream {
    rx: mpsc::UnboundedReceiver<Arc<Delivery>>,
    unacknowledged: Option<Arc<Delivery>>,
}

impl EventStream {
    /// The next message's payload, after acknowledging the previous one.
    pub async fn next(&mut self) -> Option<Vec<u8>> {
        if let Some(delivery) = self.unacknowledged.take() {
            delivery.done().await;
        }
        let delivery = self.rx.recv().await?;
        let payload = delivery.publish.payload.to_vec();
        self.unacknowledged = Some(delivery);
        Some(payload)
    }
}

/// Kotlin's `merge` of several [`EventStream`]s: their messages, each with its stream's key, in
/// one channel buffering 64 (`Channel.BUFFERED`). A message is acknowledged once it is in the
/// channel.
pub fn merge<K: Clone + Send + 'static>(
    streams: Vec<(K, EventStream)>,
) -> mpsc::Receiver<(K, Vec<u8>)> {
    let (tx, rx) = mpsc::channel(64);
    for (key, mut stream) in streams {
        let tx = tx.clone();
        tokio::spawn(async move {
            while let Some(payload) = stream.next().await {
                if tx.send((key.clone(), payload)).await.is_err() {
                    break;
                }
            }
        });
    }
    rx
}

/// Whether `topic` matches the subscription `filter` (`+` and `#` wildcards, `$share/<group>/`).
pub fn topic_matches(filter: &str, topic: &str) -> bool {
    let filter = match filter.strip_prefix("$share/") {
        Some(rest) => rest.split_once('/').map_or(rest, |(_, f)| f),
        None => filter,
    };
    if topic.starts_with('$') && (filter.starts_with('+') || filter.starts_with('#')) {
        return false;
    }
    let mut topic_levels = topic.split('/');
    for level in filter.split('/') {
        match level {
            "#" => return true,
            "+" => {
                if topic_levels.next().is_none() {
                    return false;
                }
            }
            _ => {
                if topic_levels.next() != Some(level) {
                    return false;
                }
            }
        }
    }
    topic_levels.next().is_none()
}

fn fail_all(waiters: impl IntoIterator<Item = Waiter>, error: &BusError) {
    for waiter in waiters {
        let _ = waiter.send(Err(error.clone()));
    }
}

async fn run_event_loop(
    inner: Arc<Inner>,
    mut eventloop: EventLoop,
    broker: String,
    connected: oneshot::Sender<()>,
) {
    let mut connected = Some(connected);
    let mut reconnect_attempts = 0;
    let mut reconnecting = false;
    // Requests rumqttc holds for the next connection, which it drops if the broker has no
    // session left: PUBLISHes that already have a packet id, and the number of PUBLISHes and
    // SUBSCRIBEs still waiting for one (the oldest of their queues).
    let mut held_publish_ids: Vec<u16> = Vec::new();
    let (mut held_publishes, mut held_subscribes) = (0, 0);
    loop {
        match eventloop.poll().await {
            Ok(Event::Incoming(Packet::ConnAck(connack))) => {
                eprintln!("Connected to MQTT broker {broker}");
                reconnect_attempts = 0;
                if let Some(connected) = connected.take() {
                    let _ = connected.send(());
                }
                if !reconnecting {
                    continue;
                }
                reconnecting = false;
                let mut resubscribe = Vec::new();
                {
                    let mut state = inner.state.lock().unwrap();
                    // A SUBSCRIBE that was in flight may never be acknowledged: send it again.
                    let lost: Vec<_> = state.subscribes_in_flight.drain().map(|(_, w)| w).collect();
                    fail_all(lost, &BusError::ConnectionLost);
                    if !connack.session_present {
                        let lost: Vec<_> = held_publish_ids
                            .iter()
                            .filter_map(|id| state.publishes_in_flight.remove(id))
                            .collect();
                        fail_all(lost, &BusError::ConnectionLost);
                        let n = held_publishes.min(state.publishes_queued.len());
                        let lost: Vec<_> = state.publishes_queued.drain(..n).collect();
                        fail_all(lost, &BusError::ConnectionLost);
                        let n = held_subscribes.min(state.subscribes_queued.len());
                        let lost: Vec<_> = state.subscribes_queued.drain(..n).collect();
                        fail_all(lost, &BusError::ConnectionLost);
                        // Subscriptions are restored after reconnecting, even if the broker dropped the session.
                        resubscribe = state.routes.iter().map(|r| r.filter.clone()).collect();
                    }
                }
                for filter in resubscribe {
                    inner.subscribe(filter);
                }
            }
            Ok(Event::Outgoing(Outgoing::Publish(pkid))) => {
                let mut state = inner.state.lock().unwrap();
                // A PUBLISH sent again after a reconnection already has its waiter.
                if !state.publishes_in_flight.contains_key(&pkid) {
                    if let Some(waiter) = state.publishes_queued.pop_front() {
                        state.publishes_in_flight.insert(pkid, waiter);
                    }
                }
            }
            Ok(Event::Outgoing(Outgoing::Subscribe(pkid))) => {
                let mut state = inner.state.lock().unwrap();
                if let Some(waiter) = state.subscribes_queued.pop_front() {
                    state.subscribes_in_flight.insert(pkid, waiter);
                }
            }
            Ok(Event::Incoming(Packet::PubAck(ack))) => {
                let waiter = inner
                    .state
                    .lock()
                    .unwrap()
                    .publishes_in_flight
                    .remove(&ack.pkid);
                if let Some(waiter) = waiter {
                    let result = match ack.reason {
                        PubAckReason::Success | PubAckReason::NoMatchingSubscribers => Ok(()),
                        PubAckReason::NotAuthorized => {
                            Err(BusError::NotAuthorized("NOT_AUTHORIZED".into()))
                        }
                        other => Err(BusError::Rejected(format!("{other:?}"))),
                    };
                    let _ = waiter.send(result);
                }
            }
            Ok(Event::Incoming(Packet::SubAck(ack))) => {
                let waiter = inner
                    .state
                    .lock()
                    .unwrap()
                    .subscribes_in_flight
                    .remove(&ack.pkid);
                if let Some(waiter) = waiter {
                    let result = match ack.return_codes.first() {
                        Some(SubscribeReasonCode::Success(_)) => Ok(()),
                        Some(SubscribeReasonCode::NotAuthorized) => {
                            Err(BusError::NotAuthorized("NOT_AUTHORIZED".into()))
                        }
                        other => Err(BusError::Rejected(format!("{other:?}"))),
                    };
                    let _ = waiter.send(result);
                }
            }
            Ok(Event::Incoming(Packet::Publish(publish))) => deliver(&inner, publish),
            Ok(Event::Outgoing(Outgoing::Disconnect)) => {
                let mut state = inner.state.lock().unwrap();
                if state.disconnecting {
                    for waiter in state.disconnected.drain(..) {
                        let _ = waiter.send(());
                    }
                    break;
                }
            }
            Ok(_) => {}
            Err(error) => {
                if inner.state.lock().unwrap().disconnecting {
                    break;
                }
                if connected.is_some() {
                    // Exit explicitly: a bus connected earlier would keep a half-connected
                    // process running forever.
                    eprintln!("Cannot connect to MQTT broker {broker}: {error}; exiting");
                    std::process::exit(1);
                }
                let source = match &error {
                    ConnectionError::MqttState(StateError::ServerDisconnect { .. }) => "SERVER",
                    _ => "CLIENT",
                };
                eprintln!("Disconnected from MQTT broker {broker} ({source}): {error}");
                held_publish_ids.clear();
                (held_publishes, held_subscribes) = (0, 0);
                for request in &eventloop.pending {
                    match request {
                        Request::Publish(p) if p.pkid != 0 => held_publish_ids.push(p.pkid),
                        Request::Publish(_) => held_publishes += 1,
                        Request::Subscribe(_) => held_subscribes += 1,
                        _ => {}
                    }
                }
                reconnecting = true;
                tokio::time::sleep(Duration::from_millis(backoff_ms(reconnect_attempts))).await;
                reconnect_attempts += 1;
            }
        }
    }
    let mut guard = inner.state.lock().unwrap();
    let state = &mut *guard;
    let queued = state
        .publishes_queued
        .drain(..)
        .chain(state.subscribes_queued.drain(..));
    let in_flight = state
        .publishes_in_flight
        .drain()
        .chain(state.subscribes_in_flight.drain())
        .map(|(_, w)| w);
    fail_all(queued.chain(in_flight), &BusError::Closed);
    for waiter in state.disconnected.drain(..) {
        let _ = waiter.send(());
    }
}

/// Hands a message to every subscription it matches. It is acknowledged once each has taken it,
/// or at once if none does, so it does not hold a slot of the receive window.
fn deliver(inner: &Arc<Inner>, publish: Publish) {
    let topic = String::from_utf8_lossy(&publish.topic).into_owned();
    let (streams, handlers) = {
        let state = inner.state.lock().unwrap();
        let mut streams = Vec::new();
        let mut handlers = Vec::new();
        for route in state
            .routes
            .iter()
            .filter(|r| topic_matches(&r.filter, &topic))
        {
            match &route.sink {
                Sink::Stream(tx) => streams.push(tx.clone()),
                Sink::Handler(handler) => handlers.push(handler.clone()),
            }
        }
        (streams, handlers)
    };
    // One share for each sink, plus one released below once the message has been handed out.
    let delivery = Arc::new(Delivery {
        publish,
        remaining: std::sync::atomic::AtomicUsize::new(streams.len() + handlers.len() + 1),
        client: inner.client.clone(),
    });
    let mut released = 1;
    for tx in streams {
        if tx.send(delivery.clone()).is_err() {
            released += 1; // The consumer is gone.
        }
    }
    for handler in handlers {
        handler(&delivery.publish.payload);
        released += 1;
    }
    if delivery
        .remaining
        .fetch_sub(released, std::sync::atomic::Ordering::AcqRel)
        == released
    {
        let client = inner.client.clone();
        tokio::spawn(async move {
            let _ = client.ack(&delivery.publish).await;
        });
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU32, Ordering};

    fn failing(
        times: u32,
        error: BusError,
    ) -> (
        Arc<AtomicU32>,
        impl FnMut(u32) -> BoxFuture<Result<&'static str, BusError>>,
    ) {
        let calls = Arc::new(AtomicU32::new(0));
        let counter = calls.clone();
        let send = move |_| {
            let n = counter.fetch_add(1, Ordering::SeqCst) + 1;
            let error = error.clone();
            Box::pin(async move { if n <= times { Err(error) } else { Ok("ok") } }) as BoxFuture<_>
        };
        (calls, send)
    }

    #[tokio::test]
    async fn retries_a_refused_attempt_until_it_succeeds() {
        let (calls, send) = failing(2, BusError::NotAuthorized("refused".into()));
        let result = retrying("test", is_not_authorized, |_| 0, 30_000, send).await;
        assert_eq!(result, Ok("ok"));
        assert_eq!(calls.load(Ordering::SeqCst), 3);
    }

    #[tokio::test]
    async fn does_not_retry_other_errors() {
        let (calls, send) = failing(1, BusError::Rejected("broken".into()));
        let result = retrying("test", is_not_authorized, |_| 0, 30_000, send).await;
        assert_eq!(result, Err(BusError::Rejected("broken".into())));
        assert_eq!(calls.load(Ordering::SeqCst), 1);
    }

    #[tokio::test]
    async fn gives_up_once_the_delay_reaches_its_maximum() {
        let refused = BusError::NotAuthorized("refused".into());
        let (calls, send) = failing(u32::MAX, refused.clone());
        let delay = |n| if n < 2 { 0 } else { 30_000 };
        let result = retrying("test", is_not_authorized, delay, 30_000, send).await;
        assert_eq!(
            result,
            Err(BusError::RetriesExhausted {
                what: "test".into(),
                cause: Box::new(refused)
            })
        );
        assert_eq!(calls.load(Ordering::SeqCst), 3);
    }

    #[test]
    fn backs_off_from_1s_to_30s() {
        let delays: Vec<_> = (0..7).map(backoff_ms).collect();
        assert_eq!(
            delays,
            vec![1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000]
        );
    }

    #[test]
    fn matches_topic_filters() {
        assert!(topic_matches("a/b", "a/b"));
        assert!(!topic_matches("a/b", "a/b/c"));
        assert!(topic_matches("a/+/c", "a/b/c"));
        assert!(topic_matches("a/#", "a"));
        assert!(topic_matches("a/#", "a/b/c"));
        assert!(topic_matches("$share/g/a/+", "a/b"));
        assert!(!topic_matches("#", "$SYS/x"));
        assert!(!topic_matches("a/+", "a"));
    }
}

//! A Digital Twin.
//!
//! It subscribes to the topic of each of its properties (`KUBEDT_CONFIG`, a
//! `DigitalTwinConfiguration`), keeps the latest value of each, and serves on port 1234:
//!
//! - `GET /data/{key}/currentState`: the latest value of a property as plain text, or 404.
//! - `GET /events` (WebSocket): each event received from then on, as
//!   `{"property":"<name>","value":<value>}`; the value is `null` if the event carries none
//!   (or is a NaN or infinite double, which JSON cannot represent).

use std::sync::{Arc, Mutex};

use anyhow::Result;
use axum::Router;
use axum::extract::ws::{Message, WebSocket, WebSocketUpgrade};
use axum::extract::{Path, State};
use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use axum::routing::get;
use kubedt_common::config::{get_broker, get_config};
use kubedt_common::event_builder::value_of;
use kubedt_common::mqtt_event_bus::{MqttEventBus, merge};
use kubedt_common::storage::Storage;
use kubedt_common::termination::Termination;
use kubedt_common::value::Value;
use kubedt_protos::{DigitalTwinConfiguration, Event};
use protobuf::Parse;
use tokio::sync::broadcast;

const PORT: u16 = 1234;
/// Events a WebSocket client may lag behind before it skips some.
const EVENTS_BUFFER: usize = 1024;

#[derive(Clone)]
struct AppState {
    storage: Arc<Mutex<Storage>>,
    /// Each event, already encoded as the JSON the WebSocket clients receive.
    events: broadcast::Sender<Arc<str>>,
}

fn router(state: AppState) -> Router {
    Router::new()
        .route("/data/{key}/currentState", get(current_state))
        .route("/events", get(events))
        .with_state(state)
}

async fn current_state(State(state): State<AppState>, Path(key): Path<String>) -> Response {
    let value = state.storage.lock().unwrap().entries().get(&key).cloned();
    match value {
        Some(value) => value.to_string().into_response(),
        None => (StatusCode::NOT_FOUND, "Not found").into_response(),
    }
}

async fn events(State(state): State<AppState>, ws: WebSocketUpgrade) -> Response {
    let events = state.events.subscribe();
    ws.on_upgrade(move |socket| send_events(socket, events))
}

async fn send_events(mut socket: WebSocket, mut events: broadcast::Receiver<Arc<str>>) {
    loop {
        tokio::select! {
            // Reading answers pings and notices when the client goes away.
            message = socket.recv() => match message {
                Some(Ok(Message::Close(_)) | Err(_)) | None => break,
                Some(Ok(_)) => {}
            },
            event = events.recv() => match event {
                Ok(json) => {
                    if socket.send(Message::Text(json.as_ref().into())).await.is_err() {
                        break;
                    }
                }
                Err(broadcast::error::RecvError::Lagged(skipped)) => {
                    eprintln!("A WebSocket client fell behind and skipped {skipped} events");
                }
                Err(broadcast::error::RecvError::Closed) => break,
            },
        }
    }
}

/// An event as the WebSocket clients receive it.
fn encode(property: &str, value: Option<&Value>) -> String {
    let value = match value {
        Some(Value::Long(v)) => serde_json::Value::from(*v),
        Some(Value::Double(v)) => serde_json::Value::from(*v),
        Some(Value::Boolean(v)) => serde_json::Value::from(*v),
        Some(Value::String(v)) => serde_json::Value::from(v.as_str()),
        None => serde_json::Value::Null,
    };
    serde_json::json!({ "property": property, "value": value }).to_string()
}

/// Stores the value of each event on a property's topic, and hands the event to the WebSocket
/// clients.
async fn consume(config: &DigitalTwinConfiguration, event_bus: &MqttEventBus, state: &AppState) {
    let streams = config
        .properties()
        .iter()
        .map(|p| {
            (
                p.name().to_string(),
                event_bus.events(&p.topic().to_string()),
            )
        })
        .collect();
    let mut messages = merge(streams);
    while let Some((property, payload)) = messages.recv().await {
        let event = match Event::parse(&payload) {
            Ok(event) => event,
            Err(e) => {
                eprintln!("Discarding malformed event for '{property}': {e}");
                continue;
            }
        };
        let value = value_of(&event);
        match &value {
            Some(value) => state
                .storage
                .lock()
                .unwrap()
                .update(property.clone(), value.clone()),
            None => eprintln!("Event without a value for '{property}'"),
        }
        // Without WebSocket clients there is no one to send it to.
        let _ = state.events.send(encode(&property, value.as_ref()).into());
    }
}

#[tokio::main]
async fn main() -> Result<()> {
    let termination = Termination::listen()?;
    let config: DigitalTwinConfiguration = get_config()?;
    let state = AppState {
        storage: Arc::default(),
        events: broadcast::channel(EVENTS_BUFFER).0,
    };
    let listener = tokio::net::TcpListener::bind(("0.0.0.0", PORT)).await?;

    let (broker_host, broker_port) = get_broker()?;
    let event_bus = MqttEventBus::connect(&broker_host, broker_port, None, None, false).await;
    tokio::select! {
        result = axum::serve(listener, router(state.clone())) => result?,
        () = consume(&config, &event_bus, &state) => {}
        () = termination.wait() => {}
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use futures_util::StreamExt;

    fn state() -> AppState {
        AppState {
            storage: Arc::default(),
            events: broadcast::channel(EVENTS_BUFFER).0,
        }
    }

    async fn body(response: Response) -> String {
        let bytes = axum::body::to_bytes(response.into_body(), 1024)
            .await
            .unwrap();
        String::from_utf8(bytes.to_vec()).unwrap()
    }

    #[test]
    fn encodes_events_as_json() {
        let cases = [
            (
                Some(Value::Double(21.5)),
                r#"{"property":"t","value":21.5}"#,
            ),
            (Some(Value::Long(-3)), r#"{"property":"t","value":-3}"#),
            (
                Some(Value::Boolean(true)),
                r#"{"property":"t","value":true}"#,
            ),
            (
                Some(Value::String("a\"b".into())),
                r#"{"property":"t","value":"a\"b"}"#,
            ),
            (
                Some(Value::Double(f64::NAN)),
                r#"{"property":"t","value":null}"#,
            ),
            (None, r#"{"property":"t","value":null}"#),
        ];
        for (value, expected) in cases {
            assert_eq!(encode("t", value.as_ref()), expected);
        }
    }

    #[tokio::test]
    async fn current_state_serves_the_latest_value() {
        let state = state();
        state
            .storage
            .lock()
            .unwrap()
            .update("t".into(), Value::Double(2.5));
        let ok = current_state(State(state.clone()), Path("t".into())).await;
        assert_eq!(ok.status(), StatusCode::OK);
        assert_eq!(body(ok).await, "2.5");
        let missing = current_state(State(state), Path("x".into())).await;
        assert_eq!(missing.status(), StatusCode::NOT_FOUND);
    }

    #[tokio::test]
    async fn events_are_sent_to_websocket_clients() {
        let state = state();
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let address = listener.local_addr().unwrap();
        tokio::spawn(axum::serve(listener, router(state.clone())).into_future());

        let (mut client, _) = tokio_tungstenite::connect_async(format!("ws://{address}/events"))
            .await
            .unwrap();
        // The client subscribes when the server upgrades the connection.
        while state.events.receiver_count() == 0 {
            tokio::task::yield_now().await;
        }
        let json = encode("t", Some(&Value::Double(21.5)));
        state.events.send(json.clone().into()).unwrap();
        let frame = tokio::time::timeout(std::time::Duration::from_secs(5), client.next())
            .await
            .unwrap()
            .unwrap()
            .unwrap();
        assert_eq!(frame.into_text().unwrap().as_str(), json);
    }
}

//! A Source reading an external MQTT broker.
//!
//! Each message on the configured topic of the input broker (`host` of `KUBEDT_CONFIG`, with
//! optional credentials and TLS) is parsed into property values, each published on
//! `<KUBEDT_TOPIC>/<property>` as an event that is its own end-to-end id.

use anyhow::{Result, bail};
use kubedt_common::config::{get_broker, get_config, get_topic, parse_mqtt_endpoint};
use kubedt_common::mqtt_event_bus::MqttEventBus;
use kubedt_common::termination::Termination;
use kubedt_protos::SourceConfiguration;
use kubedt_source_common::{build_event, create_parser};
use protobuf::Serialize;

#[tokio::main]
async fn main() -> Result<()> {
    let termination = Termination::listen()?;
    let config: SourceConfiguration = get_config()?;
    if !config.has_host() {
        bail!("the Source configuration has no host");
    }
    if !config.has_mqtt_options() {
        bail!("the Source configuration has no MQTT options");
    }
    let parser = create_parser(config.parsing_strategy(), config.properties())?;
    let output_topic = get_topic()?;
    let input = parse_mqtt_endpoint(&config.host().to_string())?;

    let (broker_host, broker_port) = get_broker()?;
    let event_bus = MqttEventBus::connect(&broker_host, broker_port, None, None, false).await;
    let username = config.username_opt().map(|u| u.to_string());
    let password = config.password_opt().map(|p| p.to_string());
    let input_event_bus = MqttEventBus::connect(
        &input.host,
        input.port,
        username.as_deref(),
        password.as_deref(),
        input.tls,
    )
    .await;

    let mut messages = input_event_bus.events(&config.mqtt_options().topic().to_string());
    let forward = async {
        while let Some(payload) = messages.next().await {
            for (property, value) in parser(&String::from_utf8_lossy(&payload)) {
                let event = build_event(&value).serialize()?;
                // Not awaited: the handle logs a failure itself.
                drop(
                    event_bus
                        .publish(&format!("{output_topic}/{property}"), event)
                        .await,
                );
            }
        }
        Ok(())
    };
    termination.or_terminated(forward).await.unwrap_or(Ok(()))
}

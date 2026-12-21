//! A Source polling an HTTP endpoint, run as a (Cron)Job.
//!
//! One GET of `host` (from `KUBEDT_CONFIG`, with the headers of its HTTP polling options); the
//! body is parsed into property values, each published on `<KUBEDT_TOPIC>/<property>` as an
//! event that is its own end-to-end id. It fails, so the Job is retried, if nothing could be
//! parsed or a publish fails.

use anyhow::{Context, Result, bail};
use kubedt_common::config::{get_broker, get_config, get_topic};
use kubedt_common::mqtt_event_bus::MqttEventBus;
use kubedt_common::termination::Termination;
use kubedt_protos::SourceConfiguration;
use kubedt_source_common::{build_event, create_parser};
use protobuf::Serialize;
use reqwest::header::{HeaderMap, HeaderName, HeaderValue};

/// The headers of the Source's HTTP polling options.
fn headers(config: &SourceConfiguration) -> Result<HeaderMap> {
    let mut headers = HeaderMap::new();
    for (name, value) in config.http_polling_options().headers() {
        let (name, value) = (name.to_string(), value.to_string());
        let header = HeaderName::try_from(&name)
            .with_context(|| format!("invalid HTTP header name '{name}'"))?;
        let header_value = HeaderValue::try_from(&value)
            .with_context(|| format!("invalid value of HTTP header '{name}'"))?;
        headers.append(header, header_value);
    }
    Ok(headers)
}

#[tokio::main]
async fn main() -> Result<()> {
    let termination = Termination::listen()?;
    termination.or_terminated(poll()).await.unwrap_or(Ok(()))
}

/// Polls the endpoint once and publishes what it returned.
async fn poll() -> Result<()> {
    let config: SourceConfiguration = get_config()?;
    if !config.has_host() {
        bail!("the Source configuration has no host");
    }
    let url = config.host().to_string();
    let parser = create_parser(config.parsing_strategy(), config.properties())?;
    let topic = get_topic()?;

    // Redirects are followed, and the body of a non-2xx response is parsed too.
    let body = reqwest::Client::new()
        .get(&url)
        .headers(headers(&config)?)
        .send()
        .await
        .with_context(|| format!("GET {url} failed"))?
        .text()
        .await
        .with_context(|| format!("cannot read the response of {url}"))?;
    let values = parser(&body);
    if values.is_empty() {
        let names: Vec<_> = config
            .properties()
            .iter()
            .map(|p| p.name().to_string())
            .collect();
        bail!(
            "none of [{}] could be parsed from the response of {url}",
            names.join(", ")
        );
    }

    let (broker_host, broker_port) = get_broker()?;
    let event_bus = MqttEventBus::connect(&broker_host, broker_port, None, None, false).await;
    // With JSON_OBJECT one response can carry several properties. Wait for the broker's
    // acknowledgements before disconnecting, or the process can exit before they are sent.
    let mut acknowledgements = Vec::new();
    for (property, value) in values {
        let event = build_event(&value).serialize()?;
        acknowledgements.push(
            event_bus
                .publish(&format!("{topic}/{property}"), event)
                .await,
        );
    }
    for acknowledgement in acknowledgements {
        acknowledgement.await??;
    }
    event_bus.disconnect().await;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use kubedt_protos::HttpPollingOptions;

    fn config_with_headers(headers: &[(&str, &str)]) -> SourceConfiguration {
        let mut options = HttpPollingOptions::new();
        for (name, value) in headers {
            options.headers_mut().insert(*name, *value);
        }
        let mut config = SourceConfiguration::new();
        config.set_http_polling_options(options);
        config
    }

    #[test]
    fn sends_the_configured_headers() {
        let config = config_with_headers(&[
            ("Authorization", "Bearer x"),
            ("accept", "application/json"),
        ]);
        let headers = headers(&config).unwrap();
        assert_eq!(headers.len(), 2);
        assert_eq!(headers["authorization"], "Bearer x");
        assert_eq!(headers["Accept"], "application/json");
    }

    #[test]
    fn without_polling_options_sends_no_headers() {
        assert!(headers(&SourceConfiguration::new()).unwrap().is_empty());
    }

    #[test]
    fn rejects_invalid_headers() {
        assert!(headers(&config_with_headers(&[("bad name", "x")])).is_err());
        assert!(headers(&config_with_headers(&[("x-ok", "line\nbreak")])).is_err());
    }
}

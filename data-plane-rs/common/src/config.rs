use base64::prelude::*;

const CONFIG_ENV_VAR: &str = "KUBEDT_CONFIG";
const TOPIC_ENV_VAR: &str = "KUBEDT_TOPIC";
const BROKER_ENV_VAR: &str = "KUBEDT_BROKER";
const MQTT_PORT: u16 = 1883;
const MQTTS_PORT: u16 = 8883;

#[derive(Debug)]
pub enum DecodeError {
    MissingEnvVar(&'static str),
    Base64(base64::DecodeError),
    Protobuf(protobuf::ParseError),
    /// A setting that is present but malformed: its name (or value) and why.
    Invalid(String, String),
}

impl std::fmt::Display for DecodeError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::MissingEnvVar(name) => write!(f, "{name} environment variable is not set"),
            Self::Base64(e) => write!(f, "invalid base64: {e}"),
            Self::Protobuf(e) => write!(f, "invalid protobuf message: {e}"),
            Self::Invalid(what, why) => write!(f, "invalid {what}: {why}"),
        }
    }
}

impl std::error::Error for DecodeError {}

impl From<base64::DecodeError> for DecodeError {
    fn from(value: base64::DecodeError) -> Self {
        Self::Base64(value)
    }
}

impl From<protobuf::ParseError> for DecodeError {
    fn from(value: protobuf::ParseError) -> Self {
        Self::Protobuf(value)
    }
}

/// Decodes a protobuf message encoded with the URL-safe, padded base64 alphabet,
/// as produced by the control plane with Go's `base64.URLEncoding`.
pub fn decode<M: protobuf::Parse>(data: &str) -> Result<M, DecodeError> {
    let bytes = BASE64_URL_SAFE.decode(data)?;
    Ok(M::parse(&bytes)?)
}

/// Reads the configuration message from the `KUBEDT_CONFIG` environment variable.
pub fn get_config<M: protobuf::Parse>() -> Result<M, DecodeError> {
    let data =
        std::env::var(CONFIG_ENV_VAR).map_err(|_| DecodeError::MissingEnvVar(CONFIG_ENV_VAR))?;
    decode(&data)
}

fn env(name: &'static str) -> Result<String, DecodeError> {
    std::env::var(name).map_err(|_| DecodeError::MissingEnvVar(name))
}

/// The topic (or, for a Source, the topic prefix) to publish on, from `KUBEDT_TOPIC`.
pub fn get_topic() -> Result<String, DecodeError> {
    env(TOPIC_ENV_VAR)
}

/// The broker the components share, as `(host, port)`, from `KUBEDT_BROKER` (`host[:port]`,
/// port 1883 by default).
pub fn get_broker() -> Result<(String, u16), DecodeError> {
    parse_broker(&env(BROKER_ENV_VAR)?)
}

fn parse_broker(raw: &str) -> Result<(String, u16), DecodeError> {
    match raw.rsplit_once(':') {
        Some((host, port)) if !host.is_empty() => {
            let port = port.parse().map_err(|e: std::num::ParseIntError| {
                DecodeError::Invalid(format!("{BROKER_ENV_VAR} '{raw}'"), e.to_string())
            })?;
            Ok((host.to_owned(), port))
        }
        _ => Ok((raw.to_owned(), MQTT_PORT)),
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MqttEndpoint {
    pub host: String,
    pub port: u16,
    pub tls: bool,
}

/// Parses a broker address as given in a Source's `host` field: `mqtt://host[:port]`,
/// `mqtts://host[:port]` (also `tcp`, `ssl` and `tls`) or a bare `host[:port]`.
pub fn parse_mqtt_endpoint(raw: &str) -> Result<MqttEndpoint, DecodeError> {
    let invalid = |why: String| DecodeError::Invalid(format!("MQTT address '{raw}'"), why);
    let with_scheme = if raw.contains("://") {
        raw.to_owned()
    } else {
        format!("mqtt://{raw}")
    };
    let uri = url::Url::parse(&with_scheme).map_err(|e| invalid(e.to_string()))?;
    let tls = match uri.scheme() {
        "mqtt" | "tcp" => false,
        "mqtts" | "ssl" | "tls" => true,
        other => return Err(invalid(format!("unsupported scheme '{other}'"))),
    };
    let host = match uri.host_str() {
        Some(host) if !host.is_empty() => host.trim_start_matches('[').trim_end_matches(']'),
        _ => return Err(invalid("no host".to_owned())),
    };
    Ok(MqttEndpoint {
        host: host.to_owned(),
        port: uri
            .port()
            .unwrap_or(if tls { MQTTS_PORT } else { MQTT_PORT }),
        tls,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use kubedt_protos::Context;

    fn endpoint(host: &str, port: u16, tls: bool) -> MqttEndpoint {
        MqttEndpoint {
            host: host.to_owned(),
            port,
            tls,
        }
    }

    #[test]
    fn parses_mqtt_endpoints() {
        let cases = [
            (
                "mqtt://example.com:1884",
                endpoint("example.com", 1884, false),
            ),
            ("mqtt://example.com", endpoint("example.com", 1883, false)),
            ("MQTTS://example.com", endpoint("example.com", 8883, true)),
            (
                "tls://example.com:9000",
                endpoint("example.com", 9000, true),
            ),
            ("example.com", endpoint("example.com", 1883, false)),
            ("example.com:1884", endpoint("example.com", 1884, false)),
            ("mqtt://[::1]:1883", endpoint("::1", 1883, false)),
        ];
        for (raw, expected) in cases {
            assert_eq!(parse_mqtt_endpoint(raw).unwrap(), expected, "{raw}");
        }
        for raw in ["http://example.com", "mqtt://", "mqtt://host:port"] {
            assert!(parse_mqtt_endpoint(raw).is_err(), "{raw}");
        }
    }

    #[test]
    fn parses_the_broker_address() {
        assert_eq!(
            parse_broker("broker:1884").unwrap(),
            ("broker".to_owned(), 1884)
        );
        assert_eq!(parse_broker("broker").unwrap(), ("broker".to_owned(), 1883));
        assert!(matches!(
            parse_broker("broker:x"),
            Err(DecodeError::Invalid(..))
        ));
    }

    #[test]
    fn decodes_message() {
        // Context{property: [{name: "/example-dt/computed/speed_over_limit", expression: speed_kmh > 50}],
        //         context: {speed_kmh: "/example/speed"}}
        let context: Context = decode("CkoKJS9leGFtcGxlLWR0L2NvbXB1dGVkL3NwZWVkX292ZXJfbGltaXQSIQgCEh0SGwgEEg8IACILCglzcGVlZF9rbWgaBggAGgIIMhIbCglzcGVlZF9rbWgSDi9leGFtcGxlL3NwZWVk").unwrap();
        assert_eq!(context.property().len(), 1);
        let property = context.property().get(0).unwrap();
        assert_eq!(
            property.name().to_str().unwrap(),
            "/example-dt/computed/speed_over_limit"
        );
        assert!(property.has_expression());
        assert_eq!(context.context().len(), 1);
    }

    #[test]
    fn rejects_invalid_base64() {
        assert!(matches!(
            decode::<Context>("not base64!"),
            Err(DecodeError::Base64(_))
        ));
    }

    #[test]
    fn rejects_standard_alphabet() {
        assert!(matches!(
            decode::<Context>("+/+/"),
            Err(DecodeError::Base64(_))
        ));
    }
}

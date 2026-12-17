use base64::prelude::*;

const CONFIG_ENV_VAR: &str = "KUBEDT_CONFIG";

#[derive(Debug)]
pub enum DecodeError {
    MissingEnvVar(&'static str),
    Base64(base64::DecodeError),
    Protobuf(protobuf::ParseError),
}

impl std::fmt::Display for DecodeError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::MissingEnvVar(name) => write!(f, "{name} environment variable is not set"),
            Self::Base64(e) => write!(f, "invalid base64: {e}"),
            Self::Protobuf(e) => write!(f, "invalid protobuf message: {e}"),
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

#[cfg(test)]
mod tests {
    use super::*;
    use kubedt_protos::Context;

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

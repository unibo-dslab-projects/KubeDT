//! How Sources turn a payload into property values.

use serde_json::Value as Json;

use crate::value::Value;

pub type PublishableValuesList = Vec<(String, Value)>;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ValueType {
    Int,
    Double,
    Boolean,
    String,
}

// Numeric and boolean parsers ignore surrounding whitespace, e.g. the trailing newline of an
// HTTP body; strings are kept exactly as received.

pub fn string_to_long(s: &str) -> Option<Value> {
    s.trim().parse().ok().map(Value::Long)
}

pub fn string_to_double(s: &str) -> Option<Value> {
    s.trim().parse().ok().map(Value::Double)
}

pub fn string_to_boolean(s: &str) -> Option<Value> {
    s.trim().parse().ok().map(Value::Boolean)
}

pub fn from_string(s: &str) -> Option<Value> {
    Some(Value::String(s.to_string()))
}

pub fn to_publishable(topic: &str, value: Option<Value>) -> PublishableValuesList {
    value
        .map(|v| vec![(topic.to_string(), v)])
        .unwrap_or_default()
}

/// `json` as a value of `value_type`: an Int is a JSON integer, a Double any JSON number, a
/// Boolean a JSON boolean and a String a JSON string.
fn convert(json: &Json, value_type: ValueType) -> Option<Value> {
    match value_type {
        ValueType::Int => json.as_i64().map(Value::Long),
        ValueType::Double => json.as_f64().map(Value::Double),
        ValueType::Boolean => json.as_bool().map(Value::Boolean),
        ValueType::String => json.as_str().map(|s| Value::String(s.to_string())),
    }
}

/// Extracts `keys` from a JSON object, in their order. A key that is missing or whose value
/// has another type is left out; a malformed or non-object payload yields no values.
pub fn json(keys: Vec<(String, ValueType)>) -> impl Fn(&str) -> PublishableValuesList {
    move |payload| {
        let object = match serde_json::from_str::<Json>(payload) {
            Ok(Json::Object(object)) => object,
            Ok(other) => {
                eprintln!("Discarding malformed JSON payload: expected a JSON object, got {other}");
                return Vec::new();
            }
            Err(e) => {
                eprintln!("Discarding malformed JSON payload: {e}");
                return Vec::new();
            }
        };
        keys.iter()
            .filter_map(|(key, value_type)| {
                let value = convert(object.get(key)?, *value_type)?;
                Some((key.clone(), value))
            })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn parse(json_text: &str, keys: &[(&str, ValueType)]) -> PublishableValuesList {
        json(keys.iter().map(|(k, t)| (k.to_string(), *t)).collect())(json_text)
    }

    #[test]
    fn scalar_parsers() {
        assert_eq!(string_to_long("42"), Some(Value::Long(42)));
        assert_eq!(string_to_long("garbage"), None);
        assert_eq!(string_to_double("3.14"), Some(Value::Double(3.14)));
        assert_eq!(string_to_double("garbage"), None);
        assert_eq!(string_to_boolean("false"), Some(Value::Boolean(false)));
        assert_eq!(string_to_boolean("garbage"), None);
        assert_eq!(from_string("test"), Some(Value::String("test".into())));
    }

    #[test]
    fn scalar_parsers_ignore_surrounding_whitespace_but_strings_keep_it() {
        assert_eq!(string_to_long("42\n"), Some(Value::Long(42)));
        assert_eq!(string_to_double(" 3.14\r\n"), Some(Value::Double(3.14)));
        assert_eq!(string_to_boolean("true\n"), Some(Value::Boolean(true)));
        assert_eq!(from_string(" on\n"), Some(Value::String(" on\n".into())));
    }

    #[test]
    fn to_publishable_pairs_the_topic_with_the_value() {
        assert!(to_publishable("", string_to_boolean("")).is_empty());
        assert_eq!(
            to_publishable("topic", string_to_boolean("true")),
            vec![("topic".to_string(), Value::Boolean(true))]
        );
    }

    #[test]
    fn json_extracts_typed_keys() {
        assert_eq!(
            parse(r#"{"value": 123}"#, &[("value", ValueType::Int)]),
            vec![("value".into(), Value::Long(123))]
        );
        assert_eq!(
            parse(r#"{"value": 123.456}"#, &[("value", ValueType::Double)]),
            vec![("value".into(), Value::Double(123.456))]
        );
        assert_eq!(
            parse(r#"{"value": 123}"#, &[("value", ValueType::Double)]),
            vec![("value".into(), Value::Double(123.0))]
        );
        assert_eq!(
            parse(r#"{"value": true}"#, &[("value", ValueType::Boolean)]),
            vec![("value".into(), Value::Boolean(true))]
        );
        assert_eq!(
            parse(r#"{"value": "true"}"#, &[("value", ValueType::String)]),
            vec![("value".into(), Value::String("true".into()))]
        );
    }

    #[test]
    fn json_extracts_several_keys_in_order() {
        let keys = [("b", ValueType::Boolean), ("a", ValueType::Int)];
        assert_eq!(
            parse(r#"{"a": 1, "b": false, "c": 3}"#, &keys),
            vec![
                ("b".into(), Value::Boolean(false)),
                ("a".into(), Value::Long(1))
            ]
        );
    }

    #[test]
    fn json_drops_values_of_the_wrong_type() {
        let keys = [
            ("notADouble", ValueType::Double),
            ("notALong", ValueType::Int),
            ("notABoolean", ValueType::Boolean),
            ("notAString", ValueType::String),
            ("quotedNumber", ValueType::Int),
            ("null", ValueType::String),
            ("array", ValueType::Int),
        ];
        let payload = r#"{"notADouble": true, "notALong": 123.456, "notABoolean": 123,
            "notAString": 12, "quotedNumber": "12", "null": null, "array": [1]}"#;
        assert!(parse(payload, &keys).is_empty());
    }

    #[test]
    fn json_yields_nothing_for_malformed_or_non_object_payloads() {
        assert!(parse(r#"{"value": "#, &[("value", ValueType::Int)]).is_empty());
        assert!(parse("42", &[("value", ValueType::Int)]).is_empty());
    }
}

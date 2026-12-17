//! What the Sources share.

use std::fmt;

use kubedt_common::event_builder::{self, EventExt};
use kubedt_common::value::Value;
use kubedt_common::value_parsers::{self, PublishableValuesList, ValueType};
use kubedt_protos::source_configuration::PropertyView;
use kubedt_protos::{Event, ParsingStrategy, Type};

pub type Parser = Box<dyn Fn(&str) -> PublishableValuesList + Send + Sync>;

/// The producer id every Source sets on its events.
// FIXME: a fixed id, as in the Kotlin Sources.
const PRODUCER: &str = "50be4d93-bf13-4f8a-aff2-0ee0d3f0cc93";

/// Why a Source's configuration cannot make a parser.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ParserError {
    /// A property has a type this Source does not know: its name and the type's number.
    UnsupportedType { property: String, number: i32 },
    /// The parsing strategy is unknown: its number.
    UnsupportedStrategy(i32),
    /// `SINGLE_VALUE` parsing without a property to give the value to.
    NoProperty,
}

impl fmt::Display for ParserError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::UnsupportedType { property, number } => {
                write!(f, "unsupported type {number} of property '{property}'")
            }
            Self::UnsupportedStrategy(number) => write!(f, "unsupported parsing strategy {number}"),
            Self::NoProperty => write!(f, "SINGLE_VALUE parsing needs a property"),
        }
    }
}

impl std::error::Error for ParserError {}

fn value_type(property: PropertyView<'_>) -> Result<ValueType, ParserError> {
    match property.r#type() {
        Type::Int => Ok(ValueType::Int),
        Type::Float => Ok(ValueType::Double),
        Type::Bool => Ok(ValueType::Boolean),
        Type::String => Ok(ValueType::String),
        other => Err(ParserError::UnsupportedType {
            property: property.name().to_string(),
            number: other.number(),
        }),
    }
}

/// Creates a parser for a Source's payloads. With `JSON_OBJECT`, every property in
/// `properties` is extracted from a JSON object, and a value of the wrong type is discarded.
/// With `SINGLE_VALUE`, the whole payload is the value of the first property.
pub fn create_parser<'a>(
    strategy: ParsingStrategy,
    properties: impl IntoIterator<Item = PropertyView<'a>>,
) -> Result<Parser, ParserError> {
    let mut properties = properties.into_iter();
    match strategy {
        ParsingStrategy::JsonObject => {
            let keys = properties
                .map(|p| Ok((p.name().to_string(), value_type(p)?)))
                .collect::<Result<_, _>>()?;
            Ok(Box::new(value_parsers::json(keys)))
        }
        ParsingStrategy::SingleValue => {
            let first = properties.next().ok_or(ParserError::NoProperty)?;
            let parser = match value_type(first)? {
                ValueType::Int => value_parsers::string_to_long,
                ValueType::Double => value_parsers::string_to_double,
                ValueType::Boolean => value_parsers::string_to_boolean,
                ValueType::String => value_parsers::from_string,
            };
            let name = first.name().to_string();
            Ok(Box::new(move |s| {
                value_parsers::to_publishable(&name, parser(s))
            }))
        }
        other => Err(ParserError::UnsupportedStrategy(other.number())),
    }
}

/// A new event carrying `value`, with a random UUIDv7 id, the current time and the producer.
/// It is its own end-to-end id: a Source starts the chain of events that follows from it.
pub fn build_event(value: &Value) -> Event {
    let event = event_builder::empty_event()
        .with(event_builder::value(value))
        .with(event_builder::random_id)
        .with(event_builder::current_timestamp)
        .with(event_builder::producer(PRODUCER));
    event.with(|| event_builder::end_to_end_id(event.id()))
}

#[cfg(test)]
mod tests {
    use super::*;
    use kubedt_protos::source_configuration::Property;

    fn property(name: &str, t: Type) -> Property {
        let mut p = Property::new();
        p.set_name(name);
        p.set_type(t);
        p
    }

    fn parser(strategy: ParsingStrategy, properties: &[Property]) -> Result<Parser, ParserError> {
        create_parser(strategy, properties.iter().map(|p| p.as_view()))
    }

    #[test]
    fn single_value_uses_the_first_property() {
        let parser = parser(
            ParsingStrategy::SingleValue,
            &[property("t", Type::Float), property("u", Type::Int)],
        )
        .unwrap();
        assert_eq!(
            parser("21.5\n"),
            vec![("t".to_string(), Value::Double(21.5))]
        );
        assert!(parser("warm").is_empty());
    }

    #[test]
    fn single_value_needs_a_property() {
        assert_eq!(
            parser(ParsingStrategy::SingleValue, &[]).err(),
            Some(ParserError::NoProperty)
        );
    }

    #[test]
    fn json_object_extracts_every_property() {
        let props = [property("a", Type::Int), property("b", Type::Bool)];
        let parser = parser(ParsingStrategy::JsonObject, &props).unwrap();
        assert_eq!(
            parser(r#"{"a": 1, "b": false}"#),
            vec![
                ("a".to_string(), Value::Long(1)),
                ("b".to_string(), Value::Boolean(false))
            ]
        );
    }

    #[test]
    fn unknown_types_and_strategies_are_rejected() {
        let unknown_type = [property("a", Type::from(42))];
        let error = ParserError::UnsupportedType {
            property: "a".to_owned(),
            number: 42,
        };
        assert_eq!(
            parser(ParsingStrategy::JsonObject, &unknown_type).err(),
            Some(error.clone())
        );
        assert_eq!(
            parser(ParsingStrategy::SingleValue, &unknown_type).err(),
            Some(error)
        );
        let ok = [property("a", Type::Int)];
        assert_eq!(
            parser(ParsingStrategy::from(42), &ok).err(),
            Some(ParserError::UnsupportedStrategy(42))
        );
    }

    #[test]
    fn built_events_have_every_field_and_are_their_own_end_to_end_id() {
        let event = build_event(&Value::Long(3));
        assert_eq!(event.id().len(), 16);
        assert_eq!(event.producer().len(), 16);
        assert_ne!(event.timestamp(), 0);
        assert_eq!(event.end_to_end_id(), event.id());
    }
}

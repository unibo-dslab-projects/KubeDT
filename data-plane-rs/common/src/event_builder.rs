//! `EventBuilder.kt`: events are built by merging partial events with [`EventExt::with`].

use std::time::{SystemTime, UNIX_EPOCH};

use kubedt_protos::Event;
use kubedt_protos::event::ValueOneof;

use crate::utils::parse_uuid;
use crate::value::Value;

pub trait EventExt {
    /// The event with the fields `f()` sets: an empty id, producer or end-to-end id, a zero
    /// timestamp or an unset value keeps this event's. Every field but the value is always set
    /// on the result, as the Kotlin builder sets them.
    fn with(&self, f: impl FnOnce() -> Event) -> Event;
}

impl EventExt for Event {
    fn with(&self, f: impl FnOnce() -> Event) -> Event {
        fn or<'a>(new: &'a [u8], old: &'a [u8]) -> &'a [u8] {
            if new.is_empty() { old } else { new }
        }
        let old = self;
        let new = f();
        let mut result = Event::new();
        result.set_id(or(new.id(), old.id()));
        result.set_producer(or(new.producer(), old.producer()));
        match new.value() {
            ValueOneof::not_set(_) => set_value(&mut result, old.value()),
            value => set_value(&mut result, value),
        }
        result.set_end_to_end_id(or(new.end_to_end_id(), old.end_to_end_id()));
        result.set_timestamp(if new.timestamp() == 0 {
            old.timestamp()
        } else {
            new.timestamp()
        });
        result
    }
}

fn set_value(event: &mut Event, value: ValueOneof<'_>) {
    match value {
        ValueOneof::DoubleValue(v) => event.set_double_value(v),
        ValueOneof::IntValue(v) => event.set_int_value(v),
        ValueOneof::BooleanValue(v) => event.set_boolean_value(v),
        ValueOneof::StringValue(v) => event.set_string_value(v),
        _ => {}
    }
}

pub fn empty_event() -> Event {
    Event::new()
}

/// A random UUIDv7 as the id.
pub fn random_id() -> Event {
    let mut event = Event::new();
    event.set_id(uuid::Uuid::now_v7().into_bytes().as_slice());
    event
}

/// The producer `id`, a UUID.
///
/// # Panics
/// If `id` is not a UUID, as `Utils.parseUUID` throws.
pub fn producer(id: &str) -> impl Fn() -> Event + use<> {
    let parsed = parse_uuid(id).unwrap_or_else(|_| panic!("invalid UUID '{id}'"));
    move || {
        let mut event = Event::new();
        event.set_producer(parsed.as_slice());
        event
    }
}

/// The current time, in milliseconds since the epoch.
pub fn current_timestamp() -> Event {
    let millis = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0, |d| d.as_millis() as u64);
    let mut event = Event::new();
    event.set_timestamp(millis);
    event
}

pub fn value(value: &Value) -> impl Fn() -> Event + use<> {
    let value = value.clone();
    move || {
        let mut event = Event::new();
        match &value {
            Value::Long(v) => event.set_int_value(*v),
            Value::Double(v) => event.set_double_value(*v),
            Value::Boolean(v) => event.set_boolean_value(*v),
            Value::String(v) => event.set_string_value(v.as_str()),
        }
        event
    }
}

/// The value an event carries, or `None` if it carries none.
pub fn value_of(event: &Event) -> Option<Value> {
    match event.value() {
        ValueOneof::IntValue(v) => Some(Value::Long(v)),
        ValueOneof::DoubleValue(v) => Some(Value::Double(v)),
        ValueOneof::BooleanValue(v) => Some(Value::Boolean(v)),
        ValueOneof::StringValue(v) => Some(Value::String(v.to_string())),
        _ => None,
    }
}

/// An event with only the end-to-end id set.
pub fn end_to_end_id(id: &[u8]) -> Event {
    let mut event = Event::new();
    event.set_end_to_end_id(id);
    event
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn empty_event_has_all_fields_unset() {
        let e = empty_event();
        assert!(matches!(e.value(), ValueOneof::not_set(_)));
        assert!(e.id().is_empty() && e.producer().is_empty());
        assert_eq!(e.timestamp(), 0);
    }

    #[test]
    fn random_ids_are_16_distinct_bytes() {
        assert_eq!(random_id().id().len(), 16);
        assert_ne!(random_id().id(), random_id().id());
    }

    #[test]
    fn producer_sets_the_parsed_uuid() {
        let id = "56e3a1aa-f6fe-426b-b701-942389691cbb";
        assert_eq!(
            producer(id)().producer(),
            parse_uuid(id).unwrap().as_slice()
        );
    }

    #[test]
    #[should_panic(expected = "invalid UUID")]
    fn producer_rejects_an_invalid_uuid() {
        let _ = producer("not a uuid");
    }

    #[test]
    fn with_keeps_fields_it_does_not_set() {
        let e = empty_event()
            .with(random_id)
            .with(producer("68006c3e-f3b4-4d3f-bf26-af0f2963ac93"));
        assert_eq!(e.id().len(), 16);
        let e = e
            .with(value(&Value::String("example".into())))
            .with(current_timestamp);
        assert!(matches!(e.value(), ValueOneof::StringValue(s) if s == "example"));
        assert_eq!(e.id().len(), 16);
        assert_eq!(e.producer().len(), 16);
        assert_ne!(e.timestamp(), 0);
    }

    #[test]
    fn with_replaces_the_value() {
        let e = empty_event()
            .with(value(&Value::Long(1)))
            .with(value(&Value::Double(2.5)));
        assert!(matches!(e.value(), ValueOneof::DoubleValue(v) if v == 2.5));
    }

    #[test]
    fn with_sets_every_field_but_the_value() {
        let e = empty_event().with(empty_event);
        assert!(e.has_id() && e.has_producer() && e.has_timestamp() && e.has_end_to_end_id());
        assert!(matches!(e.value(), ValueOneof::not_set(_)));
    }

    #[test]
    fn timestamps_increase() {
        let first = current_timestamp().timestamp();
        std::thread::sleep(std::time::Duration::from_millis(10));
        assert!(first < current_timestamp().timestamp());
    }

    #[test]
    fn values_of_every_type() {
        assert!(matches!(
            value(&Value::Long(123))().value(),
            ValueOneof::IntValue(123)
        ));
        assert!(matches!(
            value(&Value::Double(1.5))().value(),
            ValueOneof::DoubleValue(v) if v == 1.5
        ));
        assert!(matches!(
            value(&Value::Boolean(true))().value(),
            ValueOneof::BooleanValue(true)
        ));
    }

    #[test]
    fn value_of_reads_back_every_type() {
        for v in [
            Value::Long(-3),
            Value::Double(2.5),
            Value::Boolean(false),
            Value::String("on".into()),
        ] {
            assert_eq!(value_of(&value(&v)()), Some(v));
        }
        assert_eq!(value_of(&empty_event()), None);
    }

    #[test]
    fn can_set_the_end_to_end_id() {
        let old = random_id();
        let new = empty_event().with(|| end_to_end_id(old.id()));
        assert_eq!(new.end_to_end_id(), old.id());
    }

    #[test]
    fn survives_a_round_trip_on_the_wire() {
        use protobuf::{Parse, Serialize};
        let e = empty_event()
            .with(random_id)
            .with(value(&Value::Long(7)))
            .with(current_timestamp);
        let decoded = Event::parse(&e.serialize().unwrap()).unwrap();
        assert_eq!(decoded.id(), e.id());
        assert_eq!(decoded.timestamp(), e.timestamp());
        assert!(matches!(decoded.value(), ValueOneof::IntValue(7)));
    }
}

//! A Source computing the expression properties of a Digital Twin.
//!
//! It subscribes to the topic of each variable (`context` of `KUBEDT_CONFIG`, an
//! `ast.Context`), and once every variable has a value, evaluates every property on each new
//! one, publishing each result on the property's topic (its `name`) with the end-to-end id of
//! the event that triggered it.

mod evaluator;

use std::fmt;

use anyhow::Result;
use kubedt_common::config::{get_broker, get_config};
use kubedt_common::event_builder::{self, EventExt};
use kubedt_common::mqtt_event_bus::{MqttEventBus, merge};
use kubedt_common::storage::Storage;
use kubedt_common::value::Value;
use kubedt_protos::{Context, Event};
use kubedt_source_common::build_event;
use protobuf::{Parse, Serialize};

use evaluator::{EvalError, TreeItem, evaluate};

/// Why a [`Context`] cannot be evaluated.
#[derive(Debug, Clone, PartialEq, Eq)]
enum ContextError {
    /// A property without an expression: its name.
    NoExpression(String),
}

impl fmt::Display for ContextError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::NoExpression(property) => write!(f, "property '{property}' has no expression"),
        }
    }
}

impl std::error::Error for ContextError {}

struct Application {
    /// Each computed property: the topic its values are published on, and its expression.
    properties: Vec<(String, TreeItem)>,
    storage: Storage,
}

impl Application {
    fn new(config: &Context) -> Result<Self, ContextError> {
        let properties = config
            .property()
            .iter()
            .map(|p| {
                let name = p.name().to_string();
                if !p.has_expression() {
                    return Err(ContextError::NoExpression(name));
                }
                Ok((name, TreeItem::from(p.expression())))
            })
            .collect::<Result<_, _>>()?;
        Ok(Self {
            properties,
            storage: Storage::default(),
        })
    }

    /// Stores the new value of `variable` and evaluates every property: the topic of each,
    /// with its value or why it could not be computed (e.g. an integer division by zero). A
    /// property some of whose variables have no value yet is left out.
    fn update(&mut self, variable: String, value: Value) -> Vec<(&str, Result<Value, EvalError>)> {
        self.storage.update(variable, value);
        let entries = self.storage.entries();
        self.properties
            .iter()
            .map(|(topic, tree)| (topic.as_str(), evaluate(tree, entries)))
            .filter(|(_, result)| !matches!(result, Err(EvalError::MissingVariable(_))))
            .collect()
    }
}

#[tokio::main]
async fn main() -> Result<()> {
    let config: Context = get_config()?;
    let mut application = Application::new(&config)?;

    let (broker_host, broker_port) = get_broker()?;
    let event_bus = MqttEventBus::connect(&broker_host, broker_port, None, None, false).await;
    let streams = config
        .context()
        .iter()
        .map(|(variable, topic)| (variable.to_string(), event_bus.events(&topic.to_string())))
        .collect();
    let mut events = merge(streams);
    while let Some((variable, payload)) = events.recv().await {
        let event = match Event::parse(&payload) {
            Ok(event) => event,
            Err(e) => {
                eprintln!("Discarding malformed event for '{variable}': {e}");
                continue;
            }
        };
        let value = match event_builder::value_of(&event) {
            Some(value @ (Value::Long(_) | Value::Double(_) | Value::Boolean(_))) => value,
            other => {
                eprintln!("Discarding event for '{variable}' with value {other:?}");
                continue;
            }
        };
        let end_to_end_id = event.end_to_end_id().to_vec();
        for (topic, result) in application.update(variable, value) {
            match result {
                Ok(value) => {
                    let event = build_event(&value)
                        .with(|| event_builder::end_to_end_id(&end_to_end_id))
                        .serialize()?;
                    // Not awaited: the handle logs a failure itself.
                    drop(event_bus.publish(topic, event).await);
                }
                Err(e) => eprintln!("Discarding evaluation of {topic}: {e}"),
            }
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use kubedt_protos::function_call::BiFunction;
    use kubedt_protos::{BiFunctionKind, Expression, FunctionCall, Property, Variable};

    fn variable(name: &str) -> Expression {
        let mut variable = Variable::new();
        variable.set_name(name);
        let mut expression = Expression::new();
        expression.set_variable(variable);
        expression
    }

    fn bi(kind: BiFunctionKind, first: Expression, second: Expression) -> Expression {
        let mut bi = BiFunction::new();
        bi.set_kind(kind);
        bi.set_first(first);
        bi.set_second(second);
        let mut call = FunctionCall::new();
        call.set_bi(bi);
        let mut expression = Expression::new();
        expression.set_function(call);
        expression
    }

    /// `{{x}} + {{y}}` on topic `sum` and `{{x}} / {{y}}` on topic `ratio`.
    fn sum_and_ratio() -> Context {
        let sum = bi(BiFunctionKind::FunctionPlus, variable("x"), variable("y"));
        let ratio = bi(BiFunctionKind::FunctionDiv, variable("x"), variable("y"));
        let mut config = Context::new();
        for (name, expression) in [("sum", sum), ("ratio", ratio)] {
            let mut property = Property::new();
            property.set_name(name);
            property.set_expression(expression);
            config.property_mut().push(property);
        }
        config.context_mut().insert("x", "topic/x");
        config.context_mut().insert("y", "topic/y");
        config
    }

    #[test]
    fn waits_until_every_variable_has_a_value() {
        let mut app = Application::new(&sum_and_ratio()).unwrap();
        assert!(app.update("x".into(), Value::Long(6)).is_empty());
        assert_eq!(
            app.update("y".into(), Value::Long(3)),
            vec![("sum", Ok(Value::Long(9))), ("ratio", Ok(Value::Long(2)))]
        );
    }

    #[test]
    fn a_property_is_evaluated_once_its_own_variables_have_a_value() {
        let mut config = sum_and_ratio();
        let mut square = Property::new();
        square.set_name("square");
        square.set_expression(bi(
            BiFunctionKind::FunctionTimes,
            variable("x"),
            variable("x"),
        ));
        config.property_mut().push(square);
        let mut app = Application::new(&config).unwrap();
        assert_eq!(
            app.update("x".into(), Value::Long(4)),
            vec![("square", Ok(Value::Long(16)))]
        );
    }

    #[test]
    fn evaluates_every_property_on_each_new_value() {
        let mut app = Application::new(&sum_and_ratio()).unwrap();
        app.update("x".into(), Value::Long(6));
        app.update("y".into(), Value::Long(3));
        assert_eq!(
            app.update("x".into(), Value::Long(9)),
            vec![("sum", Ok(Value::Long(12))), ("ratio", Ok(Value::Long(3)))]
        );
    }

    #[test]
    fn a_failed_evaluation_does_not_stop_the_others() {
        let mut app = Application::new(&sum_and_ratio()).unwrap();
        app.update("x".into(), Value::Long(6));
        let results = app.update("y".into(), Value::Long(0));
        assert_eq!(results[0], ("sum", Ok(Value::Long(6))));
        assert_eq!(results[1].0, "ratio");
        assert!(results[1].1.is_err());
    }

    #[test]
    fn a_property_needs_an_expression() {
        let mut config = Context::new();
        let mut property = Property::new();
        property.set_name("empty");
        config.property_mut().push(property);
        assert_eq!(
            Application::new(&config).err(),
            Some(ContextError::NoExpression("empty".into()))
        );
    }
}

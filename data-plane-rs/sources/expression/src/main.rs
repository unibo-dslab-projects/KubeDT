//! A Source computing the expression properties of a Digital Twin.
//!
//! It subscribes to the topic of each variable (`context` of `KUBEDT_CONFIG`, an
//! `ast.Context`), and once every variable has a value, evaluates every property on each new
//! one, publishing each result on the property's topic (its `name`) with the end-to-end id of
//! the event that triggered it.

mod evaluator;

use std::collections::HashMap;

use anyhow::Result;
use kubedt_common::config::{get_broker, get_config};
use kubedt_common::event_builder::{self, EventExt};
use kubedt_common::mqtt_event_bus::{MqttEventBus, merge};
use kubedt_common::storage::Storage;
use kubedt_common::termination::Termination;
use kubedt_common::value::Value;
use kubedt_protos::{Context, Event};
use kubedt_source_common::build_event;
use protobuf::{Parse, Serialize};

use evaluator::{EvalError, TreeItem, evaluate};

type Graph = HashMap<String, Vec<String>>;
type Properties = HashMap<String, (String, TreeItem)>;

fn evaluate_dependencies(
    var: &str,
    graph: &Graph,
    storage: &mut Storage,
    properties: &Properties,
) -> Vec<(String, Result<Value, EvalError>)> {
    let mut updates = vec![];
    if let Some((topic, expression)) = properties.get(var) {
        let value = evaluate(expression, storage.entries());
        if let Ok(value) = value.clone() {
            storage.update(var.to_string(), value);
        }
        updates.push((topic.to_owned(), value));
    }

    if let Some(edges) = graph.get(var) {
        for edge in edges {
            updates.append(&mut evaluate_dependencies(edge, graph, storage, properties));
        }
    }
    updates
}

#[tokio::main]
async fn main() -> Result<()> {
    let termination = Termination::listen()?;
    let config: Context = get_config()?;
    let properties = config
        .property()
        .iter()
        .map(|x| {
            (
                x.name().to_string(),
                (x.topic().to_string(), x.expression().into()),
            )
        })
        .collect::<Properties>();
    let graph = config
        .dependencies()
        .iter()
        .fold(Graph::new(), |mut cur, x| {
            cur.entry(x.depends_on().to_string())
                .or_default()
                .push(x.dependant().to_string());
            cur
        });
    let mut storage = Storage::default();

    let (broker_host, broker_port) = get_broker()?;
    let event_bus = MqttEventBus::connect(&broker_host, broker_port, None, None, false).await;
    let streams = config
        .context()
        .iter()
        .map(|(variable, topic)| (variable.to_string(), event_bus.events(&topic.to_string())))
        .collect();
    let mut events = merge(streams);
    let evaluate = async {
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
            storage.update(variable.clone(), value);
            for (topic, result) in
                evaluate_dependencies(&variable, &graph, &mut storage, &properties)
            {
                match result {
                    Ok(value) => {
                        let event = build_event(&value)
                            .with(|| event_builder::end_to_end_id(&end_to_end_id))
                            .serialize()?;
                        // Not awaited: the handle logs a failure itself.
                        drop(event_bus.publish(&topic, event).await);
                    }
                    Err(e) => eprintln!("Discarding evaluation of {topic}: {e}"),
                }
            }
        }
        Ok(())
    };
    termination.or_terminated(evaluate).await.unwrap_or(Ok(()))
}

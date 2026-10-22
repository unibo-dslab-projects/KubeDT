//! Generation of the DSDDT custom resources that are fed to `dtc`.
//!
//! `dtc` parses one resource per file, so every resource gets its own file.

use std::path::Path;

use anyhow::Result;
use serde_json::{Value, json};

const API_VERSION: &str = "dsddt.unibo-dslab-projects.github.io/v1";
pub const TEMPLATE_NAME: &str = "bench";
const TEMPLATE_PROPERTY: &str = "value";

pub fn source_name(i: usize) -> String {
    format!("bsrc-{i}")
}

pub fn dt_name(i: usize) -> String {
    format!("bdt-{i}")
}

/// MQTT topic the Source of DT `i` subscribes to on the broker.
pub fn input_topic(i: usize) -> String {
    format!("bench/in/{i}")
}

/// One Template plus `n` (Source, DigitalTwin) pairs, as `(file name, resource)`,
/// ordered so that every resource comes after the ones it references.
///
/// Every Source is an MQTT source with the `SingleValue` parsing strategy that
/// provides a single Int measure; every DigitalTwin binds the template's only
/// slot to its own Source.
fn resources(n: usize, broker_host: &str, measure: &str) -> Vec<(String, Value)> {
    let mut out = Vec::with_capacity(2 * n + 1);
    out.push((
        "template.yaml".to_string(),
        json!({
            "apiVersion": API_VERSION,
            "kind": "Template",
            "metadata": { "name": TEMPLATE_NAME },
            "spec": {
                "properties": [{
                    "name": TEMPLATE_PROPERTY,
                    "exposed": true,
                    "source": { "kind": "Slot", "type": "Int" }
                }]
            }
        }),
    ));

    for i in 0..n {
        out.push((
            format!("source-{i}.yaml"),
            json!({
                "apiVersion": API_VERSION,
                "kind": "Source",
                "metadata": { "name": source_name(i) },
                "spec": {
                    "protocol": "MQTT",
                    "parsingStrategy": "SingleValue",
                    "connectionOptions": {
                        "host": broker_host,
                        "mqttOptions": { "topic": input_topic(i) }
                    },
                    "provides": [{ "name": measure, "unit": "", "type": "Int" }]
                }
            }),
        ));
        out.push((
            format!("digitaltwin-{i}.yaml"),
            json!({
                "apiVersion": API_VERSION,
                "kind": "DigitalTwin",
                "metadata": { "name": dt_name(i) },
                "spec": {
                    "template": {
                        "name": TEMPLATE_NAME,
                        "with": { TEMPLATE_PROPERTY: format!("{}/{measure}", source_name(i)) }
                    }
                }
            }),
        ));
    }
    out
}

/// Writes every resource to its own file in `dir`, as `dtc` expects.
pub fn write(dir: &Path, n: usize, broker_host: &str, measure: &str) -> Result<()> {
    if dir.exists() {
        std::fs::remove_dir_all(dir)?;
    }
    std::fs::create_dir_all(dir)?;
    for (file, resource) in resources(n, broker_host, measure) {
        std::fs::write(dir.join(file), serde_yaml::to_string(&resource)?)?;
    }
    Ok(())
}

/// Writes every resource to a single multi-document file, in dependency
/// order, for `kubectl apply`.
pub fn write_multi(path: &Path, n: usize, broker_host: &str, measure: &str) -> Result<()> {
    let mut out = String::new();
    for (_, resource) in resources(n, broker_host, measure) {
        out.push_str("---\n");
        out.push_str(&serde_yaml::to_string(&resource)?);
    }
    std::fs::write(path, out)?;
    Ok(())
}

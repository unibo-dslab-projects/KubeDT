//! Generation of the KubeDT custom resources that are fed to `dtc` or `kubectl`.
//!
//! `dtc` parses one resource per file, so every resource gets its own file.
//! What each of the `n` groups contains is described by a [`Profile`].

use std::collections::BTreeSet;
use std::path::Path;

use anyhow::Result;
use serde_json::{Map, Value, json};

use crate::profile::{MEASURED_PROPERTY, Profile};

const API_VERSION: &str = "kubedt.unibo-dslab-projects.github.io/v1";
/// Template of the leaf twins (the only template of the default profile).
pub const TEMPLATE_NAME: &str = "bench";

/// The Sources of group `i`, in order: leaf `l` reads `l * width .. (l + 1) * width`.
/// A group with a single Source keeps the historical name `bsrc-<i>`.
pub fn source_name(i: usize, k: usize, profile: &Profile) -> String {
    if profile.sources_per_group() == 1 {
        format!("bsrc-{i}")
    } else {
        format!("bsrc-{i}-{k}")
    }
}

/// The measured (topmost) Digital Twin of group `i`.
pub fn dt_name(i: usize) -> String {
    format!("bdt-{i}")
}

/// Leaf `l` of group `i`: the measured twin itself when there is no composition.
pub fn leaf_name(i: usize, l: usize, profile: &Profile) -> String {
    if profile.compose_depth == 0 {
        dt_name(i)
    } else {
        format!("bdt-{i}-l{l}")
    }
}

/// Composite twin at `level` (1 = right above the leaves) of group `i`.
pub fn composite_name(i: usize, level: usize, profile: &Profile) -> String {
    if level == profile.compose_depth {
        dt_name(i)
    } else {
        format!("bdt-{i}-m{level}")
    }
}

/// MQTT topic Source `k` of group `i` subscribes to on the broker.
pub fn input_topic(i: usize, k: usize, profile: &Profile) -> String {
    if profile.sources_per_group() == 1 {
        format!("bench/in/{i}")
    } else {
        format!("bench/in/{i}/{k}")
    }
}

/// Every input topic of group `i`: the harness publishes each value to all of them.
pub fn input_topics(i: usize, profile: &Profile) -> Vec<String> {
    (0..profile.sources_per_group())
        .map(|k| input_topic(i, k, profile))
        .collect()
}

fn join_template_name(inputs: usize) -> String {
    format!("bench-join-{inputs}")
}

/// Name of expression step `j` (1-based) of the leaf chain; the last one is measured.
fn step_name(j: usize, profile: &Profile) -> String {
    if j == profile.depth {
        MEASURED_PROPERTY.to_string()
    } else {
        format!("step{j}")
    }
}

fn slot(name: &str, exposed: bool) -> Value {
    json!({ "name": name, "exposed": exposed, "source": { "kind": "Slot", "type": "Int" } })
}

fn expression(name: &str, exposed: bool, expression: String) -> Value {
    json!({
        "name": name,
        "exposed": exposed,
        "source": { "kind": "Expression", "type": "Int", "expression": expression }
    })
}

fn sum_of(vars: impl IntoIterator<Item = String>) -> String {
    vars.into_iter()
        .map(|v| format!("{{{{{v}}}}}"))
        .collect::<Vec<_>>()
        .join(" + ")
}

fn template(name: &str, properties: Vec<Value>) -> Value {
    json!({
        "apiVersion": API_VERSION,
        "kind": "Template",
        "metadata": { "name": name },
        "spec": { "properties": properties }
    })
}

/// The leaf template: `width` slots summed by a chain of `depth` expressions (or the measured
/// slot itself when `depth = 0`), plus `props` exposed padding slots.
fn leaf_template(profile: &Profile) -> Value {
    let mut properties = Vec::new();
    if profile.depth == 0 {
        properties.push(slot(MEASURED_PROPERTY, true));
    } else {
        for w in 0..profile.width {
            properties.push(slot(&format!("raw{w}"), false));
        }
        for j in 1..=profile.depth {
            let inputs = if j == 1 {
                sum_of((0..profile.width).map(|w| format!("raw{w}")))
            } else {
                sum_of([step_name(j - 1, profile)])
            };
            properties.push(expression(
                &step_name(j, profile),
                j == profile.depth,
                format!("{inputs}{}", profile.increment()),
            ));
        }
    }
    for k in 0..profile.props {
        properties.push(slot(&format!("pad{k}"), true));
    }
    template(TEMPLATE_NAME, properties)
}

/// A composite template: `inputs` hidden slots (filled from included twins) summed, plus one.
fn join_template(inputs: usize, profile: &Profile) -> Value {
    let mut properties: Vec<Value> = (0..inputs)
        .map(|j| slot(&format!("in{j}"), false))
        .collect();
    properties.push(expression(
        MEASURED_PROPERTY,
        true,
        format!(
            "{}{}",
            sum_of((0..inputs).map(|j| format!("in{j}"))),
            profile.increment()
        ),
    ));
    template(&join_template_name(inputs), properties)
}

fn digital_twin(
    name: &str,
    template: &str,
    with: Map<String, Value>,
    includes: &[String],
) -> Value {
    let mut spec = json!({ "template": { "name": template, "with": with } });
    if !includes.is_empty() {
        spec["includes"] = json!(includes);
    }
    json!({
        "apiVersion": API_VERSION,
        "kind": "DigitalTwin",
        "metadata": { "name": name },
        "spec": spec
    })
}

/// The Templates, then for every group its Sources, leaves and composites, as
/// `(file name, resource)`, ordered so that every resource comes after the ones it references.
fn resources(
    n: usize,
    broker_host: &str,
    measure: &str,
    profile: &Profile,
) -> Vec<(String, Value)> {
    let mut out = vec![(
        format!("template-{TEMPLATE_NAME}.yaml"),
        leaf_template(profile),
    )];
    let mut joins = BTreeSet::new();
    if profile.compose_depth >= 1 {
        joins.insert(profile.compose_fanin);
    }
    if profile.compose_depth >= 2 {
        joins.insert(1);
    }
    for inputs in joins {
        out.push((
            format!("template-{}.yaml", join_template_name(inputs)),
            join_template(inputs, profile),
        ));
    }

    for i in 0..n {
        for k in 0..profile.sources_per_group() {
            let name = source_name(i, k, profile);
            out.push((
                format!("source-{name}.yaml"),
                json!({
                    "apiVersion": API_VERSION,
                    "kind": "Source",
                    "metadata": { "name": name },
                    "spec": {
                        "protocol": "MQTT",
                        "parsingStrategy": "SingleValue",
                        "connectionOptions": {
                            "host": broker_host,
                            "mqttOptions": { "topic": input_topic(i, k, profile) }
                        },
                        "provides": [{ "name": measure, "unit": "", "type": "Int" }]
                    }
                }),
            ));
        }

        let mut children = Vec::new();
        for l in 0..profile.compose_fanin {
            let source = |w: usize| {
                Value::String(format!(
                    "{}/{measure}",
                    source_name(i, l * profile.width + w, profile)
                ))
            };
            let mut with = Map::new();
            if profile.depth == 0 {
                with.insert(MEASURED_PROPERTY.into(), source(0));
            } else {
                for w in 0..profile.width {
                    with.insert(format!("raw{w}"), source(w));
                }
            }
            for k in 0..profile.props {
                with.insert(format!("pad{k}"), source(0));
            }
            let name = leaf_name(i, l, profile);
            out.push((
                format!("digitaltwin-{name}.yaml"),
                digital_twin(&name, TEMPLATE_NAME, with, &[]),
            ));
            children.push(name);
        }

        for level in 1..=profile.compose_depth {
            let with = children
                .iter()
                .enumerate()
                .map(|(j, child)| {
                    (
                        format!("in{j}"),
                        Value::String(format!("includes/{child}.{MEASURED_PROPERTY}")),
                    )
                })
                .collect();
            let name = composite_name(i, level, profile);
            out.push((
                format!("digitaltwin-{name}.yaml"),
                digital_twin(&name, &join_template_name(children.len()), with, &children),
            ));
            children = vec![name];
        }
    }
    out
}

/// Writes every resource to its own file in `dir`, as `dtc` expects.
pub fn write(
    dir: &Path,
    n: usize,
    broker_host: &str,
    measure: &str,
    profile: &Profile,
) -> Result<()> {
    if dir.exists() {
        std::fs::remove_dir_all(dir)?;
    }
    std::fs::create_dir_all(dir)?;
    for (file, resource) in resources(n, broker_host, measure, profile) {
        std::fs::write(dir.join(file), serde_yaml::to_string(&resource)?)?;
    }
    Ok(())
}

/// Writes every resource to a single multi-document file, in dependency
/// order, for `kubectl apply`.
pub fn write_multi(
    path: &Path,
    n: usize,
    broker_host: &str,
    measure: &str,
    profile: &Profile,
) -> Result<()> {
    let mut out = String::new();
    for (_, resource) in resources(n, broker_host, measure, profile) {
        out.push_str("---\n");
        out.push_str(&serde_yaml::to_string(&resource)?);
    }
    std::fs::write(path, out)?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::profile::LEVELS;

    fn of_kind<'a>(res: &'a [(String, Value)], kind: &str) -> Vec<&'a Value> {
        res.iter()
            .map(|(_, r)| r)
            .filter(|r| r["kind"] == kind)
            .collect()
    }

    #[test]
    fn default_profile_is_the_historical_benchmark() {
        let res = resources(2, "broker", "data", &Profile::default());
        assert_eq!(res.len(), 5);
        let t = &res[0].1;
        assert_eq!(t["metadata"]["name"], "bench");
        assert_eq!(t["spec"]["properties"].as_array().unwrap().len(), 1);
        assert_eq!(t["spec"]["properties"][0]["name"], "value");
        assert_eq!(t["spec"]["properties"][0]["source"]["kind"], "Slot");
        let src = of_kind(&res, "Source");
        assert_eq!(src[1]["metadata"]["name"], "bsrc-1");
        assert_eq!(
            src[1]["spec"]["connectionOptions"]["mqttOptions"]["topic"],
            "bench/in/1"
        );
        let dt = of_kind(&res, "DigitalTwin");
        assert_eq!(dt[1]["metadata"]["name"], "bdt-1");
        assert_eq!(dt[1]["spec"]["template"]["with"]["value"], "bsrc-1/data");
        assert!(dt[1]["spec"].get("includes").is_none());
    }

    #[test]
    fn counts_match_the_profile() {
        for (name, _) in LEVELS {
            let p = Profile::resolve(name).unwrap();
            let n = 3;
            let res = resources(n, "broker", "data", &p);
            assert_eq!(
                of_kind(&res, "Source").len(),
                n * p.sources_per_group(),
                "{name}"
            );
            assert_eq!(
                of_kind(&res, "DigitalTwin").len(),
                n * p.twins_per_group(),
                "{name}"
            );
            let expressions = of_kind(&res, "Template")
                .iter()
                .map(|t| {
                    let props = t["spec"]["properties"].as_array().unwrap();
                    let count = props
                        .iter()
                        .filter(|p| p["source"]["kind"] == "Expression")
                        .count();
                    // How many twins of a group use this template.
                    let users = of_kind(&res, "DigitalTwin")
                        .iter()
                        .filter(|d| d["spec"]["template"]["name"] == t["metadata"]["name"])
                        .count()
                        / n;
                    count * users
                })
                .sum::<usize>();
            assert_eq!(expressions, p.expressions_per_group(), "{name}");
            // Exactly one measured twin per group, named bdt-<i>.
            for i in 0..n {
                assert!(
                    of_kind(&res, "DigitalTwin")
                        .iter()
                        .any(|d| d["metadata"]["name"] == dt_name(i))
                );
            }
        }
    }

    #[test]
    fn resources_come_after_what_they_reference() {
        for (name, _) in LEVELS {
            let p = Profile::resolve(name).unwrap();
            let res = resources(2, "broker", "data", &p);
            let mut seen: BTreeSet<String> = BTreeSet::new();
            for (_, r) in &res {
                let kind = r["kind"].as_str().unwrap();
                if kind == "DigitalTwin" {
                    let spec = &r["spec"];
                    assert!(seen.contains(&format!(
                        "Template/{}",
                        spec["template"]["name"].as_str().unwrap()
                    )));
                    for v in spec["template"]["with"].as_object().unwrap().values() {
                        let v = v.as_str().unwrap();
                        let dep = match v.strip_prefix("includes/") {
                            Some(rest) => {
                                format!("DigitalTwin/{}", rest.rsplit_once('.').unwrap().0)
                            }
                            None => format!("Source/{}", v.split('/').next().unwrap()),
                        };
                        assert!(
                            seen.contains(&dep),
                            "{name}: {dep} before {}",
                            r["metadata"]["name"]
                        );
                    }
                }
                seen.insert(format!(
                    "{kind}/{}",
                    r["metadata"]["name"].as_str().unwrap()
                ));
            }
        }
    }

    #[test]
    fn l8_shape() {
        let p = Profile::resolve("L8").unwrap();
        let res = resources(1, "broker", "data", &p);
        let leaf = &res[0].1["spec"]["properties"];
        let names: Vec<&str> = leaf
            .as_array()
            .unwrap()
            .iter()
            .map(|p| p["name"].as_str().unwrap())
            .collect();
        assert_eq!(
            names,
            [
                "raw0", "raw1", "step1", "step2", "step3", "value", "pad0", "pad1", "pad2", "pad3",
                "pad4", "pad5", "pad6", "pad7"
            ]
        );
        assert_eq!(leaf[2]["source"]["expression"], "{{raw0}} + {{raw1}} + 1");
        assert_eq!(leaf[3]["source"]["expression"], "{{step1}} + 1");
        assert_eq!(leaf[5]["source"]["expression"], "{{step3}} + 1");
        assert_eq!(leaf[5]["exposed"], true);
        assert_eq!(leaf[4]["exposed"], false);

        let dts = of_kind(&res, "DigitalTwin");
        let names: Vec<&str> = dts
            .iter()
            .map(|d| d["metadata"]["name"].as_str().unwrap())
            .collect();
        assert_eq!(names, ["bdt-0-l0", "bdt-0-l1", "bdt-0-m1", "bdt-0"]);
        assert_eq!(dts[1]["spec"]["template"]["with"]["raw1"], "bsrc-0-3/data");
        assert_eq!(dts[1]["spec"]["template"]["with"]["pad0"], "bsrc-0-2/data");
        assert_eq!(dts[2]["spec"]["template"]["name"], "bench-join-2");
        assert_eq!(dts[2]["spec"]["includes"], json!(["bdt-0-l0", "bdt-0-l1"]));
        assert_eq!(
            dts[2]["spec"]["template"]["with"]["in1"],
            "includes/bdt-0-l1.value"
        );
        assert_eq!(dts[3]["spec"]["template"]["name"], "bench-join-1");
        assert_eq!(dts[3]["spec"]["includes"], json!(["bdt-0-m1"]));
        assert_eq!(
            input_topics(0, &p),
            [
                "bench/in/0/0",
                "bench/in/0/1",
                "bench/in/0/2",
                "bench/in/0/3"
            ]
        );
    }

    #[test]
    fn ops_pad_every_expression() {
        let p: Profile = "depth=1,ops=3,compose_depth=1".parse().unwrap();
        let res = resources(1, "broker", "data", &p);
        assert_eq!(
            res[0].1["spec"]["properties"][1]["source"]["expression"],
            "{{raw0}} + 1 * 1 * 1"
        );
        assert_eq!(
            res[1].1["spec"]["properties"][1]["source"]["expression"],
            "{{in0}} + 1 * 1 * 1"
        );
    }
}

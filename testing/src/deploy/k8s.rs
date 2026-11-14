//! Deployment on Kubernetes through the DSDDT operator.
//!
//! This runs inside the cluster (see `launcher`), so the Services created by
//! the operator are reached directly, through the ClusterIPs reported by a
//! watch on the namespace's Services. Every run gets a fresh namespace that is
//! deleted afterwards.
//!
//! Sources do not read from the operator's broker: every namespace gets its
//! own bare mosquitto (anonymous, no persistence), where the harness publishes.

use std::collections::HashMap;
use std::path::PathBuf;
use std::process::Stdio;
use std::time::{Duration, Instant};

use anyhow::{Context, Result, bail};
use tokio::io::{AsyncBufReadExt, BufReader};
use tokio::process::{Child, Command};
use tokio::sync::{Mutex, mpsc, watch};
use tokio::task::JoinHandle;

use super::{BROKER_PORT, CpuReading, DT_PORT, Endpoints, ServiceAddresses, monolith};
use crate::engine::run_checked;
use crate::profile::Profile;
use crate::report::RunMetrics;
use crate::stats::describe;
use crate::{Architecture, GlobalOpts, manifests};

const GROUP: &str = "dsddt.unibo-dslab-projects.github.io";
/// One line per watch event: `<name> <status of the Available condition>`.
const AVAILABLE_JSONPATH: &str =
    r#"jsonpath={.metadata.name}{" "}{.status.conditions[?(@.type=="Available")].status}{"\n"}"#;
/// One line per watch event: `<Service name> <ClusterIP>`.
const CLUSTER_IP_JSONPATH: &str = r#"jsonpath={.metadata.name}{" "}{.spec.clusterIP}{"\n"}"#;

pub fn kubectl() -> Command {
    let mut cmd = Command::new("kubectl");
    cmd.kill_on_drop(true);
    cmd
}

pub struct K8s {
    n: usize,
    /// Sources and DigitalTwins the control plane must report Available.
    resources: usize,
    monolith: Option<MonolithEndpoints>,
    pub namespace: String,
    manifest: PathBuf,
    broker_manifest: PathBuf,
    external_broker_service: String,
    cluster_domain: String,
    operator_namespace: String,
    watch: Mutex<Option<AvailabilityWatch>>,
    services: std::sync::Mutex<Option<ServiceWatch>>,
}

/// The ports the monolith serves its DTs on, when that is what is deployed.
struct MonolithEndpoints {
    ports: Vec<u16>,
}

impl K8s {
    pub fn prepare(opts: &GlobalOpts, n: usize, profile: Profile) -> Result<Self> {
        let monolith = if opts.architecture == Architecture::Monolith {
            monolith::check_ports(opts, n)?;
            Some(MonolithEndpoints {
                ports: (0..n).map(|i| monolith::dt_port(opts, i)).collect(),
            })
        } else {
            None
        };
        let dir = std::path::absolute(opts.work_dir.join("deploy").join(format!(
            "k8s-{}dts-{n}{}",
            if monolith.is_some() { "monolith-" } else { "" },
            if profile.is_default() {
                String::new()
            } else {
                format!("-{}", profile.slug())
            }
        )))?;
        std::fs::create_dir_all(&dir)?;
        let manifest = dir.join("resources.yaml");
        if monolith.is_some() {
            let resources = monolith_manifest_json(opts, n, &profile);
            std::fs::write(&manifest, serde_json::to_vec_pretty(&resources)?)?;
        } else {
            manifests::write_multi(
                &manifest,
                n,
                &opts.external_broker_service,
                &opts.measure,
                &profile,
            )?;
        }
        let broker_manifest = dir.join("broker.json");
        let broker =
            broker_manifest_json(&opts.external_broker_service, &opts.external_broker_image);
        std::fs::write(&broker_manifest, serde_json::to_vec_pretty(&broker)?)?;
        Ok(K8s {
            n,
            resources: n * (profile.sources_per_group() + profile.twins_per_group()),
            monolith,
            namespace: format!("dsddt-bench-{n}"),
            manifest,
            broker_manifest,
            external_broker_service: opts.external_broker_service.clone(),
            cluster_domain: opts.cluster_domain.clone(),
            operator_namespace: opts.operator_namespace.clone(),
            watch: Mutex::new(None),
            services: std::sync::Mutex::new(None),
        })
    }

    fn service_host(&self, service: &str) -> String {
        format!("{service}.{}.svc.{}", self.namespace, self.cluster_domain)
    }

    pub fn endpoints(&self) -> Endpoints {
        Endpoints {
            broker: (
                self.service_host(&self.external_broker_service),
                BROKER_PORT,
            ),
            dts: match &self.monolith {
                // One Service, one port per DT.
                Some(m) => m
                    .ports
                    .iter()
                    .map(|p| (monolith::NAME.to_string(), *p))
                    .collect(),
                None => (0..self.n)
                    .map(|i| (manifests::dt_name(i), DT_PORT))
                    .collect(),
            },
            addresses: Some(
                self.services
                    .lock()
                    .unwrap()
                    .as_ref()
                    .expect("setup() starts the Service watch")
                    .addresses
                    .clone(),
            ),
        }
    }

    /// Creates the namespace and waits for the mosquitto the Sources read
    /// from: it is test infrastructure, so it is not part of the measurements.
    pub async fn setup(&self) -> Result<()> {
        run_checked(kubectl().args(["create", "namespace", &self.namespace])).await?;
        *self.services.lock().unwrap() = Some(ServiceWatch::start(&self.namespace)?);
        run_checked(
            kubectl()
                .args(["apply", "-n", &self.namespace, "-f"])
                .arg(&self.broker_manifest),
        )
        .await?;
        run_checked(kubectl().args([
            "rollout",
            "status",
            &format!("deployment/{}", self.external_broker_service),
            "-n",
            &self.namespace,
            "--timeout=5m",
        ]))
        .await
        .context("waiting for the benchmark broker")?;
        Ok(())
    }

    pub async fn up(&self) -> Result<()> {
        // The monolith has no resources with a status to watch.
        if self.monolith.is_none() {
            *self.watch.lock().await = Some(AvailabilityWatch::start(&self.namespace)?);
        }
        run_checked(
            kubectl()
                .args(["apply", "-n", &self.namespace, "-f"])
                .arg(&self.manifest),
        )
        .await?;
        Ok(())
    }

    pub async fn down(&self) -> Result<()> {
        *self.watch.lock().await = None;
        *self.services.lock().unwrap() = None;
        run_checked(kubectl().args([
            "delete",
            "namespace",
            &self.namespace,
            "--ignore-not-found",
            "--wait=true",
            "--timeout=10m",
        ]))
        .await?;
        Ok(())
    }

    /// One memory sample (working set, from the metrics API) of every pod in
    /// the namespace and of the operator's pods (prefixed with `operator:`).
    /// The metrics API refreshes every ~15s, so consecutive samples may repeat.
    pub async fn memory(&self) -> Result<Vec<(String, f64)>> {
        let mut samples = pod_memory(&self.namespace, "").await?;
        // The monolith has no operator.
        if self.monolith.is_none() {
            samples.extend(pod_memory(&self.operator_namespace, "operator:").await?);
        }
        Ok(samples)
    }

    /// Cumulative CPU time of every container in the namespace and of the operator's
    /// (prefixed with `operator:`, as in [`Self::memory`]), from every node's kubelet
    /// Summary API (`usageCoreNanoSeconds`, with the time the kubelet last refreshed it).
    pub async fn cpu(&self) -> Result<Vec<(String, CpuReading)>> {
        let out = run_checked(kubectl().args([
            "get",
            "nodes",
            "-o",
            "jsonpath={.items[*].metadata.name}",
        ]))
        .await?;
        let nodes: Vec<String> = String::from_utf8_lossy(&out.stdout)
            .split_whitespace()
            .map(str::to_string)
            .collect();
        let summaries = futures_util::future::join_all(nodes.iter().map(|node| async move {
            let path = format!("/api/v1/nodes/{node}/proxy/stats/summary");
            let out = run_checked(kubectl().args(["get", "--raw", &path]))
                .await
                .with_context(|| format!("Summary API of node {node}"))?;
            Ok::<_, anyhow::Error>(serde_json::from_slice::<serde_json::Value>(&out.stdout)?)
        }))
        .await;
        let mut namespaces = vec![(self.namespace.as_str(), "")];
        // The monolith has no operator.
        if self.monolith.is_none() {
            namespaces.push((self.operator_namespace.as_str(), "operator:"));
        }
        let mut readings = Vec::new();
        for summary in summaries {
            readings.extend(summary_cpu(&summary?, &namespaces)?);
        }
        Ok(readings)
    }

    /// Waits until every Source and DigitalTwin reports `Available=True` and
    /// returns how long each kind took since `t0`.
    pub async fn control_plane(&self, t0: Instant, timeout: Duration) -> Result<RunMetrics> {
        if self.monolith.is_some() {
            return Ok(Vec::new());
        }
        let mut guard = self.watch.lock().await;
        let watch = guard.as_mut().context("control plane watch not started")?;
        let deadline = tokio::time::Instant::from(t0 + timeout);

        let mut available: HashMap<(Kind, String), f64> = HashMap::new();
        while available.len() < self.resources {
            match tokio::time::timeout_at(deadline, watch.events.recv()).await {
                Ok(Some((kind, name, at))) => {
                    available
                        .entry((kind, name))
                        .or_insert((at - t0).as_secs_f64());
                }
                Ok(None) => bail!("control plane watch ended unexpectedly"),
                Err(_) => bail!(
                    "{}/{} resources not Available within {}s",
                    self.resources - available.len(),
                    self.resources,
                    timeout.as_secs()
                ),
            }
        }
        *guard = None;

        let of = |k: Kind| -> Vec<f64> {
            available
                .iter()
                .filter(|((kind, _), _)| *kind == k)
                .map(|(_, t)| *t)
                .collect()
        };
        let mut dts = of(Kind::DigitalTwin);
        let sources = of(Kind::Source);
        let max = |xs: &[f64]| xs.iter().copied().fold(0.0, f64::max);
        let mut metrics = vec![
            ("cp_available_s".to_string(), max(&dts).max(max(&sources))),
            ("cp_dt_available_max_s".to_string(), max(&dts)),
            ("cp_source_available_max_s".to_string(), max(&sources)),
        ];
        if dts.len() > 1 {
            describe("cp_dt_available_s", &mut dts, &mut metrics);
        }
        Ok(metrics)
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
enum Kind {
    Source,
    DigitalTwin,
}

/// `kubectl get --watch` on Sources and DigitalTwins, reporting the first
/// time each resource is seen with `Available=True`.
struct AvailabilityWatch {
    events: mpsc::UnboundedReceiver<(Kind, String, Instant)>,
    // Killed on drop.
    _children: Vec<Child>,
    tasks: Vec<JoinHandle<()>>,
}

impl AvailabilityWatch {
    fn start(namespace: &str) -> Result<Self> {
        let (tx, events) = mpsc::unbounded_channel();
        let mut children = Vec::new();
        let mut tasks = Vec::new();
        for (kind, resource) in [
            (Kind::Source, "sources"),
            (Kind::DigitalTwin, "digitaltwins"),
        ] {
            let mut child = kubectl()
                .args(["get", &format!("{resource}.{GROUP}"), "-n", namespace])
                .args(["--watch", "-o", AVAILABLE_JSONPATH])
                .stdout(Stdio::piped())
                .stderr(Stdio::null())
                .spawn()
                .context("starting kubectl watch")?;
            let stdout = child.stdout.take().context("kubectl watch has no stdout")?;
            let tx = tx.clone();
            tasks.push(tokio::spawn(async move {
                let mut lines = BufReader::new(stdout).lines();
                while let Ok(Some(line)) = lines.next_line().await {
                    let at = Instant::now();
                    if let Some((name, status)) = line.split_once(' ')
                        && status.trim() == "True"
                    {
                        let _ = tx.send((kind, name.to_string(), at));
                    }
                }
            }));
            children.push(child);
        }
        Ok(AvailabilityWatch {
            events,
            _children: children,
            tasks,
        })
    }
}

impl Drop for AvailabilityWatch {
    fn drop(&mut self) {
        for t in &self.tasks {
            t.abort();
        }
    }
}

/// `kubectl get services --watch`, publishing every Service's ClusterIP as soon
/// as it is assigned.
struct ServiceWatch {
    addresses: ServiceAddresses,
    // Killed on drop.
    _child: Child,
    task: JoinHandle<()>,
}

impl ServiceWatch {
    fn start(namespace: &str) -> Result<Self> {
        let mut child = kubectl()
            .args(["get", "services", "-n", namespace])
            .args(["--watch", "-o", CLUSTER_IP_JSONPATH])
            .stdout(Stdio::piped())
            .stderr(Stdio::null())
            .spawn()
            .context("starting kubectl watch on Services")?;
        let stdout = child.stdout.take().context("kubectl watch has no stdout")?;
        let (tx, addresses) = watch::channel(HashMap::new());
        let task = tokio::spawn(async move {
            let mut lines = BufReader::new(stdout).lines();
            while let Ok(Some(line)) = lines.next_line().await {
                let Some((name, ip)) = line.split_once(' ') else {
                    continue;
                };
                let ip = ip.trim();
                // Headless Services have no ClusterIP to connect to.
                if ip.is_empty() || ip == "None" {
                    continue;
                }
                tx.send_modify(|m| {
                    m.insert(name.to_string(), ip.to_string());
                });
            }
        });
        Ok(ServiceWatch {
            addresses,
            _child: child,
            task,
        })
    }
}

impl Drop for ServiceWatch {
    fn drop(&mut self) {
        self.task.abort();
    }
}

/// Deployment and Service of a mosquitto accepting anonymous clients. The
/// image ships `/mosquitto-no-auth.conf` (listener 1883, anonymous allowed).
fn broker_manifest_json(name: &str, image: &str) -> serde_json::Value {
    let labels = serde_json::json!({ "app": name });
    serde_json::json!({
        "apiVersion": "v1",
        "kind": "List",
        "items": [
            {
                "apiVersion": "apps/v1",
                "kind": "Deployment",
                "metadata": { "name": name, "labels": labels },
                "spec": {
                    "replicas": 1,
                    "selector": { "matchLabels": labels },
                    "template": {
                        "metadata": { "labels": labels },
                        "spec": {
                            "containers": [{
                                "name": "mosquitto",
                                "image": image,
                                "command": ["mosquitto", "-c", "/mosquitto-no-auth.conf"],
                                "ports": [{ "name": "mqtt", "containerPort": BROKER_PORT }],
                                "readinessProbe": {
                                    "tcpSocket": { "port": BROKER_PORT },
                                    "periodSeconds": 1
                                }
                            }]
                        }
                    }
                }
            },
            {
                "apiVersion": "v1",
                "kind": "Service",
                "metadata": { "name": name, "labels": labels },
                "spec": {
                    "selector": labels,
                    "ports": [{ "name": "mqtt", "port": BROKER_PORT, "targetPort": BROKER_PORT }]
                }
            }
        ]
    })
}

/// Deployment and Service of the monolith; the Service exposes the port of every DT.
fn monolith_manifest_json(opts: &GlobalOpts, n: usize, profile: &Profile) -> serde_json::Value {
    let name = monolith::NAME;
    let labels = serde_json::json!({ "app": name });
    let env: Vec<_> = monolith::environment(opts, n, &opts.external_broker_service, profile)
        .into_iter()
        .map(|(k, v)| serde_json::json!({ "name": k, "value": v }))
        .collect();
    let ports: Vec<_> = (0..n)
        .map(|i| monolith::dt_port(opts, i))
        .map(|p| serde_json::json!({ "name": format!("p{p}"), "port": p, "targetPort": p }))
        .collect();
    serde_json::json!({
        "apiVersion": "v1",
        "kind": "List",
        "items": [
            {
                "apiVersion": "apps/v1",
                "kind": "Deployment",
                "metadata": { "name": name, "labels": labels },
                "spec": {
                    "replicas": 1,
                    "selector": { "matchLabels": labels },
                    "template": {
                        "metadata": { "labels": labels },
                        "spec": {
                            "containers": [{
                                "name": name,
                                "image": opts.monolith_image,
                                "imagePullPolicy": "IfNotPresent",
                                "env": env,
                            }]
                        }
                    }
                }
            },
            {
                "apiVersion": "v1",
                "kind": "Service",
                "metadata": { "name": name, "labels": labels },
                "spec": { "selector": labels, "ports": ports }
            }
        ]
    })
}

async fn pod_memory(namespace: &str, prefix: &str) -> Result<Vec<(String, f64)>> {
    let path = format!("/apis/metrics.k8s.io/v1beta1/namespaces/{namespace}/pods");
    let out = run_checked(kubectl().args(["get", "--raw", &path])).await?;
    let json: serde_json::Value = serde_json::from_slice(&out.stdout)?;
    let mut samples = Vec::new();
    for pod in json["items"].as_array().into_iter().flatten() {
        let pod_name = pod["metadata"]["name"].as_str().unwrap_or("?");
        for c in pod["containers"].as_array().into_iter().flatten() {
            let Some(mem) = c["usage"]["memory"].as_str() else {
                continue;
            };
            let bytes = parse_quantity(mem).with_context(|| format!("parsing {mem:?}"))?;
            let container = c["name"].as_str().unwrap_or("?");
            samples.push((format!("{prefix}{pod_name}/{container}"), bytes));
        }
    }
    Ok(samples)
}

/// The CPU readings of a kubelet Summary for the containers of `namespaces`, given as
/// `(namespace, name prefix)`, named `<prefix><pod>/<container>`.
fn summary_cpu(
    summary: &serde_json::Value,
    namespaces: &[(&str, &str)],
) -> Result<Vec<(String, CpuReading)>> {
    let mut readings = Vec::new();
    for pod in summary["pods"].as_array().into_iter().flatten() {
        let pod_ref = &pod["podRef"];
        let Some((_, prefix)) = namespaces
            .iter()
            .find(|(ns, _)| pod_ref["namespace"].as_str() == Some(ns))
        else {
            continue;
        };
        let pod_name = pod_ref["name"].as_str().unwrap_or("?");
        for c in pod["containers"].as_array().into_iter().flatten() {
            // A container that just started may have no CPU stats yet.
            let Some(ns) = c["cpu"]["usageCoreNanoSeconds"].as_f64() else {
                continue;
            };
            let at = match c["cpu"]["time"].as_str() {
                Some(t) => Some(parse_rfc3339(t).with_context(|| format!("parsing time {t:?}"))?),
                None => None,
            };
            let container = c["name"].as_str().unwrap_or("?");
            readings.push((
                format!("{prefix}{pod_name}/{container}"),
                CpuReading {
                    seconds: ns / 1e9,
                    at,
                },
            ));
        }
    }
    Ok(readings)
}

/// Unix seconds of an RFC 3339 timestamp (`2026-11-14T11:15:33.123456Z`, or with a
/// `+hh:mm`/`-hh:mm` offset), as the kubelet prints them.
fn parse_rfc3339(s: &str) -> Result<f64> {
    let (date, time) = s.split_once(['T', 't']).context("no 'T'")?;
    let mut d = date.splitn(3, '-').map(str::parse::<i64>);
    let (Some(Ok(year)), Some(Ok(month)), Some(Ok(day))) = (d.next(), d.next(), d.next()) else {
        bail!("invalid date {date:?}");
    };
    let (clock, offset) = if let Some(c) = time.strip_suffix(['Z', 'z']) {
        (c, 0)
    } else {
        let at = time.rfind(['+', '-']).context("no time zone")?;
        let (c, tz) = time.split_at(at);
        let sign = if tz.starts_with('-') { -1 } else { 1 };
        let (h, m) = tz[1..].split_once(':').context("invalid offset")?;
        (
            c,
            sign * (h.parse::<i64>()? * 3600 + m.parse::<i64>()? * 60),
        )
    };
    let mut t = clock.splitn(3, ':');
    let (Some(h), Some(m), Some(sec)) = (t.next(), t.next(), t.next()) else {
        bail!("invalid time {clock:?}");
    };
    // Days since 1970-01-01 of a proleptic Gregorian date (Howard Hinnant's algorithm).
    let y = if month <= 2 { year - 1 } else { year };
    let era = y.div_euclid(400);
    let yoe = y - era * 400;
    let mp = (month + 9) % 12;
    let doy = (153 * mp + 2) / 5 + day - 1;
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    let days = era * 146097 + doe - 719468;
    let whole = days * 86400 + h.parse::<i64>()? * 3600 + m.parse::<i64>()? * 60 - offset;
    Ok(whole as f64 + sec.parse::<f64>()?)
}

/// Parses a Kubernetes resource quantity (`123456Ki`, `12M`, `1e3`, ...).
fn parse_quantity(s: &str) -> Result<f64> {
    let split = s
        .find(|c: char| !(c.is_ascii_digit() || matches!(c, '.' | '-' | '+')))
        .unwrap_or(s.len());
    let (num, suffix) = s.split_at(split);
    let value: f64 = num.parse()?;
    let mult = match suffix {
        "" => 1.0,
        "n" => 1e-9,
        "u" => 1e-6,
        "m" => 1e-3,
        "k" => 1e3,
        "M" => 1e6,
        "G" => 1e9,
        "T" => 1e12,
        "P" => 1e15,
        "E" => 1e18,
        "Ki" => 1024f64,
        "Mi" => 1024f64.powi(2),
        "Gi" => 1024f64.powi(3),
        "Ti" => 1024f64.powi(4),
        "Pi" => 1024f64.powi(5),
        "Ei" => 1024f64.powi(6),
        // A decimal exponent (`2e3`, `1E-2`); a bare `E` is the exa suffix above.
        s if s.len() > 1 && s.starts_with(['e', 'E']) => 10f64.powi(s[1..].parse()?),
        other => bail!("unknown quantity suffix {other:?}"),
    };
    Ok(value * mult)
}

#[cfg(test)]
mod tests {
    use super::*;
    use clap::Parser;

    #[derive(Parser)]
    struct T {
        #[command(flatten)]
        g: GlobalOpts,
    }

    #[test]
    fn monolith_service_exposes_every_dt() {
        let opts = T::parse_from(["t", "--architecture", "monolith"]).g;
        let m = monolith_manifest_json(&opts, 2, &Profile::default());
        let ports = &m["items"][1]["spec"]["ports"];
        assert_eq!(ports.as_array().unwrap().len(), 2);
        assert_eq!(ports[1]["port"], 20001);
        let env = &m["items"][0]["spec"]["template"]["spec"]["containers"][0]["env"];
        assert!(
            env.as_array()
                .unwrap()
                .iter()
                .any(|e| e["name"] == "MONOLITH_DTS" && e["value"] == "2")
        );
    }

    #[test]
    fn timestamps() {
        assert_eq!(parse_rfc3339("1970-01-01T00:00:00Z").unwrap(), 0.0);
        assert_eq!(parse_rfc3339("2026-11-14T11:15:33Z").unwrap(), 1794654933.0);
        assert_eq!(
            parse_rfc3339("2026-11-14T11:15:33.25Z").unwrap(),
            1794654933.25
        );
        assert_eq!(
            parse_rfc3339("2026-11-14T12:15:33+01:00").unwrap(),
            1794654933.0
        );
        assert_eq!(parse_rfc3339("2024-02-29T00:00:00Z").unwrap(), 1709164800.0);
        assert!(parse_rfc3339("yesterday").is_err());
    }

    #[test]
    fn summary_readings() {
        let summary = serde_json::json!({
            "node": { "nodeName": "n1" },
            "pods": [
                {
                    "podRef": { "name": "bdt-0-abc", "namespace": "dsddt-bench-1" },
                    "containers": [
                        { "name": "digitaltwin", "cpu": { "time": "1970-01-01T00:00:10Z", "usageCoreNanoSeconds": 1500000000u64 } },
                        { "name": "starting", "cpu": { "time": "1970-01-01T00:00:10Z" } }
                    ]
                },
                {
                    "podRef": { "name": "k8s-vernemq-xyz", "namespace": "k8s-system" },
                    "containers": [{ "name": "vernemq", "cpu": { "usageCoreNanoSeconds": 2000000000u64 } }]
                },
                {
                    "podRef": { "name": "coredns-1", "namespace": "kube-system" },
                    "containers": [{ "name": "coredns", "cpu": { "usageCoreNanoSeconds": 1u64 } }]
                }
            ]
        });
        let r = summary_cpu(
            &summary,
            &[("dsddt-bench-1", ""), ("k8s-system", "operator:")],
        )
        .unwrap();
        assert_eq!(
            r,
            vec![
                (
                    "bdt-0-abc/digitaltwin".to_string(),
                    CpuReading {
                        seconds: 1.5,
                        at: Some(10.0)
                    }
                ),
                (
                    "operator:k8s-vernemq-xyz/vernemq".to_string(),
                    CpuReading {
                        seconds: 2.0,
                        at: None
                    }
                ),
            ]
        );
    }

    #[test]
    fn quantities() {
        assert_eq!(parse_quantity("2048Ki").unwrap(), 2048.0 * 1024.0);
        assert_eq!(parse_quantity("3Mi").unwrap(), 3.0 * 1024.0 * 1024.0);
        assert_eq!(parse_quantity("5M").unwrap(), 5e6);
        assert_eq!(parse_quantity("1234").unwrap(), 1234.0);
        assert_eq!(parse_quantity("2e3").unwrap(), 2000.0);
        assert!(parse_quantity("1Xi").is_err());
        assert_eq!(parse_quantity("1E").unwrap(), 1e18);
        assert_eq!(parse_quantity("2P").unwrap(), 2e15);
        assert_eq!(parse_quantity("1Pi").unwrap(), 1024f64.powi(5));
        assert_eq!(parse_quantity("1Ei").unwrap(), 1024f64.powi(6));
        assert_eq!(parse_quantity("1E2").unwrap(), 100.0);
        assert_eq!(parse_quantity("1500n").unwrap(), 1500e-9);
        assert_eq!(parse_quantity("+3k").unwrap(), 3e3);
    }
}

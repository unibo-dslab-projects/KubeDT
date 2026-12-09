//! Deployment on Kubernetes through the KubeDT operator.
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

use super::{BROKER_PORT, DT_PORT, Endpoints, NodeCpu, ServiceAddresses, monolith};
use crate::engine::run_checked;
use crate::node_agent::{self, NodeReading};
use crate::profile::Profile;
use crate::report::RunMetrics;
use crate::stats::describe;
use crate::{Architecture, GlobalOpts, manifests};

const GROUP: &str = "kubedt.unibo-dslab-projects.github.io";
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
    /// Where the CPU reader DaemonSet runs (the harness's namespace).
    agent_namespace: String,
    /// Copied from the harness's namespace into the benchmark one (`--image-pull-secret`).
    image_pull_secret: Option<String>,
    /// The cordoned nodes the harness may run on (none if not pinned).
    pub harness_nodes: Vec<String>,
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
            namespace: format!("kubedt-bench-{n}"),
            manifest,
            broker_manifest,
            external_broker_service: opts.external_broker_service.clone(),
            cluster_domain: opts.cluster_domain.clone(),
            operator_namespace: opts.operator_namespace.clone(),
            agent_namespace: opts.agent_namespace.clone(),
            image_pull_secret: opts.image_pull_secret.clone(),
            harness_nodes: opts.harness_nodes.clone(),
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
        if let Some(secret) = &self.image_pull_secret {
            copy_secret(secret, &self.agent_namespace, &self.namespace)
                .await
                .with_context(|| format!("copying the image pull secret {secret}"))?;
        }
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

    /// Cumulative CPU seconds of every container in the namespace and of the operator's
    /// (prefixed with `operator:`, as in [`Self::memory`]): their cgroup `cpu.stat`,
    /// read live on every node by the CPU reader DaemonSet ([`node_agent`]).
    pub async fn cpu(&self) -> Result<Vec<(String, f64)>> {
        let mut namespaces = vec![(self.namespace.as_str(), "")];
        // The monolith has no operator.
        if self.monolith.is_none() {
            namespaces.push((self.operator_namespace.as_str(), "operator:"));
        }
        let (readings, containers) =
            tokio::try_join!(node_readings(&self.agent_namespace), async {
                let mut all = Vec::new();
                for (ns, prefix) in &namespaces {
                    all.extend(container_ids(ns, prefix).await?);
                }
                Ok::<_, anyhow::Error>(all)
            })?;
        Ok(match_cgroups(&readings, &containers))
    }

    /// Busy CPU time of every node, from its `/proc/stat` (read by the DaemonSet).
    pub async fn node_cpu(&self) -> Result<Vec<NodeCpu>> {
        Ok(node_readings(&self.agent_namespace)
            .await?
            .into_iter()
            .map(|r| r.node)
            .collect())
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
                            }],
                            "imagePullSecrets": opts
                                .image_pull_secret
                                .iter()
                                .map(|s| serde_json::json!({ "name": s }))
                                .collect::<Vec<_>>(),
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

/// Copies the Secret `name` from namespace `from` to namespace `to`: its type and data
/// only, so it is created afresh.
async fn copy_secret(name: &str, from: &str, to: &str) -> Result<()> {
    let out = run_checked(kubectl().args(["get", "secret", name, "-n", from, "-o", "json"])).await?;
    let secret: serde_json::Value = serde_json::from_slice(&out.stdout)?;
    crate::launcher::apply(&secret_copy(&secret, name, to)).await
}

fn secret_copy(secret: &serde_json::Value, name: &str, namespace: &str) -> serde_json::Value {
    serde_json::json!({
        "apiVersion": "v1",
        "kind": "Secret",
        "metadata": { "name": name, "namespace": namespace },
        "type": secret["type"],
        "data": secret["data"],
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

/// A reading of every node, from the CPU reader DaemonSet's pods.
async fn node_readings(agent_namespace: &str) -> Result<Vec<NodeReading>> {
    let out = run_checked(kubectl().args([
        "get",
        "pods",
        "-n",
        agent_namespace,
        "-l",
        &format!("app={}", node_agent::DAEMONSET),
        "--field-selector=status.phase=Running",
        "-o",
        "jsonpath={.items[*].metadata.name}",
    ]))
    .await?;
    let pods: Vec<String> = String::from_utf8_lossy(&out.stdout)
        .split_whitespace()
        .map(str::to_string)
        .collect();
    if pods.is_empty() {
        bail!(
            "no CPU reader pods ({}/{}) running",
            agent_namespace,
            node_agent::DAEMONSET
        );
    }
    futures_util::future::join_all(pods.iter().map(|pod| async move {
        let out = run_checked(kubectl().args([
            "exec",
            "-n",
            agent_namespace,
            pod,
            "--",
            "/usr/local/bin/kubedt_testing",
            "cpu-read",
        ]))
        .await
        .with_context(|| format!("reading CPU through {pod}"))?;
        serde_json::from_slice::<NodeReading>(&out.stdout)
            .with_context(|| format!("parsing the CPU reading of {pod}"))
    }))
    .await
    .into_iter()
    .collect()
}

/// `(name, container ID)` of every running container of `namespace`, named
/// `<prefix><pod>/<container>`.
async fn container_ids(namespace: &str, prefix: &str) -> Result<Vec<(String, String)>> {
    let out = run_checked(kubectl().args(["get", "pods", "-n", namespace, "-o", "json"])).await?;
    let json: serde_json::Value = serde_json::from_slice(&out.stdout)?;
    Ok(pod_container_ids(&json, prefix))
}

fn pod_container_ids(pods: &serde_json::Value, prefix: &str) -> Vec<(String, String)> {
    let mut ids = Vec::new();
    for pod in pods["items"].as_array().into_iter().flatten() {
        let pod_name = pod["metadata"]["name"].as_str().unwrap_or("?");
        for c in pod["status"]["containerStatuses"]
            .as_array()
            .into_iter()
            .flatten()
        {
            // `containerd://<id>`; empty until the container is created.
            let Some(id) = c["containerID"]
                .as_str()
                .and_then(|id| id.split("://").nth(1))
            else {
                continue;
            };
            let name = c["name"].as_str().unwrap_or("?");
            ids.push((format!("{prefix}{pod_name}/{name}"), id.to_string()));
        }
    }
    ids
}

/// The CPU seconds of each container, from the cgroup named after its ID. A container
/// with no cgroup (just stopped, or not started yet) is left out.
fn match_cgroups(readings: &[NodeReading], containers: &[(String, String)]) -> Vec<(String, f64)> {
    let by_id: HashMap<&str, f64> = readings
        .iter()
        .flat_map(|r| &r.cgroups)
        .filter_map(|(path, seconds)| Some((node_agent::container_id(path)?, *seconds)))
        .collect();
    containers
        .iter()
        .filter_map(|(name, id)| Some((name.clone(), *by_id.get(id.as_str())?)))
        .collect()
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
    fn monolith_pulls_with_the_secret() {
        let pull_secrets = |args: &[&str]| {
            let opts = T::parse_from(args).g;
            monolith_manifest_json(&opts, 1, &Profile::default())["items"][0]["spec"]["template"]
                ["spec"]["imagePullSecrets"]
                .clone()
        };
        assert_eq!(pull_secrets(&["t"]), serde_json::json!([]));
        assert_eq!(
            pull_secrets(&["t", "--image-pull-secret", "ghcr-pull"]),
            serde_json::json!([{ "name": "ghcr-pull" }])
        );
        let secret = serde_json::json!({
            "metadata": { "name": "ghcr-pull", "namespace": "kubedt-bench", "uid": "1", "resourceVersion": "2" },
            "type": "kubernetes.io/dockerconfigjson",
            "data": { ".dockerconfigjson": "e30=" }
        });
        assert_eq!(
            secret_copy(&secret, "ghcr-pull", "kubedt-bench-1"),
            serde_json::json!({
                "apiVersion": "v1",
                "kind": "Secret",
                "metadata": { "name": "ghcr-pull", "namespace": "kubedt-bench-1" },
                "type": "kubernetes.io/dockerconfigjson",
                "data": { ".dockerconfigjson": "e30=" }
            })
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

    #[test]
    fn cgroups_matched_by_container_id() {
        let (a, b) = ("a".repeat(64), "b".repeat(64));
        let pods = serde_json::json!({ "items": [{
            "metadata": { "name": "bdt-0-x" },
            "status": { "containerStatuses": [
                { "name": "digitaltwin", "containerID": format!("containerd://{a}") },
                { "name": "waiting" },
                { "name": "gone", "containerID": format!("containerd://{b}") }
            ] }
        }] });
        let ids = pod_container_ids(&pods, "");
        assert_eq!(ids.len(), 2);
        let reading = NodeReading {
            node: NodeCpu {
                node: "n1".into(),
                busy_s: 0.0,
                cores: 1.0,
                at: 0.0,
            },
            cgroups: [
                (format!("kubepods.slice/p/cri-containerd-{a}.scope"), 2.5),
                ("kubepods.slice/p".to_string(), 9.0),
            ]
            .into(),
        };
        assert_eq!(
            match_cgroups(&[reading], &ids),
            vec![("bdt-0-x/digitaltwin".to_string(), 2.5)]
        );
    }
}

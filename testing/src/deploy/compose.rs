//! A deployment of `n` identical Digital Twins rendered by `dtc` and run with
//! `<engine> compose`.
//!
//! As on k8s, Sources do not read from the broker `dtc` deploys for DSDDT: the
//! harness adds its own bare mosquitto (anonymous, no persistence) to the
//! compose file and publishes there.

use std::collections::BTreeSet;
use std::net::TcpListener;
use std::path::PathBuf;
use std::time::{Duration, Instant};

use anyhow::{Context, Result, bail};
use rumqttc::{AsyncClient, Event, MqttOptions, Packet};
use serde_yaml::Value;

use super::{CpuReading, Endpoints, monolith};
use crate::bench::Context as BenchContext;
use crate::engine::run_checked;
use crate::profile::Profile;
use crate::{Architecture, Engine, GlobalOpts, dtc, manifests};

pub struct Compose {
    pub project: String,
    pub compose_file: PathBuf,
    /// Host port of the Digital Twin with index `i`.
    dt_ports: Vec<u16>,
    external_broker_service: String,
    external_broker_host_port: u16,
    engine: Engine,
    /// `up` and the flags it is always run with.
    up: Vec<&'static str>,
}

impl Compose {
    /// Generates the CRDs, renders them with `dtc`, adds the broker the Sources
    /// read from and publishes on the host the ports the harness needs: the
    /// broker's and one per Digital Twin.
    pub async fn prepare(ctx: &BenchContext, n: usize, profile: Profile) -> Result<Self> {
        let opts = &ctx.opts;
        if opts.architecture == Architecture::Monolith {
            return Self::prepare_monolith(opts, n, &profile).await;
        }
        let dtc_bin = ctx
            .dtc
            .as_ref()
            .context("dtc is required by the compose provider")?;

        let dir = std::path::absolute(
            opts.work_dir
                .join("deploy")
                .join(deploy_dir_name("dts", n, &profile)),
        )?;
        let manifests_dir = dir.join("manifests");
        manifests::write(
            &manifests_dir,
            n,
            &opts.external_broker_service,
            &opts.measure,
            &profile,
        )?;
        let rendered = dtc::render(dtc_bin, &manifests_dir).await?;

        let raw = std::fs::read_to_string(&rendered)?;
        let (mut compose, dt_ports) = publish_ports(&raw, opts, n)
            .with_context(|| format!("post-processing {}", rendered.display()))?;
        add_broker(&mut compose, opts)?;
        environment_as_lists(&mut compose)?;
        let compose_file = dir.join("compose.yaml");
        std::fs::write(&compose_file, serde_yaml::to_string(&compose)?)?;

        let mut up = vec!["up", "-d", "--no-build"];
        // Images are pulled before the first run, so a pull never counts in the
        // deploy time. Compose v1 has no `--pull`, but it only pulls missing images.
        if opts.engine.compose_supports_pull().await {
            up.extend(["--pull", "never"]);
        }

        Ok(Compose {
            project: format!("dsddt-bench-{n}"),
            compose_file,
            dt_ports,
            external_broker_service: opts.external_broker_service.clone(),
            external_broker_host_port: opts.external_broker_host_port,
            engine: opts.engine,
            up,
        })
    }

    /// The monolith and the broker the Sources read from, in a compose file of their own: the
    /// monolith publishes every DT's port on the host, like the DT containers do.
    async fn prepare_monolith(opts: &GlobalOpts, n: usize, profile: &Profile) -> Result<Self> {
        monolith::check_ports(opts, n)?;
        let last = monolith::dt_port(opts, n - 1);
        if (opts.host_port_base..=last).contains(&opts.external_broker_host_port) {
            bail!(
                "--external-broker-host-port {} overlaps the DT ports {}..={last}",
                opts.external_broker_host_port,
                opts.host_port_base
            );
        }
        let dir = std::path::absolute(
            opts.work_dir
                .join("deploy")
                .join(deploy_dir_name("monolith", n, profile)),
        )?;
        std::fs::create_dir_all(&dir)?;
        let mut compose = monolith_compose(opts, n, profile)?;
        add_broker(&mut compose, opts)?;
        let compose_file = dir.join("compose.yaml");
        std::fs::write(&compose_file, serde_yaml::to_string(&compose)?)?;

        let mut up = vec!["up", "-d", "--no-build"];
        if opts.engine.compose_supports_pull().await {
            up.extend(["--pull", "never"]);
        }
        Ok(Compose {
            project: format!("dsddt-bench-monolith-{n}"),
            compose_file,
            dt_ports: (0..n).map(|i| monolith::dt_port(opts, i)).collect(),
            external_broker_service: opts.external_broker_service.clone(),
            external_broker_host_port: opts.external_broker_host_port,
            engine: opts.engine,
            up,
        })
    }

    pub fn endpoints(&self) -> Endpoints {
        Endpoints {
            broker: ("127.0.0.1".to_string(), self.external_broker_host_port),
            dts: self
                .dt_ports
                .iter()
                .map(|p| ("127.0.0.1".to_string(), *p))
                .collect(),
            addresses: None,
        }
    }

    pub fn images(&self) -> Result<BTreeSet<String>> {
        let doc: Value = serde_yaml::from_str(&std::fs::read_to_string(&self.compose_file)?)?;
        let services = doc["services"].as_mapping().context("no services")?;
        Ok(services
            .values()
            .filter_map(|s| s["image"].as_str().map(str::to_string))
            .collect())
    }

    /// Starts the broker the Sources read from and waits until it accepts MQTT
    /// connections: it is test infrastructure, so it is not part of the
    /// measurements.
    pub async fn setup(&self) -> Result<()> {
        self.check_ports_free(
            self.dt_ports
                .iter()
                .chain([&self.external_broker_host_port]),
        )?;
        let mut args = self.up.clone();
        args.push(&self.external_broker_service);
        self.compose(&args).await?;
        wait_for_broker(
            "127.0.0.1",
            self.external_broker_host_port,
            Duration::from_secs(300),
        )
        .await
        .context("waiting for the benchmark broker")
    }

    pub async fn up(&self) -> Result<()> {
        self.check_ports_free(&self.dt_ports)?;
        self.compose(&self.up).await
    }

    pub async fn down(&self) -> Result<()> {
        self.compose(&["down", "--volumes", "--remove-orphans", "--timeout", "2"])
            .await
    }

    /// Prints the state and recent logs of every service, to explain a failed
    /// run before `down` removes them. Best effort: failures are only reported.
    pub async fn diagnose(&self) {
        self.dump("ps -a", &["ps", "-a"]).await;
        self.dump("logs", &["logs", "--no-color", "--tail", "200"])
            .await;
    }

    async fn dump(&self, what: &str, args: &[&str]) {
        eprintln!("===== {} {what} =====", self.project);
        match self
            .engine
            .compose(&self.project, &self.compose_file, args)
            .kill_on_drop(true)
            .output()
            .await
        {
            Ok(out) => eprint!(
                "{}{}",
                String::from_utf8_lossy(&out.stdout),
                String::from_utf8_lossy(&out.stderr)
            ),
            Err(e) => eprintln!("could not run compose {what}: {e}"),
        }
    }

    /// One memory sample of every container of the project.
    pub async fn memory(&self) -> Result<Vec<(String, f64)>> {
        self.engine.memory(&self.container_ids().await?).await
    }

    /// Cumulative CPU time of every running container of the project, read live.
    pub async fn cpu(&self) -> Result<Vec<(String, CpuReading)>> {
        let usage = self.engine.cpu_usage(&self.container_ids().await?).await?;
        Ok(usage
            .into_iter()
            .map(|(name, seconds)| (name, CpuReading { seconds, at: None }))
            .collect())
    }

    async fn container_ids(&self) -> Result<Vec<String>> {
        let out = run_checked(&mut self.engine.compose(
            &self.project,
            &self.compose_file,
            &["ps", "-q"],
        ))
        .await?;
        Ok(String::from_utf8_lossy(&out.stdout)
            .lines()
            .map(str::trim)
            .filter(|l| !l.is_empty())
            .map(str::to_string)
            .collect())
    }

    /// Fails early if a host port we are about to publish is already taken,
    /// otherwise a DT could silently be reached through someone else's socket.
    fn check_ports_free<'a>(&self, ports: impl IntoIterator<Item = &'a u16>) -> Result<()> {
        for &port in ports {
            TcpListener::bind(("127.0.0.1", port))
                .with_context(|| format!("host port {port} is already in use"))?;
        }
        Ok(())
    }

    async fn compose(&self, args: &[&str]) -> Result<()> {
        run_checked(&mut self.engine.compose(&self.project, &self.compose_file, args)).await?;
        Ok(())
    }
}

/// The monolith as a compose service, with the host ports of every DT mapped to the same
/// container ports (`--host-port-base` is also its `MONOLITH_PORT_BASE`).
fn monolith_compose(opts: &GlobalOpts, n: usize, profile: &Profile) -> Result<Value> {
    let first = monolith::dt_port(opts, 0);
    let last = monolith::dt_port(opts, n - 1);
    let environment: Vec<String> =
        monolith::environment(opts, n, &opts.external_broker_service, profile)
            .into_iter()
            .map(|(k, v)| format!("{k}={v}"))
            .collect();
    let svc = serde_yaml::to_value(serde_json::json!({
        "image": opts.monolith_image,
        "environment": environment,
        "ports": [format!("127.0.0.1:{first}-{last}:{first}-{last}")],
    }))?;
    let mut services = serde_yaml::Mapping::new();
    services.insert(monolith::NAME.into(), svc);
    let mut root = serde_yaml::Mapping::new();
    root.insert("services".into(), Value::Mapping(services));
    Ok(Value::Mapping(root))
}

/// Where the files of a configuration go: `<prefix>-<n>`, plus the profile for
/// anything but the default one.
fn deploy_dir_name(prefix: &str, n: usize, profile: &Profile) -> String {
    if profile.is_default() {
        format!("{prefix}-{n}")
    } else {
        format!("{prefix}-{n}-{}", profile.slug())
    }
}

/// Index of the group a compose service belongs to, if it is the measured
/// Digital Twin's container itself (`bdt-<i>-digitaltwin`). Leaves and
/// intermediate twins (`bdt-<i>-l<k>`, `bdt-<i>-m<k>`) and evaluators are not.
fn dt_index(service: &str) -> Option<usize> {
    service
        .strip_prefix("bdt-")?
        .strip_suffix("-digitaltwin")?
        .parse()
        .ok()
}

/// Publishes DT `i` on host port `--host-port-base + i`, bound to localhost.
/// Returns the DT ports by index.
fn publish_ports(raw: &str, opts: &GlobalOpts, n: usize) -> Result<(Value, Vec<u16>)> {
    let last = opts.host_port_base as usize + n - 1;
    if last > u16::MAX as usize {
        bail!(
            "--host-port-base {} is too high for {n} DTs",
            opts.host_port_base
        );
    }
    let dt_range = opts.host_port_base as usize..=last;
    if dt_range.contains(&(opts.external_broker_host_port as usize)) {
        bail!(
            "--external-broker-host-port {} overlaps the DT ports {}..={last}",
            opts.external_broker_host_port,
            opts.host_port_base
        );
    }

    let mut doc: Value = serde_yaml::from_str(raw)?;
    let root = doc
        .as_mapping_mut()
        .context("compose root is not a mapping")?;
    // The project name is given with `-p`.
    root.remove("name");
    let services = root
        .get_mut("services")
        .and_then(Value::as_mapping_mut)
        .context("compose file has no services")?;

    if services.contains_key(opts.external_broker_service.as_str()) {
        bail!(
            "dtc output already has a '{}' service: pick another --external-broker-service",
            opts.external_broker_service
        );
    }

    let mut dt_ports: Vec<Option<u16>> = vec![None; n];
    for (name, svc) in services.iter_mut() {
        let name = name.as_str().context("service name is not a string")?;
        let svc = svc.as_mapping_mut().context("service is not a mapping")?;
        svc.remove("name");
        let Some(i) = dt_index(name).filter(|i| *i < n) else {
            continue;
        };
        if dt_ports[i].is_some() {
            bail!("more than one service for Digital Twin {i}");
        }
        let port = opts.host_port_base + i as u16;
        dt_ports[i] = Some(port);
        let mapping = format!("127.0.0.1:{port}:{}", super::DT_PORT);
        let ports = svc
            .entry("ports".into())
            .or_insert_with(|| Value::Sequence(Vec::new()))
            .as_sequence_mut()
            .context("ports is not a sequence")?;
        ports.push(mapping.into());
    }

    let dt_ports = dt_ports
        .into_iter()
        .enumerate()
        .map(|(i, p)| p.with_context(|| format!("dtc output has no service for Digital Twin {i}")))
        .collect::<Result<Vec<_>>>()?;
    Ok((doc, dt_ports))
}

/// Adds the mosquitto the Sources read from, accepting anonymous clients and
/// published on `--external-broker-host-port`. The image ships `/mosquitto-no-auth.conf`
/// (listener 1883, anonymous allowed).
fn add_broker(doc: &mut Value, opts: &GlobalOpts) -> Result<()> {
    let broker: Value = serde_yaml::from_str(&format!(
        "image: {image}
command: [mosquitto, -c, /mosquitto-no-auth.conf]
ports: ['127.0.0.1:{host}:{port}']
",
        image = opts.external_broker_image,
        host = opts.external_broker_host_port,
        port = super::BROKER_PORT,
    ))?;
    doc["services"]
        .as_mapping_mut()
        .context("compose file has no services")?
        .insert(opts.external_broker_service.clone().into(), broker);
    Ok(())
}

/// Rewrites every service's `environment` mapping as a list of `KEY=value` strings.
///
/// The file is re-serialised by serde_yaml (YAML 1.2), which writes values such as `yes` and `on`
/// without quotes, while podman-compose and Compose v1 read it with PyYAML (YAML 1.1), which turns
/// them into booleans: VerneMQ then gets `DOCKER_VERNEMQ_ACCEPT_EULA=True` and refuses to start.
/// A list item is always a string, whatever the YAML version.
fn environment_as_lists(doc: &mut Value) -> Result<()> {
    let services = doc["services"]
        .as_mapping_mut()
        .context("compose file has no services")?;
    for svc in services.values_mut() {
        let Some(env) = svc.get_mut("environment") else {
            continue;
        };
        let Some(mapping) = env.as_mapping() else {
            continue; // already a list
        };
        let mut list = Vec::with_capacity(mapping.len());
        for (key, value) in mapping {
            let key = key
                .as_str()
                .context("environment variable name is not a string")?;
            list.push(Value::String(match value {
                Value::Null => key.to_string(),
                Value::String(s) => format!("{key}={s}"),
                Value::Bool(b) => format!("{key}={b}"),
                Value::Number(n) => format!("{key}={n}"),
                other => bail!("environment variable {key} has a non-scalar value: {other:?}"),
            }));
        }
        *env = Value::Sequence(list);
    }
    Ok(())
}

/// Waits until the broker completes an MQTT handshake. A TCP connection alone
/// is not enough: the engine's port proxy accepts it before mosquitto listens.
async fn wait_for_broker(host: &str, port: u16, timeout: Duration) -> Result<()> {
    let deadline = Instant::now() + timeout;
    loop {
        let mut opts = MqttOptions::new("dsddt-bench-probe", host, port);
        opts.set_keep_alive(Duration::from_secs(5));
        let (client, mut eventloop) = AsyncClient::new(opts, 10);
        let attempt = tokio::time::timeout(Duration::from_secs(2), async {
            loop {
                match eventloop.poll().await {
                    Ok(Event::Incoming(Packet::ConnAck(_))) => return true,
                    Ok(_) => continue,
                    Err(_) => return false,
                }
            }
        })
        .await;
        let _ = client.disconnect().await;
        if attempt == Ok(true) {
            return Ok(());
        }
        if Instant::now() >= deadline {
            bail!("broker on {host}:{port} not reachable after {timeout:?}");
        }
        tokio::time::sleep(Duration::from_millis(200)).await;
    }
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

    const RAW: &str = "name: ''
services:
  vernemq:
    image: vernemq
  bsrc-0-source:
    name: bsrc-0-source
    image: kubedt-mqtt
  bdt-0-digitaltwin:
    image: kubedt-digitaltwin
  bdt-1-digitaltwin:
    image: kubedt-digitaltwin
  bsrc-1-source:
    image: kubedt-mqtt
";

    #[test]
    fn every_dt_gets_its_own_port() {
        let opts = T::parse_from(["t"]).g;
        let (doc, ports) = publish_ports(RAW, &opts, 2).unwrap();
        assert_eq!(ports, vec![20000, 20001]);
        assert!(doc.get("name").is_none());
        assert!(doc["services"]["bsrc-0-source"].get("name").is_none());
        assert!(doc["services"]["bsrc-0-source"].get("ports").is_none());
        let port_of = |svc: &str| {
            doc["services"][svc]["ports"][0]
                .as_str()
                .unwrap()
                .to_string()
        };
        assert_eq!(port_of("bdt-0-digitaltwin"), "127.0.0.1:20000:1234");
        assert_eq!(port_of("bdt-1-digitaltwin"), "127.0.0.1:20001:1234");
        assert!(doc["services"]["vernemq"].get("ports").is_none());
    }

    #[test]
    fn adds_the_benchmark_broker() {
        let opts = T::parse_from(["t"]).g;
        let (mut doc, _) = publish_ports(RAW, &opts, 2).unwrap();
        add_broker(&mut doc, &opts).unwrap();
        let broker = &doc["services"]["external-broker"];
        assert_eq!(
            broker["image"].as_str(),
            Some(opts.external_broker_image.as_str())
        );
        assert_eq!(broker["ports"][0].as_str(), Some("127.0.0.1:18830:1883"));
        assert_eq!(
            broker["command"][2].as_str(),
            Some("/mosquitto-no-auth.conf")
        );
    }

    #[test]
    fn monolith_publishes_every_dt_port() {
        let opts = T::parse_from(["t", "--architecture", "monolith"]).g;
        let mut doc = monolith_compose(&opts, 3, &Profile::default()).unwrap();
        add_broker(&mut doc, &opts).unwrap();
        let svc = &doc["services"]["monolith"];
        assert_eq!(
            svc["ports"][0].as_str(),
            Some("127.0.0.1:20000-20002:20000-20002")
        );
        let has = |e: &str| {
            svc["environment"]
                .as_sequence()
                .unwrap()
                .iter()
                .any(|v| v.as_str() == Some(e))
        };
        assert!(has("MONOLITH_DTS=3") && has("MONOLITH_BROKER=external-broker"));
        assert!(has(&format!("MONOLITH_PROFILE={}", Profile::default())));
        assert!(doc["services"]["external-broker"].is_mapping());
    }

    #[test]
    fn only_measured_twins_are_published() {
        let raw = format!(
            "{RAW}  bdt-0-l0-digitaltwin:
    image: kubedt-digitaltwin
  bdt-0-m1-digitaltwin:
    image: kubedt-digitaltwin
  bdt-0-value-1a2b3c-evaluator:
    image: kubedt-application
"
        );
        let opts = T::parse_from(["t"]).g;
        let (doc, ports) = publish_ports(&raw, &opts, 2).unwrap();
        assert_eq!(ports, vec![20000, 20001]);
        for svc in [
            "bdt-0-l0-digitaltwin",
            "bdt-0-m1-digitaltwin",
            "bdt-0-value-1a2b3c-evaluator",
        ] {
            assert!(doc["services"][svc].get("ports").is_none(), "{svc}");
        }
    }

    #[test]
    fn rejects_incomplete_output() {
        let opts = T::parse_from(["t"]).g;
        assert!(publish_ports(RAW, &opts, 3).is_err());
        let clash = T::parse_from(["t", "--external-broker-service", "vernemq"]).g;
        assert!(publish_ports(RAW, &clash, 2).is_err());
        let overlap = T::parse_from(["t", "--external-broker-host-port", "20001"]).g;
        assert!(publish_ports(RAW, &overlap, 2).is_err());
    }

    #[test]
    fn environment_becomes_a_list_of_strings() {
        let mut doc: Value = serde_yaml::from_str(
            "services:
  vernemq:
    image: vernemq
    environment:
      DOCKER_VERNEMQ_ACCEPT_EULA: \"yes\"
      DOCKER_VERNEMQ_ALLOW_ANONYMOUS: \"on\"
      EMPTY:
  other:
    image: x
",
        )
        .unwrap();
        environment_as_lists(&mut doc).unwrap();
        let env: Vec<&str> = doc["services"]["vernemq"]["environment"]
            .as_sequence()
            .unwrap()
            .iter()
            .map(|v| v.as_str().unwrap())
            .collect();
        assert_eq!(
            env,
            [
                "DOCKER_VERNEMQ_ACCEPT_EULA=yes",
                "DOCKER_VERNEMQ_ALLOW_ANONYMOUS=on",
                "EMPTY"
            ]
        );
        assert!(doc["services"]["other"].get("environment").is_none());
    }
}

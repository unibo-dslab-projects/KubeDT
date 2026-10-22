//! A deployment of `n` identical Digital Twins rendered by `dtc` and run with
//! `<engine> compose`.

use std::collections::BTreeSet;
use std::net::TcpListener;
use std::path::PathBuf;

use anyhow::{Context, Result, bail};
use serde_yaml::Value;

use super::Endpoints;
use crate::bench::Context as BenchContext;
use crate::engine::run_checked;
use crate::{Engine, GlobalOpts, dtc, manifests};

pub struct Compose {
    pub project: String,
    pub compose_file: PathBuf,
    /// Host port of the Digital Twin with index `i`.
    dt_ports: Vec<u16>,
    broker_host_port: u16,
    engine: Engine,
}

impl Compose {
    /// Generates the CRDs, renders them with `dtc` and publishes on the host
    /// the ports the harness needs: the broker's and one per Digital Twin.
    /// Everything else (broker, networking) is up to `dtc`.
    pub async fn prepare(ctx: &BenchContext, n: usize) -> Result<Self> {
        let opts = &ctx.opts;
        let dtc_bin = ctx.dtc.as_ref().context("dtc is required by the compose provider")?;

        let dir = std::path::absolute(opts.work_dir.join("deploy").join(format!("dts-{n}")))?;
        let manifests_dir = dir.join("manifests");
        manifests::write(&manifests_dir, n, &opts.broker_service, &opts.measure)?;
        let rendered = dtc::render(dtc_bin, &manifests_dir).await?;

        let raw = std::fs::read_to_string(&rendered)?;
        let (compose, dt_ports) = publish_ports(&raw, opts, n)
            .with_context(|| format!("post-processing {}", rendered.display()))?;
        let compose_file = dir.join("compose.yaml");
        std::fs::write(&compose_file, serde_yaml::to_string(&compose)?)?;

        Ok(Compose {
            project: format!("dsddt-bench-{n}"),
            compose_file,
            dt_ports,
            broker_host_port: opts.broker_host_port,
            engine: opts.engine,
        })
    }

    pub fn endpoints(&self) -> Endpoints {
        Endpoints {
            broker: ("127.0.0.1".to_string(), self.broker_host_port),
            dts: self
                .dt_ports
                .iter()
                .map(|p| ("127.0.0.1".to_string(), *p))
                .collect(),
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

    pub async fn up(&self) -> Result<()> {
        self.check_ports_free()?;
        self.compose(&["up", "-d", "--no-build", "--pull", "never"]).await
    }

    pub async fn down(&self) -> Result<()> {
        self.compose(&["down", "--volumes", "--remove-orphans", "--timeout", "2"])
            .await
    }

    /// One memory sample of every container of the project.
    pub async fn memory(&self) -> Result<Vec<(String, f64)>> {
        let out = run_checked(&mut self.engine.compose(
            &self.project,
            &self.compose_file,
            &["ps", "-q"],
        ))
        .await?;
        let ids: Vec<String> = String::from_utf8_lossy(&out.stdout)
            .lines()
            .map(str::trim)
            .filter(|l| !l.is_empty())
            .map(str::to_string)
            .collect();
        self.engine.memory(&ids).await
    }

    /// Fails early if a host port we are about to publish is already taken,
    /// otherwise a DT could silently be reached through someone else's socket.
    fn check_ports_free(&self) -> Result<()> {
        for &port in self.dt_ports.iter().chain([&self.broker_host_port]) {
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

/// Index of the Digital Twin a compose service belongs to, if it is the
/// Digital Twin container itself (`<dt name>-digitaltwin`).
fn dt_index(service: &str) -> Option<usize> {
    service
        .strip_prefix("bdt-")?
        .strip_suffix("-digitaltwin")?
        .parse()
        .ok()
}

/// Publishes DT `i` on host port `--host-port-base + i` and the broker on
/// `--broker-host-port`, all bound to localhost. Returns the DT ports by index.
fn publish_ports(raw: &str, opts: &GlobalOpts, n: usize) -> Result<(Value, Vec<u16>)> {
    let last = opts.host_port_base as usize + n - 1;
    if last > u16::MAX as usize {
        bail!("--host-port-base {} is too high for {n} DTs", opts.host_port_base);
    }
    let dt_range = opts.host_port_base as usize..=last;
    if dt_range.contains(&(opts.broker_host_port as usize)) {
        bail!(
            "--broker-host-port {} overlaps the DT ports {}..={last}",
            opts.broker_host_port,
            opts.host_port_base
        );
    }

    let mut doc: Value = serde_yaml::from_str(raw)?;
    let root = doc.as_mapping_mut().context("compose root is not a mapping")?;
    // The project name is given with `-p`.
    root.remove("name");
    let services = root
        .get_mut("services")
        .and_then(Value::as_mapping_mut)
        .context("compose file has no services")?;

    let mut dt_ports: Vec<Option<u16>> = vec![None; n];
    let mut broker_found = false;
    for (name, svc) in services.iter_mut() {
        let name = name.as_str().context("service name is not a string")?;
        let svc = svc.as_mapping_mut().context("service is not a mapping")?;
        svc.remove("name");
        let mapping = if name == opts.broker_service {
            broker_found = true;
            format!("127.0.0.1:{}:{}", opts.broker_host_port, super::BROKER_PORT)
        } else if let Some(i) = dt_index(name).filter(|i| *i < n) {
            if dt_ports[i].is_some() {
                bail!("more than one service for Digital Twin {i}");
            }
            let port = opts.host_port_base + i as u16;
            dt_ports[i] = Some(port);
            format!("127.0.0.1:{port}:{}", opts.dt_port)
        } else {
            continue;
        };
        let ports = svc
            .entry("ports".into())
            .or_insert_with(|| Value::Sequence(Vec::new()))
            .as_sequence_mut()
            .context("ports is not a sequence")?;
        ports.push(mapping.into());
    }

    if !broker_found {
        bail!(
            "dtc output has no '{}' service: dtc is expected to deploy the MQTT broker",
            opts.broker_service
        );
    }
    let dt_ports = dt_ports
        .into_iter()
        .enumerate()
        .map(|(i, p)| p.with_context(|| format!("dtc output has no service for Digital Twin {i}")))
        .collect::<Result<Vec<_>>>()?;
    Ok((doc, dt_ports))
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
  broker:
    image: mosquitto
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
        let port_of = |svc: &str| doc["services"][svc]["ports"][0].as_str().unwrap().to_string();
        assert_eq!(port_of("bdt-0-digitaltwin"), "127.0.0.1:20000:1234");
        assert_eq!(port_of("bdt-1-digitaltwin"), "127.0.0.1:20001:1234");
        assert_eq!(port_of("broker"), "127.0.0.1:18830:1883");
    }

    #[test]
    fn rejects_incomplete_output() {
        let opts = T::parse_from(["t"]).g;
        assert!(publish_ports(RAW, &opts, 3).is_err());
        let no_broker = RAW.replace("broker:", "other:");
        assert!(publish_ports(&no_broker, &opts, 2).is_err());
        let overlap = T::parse_from(["t", "--broker-host-port", "20001"]).g;
        assert!(publish_ports(RAW, &overlap, 2).is_err());
    }
}

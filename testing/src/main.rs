mod bench;
mod deploy;
mod dtc;
mod engine;
mod fleet;
mod launcher;
mod manifests;
mod node_agent;
mod profile;
mod report;
mod stats;

use std::path::PathBuf;

use anyhow::Result;
use clap::{Args, Parser, Subcommand, ValueEnum};

/// Benchmark harness for KubeDT.
///
/// For every configuration it generates the CRDs (Template, Source, DigitalTwin)
/// and deploys them, either rendered to a compose file by `dtc` (`compose`
/// provider) or through the KubeDT operator (`k8s` provider, where the harness
/// itself runs in the cluster as a Job). Every measurement is repeated `--runs` times on a fresh deployment and
/// reported as mean ± stddev across runs.
///
/// Values are injected only through the MQTT single-value Sources: the harness
/// publishes plain integers on the Sources' input topics and reads the measured
/// property back from each Digital Twin's WebSocket.
///
/// What every one of the `n` groups contains (properties, expressions,
/// compositions) is set by `--profile`; the `complexity` test sweeps it.
#[derive(Parser, Debug)]
#[command(version, about, args_override_self = true)]
struct Cli {
    #[command(flatten)]
    global: GlobalOpts,

    #[command(subcommand)]
    test: TestCommand,
}

#[derive(Args, Debug, Clone)]
pub struct GlobalOpts {
    /// Where the system under test is deployed.
    #[arg(long, value_enum, default_value_t = Provider::Compose, global = true)]
    pub provider: Provider,

    /// [compose] Container engine used for `compose`, `stats` and `pull`.
    #[arg(long, value_enum, default_value_t = Engine::Podman, global = true)]
    pub engine: Engine,

    /// What is deployed: KubeDT (Sources, evaluators and Digital Twins as separate
    /// containers) or the single-process `baseline/monolith` with the same topology.
    /// The workload and the metrics are the same, so the results are comparable.
    #[arg(long, value_enum, default_value_t = Architecture::Kubedt, global = true)]
    pub architecture: Architecture,

    /// [monolith] Image of the monolith baseline.
    #[arg(
        long,
        default_value = "ghcr.io/unibo-dslab-projects/kubedt/kubedt-monolith:latest",
        global = true
    )]
    pub monolith_image: String,

    /// Number of repetitions of every configuration.
    #[arg(long, default_value_t = 10, global = true)]
    pub runs: usize,

    /// [compose] Path to the KubeDT repository (used to build `dtc` if `--dtc` is not given).
    #[arg(long, default_value = "../KubeDT", global = true)]
    pub kubedt: PathBuf,

    /// [compose] Path to a prebuilt `dtc` binary. If missing, it is built from
    /// `<kubedt>/control-plane` inside a `golang` container.
    #[arg(long, global = true)]
    pub dtc: Option<PathBuf>,

    /// [compose] Image tag baked into `dtc` at build time (`builder.ImageTag`).
    #[arg(long, global = true)]
    pub image_tag: Option<String>,

    /// [compose] Rebuild `dtc` even if a cached binary exists.
    #[arg(long, global = true)]
    pub rebuild_dtc: bool,

    /// Directory for generated manifests, compose files and results.
    #[arg(long, default_value = "bench-out", global = true)]
    pub work_dir: PathBuf,

    /// Name of the external MQTT broker service the Sources read from, a bare
    /// mosquitto deployed by the harness (separate from the broker KubeDT uses
    /// internally). Sources connect to it by this name and the harness publishes
    /// to it. Its memory is attributed to the `external_broker` role.
    #[arg(long, default_value = "external-broker", global = true)]
    pub external_broker_service: String,

    /// Name of KubeDT's internal MQTT broker (VerneMQ), deployed by `dtc` on
    /// compose and by the operator in its own namespace on k8s. Only used to
    /// attribute its memory to the `broker` role.
    #[arg(long, default_value = "vernemq", global = true)]
    pub broker_service: String,

    /// [compose] Host port the external broker is published on (the harness publishes here).
    #[arg(long, default_value_t = 18830, global = true)]
    pub external_broker_host_port: u16,

    /// [compose] First host port for Digital Twins; DT `i` is published on `base + i`.
    #[arg(long, default_value_t = 20000, global = true)]
    pub host_port_base: u16,

    /// Template complexity of every group: a level (`L0`..`L8`) or a spec such as
    /// `props=4,depth=2,width=2,ops=10,compose_depth=1,compose_fanin=2` (missing keys
    /// keep their default; empty is `L0`, one exposed slot fed by one Source).
    /// See `testing/src/profile.rs`.
    #[arg(long, default_value = "L0", global = true)]
    pub profile: String,

    /// Name of the measure provided by each Source.
    #[arg(long, default_value = "data", global = true)]
    pub measure: String,

    /// Give up if the deployment has not converged within this many seconds.
    #[arg(long, default_value_t = 600, global = true)]
    pub converge_timeout: u64,

    /// Interval between readiness probes sent to a not-yet-converged DT (ms).
    #[arg(long, default_value_t = 250, global = true)]
    pub probe_interval_ms: u64,

    /// [compose] Skip pulling images before the first run.
    #[arg(long, global = true)]
    pub no_pull: bool,

    /// Delay between two connection attempts to a DT's WebSocket (ms).
    #[arg(long, default_value_t = 100, global = true)]
    pub connect_retry_ms: u64,

    /// Leave the last deployment running after the test (the last run of the
    /// last `--dts` value; earlier configurations are always torn down).
    #[arg(long, global = true)]
    pub keep: bool,

    /// [k8s] Image of this harness, run in the cluster as a Job.
    #[arg(
        long,
        default_value = "docker.io/library/kubedt-bench:dev",
        global = true
    )]
    pub agent_image: String,

    /// [k8s] Pull policy of the harness image.
    #[arg(long, default_value = "IfNotPresent", global = true)]
    pub agent_pull_policy: String,

    /// [k8s] Namespace of the harness Job.
    #[arg(long, default_value = "kubedt-bench", global = true)]
    pub agent_namespace: String,

    /// [k8s] A `kubernetes.io/dockerconfigjson` Secret in `--agent-namespace` to pull
    /// private images with (e.g. the monolith's, on GHCR): copied into every benchmark
    /// namespace and used by the Deployments the harness creates itself.
    #[arg(long, global = true)]
    pub image_pull_secret: Option<String>,

    /// [k8s] Namespace of the KubeDT operator (its pods are included in the
    /// memory samples).
    #[arg(long, default_value = "k8s-system", global = true)]
    pub operator_namespace: String,

    /// Image of the external MQTT broker the Sources read from (anonymous access).
    #[arg(
        long,
        default_value = "docker.io/library/eclipse-mosquitto:2",
        global = true
    )]
    pub external_broker_image: String,

    /// [k8s] Cluster DNS domain.
    #[arg(long, default_value = "cluster.local", global = true)]
    pub cluster_domain: String,

    /// [k8s] Label (`key` or `key=value`) of the node(s) the harness Job runs on; `none`
    /// lets the scheduler choose. Unless `none`, those nodes are cordoned by label for
    /// the benchmark (and uncordoned afterwards if they were not already), so the system
    /// under test runs on the others, and they are left out of `node_cpu_util_*`
    /// (reported as `harness_node_cpu_util`).
    #[arg(
        long,
        default_value = "node.kubernetes.io/microk8s-controlplane",
        global = true
    )]
    pub agent_node_selector: String,

    /// Set by the launcher on the harness running inside the cluster.
    #[arg(long, hide = true, global = true)]
    pub in_cluster: bool,

    /// Set by the launcher: the cordoned nodes the in-cluster harness may run on.
    #[arg(long, hide = true, value_delimiter = ',', global = true)]
    pub harness_nodes: Vec<String>,
}

#[derive(ValueEnum, Debug, Clone, Copy, PartialEq, Eq)]
pub enum Provider {
    Compose,
    K8s,
}

#[derive(ValueEnum, Debug, Clone, Copy, PartialEq, Eq)]
pub enum Architecture {
    Kubedt,
    Monolith,
}

#[derive(ValueEnum, Debug, Clone, Copy, PartialEq, Eq)]
pub enum Engine {
    Docker,
    Podman,
}

#[derive(Subcommand, Debug)]
enum TestCommand {
    /// End-to-end latency (MQTT publish -> WebSocket receive).
    Latency {
        #[command(subcommand)]
        mode: LatencyMode,
    },
    /// Memory usage of the deployed containers.
    Memory(MemoryArgs),
    /// Time from deployment until every Digital Twin delivers data (and, on
    /// k8s, until the operator reports every resource as Available).
    Convergence(ConvergenceArgs),
    /// Runs one of the other tests for templates of increasing complexity (the
    /// `--levels`, or one dimension swept with `--sweep`), in a single report.
    Complexity(ComplexityArgs),
    /// [internal] Run by the k8s CPU reader DaemonSet: waits forever.
    #[command(hide = true)]
    CpuAgent,
    /// [internal] Prints this node's CPU readings (see `node_agent.rs`).
    #[command(hide = true)]
    CpuRead {
        #[arg(long, default_value = node_agent::CGROUP_MOUNT)]
        cgroup_root: PathBuf,
    },
}

#[derive(Subcommand, Debug)]
pub enum LatencyMode {
    /// One DT, one Source: send, wait for the echo on the WebSocket, repeat.
    Throughput(ThroughputArgs),
    /// N identical DTs, each receiving `--rate` messages per second.
    Scale(ScaleArgs),
    /// One closed-loop client per DT on growing deployments, to find the number of DTs
    /// that saturates the busiest machine's CPU (doubling, then a binary search).
    Saturation(SaturationArgs),
}

#[derive(Args, Debug)]
pub struct ThroughputArgs {
    /// Duration of the measurement (s).
    #[arg(long, default_value_t = 30)]
    pub duration: u64,
    /// Round trips discarded before measuring.
    #[arg(long, default_value_t = 100)]
    pub warmup: usize,
    /// A message not received within this time is counted as lost (ms).
    #[arg(long, default_value_t = 5000)]
    pub timeout_ms: u64,
}

#[derive(Args, Debug)]
pub struct ScaleArgs {
    /// Numbers of Digital Twins to test, e.g. `10,100,1000`.
    #[arg(long, value_delimiter = ',', default_value = "10,100,1000")]
    pub dts: Vec<usize>,
    /// Messages per second sent to each DT (spread evenly over the second). Several
    /// rates, e.g. `1,10,50`, run every `--dts` value at each of them.
    #[arg(long, value_delimiter = ',', default_value = "1")]
    pub rate: Vec<f64>,
    /// Duration of the measurement (s).
    #[arg(long, default_value_t = 60)]
    pub duration: u64,
    /// Extra time to wait for in-flight messages after the last send (s).
    #[arg(long, default_value_t = 5)]
    pub grace: u64,
}

#[derive(Args, Debug, Clone)]
pub struct SaturationArgs {
    /// Busiest machine's CPU utilization (0-1) at which a deployment counts as saturated.
    #[arg(long, default_value_t = 0.9)]
    pub threshold: f64,
    /// First number of DTs tried; it doubles until saturation.
    #[arg(long, default_value_t = 1)]
    pub start_dts: usize,
    /// Largest number of DTs tried.
    #[arg(long, default_value_t = 256)]
    pub max_dts: usize,
    /// The binary search stops within this fraction of the answer (0: exact).
    #[arg(long, default_value_t = 0.1)]
    pub precision: f64,
    /// Duration of every measurement (s).
    #[arg(long, default_value_t = 60)]
    pub duration: u64,
    /// Round trips every client does before measuring.
    #[arg(long, default_value_t = 20)]
    pub warmup: usize,
    /// A message not received within this time is counted as lost (ms).
    #[arg(long, default_value_t = 5000)]
    pub timeout_ms: u64,
}

#[derive(Args, Debug)]
pub struct MemoryArgs {
    /// Numbers of Digital Twins to test, e.g. `1,10,100`.
    #[arg(long, value_delimiter = ',', default_value = "1,10,100")]
    pub dts: Vec<usize>,
    /// Messages per second sent to each DT while sampling (0 = idle).
    #[arg(long, default_value_t = 1.0)]
    pub rate: f64,
    /// Duration of the sampling window (s).
    #[arg(long, default_value_t = 60)]
    pub duration: u64,
    /// Interval between two memory samples (s).
    #[arg(long, default_value_t = 2)]
    pub interval: u64,
    /// Extra time to wait for in-flight messages after the last send (s), so
    /// they are not counted as lost.
    #[arg(long, default_value_t = 5)]
    pub grace: u64,
}

#[derive(Args, Debug)]
pub struct ConvergenceArgs {
    /// Numbers of Digital Twins to test, e.g. `1,10,100`.
    #[arg(long, value_delimiter = ',', default_value = "1,10,100")]
    pub dts: Vec<usize>,
}

#[derive(ValueEnum, Debug, Clone, Copy, PartialEq, Eq)]
pub enum ComplexityTest {
    Convergence,
    /// `latency throughput` (one group).
    Throughput,
    /// `latency scale`.
    Scale,
    Memory,
    /// `latency saturation`: the saturating number of groups at every level.
    Saturation,
}

#[derive(Args, Debug)]
pub struct ComplexityArgs {
    /// Levels to run, in order (see `--profile`).
    #[arg(
        long,
        value_delimiter = ',',
        default_value = "L0,L1,L2,L3,L4,L5,L6,L7,L8",
        conflicts_with = "sweep"
    )]
    pub levels: Vec<String>,
    /// Instead of the levels, vary one dimension of `--profile`, e.g. `depth=0,1,2,4,8`.
    #[arg(long)]
    pub sweep: Option<String>,
    /// The test run at every level.
    #[arg(long, value_enum, default_value_t = ComplexityTest::Scale)]
    pub test: ComplexityTest,
    /// Numbers of groups to test at every level (ignored by `throughput`).
    #[arg(long, value_delimiter = ',', default_value = "1,10")]
    pub dts: Vec<usize>,
    /// [scale, memory] Messages per second sent to each group (0 = idle).
    #[arg(long, default_value_t = 1.0)]
    pub rate: f64,
    /// [throughput, scale, memory] Duration of the measurement (s).
    #[arg(long, default_value_t = 60)]
    pub duration: u64,
    /// [scale, memory] Extra time to wait for in-flight messages after the last send (s).
    #[arg(long, default_value_t = 5)]
    pub grace: u64,
    /// [memory] Interval between two memory samples (s).
    #[arg(long, default_value_t = 2)]
    pub interval: u64,
    /// [throughput, saturation] Round trips discarded before measuring (per client).
    #[arg(long, default_value_t = 100)]
    pub warmup: usize,
    /// [throughput, saturation] A message not received within this time is counted as lost (ms).
    #[arg(long, default_value_t = 5000)]
    pub timeout_ms: u64,
    /// [saturation] See `latency saturation`.
    #[arg(long, default_value_t = 0.9)]
    pub threshold: f64,
    /// [saturation] See `latency saturation`.
    #[arg(long, default_value_t = 1)]
    pub start_dts: usize,
    /// [saturation] See `latency saturation`.
    #[arg(long, default_value_t = 256)]
    pub max_dts: usize,
    /// [saturation] See `latency saturation`.
    #[arg(long, default_value_t = 0.1)]
    pub precision: f64,
}

#[tokio::main]
async fn main() -> Result<()> {
    let cli = Cli::parse();
    match &cli.test {
        TestCommand::CpuAgent => return node_agent::idle().await,
        TestCommand::CpuRead { cgroup_root } => return node_agent::read(cgroup_root),
        _ => {}
    }
    if cli.global.provider == Provider::K8s && !cli.global.in_cluster {
        let report = launcher::run(&cli.global).await?;
        return finish(&report, &cli.global);
    }

    let ctx = bench::Context::new(cli.global).await?;
    let mut report = match cli.test {
        TestCommand::Latency {
            mode: LatencyMode::Throughput(args),
        } => bench::latency::throughput(&ctx, &args).await?,
        TestCommand::Latency {
            mode: LatencyMode::Scale(args),
        } => bench::latency::scale(&ctx, &args).await?,
        TestCommand::Memory(args) => bench::memory::run(&ctx, &args).await?,
        TestCommand::Convergence(args) => bench::convergence::run(&ctx, &args).await?,
        TestCommand::Latency {
            mode: LatencyMode::Saturation(args),
        } => bench::saturation::run(&ctx, &args).await?,
        TestCommand::Complexity(args) => bench::complexity::run(&ctx, &args).await?,
        TestCommand::CpuAgent | TestCommand::CpuRead { .. } => unreachable!(),
    };
    // `complexity` records the profile of every level itself.
    if let Some(parameters) = report.parameters.as_object_mut() {
        parameters
            .entry("profile")
            .or_insert_with(|| ctx.profile().to_string().into());
    }
    if ctx.opts.in_cluster {
        // Picked up by the launcher from the Job's logs.
        println!(
            "{} {}",
            launcher::REPORT_MARKER,
            serde_json::to_string(&report)?
        );
        return Ok(());
    }
    finish(&report, &ctx.opts)
}

fn finish(report: &report::Report, opts: &GlobalOpts) -> Result<()> {
    report.print();
    let path = report.save(&opts.work_dir.join("results"))?;
    println!("\nRaw results written to {}", path.display());
    Ok(())
}

pub mod complexity;
pub mod convergence;
pub mod cpu;
pub mod latency;
pub mod load;
pub mod memory;

use std::collections::BTreeSet;
use std::path::PathBuf;
use std::sync::Mutex;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::{Duration, Instant};

use anyhow::{Result, anyhow, bail};
use tokio::sync::watch;
use tokio::time::{MissedTickBehavior, interval, interval_at, sleep_until};

use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::profile::Profile;
use crate::report::RunMetrics;
use crate::stats::describe;
use crate::{Architecture, GlobalOpts, Provider, dtc};

pub struct Context {
    pub opts: GlobalOpts,
    /// Only needed by the compose provider.
    pub dtc: Option<PathBuf>,
    pulled: Mutex<BTreeSet<String>>,
    /// Template complexity of the groups deployed next (`--profile`, or the level
    /// `complexity` is running).
    profile: Mutex<Profile>,
    /// Whether `--keep` may leave the last run of a test running: `complexity`
    /// only allows it on its last level.
    keep: AtomicBool,
    /// Becomes true on the first shutdown signal and stays true.
    shutdown: watch::Receiver<bool>,
}

impl Context {
    pub async fn new(opts: GlobalOpts) -> Result<Self> {
        if opts.runs == 0 {
            bail!("--runs must be at least 1");
        }
        std::fs::create_dir_all(&opts.work_dir)?;
        // The monolith is not rendered by dtc.
        let dtc = match (opts.provider, opts.architecture) {
            (Provider::Compose, Architecture::Dsddt) => Some(dtc::ensure(&opts).await?),
            _ => None,
        };
        let profile = Profile::resolve(&opts.profile)?;
        Ok(Context {
            profile: Mutex::new(profile),
            keep: AtomicBool::new(opts.keep),
            opts,
            dtc,
            pulled: Mutex::new(BTreeSet::new()),
            shutdown: listen_for_shutdown(),
        })
    }

    pub fn profile(&self) -> Profile {
        *self.profile.lock().unwrap()
    }

    pub fn set_profile(&self, profile: Profile) {
        *self.profile.lock().unwrap() = profile;
    }

    pub fn set_keep(&self, keep: bool) {
        self.keep.store(keep, Ordering::Relaxed);
    }

    fn shutting_down(&self) -> bool {
        *self.shutdown.borrow()
    }

    /// Resolves once a shutdown has been requested (immediately if it already was).
    async fn shutdown_requested(&self) {
        let _ = self.shutdown.clone().wait_for(|requested| *requested).await;
    }

    async fn pull(&self, dep: &Deployment) -> Result<()> {
        if self.opts.no_pull {
            return Ok(());
        }
        for image in dep.images()? {
            if self.pulled.lock().unwrap().contains(&image) {
                continue;
            }
            eprintln!("Pulling {image} ...");
            self.opts.engine.pull(&image).await?;
            self.pulled.lock().unwrap().insert(image);
        }
        Ok(())
    }
}

/// Deploys `n` DTs `--runs` times; on every fresh deployment waits for
/// convergence and then runs `test`. Returns the metrics of every run
/// (convergence metrics followed by the test's own).
///
/// `last` tells whether this is the test's last configuration: only its last
/// run may be left running by `--keep`, since a kept deployment would still
/// hold the resources (e.g. host ports) the next configuration needs.
pub async fn repeat<F>(ctx: &Context, n: usize, last: bool, mut test: F) -> Result<Vec<RunMetrics>>
where
    F: AsyncFnMut(&Deployment, &mut Fleet) -> Result<RunMetrics>,
{
    let dep = timed(n, "prepare", Deployment::prepare(ctx, n)).await?;
    timed(n, "pull", ctx.pull(&dep)).await?;
    eprintln!("[dts={n}] {}", dep.describe());

    let mut results = Vec::with_capacity(ctx.opts.runs);
    for run in 0..ctx.opts.runs {
        // A signal received while preparing or tearing down is not lost.
        if ctx.shutting_down() {
            bail!("interrupted");
        }
        eprintln!("[dts={n}] run {}/{}", run + 1, ctx.opts.runs);
        // Leftovers of an interrupted previous execution.
        let _ = timed(n, "clean up leftovers", dep.down()).await;

        let started = Instant::now();
        let res = tokio::select! {
            r = one_run(ctx, &dep, n, run, &mut test) => r,
            _ = ctx.shutdown_requested() => Err(anyhow!("interrupted")),
        };

        let keep =
            ctx.keep.load(Ordering::Relaxed) && last && res.is_ok() && run + 1 == ctx.opts.runs;
        if keep {
            eprintln!("[dts={n}] leaving {} running", dep.describe());
        } else if let Err(e) = timed(n, "tear down", dep.down()).await {
            eprintln!("warning: tearing down {}: {e:#}", dep.describe());
        }
        eprintln!(
            "[dts={n}] run {}/{} took {:.2}s",
            run + 1,
            ctx.opts.runs,
            started.elapsed().as_secs_f64()
        );
        results.push(res?);
    }
    Ok(results)
}

/// Listens for shutdown signals for the whole execution, not just while a run
/// is in progress: the request is remembered, so the current step finishes
/// (e.g. tearing a deployment down) and no further run starts. A second signal
/// exits immediately.
fn listen_for_shutdown() -> watch::Receiver<bool> {
    let (tx, rx) = watch::channel(false);
    tokio::spawn(async move {
        shutdown_signal().await;
        eprintln!("Shutdown requested: tearing down after the current step (repeat to exit now)");
        let _ = tx.send(true);
        shutdown_signal().await;
        std::process::exit(130);
    });
    rx
}

/// Ctrl-C locally, SIGTERM when the Job running the harness is deleted.
async fn shutdown_signal() {
    use tokio::signal::unix::{SignalKind, signal};
    match signal(SignalKind::terminate()) {
        Ok(mut term) => {
            tokio::select! {
                _ = tokio::signal::ctrl_c() => {}
                _ = term.recv() => {}
            }
        }
        Err(_) => {
            let _ = tokio::signal::ctrl_c().await;
        }
    }
}

/// Awaits one step of a run and logs how long it took, whether it succeeded or not.
async fn timed<T>(n: usize, step: &str, fut: impl Future<Output = Result<T>>) -> Result<T> {
    let start = Instant::now();
    let res = fut.await;
    let outcome = if res.is_ok() { "" } else { " (failed)" };
    eprintln!(
        "[dts={n}] {step}: {:.2}s{outcome}",
        start.elapsed().as_secs_f64()
    );
    res
}

async fn one_run<F>(
    ctx: &Context,
    dep: &Deployment,
    n: usize,
    run: usize,
    test: &mut F,
) -> Result<RunMetrics>
where
    F: AsyncFnMut(&Deployment, &mut Fleet) -> Result<RunMetrics>,
{
    let profile = ctx.profile();
    timed(n, "setup", dep.setup()).await?;
    let mut fleet = Fleet::start(&ctx.opts, &dep.endpoints(), run, profile);
    // Only the benchmark's broker is running yet.
    let cpu_before_up = cpu::snapshot(dep).await;
    let t0 = Instant::now();
    // `compose up -d` or `kubectl apply`.
    timed(n, "up", dep.up()).await?;
    let deployed = t0.elapsed();

    // What was deployed, so results can be plotted against the resources rather
    // than the level names. For the monolith these are logical counts.
    let mut metrics = vec![
        (
            "topology_twins".to_string(),
            (n * profile.twins_per_group()) as f64,
        ),
        (
            "topology_sources".to_string(),
            (n * profile.sources_per_group()) as f64,
        ),
        (
            "topology_expressions".to_string(),
            (n * profile.expressions_per_group()) as f64,
        ),
        ("deploy_s".to_string(), deployed.as_secs_f64()),
    ];
    let converged = match timed(n, "converge", converge(&ctx.opts, &mut fleet, t0)).await {
        Ok(m) => m,
        Err(e) => {
            // Before `down` removes the containers and their logs.
            if let Deployment::Compose(c) = dep {
                c.diagnose().await;
            }
            return Err(e);
        }
    };
    metrics.extend(converged);
    let timeout = Duration::from_secs(ctx.opts.converge_timeout);
    metrics.extend(timed(n, "control plane", dep.control_plane(t0, timeout)).await?);

    // Let late probe echoes arrive before starting from a clean state.
    tokio::time::sleep(Duration::from_secs(1)).await;
    fleet.reset();

    let cpu_before_test = cpu::snapshot(dep).await;
    let (broker, external) = (&ctx.opts.broker_service, &ctx.opts.external_broker_service);
    // From `up` until every DT converged (and the second of settling above): the cost of
    // starting the deployment.
    if let (Some(a), Some(b)) = (&cpu_before_up, &cpu_before_test) {
        metrics.extend(cpu::delta("startup", a, b, None, external, broker));
    }

    let started = Instant::now();
    metrics.extend(timed(n, "test", test(dep, &mut fleet)).await?);
    let elapsed = started.elapsed().as_secs_f64();
    // Tests that do nothing after convergence (`convergence`) have no window to speak of.
    if elapsed >= 1.0
        && let Some(a) = &cpu_before_test
        && let Some(b) = cpu::snapshot(dep).await
    {
        metrics.extend(cpu::delta("test", a, &b, Some(elapsed), external, broker));
    }
    Ok(metrics)
}

/// How often `converge` reports which DTs it is still waiting for.
const PROGRESS_INTERVAL: Duration = Duration::from_secs(5);
/// At most this many DT indices are listed in a progress line.
const PROGRESS_MAX_LISTED: usize = 20;

enum ConvergeEvent {
    Timeout,
    Connected(usize),
    Delivered(usize, Instant),
    Probe,
    Progress,
}

/// Waits until every DT has delivered at least one value on its WebSocket.
///
/// Once a DT's WebSocket accepts connections, a probe value is published to
/// its Source every `--probe-interval-ms` until one comes back. The time from
/// `t0` (just before `compose up`) to the first echo is that DT's
/// convergence time.
async fn converge(opts: &GlobalOpts, fleet: &mut Fleet, t0: Instant) -> Result<RunMetrics> {
    let n = fleet.len();
    let deadline = t0 + Duration::from_secs(opts.converge_timeout);
    let mut ws_ready: Vec<Option<f64>> = vec![None; n];
    let mut converged: Vec<Option<f64>> = vec![None; n];
    let mut remaining = n;
    let mut probe = interval(Duration::from_millis(opts.probe_interval_ms));
    probe.set_missed_tick_behavior(MissedTickBehavior::Delay);
    let mut progress = interval_at(
        (Instant::now() + PROGRESS_INTERVAL).into(),
        PROGRESS_INTERVAL,
    );
    progress.set_missed_tick_behavior(MissedTickBehavior::Delay);

    while remaining > 0 {
        let event = tokio::select! {
            _ = sleep_until(deadline.into()) => ConvergeEvent::Timeout,
            Some(dt) = fleet.connected.recv() => ConvergeEvent::Connected(dt),
            Some(d) = fleet.deliveries.recv() => ConvergeEvent::Delivered(d.dt, d.received),
            _ = probe.tick() => ConvergeEvent::Probe,
            _ = progress.tick() => ConvergeEvent::Progress,
        };
        match event {
            ConvergeEvent::Timeout => bail!(
                "{remaining}/{n} DTs not converged within {}s ({} WebSockets up)",
                opts.converge_timeout,
                ws_ready.iter().flatten().count()
            ),
            ConvergeEvent::Connected(dt) => {
                if ws_ready[dt].is_none() {
                    ws_ready[dt] = Some(t0.elapsed().as_secs_f64());
                }
                if converged[dt].is_none() {
                    fleet.send(dt).await?;
                }
            }
            ConvergeEvent::Delivered(dt, at) => {
                if converged[dt].is_none() {
                    converged[dt] = Some((at - t0).as_secs_f64());
                    remaining -= 1;
                }
            }
            ConvergeEvent::Probe => {
                for dt in 0..n {
                    if ws_ready[dt].is_some() && converged[dt].is_none() {
                        fleet.send(dt).await?;
                    }
                }
            }
            ConvergeEvent::Progress => {
                let waiting: Vec<usize> = (0..n).filter(|&dt| converged[dt].is_none()).collect();
                let mut listed = waiting
                    .iter()
                    .take(PROGRESS_MAX_LISTED)
                    .map(|dt| dt.to_string())
                    .collect::<Vec<_>>()
                    .join(", ");
                if waiting.len() > PROGRESS_MAX_LISTED {
                    listed.push_str(", ...");
                }
                eprintln!(
                    "[dts={n}] {:.0}s: {}/{n} converged, {} WS up, waiting on [{listed}]",
                    t0.elapsed().as_secs_f64(),
                    n - remaining,
                    ws_ready.iter().flatten().count()
                );
            }
        }
    }

    let mut ws: Vec<f64> = ws_ready.into_iter().flatten().collect();
    let mut conv: Vec<f64> = converged.into_iter().flatten().collect();
    ws.sort_by(f64::total_cmp);
    let mut metrics = vec![
        (
            "convergence_s".to_string(),
            conv.iter().copied().fold(0.0, f64::max),
        ),
        (
            "ws_ready_max_s".to_string(),
            ws.last().copied().unwrap_or(f64::NAN),
        ),
    ];
    if n > 1 {
        describe("dt_convergence_s", &mut conv, &mut metrics);
    }
    Ok(metrics)
}

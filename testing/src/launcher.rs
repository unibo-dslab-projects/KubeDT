//! Local side of the `k8s` provider.
//!
//! The benchmark itself runs inside the cluster as a Job, so that it reaches
//! the Services created by the operator directly and measures everything with
//! a single clock. Locally we only create the Job (with the same command line
//! plus `--in-cluster`), stream its logs and collect the report it prints.

use std::process::Stdio;
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use anyhow::{Context, Result, anyhow, bail};
use serde_json::json;
use tokio::io::{AsyncBufReadExt, AsyncWriteExt, BufReader};

use crate::GlobalOpts;
use crate::deploy::k8s::kubectl;
use crate::engine::run_checked;
use crate::report::Report;

/// Prefix of the log line carrying the JSON report of the in-cluster run.
pub const REPORT_MARKER: &str = "DSDDT_BENCH_REPORT";

const AGENT_NAME: &str = "dsddt-bench-agent";
const AGENT_WORK_DIR: &str = "/tmp/bench-out";

pub async fn run(opts: &GlobalOpts) -> Result<Report> {
    let ts = SystemTime::now().duration_since(UNIX_EPOCH)?.as_secs();
    let job = format!("dsddt-bench-{ts}");
    let ns = opts.agent_namespace.as_str();

    let mut args: Vec<String> = std::env::args().skip(1).collect();
    args.extend(["--in-cluster", "--work-dir", AGENT_WORK_DIR].map(String::from));

    let manifest = agent_manifest(opts, &job, &args);
    apply(&manifest)
        .await
        .context("creating the benchmark Job")?;
    eprintln!("Started Job {ns}/{job} (image {})", opts.agent_image);

    let res = tokio::select! {
        r = follow(ns, &job) => r,
        _ = tokio::signal::ctrl_c() => Err(anyhow!("interrupted")),
    };
    if res.is_err() {
        // The agent cleans up its namespace on SIGTERM.
        eprintln!("Deleting Job {ns}/{job} ...");
        let _ =
            run_checked(kubectl().args(["delete", "job", &job, "-n", ns, "--wait=false"])).await;
    }
    res
}

/// Namespace, RBAC and Job for the in-cluster harness.
fn agent_manifest(opts: &GlobalOpts, job: &str, args: &[String]) -> serde_json::Value {
    let ns = &opts.agent_namespace;
    json!({
        "apiVersion": "v1",
        "kind": "List",
        "items": [
            {
                "apiVersion": "v1",
                "kind": "Namespace",
                "metadata": { "name": ns }
            },
            {
                "apiVersion": "v1",
                "kind": "ServiceAccount",
                "metadata": { "name": AGENT_NAME, "namespace": ns }
            },
            {
                "apiVersion": "rbac.authorization.k8s.io/v1",
                "kind": "ClusterRole",
                "metadata": { "name": AGENT_NAME },
                "rules": [
                    {
                        "apiGroups": [""],
                        "resources": ["namespaces"],
                        "verbs": ["get", "list", "watch", "create", "delete"]
                    },
                    {
                        "apiGroups": [""],
                        "resources": ["pods"],
                        "verbs": ["get", "list", "watch"]
                    },
                    // The benchmark broker.
                    {
                        "apiGroups": [""],
                        "resources": ["services"],
                        "verbs": ["get", "list", "watch", "create", "patch"]
                    },
                    {
                        "apiGroups": ["apps"],
                        "resources": ["deployments"],
                        "verbs": ["get", "list", "watch", "create", "patch"]
                    },
                    {
                        "apiGroups": ["dsddt.unibo-dslab-projects.github.io"],
                        "resources": ["sources", "templates", "digitaltwins"],
                        "verbs": ["*"]
                    },
                    {
                        "apiGroups": ["metrics.k8s.io"],
                        "resources": ["pods"],
                        "verbs": ["get", "list"]
                    }
                ]
            },
            {
                "apiVersion": "rbac.authorization.k8s.io/v1",
                "kind": "ClusterRoleBinding",
                "metadata": { "name": AGENT_NAME },
                "roleRef": {
                    "apiGroup": "rbac.authorization.k8s.io",
                    "kind": "ClusterRole",
                    "name": AGENT_NAME
                },
                "subjects": [{ "kind": "ServiceAccount", "name": AGENT_NAME, "namespace": ns }]
            },
            {
                "apiVersion": "batch/v1",
                "kind": "Job",
                "metadata": { "name": job, "namespace": ns },
                "spec": {
                    "backoffLimit": 0,
                    "ttlSecondsAfterFinished": 86400,
                    "template": {
                        "spec": {
                            "serviceAccountName": AGENT_NAME,
                            "restartPolicy": "Never",
                            // Time to delete the benchmark namespace on SIGTERM.
                            "terminationGracePeriodSeconds": 600,
                            // Service FQDNs resolve at the first query instead of
                            // going through every search domain.
                            "dnsConfig": { "options": [{ "name": "ndots", "value": "1" }] },
                            "containers": [{
                                "name": "harness",
                                "image": opts.agent_image,
                                "imagePullPolicy": opts.agent_pull_policy,
                                "args": args
                            }]
                        }
                    }
                }
            }
        ]
    })
}

async fn apply(manifest: &serde_json::Value) -> Result<()> {
    let mut child = kubectl()
        .args(["apply", "-f", "-"])
        .stdin(Stdio::piped())
        .stdout(Stdio::null())
        .stderr(Stdio::piped())
        .spawn()?;
    let mut stdin = child.stdin.take().context("kubectl has no stdin")?;
    stdin.write_all(&serde_json::to_vec(manifest)?).await?;
    drop(stdin);
    let out = child.wait_with_output().await?;
    if !out.status.success() {
        bail!(
            "kubectl apply failed: {}",
            String::from_utf8_lossy(&out.stderr)
        );
    }
    Ok(())
}

enum JobState {
    Active,
    Succeeded,
    Failed,
}

async fn job_state(ns: &str, job: &str) -> Result<JobState> {
    let out = run_checked(kubectl().args([
        "get",
        "job",
        job,
        "-n",
        ns,
        "-o",
        "jsonpath={.status.succeeded}/{.status.failed}",
    ]))
    .await?;
    let s = String::from_utf8_lossy(&out.stdout);
    let (ok, ko) = s.trim().split_once('/').unwrap_or(("", ""));
    let count = |x: &str| x.parse::<u32>().unwrap_or(0);
    Ok(if count(ok) > 0 {
        JobState::Succeeded
    } else if count(ko) > 0 {
        JobState::Failed
    } else {
        JobState::Active
    })
}

/// Fails if the Job's pod cannot start (wrong image, pull errors, ...).
async fn check_pod_startable(ns: &str, job: &str) -> Result<()> {
    let out = run_checked(kubectl().args([
        "get",
        "pods",
        "-n",
        ns,
        "-l",
        &format!("job-name={job}"),
        "-o",
        "jsonpath={.items[*].status.containerStatuses[*].state.waiting.reason}",
    ]))
    .await?;
    let reasons = String::from_utf8_lossy(&out.stdout);
    for reason in reasons.split_whitespace() {
        if matches!(
            reason,
            "ErrImagePull"
                | "ImagePullBackOff"
                | "InvalidImageName"
                | "ErrImageNeverPull"
                | "CreateContainerConfigError"
        ) {
            bail!("the benchmark pod cannot start: {reason}");
        }
    }
    Ok(())
}

/// Streams the Job's logs until it finishes, then extracts the report.
async fn follow(ns: &str, job: &str) -> Result<Report> {
    let target = format!("job/{job}");
    let mut attached = false;
    loop {
        match job_state(ns, job).await? {
            JobState::Active => {}
            JobState::Succeeded => break,
            JobState::Failed => bail!(
                "the benchmark Job failed:\n{}",
                logs_tail(ns, &target).await
            ),
        }

        // After a disconnection only show what is new.
        let mut cmd = kubectl();
        cmd.args(["logs", "-f", &target, "-n", ns]);
        if attached {
            cmd.arg("--since=2s");
        }
        let mut child = cmd.stdout(Stdio::piped()).stderr(Stdio::null()).spawn()?;
        let mut lines = BufReader::new(child.stdout.take().context("no stdout")?).lines();
        while let Some(line) = lines.next_line().await? {
            attached = true;
            if !line.starts_with(REPORT_MARKER) {
                eprintln!("  | {line}");
            }
        }
        let _ = child.wait().await;

        if !attached {
            // Pod not started yet.
            check_pod_startable(ns, job).await?;
        }
        // The pod may have finished before the Job status is updated.
        tokio::time::sleep(Duration::from_secs(2)).await;
    }

    // The full log is read again so that the report is found even if the
    // stream above was interrupted.
    let out = run_checked(kubectl().args(["logs", &target, "-n", ns])).await?;
    let log = String::from_utf8_lossy(&out.stdout);
    let json = log
        .lines()
        .rev()
        .find_map(|l| l.strip_prefix(REPORT_MARKER))
        .context("the benchmark Job finished without printing a report")?;
    serde_json::from_str(json.trim()).context("parsing the report of the benchmark Job")
}

async fn logs_tail(ns: &str, target: &str) -> String {
    match run_checked(kubectl().args(["logs", target, "-n", ns, "--tail=30"])).await {
        Ok(out) => String::from_utf8_lossy(&out.stdout).into_owned(),
        Err(e) => format!("(logs unavailable: {e:#})"),
    }
}

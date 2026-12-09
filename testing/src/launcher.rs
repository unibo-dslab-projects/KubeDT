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
use crate::node_agent;
use crate::report::Report;

/// Prefix of the log line carrying the JSON report of the in-cluster run.
pub const REPORT_MARKER: &str = "KUBEDT_BENCH_REPORT";

const AGENT_NAME: &str = "kubedt-bench-agent";
const AGENT_WORK_DIR: &str = "/tmp/bench-out";
/// Failed kubectl calls in a row tolerated while following the Job (one every
/// ~2s), e.g. an API server restart or credentials being refreshed.
const MAX_CONSECUTIVE_FAILURES: u32 = 30;

/// Following the Job was given up after repeated kubectl failures. The Job
/// itself may still be running fine, so it is not deleted.
#[derive(Debug)]
struct LostTrack(String);

impl std::fmt::Display for LostTrack {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "lost track of the benchmark Job: {}", self.0)
    }
}

impl std::error::Error for LostTrack {}

/// Consecutive transient kubectl failures.
struct Failures(u32);

impl Failures {
    fn reset(&mut self) {
        self.0 = 0;
    }

    /// Records a failure; fails with [`LostTrack`] once too many happened in a row.
    fn record(&mut self, e: anyhow::Error) -> Result<()> {
        self.0 += 1;
        eprintln!(
            "warning: kubectl failed ({}/{MAX_CONSECUTIVE_FAILURES}): {e:#}",
            self.0
        );
        if self.0 >= MAX_CONSECUTIVE_FAILURES {
            return Err(LostTrack(format!("{e:#}")).into());
        }
        Ok(())
    }
}

pub async fn run(opts: &GlobalOpts) -> Result<Report> {
    let ts = SystemTime::now().duration_since(UNIX_EPOCH)?.as_secs();
    let job = format!("kubedt-bench-{ts}");

    let harness = harness_nodes(opts).await?;
    let mut args: Vec<String> = std::env::args().skip(1).collect();
    args.extend(["--in-cluster", "--work-dir", AGENT_WORK_DIR].map(String::from));
    // Nodes this launcher cordoned, to uncordon afterwards.
    let mut cordoned = Vec::new();
    if let Some(h) = &harness {
        args.extend(["--harness-nodes".to_string(), h.nodes.join(",")]);
        cordoned = cordon(h, &opts.agent_namespace).await?;
    }

    let res = launch(opts, &job, &args, harness.as_ref()).await;
    if let Some(h) = &harness
        && !cordoned.is_empty()
    {
        // By label when this launcher cordoned them all, so the selector stays the source.
        let target: Vec<String> = if cordoned.len() == h.nodes.len() {
            vec!["-l".to_string(), h.selector.clone()]
        } else {
            cordoned.clone()
        };
        if matches!(&res, Err(e) if e.is::<LostTrack>()) {
            eprintln!(
                "{} left cordoned for the Job still running: `kubectl uncordon {}` once it is done.",
                cordoned.join(", "),
                target.join(" ")
            );
        } else {
            eprintln!("Uncordoning {} ...", cordoned.join(", "));
            if let Err(e) = run_checked(kubectl().arg("uncordon").args(&target)).await {
                eprintln!("warning: could not uncordon {}: {e:#}", cordoned.join(", "));
            }
        }
    }
    res
}

/// Creates the Job (on the harness nodes, if any) and follows it.
async fn launch(
    opts: &GlobalOpts,
    job: &str,
    args: &[String],
    harness: Option<&HarnessNodes>,
) -> Result<Report> {
    let ns = opts.agent_namespace.as_str();
    let manifest = agent_manifest(opts, job, args, harness.map(|h| h.selector.as_str()));
    apply(&manifest)
        .await
        .context("creating the benchmark Job")?;
    eprintln!(
        "Started Job {ns}/{job} (image {}{})",
        opts.agent_image,
        harness
            .map(|h| format!(", on {}", h.nodes.join(" or ")))
            .unwrap_or_default()
    );
    // The first CPU reading is taken once the deployment converged, but a reader that
    // cannot start (e.g. a host without cgroup v2) is better reported right away.
    if let Err(e) = run_checked(kubectl().args([
        "rollout",
        "status",
        &format!("daemonset/{}", node_agent::DAEMONSET),
        "-n",
        ns,
        "--timeout=3m",
    ]))
    .await
    {
        eprintln!(
            "warning: the CPU reader DaemonSet is not ready, CPU metrics may be missing: {e:#}"
        );
    }

    let res = tokio::select! {
        r = follow(ns, job) => r,
        _ = tokio::signal::ctrl_c() => Err(anyhow!("interrupted")),
    };
    match &res {
        Err(e) if e.is::<LostTrack>() => eprintln!(
            "Job {ns}/{job} was left running. Follow it with `kubectl logs -f job/{job} -n {ns}`; \
             its report is the log line starting with {REPORT_MARKER}."
        ),
        Err(_) => {
            // The agent cleans up its namespace on SIGTERM.
            eprintln!("Deleting Job {ns}/{job} ...");
            let _ =
                run_checked(kubectl().args(["delete", "job", job, "-n", ns, "--wait=false"])).await;
        }
        Ok(_) => {}
    }
    res
}

/// The nodes the harness runs on: those matching `--agent-node-selector`.
struct HarnessNodes {
    /// The label selector (`key` or `key=value`).
    selector: String,
    nodes: Vec<String>,
}

/// The nodes `--agent-node-selector` matches, or `None` for `none`.
async fn harness_nodes(opts: &GlobalOpts) -> Result<Option<HarnessNodes>> {
    let selector = opts.agent_node_selector.trim();
    if selector == "none" {
        return Ok(None);
    }
    let out = run_checked(kubectl().args(["get", "nodes", "-o", "json"])).await?;
    let nodes: serde_json::Value = serde_json::from_slice(&out.stdout)?;
    Ok(Some(HarnessNodes {
        selector: selector.to_string(),
        nodes: select_nodes(&nodes, selector)?,
    }))
}

/// `key` or `key=value`.
fn parse_selector(selector: &str) -> Result<(&str, Option<&str>)> {
    let (key, value) = match selector.split_once('=') {
        Some((k, v)) => (k.trim(), Some(v.trim())),
        None => (selector.trim(), None),
    };
    if key.is_empty() || selector.contains(',') || selector.contains("!=") {
        bail!("--agent-node-selector takes one label: `key` or `key=value`, got {selector:?}");
    }
    Ok((key, value))
}

/// Names of the nodes matching `selector`; fails if none does, or if no other node is
/// schedulable (cordoning them would leave nowhere to deploy).
fn select_nodes(nodes: &serde_json::Value, selector: &str) -> Result<Vec<String>> {
    let (key, value) = parse_selector(selector)?;
    let items = nodes["items"].as_array().cloned().unwrap_or_default();
    let name = |n: &serde_json::Value| n["metadata"]["name"].as_str().unwrap_or("").to_string();
    let matches = |n: &serde_json::Value| match (n["metadata"]["labels"].get(key), value) {
        (Some(_), None) => true,
        (Some(v), Some(want)) => v.as_str() == Some(want),
        (None, _) => false,
    };
    let chosen: Vec<String> = items.iter().filter(|n| matches(n)).map(name).collect();
    if chosen.is_empty() {
        bail!(
            "no node has the label {selector:?} (--agent-node-selector); `none` lets the \
             scheduler place the harness"
        );
    }
    let others = items
        .iter()
        .filter(|n| !matches(n) && n["spec"]["unschedulable"].as_bool() != Some(true))
        .count();
    if others == 0 {
        bail!(
            "every schedulable node has the label {selector:?}: cordoning them would leave none \
             for the benchmark (--agent-node-selector none to skip)"
        );
    }
    Ok(chosen)
}

/// Cordons the harness nodes by label, so nothing but DaemonSets and the harness is
/// scheduled there. Returns those that were schedulable before (to be uncordoned
/// afterwards). Warns about pods already running there, which would share the
/// harness's CPU.
async fn cordon(harness: &HarnessNodes, agent_namespace: &str) -> Result<Vec<String>> {
    let out = run_checked(kubectl().args([
        "get",
        "nodes",
        "-l",
        &harness.selector,
        "-o",
        r#"jsonpath={range .items[*]}{.metadata.name}{" "}{.spec.unschedulable}{"\n"}{end}"#,
    ]))
    .await?;
    let schedulable: Vec<String> = String::from_utf8_lossy(&out.stdout)
        .lines()
        .filter_map(|l| {
            let mut parts = l.split_whitespace();
            let name = parts.next()?;
            (parts.next() != Some("true")).then(|| name.to_string())
        })
        .collect();
    if !schedulable.is_empty() {
        eprintln!(
            "Cordoning the nodes labelled {} ({}) for the harness ...",
            harness.selector,
            schedulable.join(", ")
        );
        run_checked(kubectl().args(["cordon", "-l", &harness.selector]))
            .await
            .with_context(|| format!("cordoning the nodes labelled {}", harness.selector))?;
    }
    for node in &harness.nodes {
        let out = run_checked(kubectl().args([
            "get",
            "pods",
            "-A",
            "--field-selector",
            &format!("spec.nodeName={node},status.phase=Running"),
            "-o",
            "json",
        ]))
        .await?;
        let pods: serde_json::Value = serde_json::from_slice(&out.stdout)?;
        let squatters = foreign_pods(&pods, agent_namespace);
        if !squatters.is_empty() {
            eprintln!(
                "warning: already running on {node}, sharing its CPU with the harness (delete \
                 them to have them rescheduled elsewhere): {}",
                squatters.join(", ")
            );
        }
    }
    Ok(schedulable)
}

/// Pods that are neither DaemonSet-managed, nor the cluster's own (`kube-system`), nor
/// the harness's: as `namespace/name`.
fn foreign_pods(pods: &serde_json::Value, agent_namespace: &str) -> Vec<String> {
    pods["items"]
        .as_array()
        .into_iter()
        .flatten()
        .filter(|p| {
            let ns = p["metadata"]["namespace"].as_str().unwrap_or("");
            let daemon = p["metadata"]["ownerReferences"]
                .as_array()
                .into_iter()
                .flatten()
                .any(|o| o["kind"] == "DaemonSet");
            !daemon && ns != "kube-system" && ns != agent_namespace
        })
        .map(|p| {
            format!(
                "{}/{}",
                p["metadata"]["namespace"].as_str().unwrap_or("?"),
                p["metadata"]["name"].as_str().unwrap_or("?")
            )
        })
        .collect()
}

/// Reading the image pull secret (`--image-pull-secret`) and creating its copies in the
/// benchmark namespaces.
fn pull_secret_rules(secret: Option<&str>) -> Vec<serde_json::Value> {
    secret
        .map(|s| {
            vec![
                json!({
                    "apiGroups": [""],
                    "resources": ["secrets"],
                    "resourceNames": [s],
                    "verbs": ["get", "patch"]
                }),
                json!({ "apiGroups": [""], "resources": ["secrets"], "verbs": ["create"] }),
            ]
        })
        .unwrap_or_default()
}

/// Namespace, RBAC, CPU reader DaemonSet and Job for the in-cluster harness, pinned to
/// the nodes matching `selector` (cordoned: hence the toleration) if given.
fn agent_manifest(
    opts: &GlobalOpts,
    job: &str,
    args: &[String],
    selector: Option<&str>,
) -> serde_json::Value {
    let ns = &opts.agent_namespace;
    let mut pod_spec = json!({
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
    });
    if let Some((key, value)) = selector.and_then(|s| parse_selector(s).ok()) {
        let expression = match value {
            Some(v) => json!({ "key": key, "operator": "In", "values": [v] }),
            None => json!({ "key": key, "operator": "Exists" }),
        };
        pod_spec["affinity"] = json!({ "nodeAffinity": {
            "requiredDuringSchedulingIgnoredDuringExecution": {
                "nodeSelectorTerms": [{ "matchExpressions": [expression] }]
            }
        } });
        pod_spec["tolerations"] = json!([{
            "key": "node.kubernetes.io/unschedulable",
            "operator": "Exists",
            "effect": "NoSchedule"
        }]);
    }
    let mut manifest = json!({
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
                        "apiGroups": ["kubedt.unibo-dslab-projects.github.io"],
                        "resources": ["sources", "templates", "digitaltwins"],
                        "verbs": ["*"]
                    },
                    {
                        "apiGroups": ["metrics.k8s.io"],
                        "resources": ["pods"],
                        "verbs": ["get", "list"]
                    },
                    // CPU readings, through the CPU reader DaemonSet's pods.
                    {
                        "apiGroups": [""],
                        "resources": ["pods/exec"],
                        "verbs": ["create"]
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
            node_agent::daemonset(ns, &opts.agent_image, &opts.agent_pull_policy),
            {
                "apiVersion": "batch/v1",
                "kind": "Job",
                "metadata": { "name": job, "namespace": ns },
                "spec": {
                    "backoffLimit": 0,
                    "ttlSecondsAfterFinished": 86400,
                    "template": { "spec": pod_spec }
                }
            }
        ]
    });
    if let Some(rules) = manifest["items"][2]["rules"].as_array_mut() {
        rules.extend(pull_secret_rules(opts.image_pull_secret.as_deref()));
    }
    manifest
}

/// `kubectl apply` of a manifest.
pub(crate) async fn apply(manifest: &serde_json::Value) -> Result<()> {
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

/// Returns why the Job's pod cannot start (wrong image, pull errors, ...), if it
/// cannot; fails only if kubectl does.
async fn pod_unstartable_reason(ns: &str, job: &str) -> Result<Option<String>> {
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
            return Ok(Some(reason.to_string()));
        }
    }
    Ok(None)
}

/// Streams the Job's logs until it finishes, then extracts the report.
///
/// Only the Job failing or its pod being unable to start are fatal; a failed
/// kubectl call or a broken log stream is retried (see [`Failures`]).
async fn follow(ns: &str, job: &str) -> Result<Report> {
    let target = format!("job/{job}");
    let mut attached = false;
    let mut failures = Failures(0);
    loop {
        let state = match job_state(ns, job).await {
            Ok(state) => {
                failures.reset();
                state
            }
            Err(e) => {
                failures.record(e)?;
                tokio::time::sleep(Duration::from_secs(2)).await;
                continue;
            }
        };
        match state {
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
        match cmd.stdout(Stdio::piped()).stderr(Stdio::null()).spawn() {
            Ok(mut child) => {
                if let Some(stdout) = child.stdout.take() {
                    let mut lines = BufReader::new(stdout).lines();
                    // A broken stream is reattached on the next iteration.
                    while let Ok(Some(line)) = lines.next_line().await {
                        attached = true;
                        if !line.starts_with(REPORT_MARKER) {
                            eprintln!("  | {line}");
                        }
                    }
                }
                let _ = child.wait().await;
            }
            Err(e) => failures.record(anyhow!(e).context("starting kubectl logs"))?,
        }

        if !attached {
            // Pod not started yet.
            match pod_unstartable_reason(ns, job).await {
                Ok(Some(reason)) => bail!("the benchmark pod cannot start: {reason}"),
                Ok(None) => {}
                Err(e) => failures.record(e)?,
            }
        }
        // The pod may have finished before the Job status is updated.
        tokio::time::sleep(Duration::from_secs(2)).await;
    }

    // The full log is read again so that the report is found even if the
    // stream above was interrupted.
    let out = loop {
        match run_checked(kubectl().args(["logs", &target, "-n", ns])).await {
            Ok(out) => break out,
            Err(e) => {
                failures.record(e)?;
                tokio::time::sleep(Duration::from_secs(2)).await;
            }
        }
    };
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

#[cfg(test)]
mod failure_tests {
    use super::*;

    #[test]
    fn gives_up_only_after_consecutive_failures() {
        let mut f = Failures(0);
        for _ in 1..MAX_CONSECUTIVE_FAILURES {
            assert!(f.record(anyhow!("boom")).is_ok());
        }
        f.reset();
        for _ in 1..MAX_CONSECUTIVE_FAILURES {
            assert!(f.record(anyhow!("boom")).is_ok());
        }
        let err = f.record(anyhow!("boom")).unwrap_err();
        assert!(err.is::<LostTrack>());
    }

    #[test]
    fn may_read_the_image_pull_secret() {
        #[derive(clap::Parser)]
        struct T {
            #[command(flatten)]
            g: GlobalOpts,
        }
        let secret_rules = |args: &[&str]| {
            let opts = <T as clap::Parser>::parse_from(args).g;
            let m = agent_manifest(&opts, "job", &[], None);
            assert_eq!(m["items"][2]["kind"], "ClusterRole");
            m["items"][2]["rules"]
                .as_array()
                .unwrap()
                .iter()
                .filter(|r| r["resources"][0] == "secrets")
                .cloned()
                .collect::<Vec<_>>()
        };
        assert!(secret_rules(&["t"]).is_empty());
        let rules = secret_rules(&["t", "--image-pull-secret", "ghcr-pull"]);
        assert_eq!(rules[0]["resourceNames"], serde_json::json!(["ghcr-pull"]));
        assert_eq!(rules[1]["verbs"], serde_json::json!(["create"]));
    }

    #[test]
    fn selects_the_harness_nodes_by_label() {
        let nodes = serde_json::json!({ "items": [
            { "metadata": { "name": "k8s-control", "labels": { "node.kubernetes.io/microk8s-controlplane": "microk8s-controlplane" } }, "spec": {} },
            { "metadata": { "name": "k8s-worker1", "labels": { "node.kubernetes.io/microk8s-worker": "microk8s-worker" } }, "spec": {} },
            { "metadata": { "name": "k8s-worker2", "labels": {} }, "spec": { "unschedulable": true } }
        ] });
        let cp = "node.kubernetes.io/microk8s-controlplane";
        assert_eq!(
            super::select_nodes(&nodes, cp).unwrap(),
            vec!["k8s-control"]
        );
        assert_eq!(
            super::select_nodes(&nodes, &format!("{cp}=microk8s-controlplane")).unwrap(),
            vec!["k8s-control"]
        );
        assert!(super::select_nodes(&nodes, &format!("{cp}=other")).is_err());
        // The only other schedulable node would be cordoned too.
        assert!(super::select_nodes(&nodes, "node.kubernetes.io/microk8s-worker").is_ok());
        let alone = serde_json::json!({ "items": [
            { "metadata": { "name": "solo", "labels": { "role": "cp" } }, "spec": {} }
        ] });
        assert!(super::select_nodes(&alone, "role").is_err());
        assert!(super::parse_selector("a,b").is_err());
        assert!(super::parse_selector("a!=b").is_err());
    }

    #[test]
    fn foreign_pods_on_the_harness_node() {
        let pods = serde_json::json!({ "items": [
            { "metadata": { "namespace": "kube-system", "name": "coredns" } },
            { "metadata": { "namespace": "x", "name": "ds", "ownerReferences": [{ "kind": "DaemonSet" }] } },
            { "metadata": { "namespace": "kubedt-bench", "name": "job" } },
            { "metadata": { "namespace": "k8s-system", "name": "k8s-vernemq-0" } }
        ] });
        assert_eq!(
            super::foreign_pods(&pods, "kubedt-bench"),
            vec!["k8s-system/k8s-vernemq-0"]
        );
    }
}

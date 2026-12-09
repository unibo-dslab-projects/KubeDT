# Running the benchmarks

All commands assume `R=~/progetti/uni/KubeDT`.

## 0. Before you start

- `main` is **10 commits ahead of `origin/main`**, all in `control-plane/`.
  CI has not built an operator image with them, so build it yourself (step 2)
  or push first and use the CI image (`docker.io/eugeniotampieri/kubedt-operator:<sha>`).
  Data-plane images (`docker.io/eugeniotampieri/kubedt-*:latest`) are unchanged.
- Pick the cluster and point kubectl at it:
  ```sh
  kubectl config get-contexts
  kubectl config use-context <ctx>
  kubectl get nodes
  ```
  On 2026-10-23 the `default` context answered "You must be logged in to the
  server": refresh its credentials (or pick `cinema` / `im4`) first.
- The memory test reads `metrics.k8s.io`: check `kubectl top pods -A` works.
  k3s ships metrics-server; kind does not (install it with
  `kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml`
  and add `--kubelet-insecure-tls` to its args).
- Note the cluster version (`kubectl version`) for step 3.

## 1. Generate the code the operator build needs

`control-plane/proto/*.pb.go` already exists locally. The ANTLR parser does not:

```sh
cd $R/control-plane/expressions && ./generate.sh     # needs java (present)
cd $R/control-plane && make manifests generate        # CRDs + deepcopy
go build ./...                                        # sanity check
```

## 2. Build and install the operator (with its VerneMQ)

```sh
cd $R/control-plane
IMG=docker.io/eugeniotampieri/kubedt:dev
make docker-build IMG=$IMG CONTAINER_TOOL=podman
```

Get the image into the cluster:

- **k3s**: `podman save $IMG | sudo k3s ctr images import -`
- **kind**: `podman save $IMG -o /tmp/op.tar && kind load image-archive /tmp/op.tar`
- **remote cluster**: `podman push $IMG` (then it pulls from Docker Hub)

Deploy (CRDs, RBAC, manager, VerneMQ, all in `k8s-system`):

```sh
make deploy IMG=$IMG
kubectl -n k8s-system rollout status deploy/k8s-controller-manager
kubectl -n k8s-system rollout status deploy/k8s-vernemq
```

If an older operator was already running: `make undeploy` first, or at least
`kubectl -n k8s-system rollout restart deploy/k8s-controller-manager` after deploy.

## 3. Build the harness image

```sh
cd $R/testing
cargo test                                             # quick check
podman build --build-arg KUBECTL_VERSION=v1.34.1 \
  -t docker.io/library/kubedt-bench:dev .               # match the cluster's minor version
podman save docker.io/library/kubedt-bench:dev | sudo k3s ctr images import -   # or kind load / push
```

If you push it to a registry instead, pass `--agent-image <ref>` to every run below.

## 4. Smoke test (≈2 min)

Run from `$R/testing`. The local process only starts a Job in `kubedt-bench`,
streams its logs and saves the report.

```sh
cargo run --release -- --provider k8s --runs 1 convergence --dts 1
```

Expect a table with `convergence_s` and `cp_*_available_s` metrics, and
`Raw results written to bench-out/results/convergence-<ts>.json`.

If it fails, look at:
```sh
kubectl -n kubedt-bench get pods
kubectl -n kubedt-bench-1 get pods,sources,templates,digitaltwins
kubectl -n k8s-system logs deploy/k8s-controller-manager
```

## 5. The real runs

One at a time (each deploys into `kubedt-bench-<n>`, so they must not overlap).
Defaults: `--runs 10`, `--converge-timeout 600`.

```sh
B="cargo run --release -- --provider k8s"

$B convergence --dts 1,10,100
$B memory --dts 1,10,100 --rate 1 --duration 60
$B memory --dts 1,10,100 --rate 0              # idle baseline
$B latency throughput --duration 30
$B latency scale --dts 10,100 --rate 1 --duration 60
$B latency scale --dts 1000 --rate 1 --duration 60   # only if 100 was healthy
$B latency scale --dts 1,10 --rate 10,50 --duration 60   # higher rates, few sizes
$B latency saturation --runs 3                         # DTs that saturate the CPU
```

**Higher rates.** `--rate` takes a list: every `--dts` value runs at each rate,
labelled `rate=<r>,dts=<n>`. Keep the sizes few, since the grid grows fast.

**Saturation.** `latency saturation` runs one closed-loop client per DT. Each client
publishes a value, waits for it on its DT's WebSocket (or `--timeout-ms`), and
publishes the next. A client has at most one value in flight, and replies are routed
by DT, so the clients never confuse each other's replies. Starting from
`--start-dts` (1), the number of DTs doubles until the busiest machine's CPU
utilization (`node_cpu_util_max`, mean over the runs) reaches `--threshold` (0.9).
Then a binary search between the last unsaturated and the first saturated size
narrows it to within `--precision` (10%; 0 for exact). It never goes beyond
`--max-dts` (256). A size whose deployment fails (e.g. it does not converge) counts
as saturated, and its error is recorded. `parameters.saturating_dts` is the answer
(`null` if `--max-dts` did not saturate). `probes` lists every size in the order
tried, and every size gets its own configuration with `clients`,
`throughput_msg_s`, `client_throughput_msg_s_*` (fairness across DTs), latency and
`node_cpu_util_{max,mean}`. The measurement starts once every client has done
`--warmup` round trips (20), and lasts `--duration` (60 s). `complexity --test
saturation` gives the saturating size at every level (in `steps[].test_parameters`).

**Where the harness runs.** The launcher pins the harness Job to the nodes with the
label `--agent-node-selector` (`key` or `key=value`; default
`node.kubernetes.io/microk8s-controlplane`, MicroK8s's control plane). It first
cordons those nodes by label (`kubectl cordon -l <label>`). The system under test
then lands on the other nodes, and the harness has its node to itself (DaemonSets,
such as the CPU reader, still run there). Afterwards it uncordons the nodes it
cordoned, by the same label. Nodes that were already cordoned stay cordoned. It
warns about pods already running there (e.g. an operator deployed before the
cordon). Delete those pods to move them, or cordon before deploying the operator,
as CI does. Those nodes are left out of `node_cpu_util_*` and reported as
`harness_node_cpu_util`. On a cluster labelled differently, pass its label (e.g.
`node-role.kubernetes.io/control-plane`). `--agent-node-selector none` restores the
old behaviour (no pin, no cordon). Cordoning needs `nodes` patch rights for whoever
launches.

Tips:
- Run them inside `tmux`: a run with `--dts 100` × 10 runs takes a while.
- Do the 1000-DT scale last and alone; raise `--converge-timeout` if it times out.
- Each command saves its own JSON in `bench-out/results/`; copy that folder
  somewhere safe at the end of the day.

## 6. Template complexity

Every group (one measured DT, `bdt-<i>`) can be more than one slot fed by one
Source. `--profile` shapes it, for any test:

| Key             | Meaning                                                                 |
|-----------------|-------------------------------------------------------------------------|
| `props`         | extra exposed slots (`pad<k>`), fed by the leaf's first Source           |
| `depth`         | chain of expressions `step1 .. value`, each `{{prev}} + 1`               |
| `width`         | Sources per leaf, summed by the first expression (needs `depth >= 1`)    |
| `ops`           | operators per expression (`+ 1 * 1 * ..`): CPU work, no extra pods      |
| `compose_depth` | composite twins above the leaves (`includes`), each adding `+ 1`        |
| `compose_fanin` | leaves summed by the first composite (needs `compose_depth >= 1`)       |

The harness publishes `v` to every Source of the group and expects exactly
`compose_fanin * (width * v + depth) + compose_depth` on `bdt-<i>`'s `value`, so it
also checks that the result is right. Every
expression is one evaluator pod per twin in KubeDT: a group has
`compose_fanin * depth + compose_depth` of them, `compose_fanin * width` Sources and
`compose_fanin + compose_depth` twins (reported as `topology_*` metrics).

Named levels, from the simplest (`L0`, the default, the benchmark as before) up:

| Level | Profile                                                   | Pods per group* |
|-------|-----------------------------------------------------------|-----------------|
| L0    | (default)                                                 | 2               |
| L1    | `props=4`                                                 | 2               |
| L2    | `depth=1`                                                 | 3               |
| L3    | `depth=4`                                                 | 6               |
| L4    | `depth=4,width=2,ops=10`                                  | 7               |
| L5    | `depth=1,compose_depth=1`                                 | 5               |
| L6    | `depth=1,compose_depth=3`                                 | 9               |
| L7    | `depth=2,compose_depth=1,compose_fanin=4`                 | 18              |
| L8    | `props=8,depth=4,width=2,compose_depth=2,compose_fanin=2` | 18              |

\* Sources + twins + evaluators. Size `--dts` accordingly: L8 with `--dts 100` is
1800 pods.

```sh
$B --profile L3 latency scale --dts 10                     # one level, any test
$B complexity --test scale --dts 1,10 --duration 30        # L0..L8, one report
$B complexity --test convergence --levels L0,L2,L5 --dts 10
$B complexity --test memory --dts 10 --rate 1
$B --profile depth=1 complexity --test scale --sweep compose_depth=0,1,2,4
```

Configurations are labelled `level=L3,dts=10` (or `compose_depth=2,dts=10`).
Extra metrics: `other_events` (events for properties other than `value`, e.g. the
padding) and `intermediate` (with fan-in, the partial results of an expression
re-evaluated as each input arrives; without fan-in, such values count as
`unexpected`). `--architecture monolith` builds the same topology
(`MONOLITH_PROFILE`).

## 7. CPU usage

Every run reads each container's cumulative CPU time right before the test and
right after it. The same counters are used on both providers, read live:

- **compose**: `usage_usec` in the container's cgroup v2 `cpu.stat`, found from
  the host through the container's PID (the images have no shell).
- **k8s**: the same files, read on every node by a DaemonSet the launcher creates
  in the harness's namespace (`kubedt-bench-cpu`, the harness image running
  `cpu-agent`, with the host's `/sys/fs/cgroup` mounted read-only). The harness
  `kubectl exec`s `cpu-read` in each of its pods. Each container's cgroup is found
  by its container ID, in the benchmark namespace and the operator's (`operator:`
  roles). The harness's ClusterRole gets `pods/exec` create. Whoever launches it
  needs that right too, and the right to create a DaemonSet with a `hostPath`
  volume.

Both need a cgroup v2 host. The deltas are reported by role as `cpu_test_*_s`,
during the test (left out when the test does nothing after convergence, as
`convergence`), with `cpu_test_sut_cores` the average number of cores used.
Starting and tearing down the deployment are not measured.

`sut` is the system under test: every role but `external_broker` (on k8s
`operator` and `broker` include the whole operator namespace, as for memory). A
failed reading only skips the CPU metrics of that run, with a warning.

The closed-loop tests (`latency throughput`, `latency saturation`) also report how
busy the machines were: `node_cpu_util_max` (the busiest) and `node_cpu_util_mean`.
This is busy time over CPUs, from `/proc/stat` (everything but idle and iowait), so
it includes the harness and the external broker. On compose it covers the host. On
k8s it covers every node, read by the same DaemonSet.

## 8. If something goes wrong

- **Ctrl-C once**: the harness finishes the current step, tears down, stops.
  Twice: exits immediately (the Job deletes its namespace on SIGTERM).
- **"lost track of the benchmark Job"**: the Job is still running. Follow it with
  `kubectl logs -f job/<name> -n kubedt-bench`; the report is the line starting
  with `KUBEDT_BENCH_REPORT` (copy the JSON after it).
- **Leftover namespaces** from a crashed run: `kubectl delete ns kubedt-bench-<n>`
  (the next run also cleans up the namespace it needs).
- **Pod can't start (`ErrImagePull`...)**: the image wasn't imported on the node
  that runs it; re-import, or push and use `--agent-image` / a registry IMG.
- **DTs never converge**: check that Source/DigitalTwin pods pull
  `kubectl -n kubedt-bench-<n> describe pod <pod>`, and the operator logs.

## Alternative: compose provider (no cluster)

From `$R/testing` (note `--kubedt ..`: the default `../KubeDT` is wrong from here):

```sh
cargo run --release -- --provider compose --kubedt .. --runs 1 convergence --dts 1
```

It builds `dtc` in a `golang` container on first use and uses podman by default
(`--engine docker` to switch).

## Baseline: the monolith

`--architecture monolith` runs the same workload against `baseline/monolith`
(same topology, same metrics), so the reports can be compared with the KubeDT ones.

**compose provider**: the monolith runs as a container from `--monolith-image`
(default `ghcr.io/unibo-dslab-projects/kubedt/kubedt-monolith:latest`, built by CI and pushed to GHCR only; to use a local build, pass `--monolith-image` and and
pass `--no-pull`). DT `i` is on `--host-port-base + i`, as with KubeDT.

```sh
cd testing
cargo run --release -- --provider compose --architecture monolith --runs 1 convergence --dts 1
cargo run --release -- --provider compose --architecture monolith memory --dts 1,10,100
```

**k8s provider**: a Deployment and Service from the same image; no operator is involved, so
`cp_*` metrics are absent and the operator's memory is not counted.

The GHCR image is private: create a pull secret in the harness's namespace and name it with
`--image-pull-secret`; the harness copies it into every benchmark namespace (CI does the same
with its `GITHUB_TOKEN`). On compose, `docker login ghcr.io` first.

```sh
kubectl create namespace kubedt-bench
kubectl -n kubedt-bench create secret docker-registry ghcr-pull --docker-server=ghcr.io \
  --docker-username=<github user> --docker-password=<token with read:packages>
cargo run --release -- --provider k8s --architecture monolith --image-pull-secret ghcr-pull latency scale --dts 10,100
```

```sh
cargo run --release -- --provider k8s --architecture monolith latency scale --dts 10,100
```

## Native vs JVM data plane

CI builds every data-plane image twice (`containers.yml`): the GraalVM native image KubeDT
ships (Docker Hub and GHCR, `<sha>`/`latest`) and a plain JVM build (`data-plane/jvm.Dockerfile`,
Temurin 25 JRE), pushed to GHCR only as `ghcr.io/unibo-dslab-projects/kubedt/kubedt-*:<sha>-jvm`
(`latest-jvm` on `main`). The `variants` workflow runs the same compose benchmarks with both on
one hosted runner each and puts the key metrics side by side in the run summary
(`testing/compare-variants.py`; artifact `variants`).

`dtc` and the operator pick the data-plane images from two environment variables, so the JVM
builds need no rebuild of either:

```sh
export KUBEDT_IMAGE_REPOSITORY=ghcr.io/unibo-dslab-projects/kubedt/kubedt-
export KUBEDT_IMAGE_TAG=<sha>-jvm
cargo run --release -- --provider compose --engine docker --runs 1 convergence --dts 1
# k8s: the same variables on the operator
kubectl -n k8s-system set env deploy/k8s-controller-manager \
  KUBEDT_IMAGE_REPOSITORY=ghcr.io/unibo-dslab-projects/kubedt/kubedt- KUBEDT_IMAGE_TAG=<sha>-jvm
```

Compare two report folders by hand with `python3 testing/compare-variants.py <native> <jvm>`.

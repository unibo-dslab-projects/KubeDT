# Running the benchmarks

All commands assume `R=~/progetti/uni/DSDDT`.

## 0. Before you start

- `main` is **10 commits ahead of `origin/main`**, all in `control-plane/`.
  CI has not built an operator image with them, so build it yourself (step 2)
  or push first and use the CI image (`docker.io/eugeniotampieri/dsddt-operator:<sha>`).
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
IMG=docker.io/eugeniotampieri/dsddt:dev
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
  -t docker.io/library/dsddt-bench:dev .               # match the cluster's minor version
podman save docker.io/library/dsddt-bench:dev | sudo k3s ctr images import -   # or kind load / push
```

If you push it to a registry instead, pass `--agent-image <ref>` to every run below.

## 4. Smoke test (≈2 min)

Run from `$R/testing`. The local process only starts a Job in `dsddt-bench`,
streams its logs and saves the report.

```sh
cargo run --release -- --provider k8s --runs 1 convergence --dts 1
```

Expect a table with `convergence_s` and `cp_*_available_s` metrics, and
`Raw results written to bench-out/results/convergence-<ts>.json`.

If it fails, look at:
```sh
kubectl -n dsddt-bench get pods
kubectl -n dsddt-bench-1 get pods,sources,templates,digitaltwins
kubectl -n k8s-system logs deploy/k8s-controller-manager
```

## 5. The real runs

One at a time (each deploys into `dsddt-bench-<n>`, so they must not overlap).
Defaults: `--runs 5`, `--converge-timeout 600`.

```sh
B="cargo run --release -- --provider k8s"

$B convergence --dts 1,10,100
$B memory --dts 1,10,100 --rate 1 --duration 60
$B memory --dts 1,10,100 --rate 0              # idle baseline
$B latency throughput --duration 30
$B latency scale --dts 10,100 --rate 1 --duration 60
$B latency scale --dts 1000 --rate 1 --duration 60   # only if 100 was healthy
```

Tips:
- Run them inside `tmux`: a run with `--dts 100` × 5 runs takes a while.
- Do the 1000-DT scale last and alone; raise `--converge-timeout` if it times out.
- Each command saves its own JSON in `bench-out/results/`; copy that folder
  somewhere safe at the end of the day.

## 6. If something goes wrong

- **Ctrl-C once**: the harness finishes the current step, tears down, stops.
  Twice: exits immediately (the Job deletes its namespace on SIGTERM).
- **"lost track of the benchmark Job"**: the Job is still running. Follow it with
  `kubectl logs -f job/<name> -n dsddt-bench`; the report is the line starting
  with `DSDDT_BENCH_REPORT` (copy the JSON after it).
- **Leftover namespaces** from a crashed run: `kubectl delete ns dsddt-bench-<n>`
  (the next run also cleans up the namespace it needs).
- **Pod can't start (`ErrImagePull`...)**: the image wasn't imported on the node
  that runs it; re-import, or push and use `--agent-image` / a registry IMG.
- **DTs never converge**: check that Source/DigitalTwin pods pull
  `kubectl -n dsddt-bench-<n> describe pod <pod>`, and the operator logs.

## Alternative: compose provider (no cluster)

From `$R/testing` (note `--dsddt ..`: the default `../DSDDT` is wrong from here):

```sh
cargo run --release -- --provider compose --dsddt .. --runs 1 convergence --dts 1
```

It builds `dtc` in a `golang` container on first use and uses podman by default
(`--engine docker` to switch).

## Baseline: the monolith

`--architecture monolith` runs the same workload against `baseline/monolith`
(same topology, same metrics), so the reports can be compared with the DSDDT ones.

**compose provider**: the monolith runs as a container from `--monolith-image`
(default `ghcr.io/unibo-dslab-projects/dsddt/kubedt-monolith:latest`, built by CI and pushed to GHCR only; to use a local build, pass `--monolith-image` and and
pass `--no-pull`). DT `i` is on `--host-port-base + i`, as with DSDDT.

```sh
cd testing
cargo run --release -- --provider compose --architecture monolith --runs 1 convergence --dts 1
cargo run --release -- --provider compose --architecture monolith memory --dts 1,10,100
```

**k8s provider**: a Deployment and Service from the same image; no operator is involved, so
`cp_*` metrics are absent and the operator's memory is not counted.

```sh
cargo run --release -- --provider k8s --architecture monolith latency scale --dts 10,100
```

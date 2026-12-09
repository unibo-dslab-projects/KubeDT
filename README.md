# KubeDT

KubeDT runs Digital Twins on Kubernetes. You describe data sources, twin templates and
twins as custom resources; an operator turns them into the workloads that collect the
data, compute the derived properties and expose each twin.

## How it works

Three custom resources, in the `kubedt.unibo-dslab-projects.github.io/v1` API group:

- **Source**: an external data source (MQTT or HTTP polling) and the measures it
  `provides`, each with a name, a unit and a type.
- **Template**: the properties of a kind of twin. Each property is filled by a `Slot`
  (bound to a Source measure), an `Expression` over other properties, or `ExternalLogic`.
- **DigitalTwin**: a twin made from a Template, binding its slots to Source measures.

```yaml
apiVersion: kubedt.unibo-dslab-projects.github.io/v1
kind: DigitalTwin
metadata:
  name: engine
spec:
  template:
    name: engine
    with:
      rpm: source-sample/pressure   # <source>/<measure>
```

More examples are in [`control-plane/config/samples`](control-plane/config/samples).

The system is split in two:

- **Control plane** (Go, [kubebuilder](https://book.kubebuilder.io)): the operator
  reconciles the resources above into Deployments, and deploys the MQTT broker (VerneMQ)
  the components talk through. Expressions are parsed with ANTLR and shipped to the data
  plane as protobuf.
- **Data plane** (Kotlin and Scala): the Source adapters (`mqtt`, `http-polling`), the
  expression evaluator (`application`) and the Digital Twin service (`digitaltwin`).
  Every component is published both as a GraalVM native image and as a JVM image, so
  the two can be compared.

`dtc` renders the same resources into a `docker-compose.yaml` instead, to run a system
without Kubernetes.

## Repository layout

| Path | Contents |
|---|---|
| `control-plane/` | Operator (`cmd/manager`), `dtc` (`cmd/dtc`), CRDs and manifests (`config/`), expression grammar (`expressions/`) |
| `data-plane/` | JVM components and their Dockerfiles (`common.Dockerfile` native, `jvm.Dockerfile` JVM) |
| `proto/` | Protobuf messages shared by the control plane and the data plane |
| `testing/` | Benchmark harness (Rust); see [`testing/RUNBOOK.md`](testing/RUNBOOK.md) |
| `Makefile` | Single entry point for tools, code generation, builds, tests and images |

## Building

Every part keeps its own build tool (`control-plane/Makefile`, Gradle, Cargo); the root
`Makefile` drives them all.

### Tools

```sh
make tools     # install whatever is missing into .tools/
make doctor    # show which tools are used, and from where
```

`make tools` installs Go, a JDK (GraalVM) and Rust only if they are not already on your
`PATH`, plus pinned versions of protoc, protoc-gen-go, ANTLR and the kubebuilder tools
(`controller-gen`, `kustomize`, `setup-envtest`). Tools in `.tools/` take precedence over
the system ones; `make clean-tools` removes them.

You need `curl`, `tar`, `unzip` and `git` beforehand, and `podman` or `docker` for the
images. The native images also need GraalVM's `native-image`: `make tools-native`.

### Common targets

```sh
make           # generate code and build everything
make test      # every unit test (control plane with envtest, data plane, harness)
make gen       # only the generated Go code (protobuf, ANTLR)
make images    # every image, tagged localhost/kubedt-*:dev
make help      # every target
```

Each of `build` and `test` also comes per part: `-go`, `-jvm`, `-rust`. Images come as
`image-operator`, `images-native`, `images-jvm` and `image-bench`; set `IMAGE_PREFIX`,
`IMAGE_TAG` or `CONTAINER_TOOL` to change how they are built. CI tags and pushes the
published images.

The generated Go code (`control-plane/proto/`, the ANTLR parser in
`control-plane/expressions/`) is not committed: run `make gen` (or any build) before
building the control plane by hand. The JVM build generates its own protobuf code.

## Running

### On Kubernetes

```sh
cd control-plane
make install                     # CRDs
make deploy IMG=<operator image> # operator and broker
kubectl apply -k config/samples/
```

For a local cluster with kind, see [`control-plane/testing.md`](control-plane/testing.md).

The operator pulls the data-plane images from `docker.io/eugeniotampieri/kubedt-<component>`,
with the tag of the release it was built from. Override them at run time with
`KUBEDT_IMAGE_REPOSITORY` (e.g. `ghcr.io/unibo-dslab-projects/kubedt/kubedt-`) and
`KUBEDT_IMAGE_TAG` (e.g. `<sha>-jvm` for the JVM builds). The broker address comes from
`--broker-address` or `KUBEDT_BROKER_ADDRESS`.

### With Docker Compose

```sh
make build-go
cd <directory with the Source, Template and DigitalTwin YAML files>
<repo>/control-plane/bin/dtc     # writes docker-compose.yaml
docker compose up
```

`dtc` reads every resource under the current directory. It does not read Kubernetes
Secrets: give credentials inline.

## Benchmarks

The harness in `testing/` deploys a workload on Docker Compose or Kubernetes and measures
latency, load, CPU and memory use, convergence and saturation, for KubeDT or a single-process baseline. See
[`testing/RUNBOOK.md`](testing/RUNBOOK.md).

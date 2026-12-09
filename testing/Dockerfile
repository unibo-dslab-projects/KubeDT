# Image of the harness run in the cluster by `--provider k8s`.
#
# On k3s, build and import it into containerd (no registry needed):
#   podman build -t docker.io/library/kubedt-bench:dev .
#   podman save docker.io/library/kubedt-bench:dev | sudo k3s ctr images import -

FROM docker.io/library/rust:1-trixie AS build
# Should match the cluster's minor version.
ARG KUBECTL_VERSION=v1.34.1
RUN curl -fsSLo /usr/local/bin/kubectl \
        "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/$(dpkg --print-architecture)/kubectl" \
    && chmod 755 /usr/local/bin/kubectl
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN cargo build --release --locked

FROM docker.io/library/debian:trixie-slim
COPY --from=build /usr/local/bin/kubectl /usr/local/bin/kubectl
COPY --from=build /src/target/release/kubedt_testing /usr/local/bin/kubedt_testing
ENTRYPOINT ["/usr/local/bin/kubedt_testing"]

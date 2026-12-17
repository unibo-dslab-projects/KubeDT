# A data-plane component built from the Rust workspace, the alternative to the GraalVM native
# image of ../data-plane/common.Dockerfile, with the same entry point. The context is the
# repository root, as the protobuf code is generated from ../proto (see ../.dockerignore):
#
#   docker build -f data-plane-rs/Dockerfile --build-arg BINARY=kubedt-source-mqtt .
#
# BINARY is one of kubedt-source-mqtt, kubedt-source-http-polling, kubedt-source-expression
# and kubedt-digitaltwin; `make images-rs` builds them all.
# Pinned: the version the benchmarked images were built with.
FROM docker.io/library/rust:1.100.1-trixie AS build
ARG BINARY
# The protoc that protos/build.rs runs, where `make tools` installs it: google-protobuf needs
# this exact release, newer than Debian's. The image already has curl and unzip.
ARG PROTOC_VERSION=37.0
RUN set -eux; \
    case "$(dpkg --print-architecture)" in \
        amd64) arch=x86_64 ;; \
        arm64) arch=aarch_64 ;; \
        *) echo "unsupported architecture" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo /tmp/protoc.zip \
        "https://github.com/protocolbuffers/protobuf/releases/download/v${PROTOC_VERSION}/protoc-${PROTOC_VERSION}-linux-${arch}.zip"; \
    mkdir -p /src/.tools; \
    unzip -q /tmp/protoc.zip -d "/src/.tools/protoc-${PROTOC_VERSION}"; \
    rm /tmp/protoc.zip
WORKDIR /src
COPY proto ./proto
COPY data-plane-rs ./data-plane-rs
WORKDIR /src/data-plane-rs
# The registry and the target directory are cached across builds, so the images after the
# first only build their own crate; the binary is copied out of the cache.
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/data-plane-rs/target \
    cargo build --release --locked --bin "${BINARY}" \
    && cp "target/release/${BINARY}" /application

# glibc and libgcc only: TLS is rustls, so no OpenSSL.
FROM gcr.io/distroless/cc-debian13:latest
COPY --from=build /application /opt/application
CMD ["/opt/application"]

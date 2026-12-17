# One entry point for the whole repository. Each part keeps its own build tool, which this
# file only drives:
#   - control plane (Go): control-plane/Makefile (kubebuilder)
#   - data plane (Kotlin/Scala): Gradle, from the repository root
#   - data plane (Rust): Cargo, in data-plane-rs/
#   - benchmark harness (Rust): Cargo, in testing/
#
# Getting started:
#   make tools     install what is missing (pinned versions, into .tools/)
#   make doctor    show which tools are used and from where
#   make           generate code and build everything
#   make test      run every unit test
#   make help      list all targets

SHELL := /usr/bin/env bash -o pipefail
.SHELLFLAGS := -ec
.DEFAULT_GOAL := build

ROOT := $(CURDIR)
TOOLS := $(ROOT)/.tools

# Versions

# Go is installed (if missing) at the version go.mod asks for; a newer system Go also works.
GO_VERSION ?= $(shell awk '$$1 == "go" { print $$2 }' control-plane/go.mod)
# protoc matches the protobuf-java runtime (protobufVersion in build.gradle.kts: 4.33.1).
PROTOC_VERSION ?= 37.0
# protoc-gen-go matches the protobuf Go runtime in go.mod, so generated code and runtime agree.
PROTOC_GEN_GO_VERSION ?= $(shell awk '$$1 == "google.golang.org/protobuf" { print $$2 }' control-plane/go.mod)
ANTLR_VERSION ?= 4.13.2
# The JDK used for Gradle and ANTLR when no `java` is installed, and for the native images.
GRAALVM_VERSION ?= 24
RUST_TOOLCHAIN ?= stable

# Platform

OS := $(shell uname -s | tr '[:upper:]' '[:lower:]')
ARCH := $(shell uname -m)
ifeq ($(filter $(ARCH),x86_64 amd64),)
GO_ARCH := arm64
PROTOC_ARCH := aarch_64
GRAALVM_ARCH := aarch64
else
GO_ARCH := amd64
PROTOC_ARCH := x86_64
GRAALVM_ARCH := x64
endif
ifeq ($(OS),darwin)
PROTOC_OS := osx
GRAALVM_OS := macos
GRAALVM_SUBDIR := /Contents/Home
else
PROTOC_OS := linux
GRAALVM_OS := linux
GRAALVM_SUBDIR :=
endif

# Tool locations

GO_DIR := $(TOOLS)/go-$(GO_VERSION)
PROTOC_DIR := $(TOOLS)/protoc-$(PROTOC_VERSION)
PROTOC := $(PROTOC_DIR)/bin/protoc
PROTOC_GEN_GO := $(TOOLS)/protoc-gen-go-$(PROTOC_GEN_GO_VERSION)/protoc-gen-go
ANTLR_JAR := $(TOOLS)/antlr-$(ANTLR_VERSION)-complete.jar
GRAALVM_DIR := $(TOOLS)/graalvm-jdk-$(GRAALVM_VERSION)
GRAALVM_HOME_DIR := $(GRAALVM_DIR)$(GRAALVM_SUBDIR)
RUSTUP_DIR := $(TOOLS)/rustup
CARGO_DIR := $(TOOLS)/cargo

# Toolchains installed into .tools/ take precedence over the system ones.
export PATH := $(GO_DIR)/bin:$(CARGO_DIR)/bin:$(GRAALVM_HOME_DIR)/bin:$(PATH)
ifneq ($(wildcard $(GRAALVM_HOME_DIR)/bin/java),)
export JAVA_HOME := $(GRAALVM_HOME_DIR)
export GRAALVM_HOME := $(GRAALVM_HOME_DIR)
endif
ifneq ($(wildcard $(CARGO_DIR)/bin/cargo),)
export RUSTUP_HOME := $(RUSTUP_DIR)
export CARGO_HOME := $(CARGO_DIR)
endif

CURL := curl -fsSL --retry 3

# Project layout

# One Gradle task per module: a root-level task also reaches the grouping projects
# (`:data-plane`, ...), which have the Kotlin plugin but no repositories.
JVM_MODULES := \
	:data-plane:common \
	:data-plane:sources:common \
	:data-plane:sources:http-polling \
	:data-plane:sources:mqtt \
	:data-plane:sources:expression:evaluator \
	:data-plane:sources:expression:application \
	:data-plane:digitaltwin
# Data-plane images: name|project directory|main class.
JVM_APPS := \
	mqtt|data-plane/sources/mqtt|eu.eutampieri.kubedt.sources.mqtt.MainKt \
	http-polling|data-plane/sources/http-polling|eu.eutampieri.kubedt.sources.httppolling.MainKt \
	application|data-plane/sources/expression/application|eu.eutampieri.kubedt.sources.expression.MainKt \
	digitaltwin|data-plane/digitaltwin|eu.eutampieri.kubedt.digitaltwin.MainKt
# Data-plane images built from the Rust workspace: name|binary.
RS_APPS := \
	mqtt|kubedt-source-mqtt \
	http-polling|kubedt-source-http-polling \
	application|kubedt-source-expression \
	digitaltwin|kubedt-digitaltwin
DATA_PLANE_RS_MANIFEST := data-plane-rs/Cargo.toml
BENCH_MANIFEST := testing/Cargo.toml

GO_PROTOS := expression config type
GO_PROTO_OUT := $(patsubst %,control-plane/proto/%.pb.go,$(GO_PROTOS))
ANTLR_GRAMMAR := control-plane/expressions/Expression.g4
ANTLR_OUT := control-plane/expressions/expression_parser.go

GRADLE := ./gradlew
CONTAINER_TOOL ?= $(shell command -v podman >/dev/null 2>&1 && echo podman || echo docker)
IMAGE_PREFIX ?= localhost/
IMAGE_TAG ?= dev

##@ General

.PHONY: help
help: ## Show this help.
	@awk 'BEGIN { FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n" } \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Tools

.PHONY: tools
tools: tool-prerequisites tool-go tool-java tool-rust $(PROTOC) $(PROTOC_GEN_GO) $(ANTLR_JAR) tool-control-plane ## Install the tools needed to build and test (only the missing ones).
	@echo "Tools ready; run 'make doctor' to see which ones are used."

.PHONY: tools-native
tools-native: $(GRAALVM_HOME_DIR)/bin/native-image ## Install GraalVM, needed for the native data-plane images.

.PHONY: tool-prerequisites
tool-prerequisites:
	@missing=""; for t in curl tar unzip git; do command -v $$t >/dev/null 2>&1 || missing="$$missing $$t"; done; \
	if [ -n "$$missing" ]; then echo "Install these with your package manager first:$$missing" >&2; exit 1; fi

.PHONY: tool-go
tool-go:
	@if command -v go >/dev/null 2>&1; then echo "go: $$(command -v go)"; \
	else $(MAKE) --no-print-directory $(GO_DIR)/bin/go; fi

$(GO_DIR)/bin/go:
	@echo "Installing Go $(GO_VERSION) into $(GO_DIR)"
	@rm -rf $(GO_DIR) && mkdir -p $(GO_DIR)
	$(CURL) https://go.dev/dl/go$(GO_VERSION).$(OS)-$(GO_ARCH).tar.gz | tar -xz --strip-components=1 -C $(GO_DIR)

.PHONY: tool-java
tool-java:
	@if command -v java >/dev/null 2>&1; then echo "java: $$(command -v java)"; \
	else $(MAKE) --no-print-directory $(GRAALVM_HOME_DIR)/bin/native-image; fi

$(GRAALVM_HOME_DIR)/bin/native-image:
	@echo "Installing GraalVM JDK $(GRAALVM_VERSION) into $(GRAALVM_DIR)"
	@rm -rf $(GRAALVM_DIR) && mkdir -p $(GRAALVM_DIR)
	$(CURL) https://download.oracle.com/graalvm/$(GRAALVM_VERSION)/latest/graalvm-jdk-$(GRAALVM_VERSION)_$(GRAALVM_OS)-$(GRAALVM_ARCH)_bin.tar.gz \
		| tar -xz --strip-components=1 -C $(GRAALVM_DIR)

.PHONY: tool-rust
tool-rust:
	@if command -v cargo >/dev/null 2>&1; then echo "cargo: $$(command -v cargo)"; \
	else $(MAKE) --no-print-directory $(CARGO_DIR)/bin/cargo; fi

$(CARGO_DIR)/bin/cargo:
	@echo "Installing Rust ($(RUST_TOOLCHAIN)) into $(CARGO_DIR)"
	$(CURL) https://sh.rustup.rs | RUSTUP_HOME=$(RUSTUP_DIR) CARGO_HOME=$(CARGO_DIR) \
		sh -s -- -y --no-modify-path --profile minimal --default-toolchain $(RUST_TOOLCHAIN)

$(PROTOC):
	@echo "Installing protoc $(PROTOC_VERSION) into $(PROTOC_DIR)"
	@rm -rf $(PROTOC_DIR) && mkdir -p $(PROTOC_DIR)
	$(CURL) -o $(PROTOC_DIR).zip \
		https://github.com/protocolbuffers/protobuf/releases/download/v$(PROTOC_VERSION)/protoc-$(PROTOC_VERSION)-$(PROTOC_OS)-$(PROTOC_ARCH).zip
	unzip -q -o $(PROTOC_DIR).zip -d $(PROTOC_DIR)
	@rm -f $(PROTOC_DIR).zip

$(PROTOC_GEN_GO):
	@echo "Installing protoc-gen-go $(PROTOC_GEN_GO_VERSION)"
	GOBIN=$(dir $@) go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)

$(ANTLR_JAR):
	@echo "Installing ANTLR $(ANTLR_VERSION)"
	@mkdir -p $(TOOLS)
	$(CURL) -o $@.tmp https://www.antlr.org/download/antlr-$(ANTLR_VERSION)-complete.jar
	@mv $@.tmp $@

# controller-gen, kustomize and setup-envtest, pinned and installed by the kubebuilder Makefile.
.PHONY: tool-control-plane
tool-control-plane:
	$(MAKE) -C control-plane controller-gen kustomize envtest

.PHONY: doctor
doctor: ## Show the tools in use, their location and version.
	@show() { if command -v "$$1" >/dev/null 2>&1; then printf '  %-16s %s\n' "$$1" "$$(command -v $$1)"; \
		else printf '  %-16s MISSING (%s)\n' "$$1" "$$2"; fi; }; \
	pinned() { if [ -e "$$2" ]; then printf '  %-16s %s\n' "$$1" "$$2"; \
		else printf '  %-16s not installed yet (installed on first use, or by make %s)\n' "$$1" "$$3"; fi; }; \
	echo "Toolchains:"; \
	show go "make tools"; show java "make tools"; show cargo "make tools"; \
	show native-image "make tools-native, only for the native images"; \
	show $(CONTAINER_TOOL) "your package manager, only for the images"; \
	echo "Pinned tools:"; \
	pinned "protoc" "$(PROTOC)" tools; pinned "protoc-gen-go" "$(PROTOC_GEN_GO)" tools; \
	pinned "antlr" "$(ANTLR_JAR)" tools; \
	echo "Versions:"; \
	command -v go >/dev/null 2>&1 && echo "  $$(go version)" || true; \
	command -v java >/dev/null 2>&1 && echo "  $$(java -version 2>&1 | head -1)" || true; \
	command -v cargo >/dev/null 2>&1 && echo "  $$(cargo --version)" || true

.PHONY: clean-tools
clean-tools: ## Remove everything installed into .tools/.
	rm -rf $(TOOLS)

##@ Code generation

.PHONY: gen
gen: $(GO_PROTO_OUT) $(ANTLR_OUT) ## Generate the protobuf and ANTLR Go code (the JVM and Rust builds generate their own).

control-plane/proto/%.pb.go: proto/%.proto $(PROTOC) $(PROTOC_GEN_GO)
	$(PROTOC) -I proto -I $(PROTOC_DIR)/include --plugin=protoc-gen-go=$(PROTOC_GEN_GO) \
		--go_out=control-plane $*.proto

# ANTLR writes several files at once; the parser stands for all of them.
$(ANTLR_OUT): $(ANTLR_GRAMMAR) $(ANTLR_JAR)
	cd $(dir $<) && java -Xmx500M -jar $(ANTLR_JAR) -Dlanguage=Go -visitor -package expressions $(notdir $<)

##@ Build

.PHONY: build
build: build-go build-jvm build-data-plane-rs build-bench ## Build everything.

.PHONY: build-go
build-go: gen ## Build the operator and dtc (control-plane/bin/).
	$(MAKE) -C control-plane build dtc

.PHONY: build-jvm
build-jvm: ## Build the data plane (JVM).
	$(GRADLE) $(addsuffix :assemble,$(JVM_MODULES))

.PHONY: build-data-plane-rs
build-data-plane-rs: $(PROTOC) ## Build the data plane (Rust).
	cargo build --locked --manifest-path $(DATA_PLANE_RS_MANIFEST)

.PHONY: build-bench
build-bench: ## Build the benchmark harness.
	cargo build --locked --manifest-path $(BENCH_MANIFEST)

##@ Test

.PHONY: test
test: test-go test-jvm test-data-plane-rs test-bench ## Run every unit test.

.PHONY: test-go
test-go: gen ## Unit and envtest tests of the control plane (no e2e).
	$(MAKE) -C control-plane test

.PHONY: test-jvm
test-jvm: ## Tests of the data plane (JVM).
	$(GRADLE) $(addsuffix :test,$(JVM_MODULES))

.PHONY: test-data-plane-rs
test-data-plane-rs: $(PROTOC) ## Tests of the data plane (Rust).
	cargo test --locked --manifest-path $(DATA_PLANE_RS_MANIFEST)

.PHONY: test-bench
test-bench: ## Tests of the benchmark harness.
	cargo test --locked --manifest-path $(BENCH_MANIFEST)

##@ Images (local only: CI tags and pushes them)

.PHONY: images
images: image-operator images-native images-jvm images-rs image-bench ## Build every image.

.PHONY: image-operator
image-operator: gen ## Operator image (localhost/kubedt-operator:dev).
	$(MAKE) -C control-plane docker-build CONTAINER_TOOL=$(CONTAINER_TOOL) IMG=$(IMAGE_PREFIX)kubedt-operator:$(IMAGE_TAG)

.PHONY: images-native
images-native: ## Data-plane native images (localhost/kubedt-<app>:dev).
	@command -v native-image >/dev/null 2>&1 || { echo "native-image not found: run 'make tools-native'" >&2; exit 1; }
	@set -e; for app in $(patsubst %,'%',$(JVM_APPS)); do IFS='|' read -r name dir main <<< "$$app"; \
		echo "== $$name (native)"; \
		$(GRADLE) nativeCompile -p $$dir; \
		$(CONTAINER_TOOL) build -t $(IMAGE_PREFIX)kubedt-$$name:$(IMAGE_TAG) \
			-f data-plane/common.Dockerfile --build-arg=BINARY=$$name $$dir; \
	done

.PHONY: images-jvm
images-jvm: ## Data-plane JVM images (localhost/kubedt-<app>:dev-jvm).
	@set -e; for app in $(patsubst %,'%',$(JVM_APPS)); do IFS='|' read -r name dir main <<< "$$app"; \
		echo "== $$name (jvm)"; \
		$(GRADLE) installDist -p $$dir; \
		$(CONTAINER_TOOL) build -t $(IMAGE_PREFIX)kubedt-$$name:$(IMAGE_TAG)-jvm \
			-f data-plane/jvm.Dockerfile --build-arg=BINARY=$$name --build-arg=MAIN_CLASS=$$main $$dir; \
	done

.PHONY: images-rs
images-rs: ## Data-plane images built from the Rust workspace (localhost/kubedt-<app>:dev-rs).
	@set -e; for app in $(patsubst %,'%',$(RS_APPS)); do IFS='|' read -r name binary <<< "$$app"; \
		echo "== $$name (rust)"; \
		$(CONTAINER_TOOL) build -t $(IMAGE_PREFIX)kubedt-$$name:$(IMAGE_TAG)-rs \
			-f data-plane-rs/Dockerfile --build-arg=BINARY=$$binary .; \
	done

.PHONY: image-bench
image-bench: ## Benchmark harness image (docker.io/library/kubedt-bench:dev).
	$(CONTAINER_TOOL) build -t docker.io/library/kubedt-bench:$(IMAGE_TAG) -f testing/Dockerfile testing

##@ Cleanup

.PHONY: clean
clean: ## Remove build outputs and generated code (not the tools).
	$(GRADLE) clean
	cargo clean --manifest-path $(DATA_PLANE_RS_MANIFEST)
	cargo clean --manifest-path $(BENCH_MANIFEST)
	rm -rf control-plane/bin/manager control-plane/bin/dtc control-plane/proto
	cd control-plane/expressions && rm -f *.interp *.tokens expression_*.go

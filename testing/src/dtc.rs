//! Obtaining and running `dtc`, the control plane's compose renderer.

use std::path::{Path, PathBuf};

use anyhow::{Context, Result, bail};
use tokio::process::Command;

use crate::GlobalOpts;
use crate::engine::run_checked;

const GO_IMAGE: &str = "docker.io/library/golang:1.24";
const IMAGE_TAG_VAR: &str = "unibo-dslab-projects.github.io/kubedt/common/builder.ImageTag";

/// Returns the path of a usable `dtc` binary, building it if needed.
///
/// The build runs inside a `golang` container so no local Go toolchain is
/// required; the module and build caches live in a named volume.
pub async fn ensure(opts: &GlobalOpts) -> Result<PathBuf> {
    if let Some(dtc) = &opts.dtc {
        return std::path::absolute(dtc).context("resolving --dtc");
    }

    let bin_dir = std::path::absolute(opts.work_dir.join("bin"))?;
    std::fs::create_dir_all(&bin_dir)?;
    let bin_name = format!("dtc-{}", opts.image_tag.as_deref().unwrap_or("default"));
    let bin = bin_dir.join(&bin_name);
    if bin.exists() && !opts.rebuild_dtc {
        return Ok(bin);
    }
    let _ = std::fs::remove_file(&bin);

    let control_plane = std::path::absolute(opts.kubedt.join("control-plane"))?;
    if !control_plane.join("cmd/dtc").is_dir() {
        bail!("{} does not contain cmd/dtc", control_plane.display());
    }

    let mut ldflags = String::from("-s -w");
    if let Some(tag) = &opts.image_tag {
        ldflags.push_str(&format!(" -X {IMAGE_TAG_VAR}={tag}"));
    }

    eprintln!("Building dtc from {} ...", control_plane.display());
    let mut cmd = Command::new(opts.engine.bin());
    cmd.args(["run", "--rm"])
        .args(["-e", "CGO_ENABLED=0", "-e", "GOFLAGS=-buildvcs=false"])
        .args([
            "-e",
            "GOCACHE=/gocache/build",
            "-e",
            "GOMODCACHE=/gocache/mod",
        ])
        .args(["-v", "kubedt-bench-gocache:/gocache"])
        .arg("-v")
        .arg(format!("{}:/src:ro,z", control_plane.display()))
        .arg("-v")
        .arg(format!("{}:/out:z", bin_dir.display()))
        .args(["-w", "/src", GO_IMAGE, "go", "build"])
        .args(["-ldflags", &ldflags])
        .args(["-o", &format!("/out/{bin_name}"), "./cmd/dtc"]);
    run_checked(&mut cmd).await.context("building dtc")?;
    Ok(bin)
}

/// Runs `dtc` on the manifests in `manifests_dir` and returns the path of the
/// compose file it produced. `dtc` walks its working directory and always
/// writes `./docker-compose.yaml`.
pub async fn render(dtc: &Path, manifests_dir: &Path) -> Result<PathBuf> {
    let out = manifests_dir.join("docker-compose.yaml");
    let _ = std::fs::remove_file(&out);
    let mut cmd = Command::new(dtc);
    cmd.current_dir(manifests_dir);
    run_checked(&mut cmd).await.context("running dtc")?;
    if !out.exists() {
        bail!("dtc did not produce {}", out.display());
    }
    Ok(out)
}

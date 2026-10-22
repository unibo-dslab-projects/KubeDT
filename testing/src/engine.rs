//! Thin wrappers around the container engine CLI.

use std::path::Path;
use std::process::Output;

use anyhow::{Context, Result, bail};
use tokio::process::Command;

use crate::Engine;

impl Engine {
    pub fn bin(self) -> &'static str {
        match self {
            Engine::Docker => "docker",
            Engine::Podman => "podman",
        }
    }

    /// `<engine> compose -p <project> -f <file> <args...>`
    pub fn compose(self, project: &str, file: &Path, args: &[&str]) -> Command {
        let mut cmd = Command::new(self.bin());
        cmd.args(["compose", "-p", project, "-f"])
            .arg(file)
            .args(args);
        cmd
    }

    /// Whether `<engine> compose up` accepts `--pull`: Compose v2 does, Compose
    /// v1 (`docker-compose`, also what `podman compose` may delegate to) does not.
    pub async fn compose_supports_pull(self) -> bool {
        match Command::new(self.bin())
            .args(["compose", "up", "--help"])
            .output()
            .await
        {
            Ok(out) => String::from_utf8_lossy(&out.stdout).contains("--pull"),
            Err(_) => false,
        }
    }

    pub async fn pull(self, image: &str) -> Result<()> {
        run_checked(Command::new(self.bin()).args(["pull", image]))
            .await
            .with_context(|| format!("pulling {image}"))?;
        Ok(())
    }

    /// One memory sample of the given containers: `(container name, bytes)`.
    pub async fn memory(self, ids: &[String]) -> Result<Vec<(String, f64)>> {
        if ids.is_empty() {
            return Ok(Vec::new());
        }
        let out = run_checked(
            Command::new(self.bin())
                .args([
                    "stats",
                    "--no-stream",
                    "--format",
                    "{{.Name}}\t{{.MemUsage}}",
                ])
                .args(ids),
        )
        .await?;
        let stdout = String::from_utf8_lossy(&out.stdout);
        let mut samples = Vec::new();
        for line in stdout.lines().filter(|l| !l.trim().is_empty()) {
            let Some((name, usage)) = line.split_once('\t') else {
                bail!("unexpected stats line: {line:?}");
            };
            let used = usage.split('/').next().unwrap_or("").trim();
            // E.g. `--` for a container that is starting or stopping: leave it out
            // of this sample instead of failing the whole sample.
            match parse_size(used) {
                Ok(bytes) => samples.push((name.trim().to_string(), bytes)),
                Err(e) => eprintln!(
                    "warning: no memory reading for {}: {used:?} ({e:#})",
                    name.trim()
                ),
            }
        }
        Ok(samples)
    }
}

/// Runs a command to completion, failing with its stderr if it exits non-zero.
pub async fn run_checked(cmd: &mut Command) -> Result<Output> {
    let out = cmd
        .kill_on_drop(true)
        .output()
        .await
        .with_context(|| format!("spawning {:?}", cmd.as_std()))?;
    if !out.status.success() {
        bail!(
            "{:?} failed ({}):\n{}{}",
            cmd.as_std(),
            out.status,
            String::from_utf8_lossy(&out.stdout),
            String::from_utf8_lossy(&out.stderr)
        );
    }
    Ok(out)
}

/// Parses sizes as printed by `docker stats` (`12.5MiB`) and `podman stats` (`12.5MB`).
fn parse_size(s: &str) -> Result<f64> {
    let split = s
        .find(|c: char| !(c.is_ascii_digit() || c == '.'))
        .unwrap_or(s.len());
    let (num, unit) = s.split_at(split);
    let value: f64 = num.parse()?;
    let mult = match unit.trim().to_ascii_lowercase().as_str() {
        "" | "b" => 1.0,
        "kb" => 1e3,
        "mb" => 1e6,
        "gb" => 1e9,
        "tb" => 1e12,
        "kib" => 1024.0,
        "mib" => 1024.0 * 1024.0,
        "gib" => 1024.0 * 1024.0 * 1024.0,
        "tib" => 1024.0 * 1024.0 * 1024.0 * 1024.0,
        other => bail!("unknown unit {other:?}"),
    };
    Ok(value * mult)
}

#[cfg(test)]
mod tests {
    use super::parse_size;

    #[test]
    fn sizes() {
        assert_eq!(parse_size("512B").unwrap(), 512.0);
        assert_eq!(parse_size("1.5MiB").unwrap(), 1.5 * 1024.0 * 1024.0);
        assert_eq!(parse_size("2kB").unwrap(), 2000.0);
        assert_eq!(parse_size("3GB").unwrap(), 3e9);
        assert!(parse_size("1XB").is_err());
    }
}

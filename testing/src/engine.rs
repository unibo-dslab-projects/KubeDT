//! Thin wrappers around the container engine CLI.

use std::path::{Path, PathBuf};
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

    /// Cumulative CPU time of the given running containers since they started:
    /// `(container name, seconds)`, from `usage_usec` in their cgroup v2 `cpu.stat`.
    /// A container whose file cannot be read is left out with a warning.
    pub async fn cpu_usage(self, ids: &[String]) -> Result<Vec<(String, f64)>> {
        let mut samples = Vec::new();
        for (name, file) in self.cpu_stat_files(ids).await? {
            match read_cpu_stat(&file) {
                Ok(seconds) => samples.push((name, seconds)),
                Err(e) => eprintln!("warning: no CPU reading for {name}: {e:#}"),
            }
        }
        Ok(samples)
    }

    /// The cgroup v2 `cpu.stat` file of each of the given running containers:
    /// `(container name, path)`. The file disappears with the container.
    ///
    /// The images are distroless (no shell to `exec`), so the file is read from the
    /// host: the container's main process gives its cgroup (`/proc/<pid>/cgroup`),
    /// whatever the cgroup driver, for rootful and rootless engines alike. A
    /// container that is not running or cannot be located is left out with a warning.
    pub async fn cpu_stat_files(self, ids: &[String]) -> Result<Vec<(String, PathBuf)>> {
        if ids.is_empty() {
            return Ok(Vec::new());
        }
        let out = run_checked(
            Command::new(self.bin())
                .args(["inspect", "--format", "{{.Name}}\t{{.State.Pid}}"])
                .args(ids),
        )
        .await?;
        let stdout = String::from_utf8_lossy(&out.stdout);
        let mut files = Vec::new();
        for line in stdout.lines().filter(|l| !l.trim().is_empty()) {
            let Some((name, pid)) = line.split_once('\t') else {
                bail!("unexpected inspect line: {line:?}");
            };
            // Docker prefixes names with `/`, podman does not.
            let name = name.trim().trim_start_matches('/');
            let pid: u32 = pid
                .trim()
                .parse()
                .with_context(|| format!("pid of {name}"))?;
            if pid == 0 {
                eprintln!("warning: no CPU reading for {name}: not running");
                continue;
            }
            match cpu_stat_file(pid) {
                Ok(file) => files.push((name.to_string(), file)),
                Err(e) => eprintln!("warning: no CPU reading for {name}: {e:#}"),
            }
        }
        Ok(files)
    }
}

/// The `cpu.stat` of the cgroup of process `pid`.
fn cpu_stat_file(pid: u32) -> Result<PathBuf> {
    let cgroups = std::fs::read_to_string(format!("/proc/{pid}/cgroup"))?;
    let path = cgroup_v2_path(&cgroups).context("not in a cgroup v2 hierarchy")?;
    Ok(PathBuf::from(format!("/sys/fs/cgroup{path}/cpu.stat")))
}

/// `usage_usec` of a cgroup's `cpu.stat`, in seconds.
pub fn read_cpu_stat(file: &Path) -> Result<f64> {
    let stat =
        std::fs::read_to_string(file).with_context(|| format!("reading {}", file.display()))?;
    let usec = usage_usec(&stat).with_context(|| format!("no usage_usec in {}", file.display()))?;
    Ok(usec as f64 / 1e6)
}

/// The unified hierarchy's entry of `/proc/<pid>/cgroup` (`0::<path>`).
fn cgroup_v2_path(cgroups: &str) -> Option<&str> {
    cgroups.lines().find_map(|l| l.strip_prefix("0::"))
}

fn usage_usec(stat: &str) -> Option<u64> {
    stat.lines()
        .find_map(|l| l.strip_prefix("usage_usec "))
        .and_then(|v| v.trim().parse().ok())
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
    use super::{cgroup_v2_path, parse_size, usage_usec};

    #[test]
    fn cpu_stat() {
        assert_eq!(
            cgroup_v2_path("12:cpuset:/x\n0::/system.slice/docker-abc.scope\n"),
            Some("/system.slice/docker-abc.scope")
        );
        assert_eq!(cgroup_v2_path("12:cpuset:/x\n"), None);
        let stat = "usage_usec 1234567\nuser_usec 1000000\nsystem_usec 234567\n";
        assert_eq!(usage_usec(stat), Some(1234567));
        assert_eq!(usage_usec("user_usec 1\n"), None);
    }

    #[test]
    fn own_cgroup_is_readable() {
        // The harness's own process, on a cgroup v2 host.
        if std::path::Path::new("/sys/fs/cgroup/cgroup.controllers").exists() {
            let file = super::cpu_stat_file(std::process::id()).unwrap();
            assert!(super::read_cpu_stat(&file).unwrap() >= 0.0);
        }
    }

    #[test]
    fn sizes() {
        assert_eq!(parse_size("512B").unwrap(), 512.0);
        assert_eq!(parse_size("1.5MiB").unwrap(), 1.5 * 1024.0 * 1024.0);
        assert_eq!(parse_size("2kB").unwrap(), 2000.0);
        assert_eq!(parse_size("3GB").unwrap(), 3e9);
        assert!(parse_size("1XB").is_err());
    }
}

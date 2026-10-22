use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::time::{SystemTime, UNIX_EPOCH};

use anyhow::Result;
use serde::{Deserialize, Serialize};

use crate::stats::Summary;

/// Metrics of a single run, in insertion order.
pub type RunMetrics = Vec<(String, f64)>;

#[derive(Debug, Serialize, Deserialize)]
pub struct ConfigResult {
    /// Human readable label, e.g. `dts=100`.
    pub label: String,
    /// Metrics of every run; `None` for non-finite values.
    pub runs: Vec<BTreeMap<String, Option<f64>>>,
    pub summary: BTreeMap<String, Summary>,
    /// Metric names in the order they were produced.
    #[serde(rename = "metric_order")]
    order: Vec<String>,
}

impl ConfigResult {
    pub fn new(label: impl Into<String>, runs: Vec<RunMetrics>) -> Self {
        let mut order: Vec<String> = Vec::new();
        for (k, _) in runs.iter().flatten() {
            if !order.contains(k) {
                order.push(k.clone());
            }
        }
        let summary = order
            .iter()
            .map(|k| {
                let xs: Vec<f64> = runs
                    .iter()
                    .filter_map(|r| r.iter().find(|(name, _)| name == k).map(|(_, v)| *v))
                    .collect();
                (k.clone(), Summary::of(&xs))
            })
            .collect();
        ConfigResult {
            label: label.into(),
            runs: runs
                .into_iter()
                .map(|r| {
                    r.into_iter()
                        .map(|(k, v)| (k, v.is_finite().then_some(v)))
                        .collect()
                })
                .collect(),
            summary,
            order,
        }
    }
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Report {
    pub test: String,
    pub parameters: serde_json::Value,
    pub configs: Vec<ConfigResult>,
}

impl Report {
    pub fn print(&self) {
        println!("\n=== {} ===", self.test);
        println!("parameters: {}", self.parameters);
        for c in &self.configs {
            println!("\n[{}]  ({} runs)", c.label, c.runs.len());
            let width = c.order.iter().map(String::len).max().unwrap_or(0);
            for k in &c.order {
                let s = &c.summary[k];
                println!(
                    "  {k:<width$}  {:>12.3} ± {:<10.3} [{:.3} .. {:.3}]",
                    s.mean, s.stddev, s.min, s.max
                );
            }
        }
    }

    pub fn save(&self, dir: &Path) -> Result<PathBuf> {
        std::fs::create_dir_all(dir)?;
        let ts = SystemTime::now().duration_since(UNIX_EPOCH)?.as_secs();
        let path = dir.join(format!("{}-{ts}.json", self.test.replace(' ', "-")));
        std::fs::write(&path, serde_json::to_string_pretty(self)?)?;
        Ok(path)
    }
}

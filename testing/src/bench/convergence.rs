use anyhow::Result;
use serde_json::json;

use super::{Context, repeat};
use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report};
use crate::ConvergenceArgs;

/// Convergence is measured by `repeat` on every deployment; nothing else to do.
pub async fn run(ctx: &Context, args: &ConvergenceArgs) -> Result<Report> {
    let mut configs = Vec::new();
    for &n in &args.dts {
        let runs = repeat(ctx, n, async |_: &Deployment, _: &mut Fleet| Ok(Vec::new())).await?;
        configs.push(ConfigResult::new(format!("dts={n}"), runs));
    }

    Ok(Report {
        test: "convergence".into(),
        parameters: json!({
            "dts": args.dts,
            "probe_interval_ms": ctx.opts.probe_interval_ms,
            "runs": ctx.opts.runs,
        }),
        configs,
    })
}

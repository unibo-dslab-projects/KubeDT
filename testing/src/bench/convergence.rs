use anyhow::Result;
use serde_json::json;

use super::{Context, repeat};
use crate::ConvergenceArgs;
use crate::deploy::Deployment;
use crate::fleet::Fleet;
use crate::report::{ConfigResult, Report};

/// Convergence is measured by `repeat` on every deployment; nothing else to do.
pub async fn run(ctx: &Context, args: &ConvergenceArgs) -> Result<Report> {
    let mut configs = Vec::new();
    for (i, &n) in args.dts.iter().enumerate() {
        let last = i + 1 == args.dts.len();
        let runs = repeat(ctx, n, last, async |_: &Deployment, _: &mut Fleet| {
            Ok(Vec::new())
        })
        .await?;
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

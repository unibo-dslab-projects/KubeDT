//! Templates of increasing complexity: the same test at every level (or every value of one
//! swept dimension), merged into one report whose configurations are labelled
//! `<level>,dts=<n>`.

use anyhow::{Context as _, Result, bail};
use serde_json::json;

use super::{Context, convergence, latency, memory, saturation};
use crate::profile::Profile;
use crate::report::Report;
use crate::{
    ComplexityArgs, ComplexityTest, ConvergenceArgs, MemoryArgs, SaturationArgs, ScaleArgs,
    ThroughputArgs,
};

/// `(label, profile)` of every step, in order.
fn steps(ctx: &Context, args: &ComplexityArgs) -> Result<Vec<(String, Profile)>> {
    let Some(sweep) = &args.sweep else {
        return args
            .levels
            .iter()
            .map(|level| {
                let profile =
                    Profile::resolve(level).with_context(|| format!("level '{level}'"))?;
                Ok((format!("level={level}"), profile))
            })
            .collect();
    };
    let (key, values) = sweep
        .split_once('=')
        .context("--sweep expects key=v1,v2,..., e.g. depth=0,1,2,4")?;
    let base = ctx.profile().to_string();
    let steps = values
        .split(',')
        .map(str::trim)
        .filter(|v| !v.is_empty())
        .map(|value| {
            // A later key overrides the base's.
            let profile: Profile = format!("{base},{key}={value}")
                .parse()
                .with_context(|| format!("--sweep {key}={value} on --profile {base}"))?;
            Ok((format!("{key}={value}"), profile))
        })
        .collect::<Result<Vec<_>>>()?;
    if steps.is_empty() {
        bail!("--sweep {sweep} has no values");
    }
    Ok(steps)
}

pub async fn run(ctx: &Context, args: &ComplexityArgs) -> Result<Report> {
    let steps = steps(ctx, args)?;
    let mut configs = Vec::new();
    let mut parameters = serde_json::Value::Null;
    // Every level's own parameters: `saturation` reports its result there.
    let mut step_parameters = Vec::new();
    for (i, (label, profile)) in steps.iter().enumerate() {
        eprintln!("[complexity] {label}: {profile}");
        ctx.set_profile(*profile);
        // A kept deployment would hold what the next level needs.
        ctx.set_keep(ctx.opts.keep && i + 1 == steps.len());
        let report = one(ctx, args).await?;
        step_parameters.push(report.parameters.clone());
        parameters = report.parameters;
        for mut config in report.configs {
            config.label = format!("{label},{}", config.label);
            configs.push(config);
        }
    }

    let test = match args.test {
        ComplexityTest::Convergence => "convergence",
        ComplexityTest::Throughput => "throughput",
        ComplexityTest::Scale => "scale",
        ComplexityTest::Memory => "memory",
        ComplexityTest::Saturation => "saturation",
    };
    Ok(Report {
        test: format!("complexity {test}"),
        parameters: json!({
            "test": test,
            "test_parameters": parameters,
            "steps": steps
                .iter()
                .zip(&step_parameters)
                .map(|((label, p), test_parameters)| json!({
                    "label": label,
                    "test_parameters": test_parameters,
                    "profile": p.to_string(),
                    "twins_per_group": p.twins_per_group(),
                    "sources_per_group": p.sources_per_group(),
                    "expressions_per_group": p.expressions_per_group(),
                }))
                .collect::<Vec<_>>(),
        }),
        configs,
    })
}

/// The chosen test with the current profile.
async fn one(ctx: &Context, args: &ComplexityArgs) -> Result<Report> {
    match args.test {
        ComplexityTest::Convergence => {
            convergence::run(
                ctx,
                &ConvergenceArgs {
                    dts: args.dts.clone(),
                },
            )
            .await
        }
        ComplexityTest::Throughput => {
            latency::throughput(
                ctx,
                &ThroughputArgs {
                    duration: args.duration,
                    warmup: args.warmup,
                    timeout_ms: args.timeout_ms,
                },
            )
            .await
        }
        ComplexityTest::Scale => {
            latency::scale(
                ctx,
                &ScaleArgs {
                    dts: args.dts.clone(),
                    rate: vec![args.rate],
                    duration: args.duration,
                    grace: args.grace,
                },
            )
            .await
        }
        ComplexityTest::Saturation => {
            saturation::run(
                ctx,
                &SaturationArgs {
                    threshold: args.threshold,
                    start_dts: args.start_dts,
                    max_dts: args.max_dts,
                    precision: args.precision,
                    duration: args.duration,
                    warmup: args.warmup,
                    timeout_ms: args.timeout_ms,
                },
            )
            .await
        }
        ComplexityTest::Memory => {
            memory::run(
                ctx,
                &MemoryArgs {
                    dts: args.dts.clone(),
                    rate: args.rate,
                    duration: args.duration,
                    interval: args.interval,
                    grace: args.grace,
                },
            )
            .await
        }
    }
}

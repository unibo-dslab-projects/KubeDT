use serde::{Deserialize, Deserializer, Serialize};

pub fn mean(xs: &[f64]) -> f64 {
    if xs.is_empty() {
        return f64::NAN;
    }
    xs.iter().sum::<f64>() / xs.len() as f64
}

/// Sample standard deviation (n - 1). Zero for a single sample.
pub fn stddev(xs: &[f64]) -> f64 {
    if xs.len() < 2 {
        return if xs.is_empty() { f64::NAN } else { 0.0 };
    }
    let m = mean(xs);
    let var = xs.iter().map(|x| (x - m).powi(2)).sum::<f64>() / (xs.len() - 1) as f64;
    var.sqrt()
}

/// Nearest-rank percentile, `p` in [0, 100]. `sorted` must be sorted ascending.
pub fn percentile(sorted: &[f64], p: f64) -> f64 {
    if sorted.is_empty() {
        return f64::NAN;
    }
    let rank = ((p / 100.0) * sorted.len() as f64).ceil() as usize;
    sorted[rank.clamp(1, sorted.len()) - 1]
}

/// Non-finite values are written as `null` in JSON; read them back as NaN.
fn nan_if_null<'de, D: Deserializer<'de>>(d: D) -> Result<f64, D::Error> {
    Ok(Option::<f64>::deserialize(d)?.unwrap_or(f64::NAN))
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Summary {
    pub n: usize,
    #[serde(deserialize_with = "nan_if_null")]
    pub mean: f64,
    #[serde(deserialize_with = "nan_if_null")]
    pub stddev: f64,
    #[serde(deserialize_with = "nan_if_null")]
    pub min: f64,
    #[serde(deserialize_with = "nan_if_null")]
    pub max: f64,
}

impl Summary {
    pub fn of(xs: &[f64]) -> Self {
        let finite: Vec<f64> = xs.iter().copied().filter(|x| x.is_finite()).collect();
        Summary {
            n: finite.len(),
            mean: mean(&finite),
            stddev: stddev(&finite),
            min: finite.iter().copied().fold(f64::NAN, f64::min),
            max: finite.iter().copied().fold(f64::NAN, f64::max),
        }
    }
}

/// Distribution of a set of samples, flattened into named metrics.
pub fn describe(prefix: &str, samples: &mut [f64], out: &mut Vec<(String, f64)>) {
    samples.sort_by(f64::total_cmp);
    out.push((format!("{prefix}_mean"), mean(samples)));
    out.push((format!("{prefix}_stddev"), stddev(samples)));
    out.push((format!("{prefix}_p50"), percentile(samples, 50.0)));
    out.push((format!("{prefix}_p90"), percentile(samples, 90.0)));
    out.push((format!("{prefix}_p99"), percentile(samples, 99.0)));
    out.push((
        format!("{prefix}_max"),
        samples.last().copied().unwrap_or(f64::NAN),
    ));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn basic_stats() {
        let xs = [2.0, 4.0, 4.0, 4.0, 5.0, 5.0, 7.0, 9.0];
        assert_eq!(mean(&xs), 5.0);
        assert!((stddev(&xs) - 2.138).abs() < 1e-3);
        assert_eq!(percentile(&xs, 50.0), 4.0);
        assert_eq!(percentile(&xs, 100.0), 9.0);
        assert_eq!(percentile(&xs, 0.0), 2.0);
        assert_eq!(stddev(&[3.0]), 0.0);
    }
}

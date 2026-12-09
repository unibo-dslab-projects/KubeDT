//! Template complexity profiles: what every one of the `n` deployed units looks like.
//!
//! A unit (group) is the set of resources behind one measured Digital Twin, `bdt-<i>`:
//!
//! - `compose_fanin` (F) leaf twins, each with the leaf template. A leaf has `width` (W)
//!   Sources, each filling one slot `raw<k>`; a chain of `depth` (D) expressions
//!   `step1 = {{raw0}} + .. + {{raw<W-1>}} + 1`, `step<j> = {{step<j-1>}} + 1`, the last one
//!   named `value` and the only one exposed; and `props` (P) extra exposed slots `pad<k>`,
//!   filled by the leaf's first Source, that the measured value does not depend on.
//!   With `depth = 0`, `value` is a plain slot (today's benchmark).
//! - `compose_depth` (C) composite twins above the leaves: the first one includes the F leaves
//!   and computes `{{in0}} + .. + {{in<F-1>}} + 1`, each further one includes the previous and
//!   computes `{{in0}} + 1`. The topmost one is `bdt-<i>`; with `C = 0` the (only) leaf is.
//!
//! Every `+ 1` is followed by `ops - 1` multiplications by 1 (`+ 1 * 1 * 1`), so evaluation
//! work grows without changing the value. Everything is `Int`, so the value the harness
//! expects back for a published `v` is exact: `F * (W * v + D) + C` (see [`Profile::expected`]).
//!
//! The same profile, in its canonical form, configures the monolith baseline
//! (`MONOLITH_PROFILE`), which builds the same topology.

use std::fmt;
use std::str::FromStr;

use anyhow::{Context, Result, bail};
use serde::Serialize;

/// Name of the measured property, on every leaf and composite template.
pub const MEASURED_PROPERTY: &str = "value";

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub struct Profile {
    pub props: usize,
    pub depth: usize,
    pub width: usize,
    pub ops: usize,
    pub compose_depth: usize,
    pub compose_fanin: usize,
}

impl Default for Profile {
    /// One exposed slot fed by one Source: the benchmark as it was before profiles.
    fn default() -> Self {
        Profile {
            props: 0,
            depth: 0,
            width: 1,
            ops: 1,
            compose_depth: 0,
            compose_fanin: 1,
        }
    }
}

/// The named levels, from the simplest to the most complex, as `(name, spec)`.
pub const LEVELS: [(&str, &str); 9] = [
    // Today's baseline.
    ("L0", ""),
    // More state, no evaluators.
    ("L1", "props=4"),
    // One evaluator hop.
    ("L2", "depth=1"),
    ("L3", "depth=4"),
    ("L4", "depth=4,width=2,ops=10"),
    // A root over a leaf with one expression.
    ("L5", "depth=1,compose_depth=1"),
    ("L6", "depth=1,compose_depth=3"),
    ("L7", "depth=2,compose_depth=1,compose_fanin=4"),
    // Everything at once.
    (
        "L8",
        "props=8,depth=4,width=2,compose_depth=2,compose_fanin=2",
    ),
];

impl Profile {
    /// A level name (`L3`) or a spec (`depth=4,width=2`; empty for the default).
    pub fn resolve(s: &str) -> Result<Profile> {
        match LEVELS.iter().find(|(name, _)| name.eq_ignore_ascii_case(s)) {
            Some((_, spec)) => spec.parse(),
            None => s.parse(),
        }
    }

    pub fn is_default(&self) -> bool {
        *self == Profile::default()
    }

    fn validate(self) -> Result<Profile> {
        if self.width == 0 || self.ops == 0 || self.compose_fanin == 0 {
            bail!("width, ops and compose_fanin must be at least 1");
        }
        if self.width > 1 && self.depth == 0 {
            bail!("width > 1 needs depth >= 1: the slots are summed by the first expression");
        }
        if self.compose_fanin > 1 && self.compose_depth == 0 {
            bail!(
                "compose_fanin > 1 needs compose_depth >= 1: the leaves are summed by a composite"
            );
        }
        Ok(self)
    }

    /// The value the measured property takes when every Source of a group receives `v`.
    pub fn expected(&self, v: i64) -> i64 {
        let leaf = if self.depth == 0 {
            v
        } else {
            self.width as i64 * v + self.depth as i64
        };
        self.compose_fanin as i64 * leaf + self.compose_depth as i64
    }

    /// Whether the measured property may take intermediate values: an expression reading
    /// several inputs is re-evaluated as each of them arrives.
    pub fn has_fan_in(&self) -> bool {
        (self.depth > 0 && self.width > 1) || (self.compose_depth > 0 && self.compose_fanin > 1)
    }

    /// Sources per group: the harness publishes every value to each of them.
    pub fn sources_per_group(&self) -> usize {
        self.compose_fanin * self.width
    }

    /// Digital Twins per group (leaves and composites).
    pub fn twins_per_group(&self) -> usize {
        self.compose_fanin + self.compose_depth
    }

    /// Expression properties per group (one evaluator pod each in KubeDT).
    pub fn expressions_per_group(&self) -> usize {
        self.compose_fanin * self.depth + self.compose_depth
    }

    /// Short name for directories, `base` for the default.
    pub fn slug(&self) -> String {
        if self.is_default() {
            return "base".to_string();
        }
        format!(
            "p{}-d{}-w{}-k{}-c{}-f{}",
            self.props, self.depth, self.width, self.ops, self.compose_depth, self.compose_fanin
        )
    }

    /// The `+ 1 * 1 * ..` tail of every expression: `ops` operators in all.
    pub fn increment(&self) -> String {
        let mut s = " + 1".to_string();
        for _ in 1..self.ops {
            s.push_str(" * 1");
        }
        s
    }
}

/// The canonical spec, every field in a fixed order: what the monolith parses.
impl fmt::Display for Profile {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "props={},depth={},width={},ops={},compose_depth={},compose_fanin={}",
            self.props, self.depth, self.width, self.ops, self.compose_depth, self.compose_fanin
        )
    }
}

impl FromStr for Profile {
    type Err = anyhow::Error;

    /// `key=value` pairs separated by commas; missing keys keep their default.
    fn from_str(s: &str) -> Result<Profile> {
        let mut p = Profile::default();
        for pair in s.split(',').map(str::trim).filter(|p| !p.is_empty()) {
            let (key, value) = pair
                .split_once('=')
                .with_context(|| format!("expected key=value, got '{pair}'"))?;
            let value: usize = value
                .trim()
                .parse()
                .with_context(|| format!("invalid value for {key}: '{value}'"))?;
            let field = match key.trim() {
                "props" => &mut p.props,
                "depth" => &mut p.depth,
                "width" => &mut p.width,
                "ops" => &mut p.ops,
                "compose_depth" => &mut p.compose_depth,
                "compose_fanin" => &mut p.compose_fanin,
                other => bail!(
                    "unknown profile key '{other}': expected props, depth, width, ops, \
                     compose_depth or compose_fanin"
                ),
            };
            *field = value;
        }
        p.validate()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn default_is_the_plain_slot() {
        let p = Profile::resolve("L0").unwrap();
        assert!(p.is_default());
        assert_eq!(p.expected(42), 42);
        assert_eq!(p.slug(), "base");
        assert_eq!(
            (
                p.sources_per_group(),
                p.twins_per_group(),
                p.expressions_per_group()
            ),
            (1, 1, 0)
        );
        assert!(!p.has_fan_in());
    }

    #[test]
    fn parses_and_round_trips() {
        let p: Profile = "depth=4, width=2,ops=10".parse().unwrap();
        assert_eq!((p.depth, p.width, p.ops, p.compose_fanin), (4, 2, 10, 1));
        assert_eq!(p.to_string().parse::<Profile>().unwrap(), p);
        assert_eq!(p.increment(), format!(" + 1{}", " * 1".repeat(9)));
        assert!("depth=x".parse::<Profile>().is_err());
        assert!("colour=1".parse::<Profile>().is_err());
        assert!("width=2".parse::<Profile>().is_err());
        assert!("compose_fanin=2".parse::<Profile>().is_err());
        assert!("ops=0".parse::<Profile>().is_err());
    }

    #[test]
    fn every_level_is_valid_and_more_complex_than_l0() {
        for (name, _) in LEVELS {
            let p = Profile::resolve(name).unwrap();
            assert_eq!(Profile::resolve(&name.to_lowercase()).unwrap(), p);
            assert_eq!(name == "L0", p.is_default());
        }
    }

    #[test]
    fn expected_values() {
        // leaf: 2v + 4; root over 2 leaves, 2 levels: 2 * (2v + 4) + 2.
        let p = Profile::resolve("L8").unwrap();
        assert_eq!(p.expected(10), 2 * (2 * 10 + 4) + 2);
        assert_eq!(
            (
                p.sources_per_group(),
                p.twins_per_group(),
                p.expressions_per_group()
            ),
            (4, 4, 10)
        );
        assert!(p.has_fan_in());
        let p = Profile::resolve("L6").unwrap();
        assert_eq!(p.expected(10), 10 + 1 + 3);
        assert!(!p.has_fan_in());
    }
}

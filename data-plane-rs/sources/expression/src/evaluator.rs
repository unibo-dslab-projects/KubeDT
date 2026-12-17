#[cfg(test)]
mod tests;

mod tree;
mod types;

use core::f64;
use std::fmt;

use kubedt_common::value::Value;
use kubedt_protos::{BiFunctionKind, SingleFunctionKind};
use tree::*;

pub use tree::TreeItem;

/// Why an expression could not be evaluated.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum EvalError {
    /// A variable that has no value yet: its name.
    MissingVariable(String),
    /// A variable whose value is a string, which expressions cannot use: its name.
    StringVariable(String),
    /// A numeric operation on a value that is not a number.
    ExpectedNumber,
    /// A boolean operation on a value that is not a boolean.
    ExpectedBoolean,
    /// An integer division by zero, or one that overflows (`i64::MIN / -1`).
    IntegerDivision,
    /// A single-argument function this evaluator does not know: its number.
    UnknownFunction(i32),
    /// A two-argument function this evaluator does not know: its number.
    UnknownBiFunction(i32),
    /// A constant this evaluator does not know: its number.
    UnknownConstant(i32),
}

impl fmt::Display for EvalError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::MissingVariable(name) => write!(f, "variable '{name}' has no value"),
            Self::StringVariable(name) => write!(f, "variable '{name}' is a string"),
            Self::ExpectedNumber => write!(f, "expected a number"),
            Self::ExpectedBoolean => write!(f, "expected a boolean"),
            Self::IntegerDivision => write!(f, "integer division by zero or overflow"),
            Self::UnknownFunction(n) => write!(f, "unknown function {n}"),
            Self::UnknownBiFunction(n) => write!(f, "unknown two-argument function {n}"),
            Self::UnknownConstant(n) => write!(f, "unknown constant {n}"),
        }
    }
}

impl std::error::Error for EvalError {}

fn as_f64(value: &Value) -> Result<f64, EvalError> {
    match value {
        Value::Long(l) => Ok(*l as f64),
        Value::Double(d) => Ok(*d),
        _ => Err(EvalError::ExpectedNumber),
    }
}

/// Integer operands stay integers; any double operand promotes both to doubles.
/// `long_fn` returning `None` signals an arithmetic error (e.g. integer division by zero).
fn numeric(
    left: Value,
    right: Value,
    long_fn: impl Fn(i64, i64) -> Option<i64>,
    double_fn: impl Fn(f64, f64) -> f64,
) -> Result<Value, EvalError> {
    match (&left, &right) {
        (Value::Long(a), Value::Long(b)) => long_fn(*a, *b)
            .map(Value::Long)
            .ok_or(EvalError::IntegerDivision),
        _ => Ok(Value::Double(double_fn(as_f64(&left)?, as_f64(&right)?))),
    }
}

fn comparison(
    left: Value,
    right: Value,
    long_fn: impl Fn(i64, i64) -> bool,
    double_fn: impl Fn(f64, f64) -> bool,
) -> Result<Value, EvalError> {
    match (&left, &right) {
        (Value::Long(a), Value::Long(b)) => Ok(Value::Boolean(long_fn(*a, *b))),
        _ => Ok(Value::Boolean(double_fn(as_f64(&left)?, as_f64(&right)?))),
    }
}

fn boolean(left: Value, right: Value, f: impl Fn(bool, bool) -> bool) -> Result<Value, EvalError> {
    match (left, right) {
        (Value::Boolean(a), Value::Boolean(b)) => Ok(Value::Boolean(f(a, b))),
        _ => Err(EvalError::ExpectedBoolean),
    }
}

pub fn evaluate(
    tree: &TreeItem,
    context: &std::collections::HashMap<String, Value>,
) -> Result<Value, EvalError> {
    match tree {
        TreeItem::FunctionCall(function) => match function {
            Function::SingleFunction(single_function_kind, tree_item) => {
                let value = evaluate(tree_item, context)?;
                if *single_function_kind == SingleFunctionKind::FunctionNot {
                    return match value {
                        Value::Boolean(b) => Ok(Value::Boolean(!b)),
                        _ => Err(EvalError::ExpectedBoolean),
                    };
                }
                let x = as_f64(&value)?;
                let result = match *single_function_kind {
                    SingleFunctionKind::FunctionSin => x.sin(),
                    SingleFunctionKind::FunctionCos => x.cos(),
                    SingleFunctionKind::FunctionTan => x.tan(),
                    SingleFunctionKind::FunctionArcsin => x.asin(),
                    SingleFunctionKind::FunctionArccos => x.acos(),
                    SingleFunctionKind::FunctionArctan => x.atan(),
                    SingleFunctionKind::FunctionSinh => x.sinh(),
                    SingleFunctionKind::FunctionCosh => x.cosh(),
                    SingleFunctionKind::FunctionTanh => x.tanh(),
                    SingleFunctionKind::FunctionArcsinh => x.asinh(),
                    SingleFunctionKind::FunctionArccosh => x.acosh(),
                    SingleFunctionKind::FunctionArctanh => x.atanh(),
                    other => return Err(EvalError::UnknownFunction(other.number())),
                };
                Ok(Value::Double(result))
            }
            Function::BiFunction(bi_function_kind, left, right) => {
                let left = evaluate(left, context)?;
                let right = evaluate(right, context)?;
                match *bi_function_kind {
                    BiFunctionKind::FunctionPlus => {
                        numeric(left, right, |a, b| Some(a + b), |a, b| a + b)
                    }
                    BiFunctionKind::FunctionMinus => {
                        numeric(left, right, |a, b| Some(a - b), |a, b| a - b)
                    }
                    BiFunctionKind::FunctionTimes => {
                        numeric(left, right, |a, b| Some(a * b), |a, b| a * b)
                    }
                    BiFunctionKind::FunctionDiv => {
                        numeric(left, right, |a, b| a.checked_div(b), |a, b| a / b)
                    }
                    BiFunctionKind::FunctionGreat => {
                        comparison(left, right, |a, b| a > b, |a, b| a > b)
                    }
                    BiFunctionKind::FunctionLess => {
                        comparison(left, right, |a, b| a < b, |a, b| a < b)
                    }
                    BiFunctionKind::FunctionGreatEqual => {
                        comparison(left, right, |a, b| a >= b, |a, b| a >= b)
                    }
                    BiFunctionKind::FunctionLessEqual => {
                        comparison(left, right, |a, b| a <= b, |a, b| a <= b)
                    }
                    BiFunctionKind::FunctionEquals => {
                        comparison(left, right, |a, b| a == b, |a, b| a == b)
                    }
                    BiFunctionKind::FunctionNotEquals => {
                        comparison(left, right, |a, b| a != b, |a, b| a != b)
                    }
                    BiFunctionKind::FunctionAnd => boolean(left, right, |a, b| a && b),
                    BiFunctionKind::FunctionOr => boolean(left, right, |a, b| a || b),
                    BiFunctionKind::FunctionPow => {
                        Ok(Value::Double(as_f64(&left)?.powf(as_f64(&right)?)))
                    }
                    BiFunctionKind::FunctionRoot => {
                        Ok(Value::Double(as_f64(&left)?.powf(1.0 / as_f64(&right)?)))
                    }
                    BiFunctionKind::FunctionLog => {
                        Ok(Value::Double(as_f64(&left)?.ln() / as_f64(&right)?.ln()))
                    }
                    other => Err(EvalError::UnknownBiFunction(other.number())),
                }
            }
        },
        TreeItem::Immediate(value) => Ok(value.clone()),
        TreeItem::Variable(name) => match context.get(name) {
            Some(Value::String(_)) => Err(EvalError::StringVariable(name.clone())),
            Some(v) => Ok(v.clone()),
            None => Err(EvalError::MissingVariable(name.clone())),
        },
        TreeItem::Constant(constant) => match *constant {
            kubedt_protos::Constant::E => Ok(Value::Double(f64::consts::E)),
            kubedt_protos::Constant::Pi => Ok(Value::Double(f64::consts::PI)),
            other => Err(EvalError::UnknownConstant(other.number())),
        },
    }
}

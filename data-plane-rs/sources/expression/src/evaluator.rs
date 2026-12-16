#[cfg(test)]
mod tests;

mod tree;
mod types;

use core::f64;

use kubedt_common::value::Value;
use kubedt_protos::{BiFunctionKind, SingleFunctionKind};
use tree::*;

fn as_f64(value: &Value) -> Result<f64, &'static str> {
    match value {
        Value::Long(l) => Ok(*l as f64),
        Value::Double(d) => Ok(*d),
        _ => Err("cannot apply a numeric function to a non-numeric value"),
    }
}

/// Integer operands stay integers; any double operand promotes both to doubles.
/// `long_fn` returning `None` signals an arithmetic error (e.g. integer division by zero).
fn numeric(
    left: Value,
    right: Value,
    long_fn: impl Fn(i64, i64) -> Option<i64>,
    double_fn: impl Fn(f64, f64) -> f64,
) -> Result<Value, &'static str> {
    match (&left, &right) {
        (Value::Long(a), Value::Long(b)) => long_fn(*a, *b)
            .map(Value::Long)
            .ok_or("arithmetic error (division by zero?)"),
        _ => Ok(Value::Double(double_fn(as_f64(&left)?, as_f64(&right)?))),
    }
}

fn comparison(
    left: Value,
    right: Value,
    long_fn: impl Fn(i64, i64) -> bool,
    double_fn: impl Fn(f64, f64) -> bool,
) -> Result<Value, &'static str> {
    match (&left, &right) {
        (Value::Long(a), Value::Long(b)) => Ok(Value::Boolean(long_fn(*a, *b))),
        _ => Ok(Value::Boolean(double_fn(as_f64(&left)?, as_f64(&right)?))),
    }
}

fn boolean(
    left: Value,
    right: Value,
    f: impl Fn(bool, bool) -> bool,
) -> Result<Value, &'static str> {
    match (left, right) {
        (Value::Boolean(a), Value::Boolean(b)) => Ok(Value::Boolean(f(a, b))),
        _ => Err("cannot apply a boolean operator to non-boolean values"),
    }
}

pub fn evaluate(
    tree: TreeItem,
    context: &std::collections::HashMap<String, Value>,
) -> Result<Value, &'static str> {
    match tree {
        TreeItem::FunctionCall(function) => match function {
            Function::SingleFunction(single_function_kind, tree_item) => {
                let value = evaluate(*tree_item, context)?;
                if single_function_kind == SingleFunctionKind::FunctionNot {
                    return match value {
                        Value::Boolean(b) => Ok(Value::Boolean(!b)),
                        _ => Err("cannot negate a non-boolean value"),
                    };
                }
                let x = match value {
                    Value::Long(l) => l as f64,
                    Value::Double(d) => d,
                    _ => return Err("cannot apply a numeric function to a non-numeric value"),
                };
                let result = match single_function_kind {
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
                    _ => return Err("unknown function!"),
                };
                Ok(Value::Double(result))
            }
            Function::BiFunction(bi_function_kind, left, right) => {
                let left = evaluate(*left, context)?;
                let right = evaluate(*right, context)?;
                match bi_function_kind {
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
                    _ => Err("unknown bifunction!"),
                }
            }
        },
        TreeItem::Immediate(value) => Ok(value),
        TreeItem::Variable(name) => {
            if let Some(v) = context.get(&name) {
                match v {
                    Value::Long(l) => Ok(Value::Long(*l)),
                    Value::Double(d) => Ok(Value::Double(*d)),
                    Value::Boolean(b) => Ok(Value::Boolean(*b)),
                    _ => Err("invalid variable type"),
                }
            } else {
                Err("variable not found")
            }
        }
        TreeItem::Constant(constant) => match constant {
            kubedt_protos::Constant::E => Ok(Value::Double(f64::consts::E)),
            kubedt_protos::Constant::Pi => Ok(Value::Double(f64::consts::PI)),
            _ => Err("unknown constant"),
        },
    }
}

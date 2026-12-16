#[cfg(test)]
mod tests;

mod tree;
mod types;

use core::f64;

use kubedt_common::value::Value;
use tree::*;

pub fn evaluate(
    tree: TreeItem,
    context: &std::collections::HashMap<String, Value>,
) -> Result<Value, &'static str> {
    match tree {
        TreeItem::FunctionCall(function) => match function {
            Function::SingleFunction(single_function_kind, tree_item) => {
                let value = evaluate(*tree_item, context)?;
                match single_function_kind {
                    _ => Err("unknown function!"),
                }
            }
            Function::BiFunction(bi_function_kind, left, right) => {
                let left = evaluate(*left, context)?;
                let right = evaluate(*right, context)?;
                match bi_function_kind {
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

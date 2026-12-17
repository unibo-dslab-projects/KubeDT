use std::collections::HashMap;

use kubedt_common::config::decode;
use kubedt_protos::{BiFunctionKind, Expression, SingleFunctionKind};

use super::*;

fn parse_expression(expression: &str) -> Option<TreeItem> {
    let decoded: Expression = decode(expression).ok()?;
    Some(decoded.as_view().into())
}

#[test]
fn single_value_returns_itself() {
    let expression = "CAAaAggC"; // 2
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = evaluated.unwrap();
    let expected = Value::Long(2);
    assert_eq!(expected, evaluated);
}

#[test]
fn sum_produces_correct_result() {
    let expression = "CAASFBISCAASBggAGgIIAhoGCAAaAggC"; // 2 + 2
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = evaluated.unwrap();
    let expected = Value::Long(4);
    assert_eq!(expected, evaluated);
}

#[test]
fn subtraction_produces_correct_result() {
    let expression = "CAASFBISCAESBggAGgIIAhoGCAAaAggD"; // 2 - 3
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = evaluated.unwrap();
    let expected = Value::Long(-1);
    assert_eq!(expected, evaluated);
}

#[test]
fn multiplication_produces_correct_result() {
    let expression = "CAASFBISCAISBggAGgIIAhoGCAAaAggD"; // 2 * 3
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = evaluated.unwrap();
    let expected = Value::Long(6);
    assert_eq!(expected, evaluated);
}

#[test]
fn division_produces_correct_result() {
    let expression = "CAASFBISCAMSBggAGgIIAhoGCAAaAggC"; // 2 / 2
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = evaluated.unwrap();
    let expected = Value::Long(1);
    assert_eq!(expected, evaluated);
}

#[test]
fn sin_pi() {
    let expression = "CAESCgoICAESBAgBKAE="; // sin(pi)
    let parsed = parse_expression(expression);
    let evaluated = evaluate(&parsed.unwrap(), &HashMap::new());
    let evaluated = match evaluated.unwrap() {
        Value::Double(x) => x,
        _ => panic!("Expected double value, other type found!"),
    };
    assert!(evaluated < f64::EPSILON);
}

fn variable(name: String) -> TreeItem {
    TreeItem::Variable(name)
}

fn integer(value: i64) -> TreeItem {
    TreeItem::Immediate(Value::Long(value))
}

fn bi(kind: BiFunctionKind, first: TreeItem, second: TreeItem) -> TreeItem {
    TreeItem::FunctionCall(Function::BiFunction(
        kind,
        Box::new(first),
        Box::new(second),
    ))
}

fn times(first: TreeItem, second: TreeItem) -> TreeItem {
    bi(BiFunctionKind::FunctionTimes, first, second)
}

#[test]
fn variable_returns_its_value() {
    let evaluated = evaluate(&variable("x".to_owned()), &map_of(("x", Value::Long(3))));
    let evaluated = evaluated.unwrap();
    assert_eq!(Value::Long(3), evaluated);
}

#[test]
fn variables_combine_with_immediates() {
    let evaluated = evaluate(
        &times(variable("x".to_owned()), integer(2)),
        &map_of(("x", Value::Double(1.5))),
    );
    let evaluated = evaluated.unwrap();
    assert_eq!(Value::Double(3.0), evaluated);
}

#[test]
fn missing_variable_returns_error() {
    assert_eq!(
        evaluate(&variable("x".to_owned()), &HashMap::new()),
        Err(EvalError::MissingVariable("x".to_owned()))
    );
}

#[test]
fn integer_division_by_zero_returns_error() {
    assert_eq!(
        evaluate(
            &bi(
                BiFunctionKind::FunctionDiv,
                variable("x".to_owned()),
                integer(0)
            ),
            &map_of(("x", Value::Long(1)))
        ),
        Err(EvalError::IntegerDivision)
    )
}

#[test]
fn negating_a_number_returns_error() {
    let not = TreeItem::FunctionCall(Function::SingleFunction(
        SingleFunctionKind::FunctionNot,
        Box::new(integer(2)),
    ));
    assert_eq!(
        evaluate(&not, &HashMap::new()),
        Err(EvalError::ExpectedBoolean)
    );
}

#[test]
fn a_string_variable_returns_error() {
    assert_eq!(
        evaluate(
            &variable("x".to_owned()),
            &map_of(("x", Value::String("on".to_owned())))
        ),
        Err(EvalError::StringVariable("x".to_owned()))
    );
}

fn map_of(a: (&'static str, Value)) -> HashMap<String, Value> {
    [a].into_iter().map(|(k, v)| (k.to_owned(), v)).collect()
}

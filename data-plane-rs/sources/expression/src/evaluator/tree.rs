use kubedt_common::value::Value;
use kubedt_protos::{BiFunctionKind, ExpressionView, SingleFunctionKind};

pub enum TreeItem {
    FunctionCall(Function),
    Immediate(Value),
    Variable(String),
    Constant(kubedt_protos::Constant),
}

pub enum Function {
    SingleFunction(SingleFunctionKind, Box<TreeItem>),
    BiFunction(BiFunctionKind, Box<TreeItem>, Box<TreeItem>),
}

impl From<ExpressionView<'_>> for TreeItem {
    fn from(value: ExpressionView) -> Self {
        if let Some(constant) = value.constant_opt() {
            TreeItem::Constant(constant)
        } else if let Some(fun) = value.function_opt() {
            if let Some(s) = fun.single_opt() {
                TreeItem::FunctionCall(Function::SingleFunction(
                    s.kind(),
                    Box::new(s.operand().into()),
                ))
            } else if let Some(bi) = fun.bi_opt() {
                TreeItem::FunctionCall(Function::BiFunction(
                    bi.kind(),
                    Box::new(bi.first().into()),
                    Box::new(bi.second().into()),
                ))
            } else {
                panic!("unknown function call!")
            }
        } else if let Some(imm) = value.immediate_opt() {
            if let Some(f) = imm.float_opt() {
                TreeItem::Immediate(Value::Double(f))
            } else if let Some(i) = imm.integer_opt() {
                TreeItem::Immediate(Value::Long(i))
            } else {
                panic!("unknown immediate type found!")
            }
        } else if let Some(var) = value.variable_opt() {
            TreeItem::Variable(var.name().to_string())
        } else {
            panic!("an empty expression is not allowed!")
        }
    }
}

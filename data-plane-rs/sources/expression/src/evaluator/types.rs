#[derive(Clone, Copy)]
pub enum Type {
    Int,
    Float,
    Bool,
    String,
}

impl From<kubedt_protos::Type> for Type {
    fn from(value: kubedt_protos::Type) -> Self {
        match value {
            kubedt_protos::Type::Int => Self::Int,
            kubedt_protos::Type::Float => Self::Float,
            kubedt_protos::Type::Bool => Self::Bool,
            kubedt_protos::Type::String => Self::String,
            _ => panic!("Unknown type {}", value.number()),
        }
    }
}

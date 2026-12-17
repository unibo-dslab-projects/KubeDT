#[derive(Clone, Debug, PartialEq)]
pub enum Value {
    Long(i64),
    Double(f64),
    Boolean(bool),
    String(String),
}

impl Value {
    pub fn same_type(&self, other: &Self) -> bool {
        match (self, other) {
            (Self::Long(_), Self::Long(_)) => true,
            (Self::Double(_), Self::Double(_)) => true,
            (Self::Boolean(_), Self::Boolean(_)) => true,
            (Self::String(_), Self::String(_)) => true,
            _ => false,
        }
    }
}

/// The value as plain text, e.g. for an HTTP response: `21.5`, `-3`, `true`, or the string
/// itself.
impl std::fmt::Display for Value {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Long(v) => write!(f, "{v}"),
            Self::Double(v) => write!(f, "{v}"),
            Self::Boolean(v) => write!(f, "{v}"),
            Self::String(v) => write!(f, "{v}"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn displays_as_plain_text() {
        assert_eq!(Value::Long(-3).to_string(), "-3");
        assert_eq!(Value::Double(21.5).to_string(), "21.5");
        assert_eq!(Value::Boolean(true).to_string(), "true");
        assert_eq!(Value::String("on".into()).to_string(), "on");
    }

    #[test]
    fn long_same_type() {
        let left = Value::Long(1);
        let right = Value::Long(2);
        assert!(left.same_type(&right));
    }

    #[test]
    fn long_different_type() {
        let left = Value::Long(1);
        let right = Value::Double(2.0);
        assert!(!left.same_type(&right));
    }

    #[test]
    fn double_same_type() {
        let left = Value::Double(1.0);
        let right = Value::Double(2.0);
        assert!(left.same_type(&right));
    }

    #[test]
    fn double_different_type() {
        let left = Value::Double(1.0);
        let right = Value::Long(2);
        assert!(!left.same_type(&right));
    }

    #[test]
    fn boolean_same_type() {
        let left = Value::Boolean(true);
        let right = Value::Boolean(false);
        assert!(left.same_type(&right));
    }

    #[test]
    fn boolean_different_type() {
        let left = Value::Boolean(false);
        let right = Value::Double(2.0);
        assert!(!left.same_type(&right));
    }

    #[test]
    fn string_same_type() {
        let left = Value::String("a".to_owned());
        let right = Value::String("b".to_owned());
        assert!(left.same_type(&right));
    }

    #[test]
    fn string_different_type() {
        let left = Value::String("a".to_owned());
        let right = Value::Double(2.0);
        assert!(!left.same_type(&right));
    }
}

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

#[cfg(test)]
mod tests {
    use super::*;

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

use crate::value::Value;

#[derive(Default)]
pub struct Storage(std::collections::HashMap<String, Value>);

impl Storage {
    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn update(&mut self, key: String, value: Value) {
        if self
            .0
            .get(&key)
            .map(|x| x.same_type(&value))
            .unwrap_or(true)
        {
            self.0.insert(key, value);
        }
    }

    pub fn entries(&self) -> &std::collections::HashMap<String, Value> {
        &self.0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const KEY: &str = "key";

    #[test]
    fn the_storage_is_initially_empty() {
        let storage: Storage = Default::default();
        assert!(storage.is_empty());
    }

    #[test]
    fn inserting_an_item_causes_the_storage_to_not_be_empty() {
        let mut storage = Storage::default();
        storage.update(KEY.to_owned(), Value::Long(123));
        assert!(!storage.is_empty());
    }

    #[test]
    fn inserting_an_item_causes_it_to_appear_in_the_storage_entries() {
        let mut storage = Storage::default();
        let value = Value::Long(1);
        storage.update(KEY.to_owned(), value.clone());
        assert_eq!(storage.entries().get(KEY), Some(&value));
    }

    #[test]
    fn after_inserting_two_values_with_the_same_key_only_the_second_is_returned() {
        let mut store = Storage::default();
        store.update(KEY.to_owned(), Value::Long(123));
        store.update(KEY.to_owned(), Value::Long(456));
        assert_eq!(store.entries().get(KEY), Some(&Value::Long(456)));
    }

    #[test]
    fn inserting_two_values_with_different_types_causes_the_second_to_be_discarded() {
        let mut store = Storage::default();
        store.update(KEY.to_owned(), Value::Long(123));
        store.update(KEY.to_owned(), Value::Double(456.0));
        assert_eq!(store.entries().get(KEY), Some(&Value::Long(123)));
    }
}

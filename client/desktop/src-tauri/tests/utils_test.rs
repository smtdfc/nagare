use std::fs;

use nagare_desktop_app_lib::utils::{load_or_create_json, save_json};

#[cfg(test)]
mod tests {
    use super::*;
    use tempfile::tempdir;

    fn test_path(dir: &std::path::Path) -> std::path::PathBuf {
        dir.join("test.json")
    }

    #[test]
    fn load_or_create_creates_file_when_missing() {
        let dir = tempdir().unwrap();
        let path = test_path(dir.path());
        assert!(!path.exists());

        let value: serde_json::Value = load_or_create_json(&path).unwrap();
        assert!(path.exists());
        // serde_json::Value::default() is `Null`, not an empty object; the
        // pretty-printed file will therefore contain the literal `null`.
        assert_eq!(value, serde_json::Value::Null);
        let raw = fs::read_to_string(&path).unwrap();
        assert_eq!(raw.trim(), "null");
    }

    #[test]
    fn load_or_create_reads_existing_file() {
        let dir = tempdir().unwrap();
        let path = test_path(dir.path());
        fs::write(&path, r#"{"a":1}"#).unwrap();

        let value: serde_json::Value = load_or_create_json(&path).unwrap();
        assert_eq!(value, serde_json::json!({"a":1}));
    }

    #[test]
    fn load_or_create_returns_error_on_invalid_json() {
        let dir = tempdir().unwrap();
        let path = test_path(dir.path());
        fs::write(&path, "not-json").unwrap();

        let result: Result<serde_json::Value, _> = load_or_create_json(&path);
        assert!(result.is_err());
    }

    #[test]
    fn save_json_writes_valid_json() {
        let dir = tempdir().unwrap();
        let path = test_path(dir.path());
        let value = serde_json::json!({"key":"value","nested":{"x":1}});

        save_json(&path, &value).unwrap();
        // save_json writes with serde_json::to_string_pretty, so the on-disk form is
        // pretty-printed; round-trip via parse to verify semantic equality.
        let reloaded: serde_json::Value = load_or_create_json(&path).unwrap();
        assert_eq!(reloaded, value);
    }

    #[test]
    fn save_json_creates_parent_dir_if_missing() {
        let dir = tempdir().unwrap();
        let nested = dir.path().join("a/b/c.json");
        let value = serde_json::json!({"x":1});

        save_json(&nested, &value).unwrap();
        assert!(nested.exists());
        let reloaded: serde_json::Value = load_or_create_json(&nested).unwrap();
        assert_eq!(reloaded, value);
    }
}

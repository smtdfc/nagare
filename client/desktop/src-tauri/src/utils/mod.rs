use std::{fs, io::ErrorKind, path::Path};

use anyhow::{Context, Result};
use serde::{Serialize, de::DeserializeOwned};

#[allow(unused)]
pub fn load_or_create_json<T>(path: impl AsRef<Path>) -> Result<T>
where
    T: DeserializeOwned + Serialize + Default,
{
    let path = path.as_ref();

    match fs::read_to_string(path) {
        Ok(s) => {
            serde_json::from_str(&s).with_context(|| format!("Invalid json in {}", path.display()))
        }
        Err(e) if e.kind() == ErrorKind::NotFound => {
            let cfg = T::default();

            if let Some(dir) = path.parent() {
                fs::create_dir_all(dir)?;
            }
            let json = serde_json::to_string_pretty(&cfg)?;
            fs::write(path, json)
                .with_context(|| format!("Failed to create {}", path.display()))?;

            Ok(cfg)
        }
        Err(e) => Err(e).with_context(|| format!("Cannot read {}", path.display())),
    }
}

#[allow(unused)]
pub fn save_json<T: Serialize>(path: impl AsRef<Path>, value: &T) -> Result<()> {
    let path = path.as_ref();

    if let Some(dir) = path.parent() {
        fs::create_dir_all(dir).with_context(|| format!("failed to create {}", dir.display()))?;
    }

    let json = serde_json::to_string_pretty(value)?;

    let tmp = path.with_extension("json.tmp");
    fs::write(&tmp, json).with_context(|| format!("cannot write {}", tmp.display()))?;
    fs::rename(&tmp, path).with_context(|| format!("failed to rename {}", path.display()))?;

    Ok(())
}

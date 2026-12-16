use std::{
    collections::BTreeMap,
    path::PathBuf,
    sync::{LazyLock, RwLock},
};

use anyhow::{Context, Result, anyhow};
use serde::{Serialize, de::DeserializeOwned};
use serde_json::Value;

use crate::utils::{load_or_create_json, save_json};

type Store = BTreeMap<String, Value>;

static STORE: LazyLock<RwLock<Store>> = LazyLock::new(|| {
    let store = KvStorage::load_from_disk().unwrap_or_else(|e| {
        eprintln!("failed to load kv storage: {e:#}");
        Store::default()
    });
    RwLock::new(store)
});

pub struct KvStorage;

impl KvStorage {
    fn path() -> Result<PathBuf> {
        let home = dirs::home_dir().context("failed to locate home dir")?;
        Ok(home.join(".nagare/desktop/store/kv.json"))
    }

    fn load_from_disk() -> Result<Store> {
        load_or_create_json(Self::path()?)
    }

    fn update<R>(f: impl FnOnce(&mut Store) -> Result<R>) -> Result<R> {
        let mut guard = STORE.write().map_err(|_| anyhow!("kv lock poisoned"))?;
        let mut next = guard.clone();
        let result = f(&mut next)?;
        save_json(Self::path()?, &next)?;
        *guard = next;
        Ok(result)
    }

    pub fn get<T: DeserializeOwned>(key: &str) -> Result<Option<T>> {
        let guard = STORE.read().map_err(|_| anyhow!("kv lock poisoned"))?;
        guard
            .get(key)
            .map(|v| {
                serde_json::from_value(v.clone())
                    .with_context(|| format!("kv key `{key}` has unexpected type"))
            })
            .transpose()
    }

    pub fn get_or<T: DeserializeOwned>(key: &str, default: T) -> Result<T> {
        Ok(Self::get(key)?.unwrap_or(default))
    }

    pub fn set<T: Serialize>(key: &str, value: &T) -> Result<()> {
        let value = serde_json::to_value(value)
            .with_context(|| format!("failed to serialize value for `{key}`"))?;
        Self::update(|s| {
            s.insert(key.to_string(), value);
            Ok(())
        })
    }

    pub fn remove(key: &str) -> Result<bool> {
        Self::update(|s| Ok(s.remove(key).is_some()))
    }

    pub fn contains(key: &str) -> Result<bool> {
        let guard = STORE.read().map_err(|_| anyhow!("kv lock poisoned"))?;
        Ok(guard.contains_key(key))
    }

    pub fn keys() -> Result<Vec<String>> {
        let guard = STORE.read().map_err(|_| anyhow!("kv lock poisoned"))?;
        Ok(guard.keys().cloned().collect())
    }

    pub fn clear() -> Result<()> {
        Self::update(|s| {
            s.clear();
            Ok(())
        })
    }
}

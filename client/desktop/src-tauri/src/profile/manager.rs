use std::{
    path::PathBuf,
    sync::{LazyLock, RwLock},
};

use anyhow::{Context, Result, anyhow, bail};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::{
    profile::profile::Profile,
    utils::{load_or_create_json, save_json},
};

#[derive(Serialize, Deserialize, Debug, Default, Clone)]
struct ProfileStore {
    profiles: Vec<Profile>,
    current: Option<Uuid>,
}

static STORE: LazyLock<RwLock<ProfileStore>> = LazyLock::new(|| {
    let store = ProfileManager::load_from_disk().unwrap_or_else(|e| {
        eprintln!("failed to load profiles: {e:#}");
        ProfileStore::default()
    });
    RwLock::new(store)
});

pub struct ProfileManager;

impl ProfileManager {
    fn profiles_path() -> Result<PathBuf> {
        let home = dirs::home_dir().context("failed to locate home dir")?;
        Ok(home.join(".nagare/desktop/store/profiles.json"))
    }

    fn load_from_disk() -> Result<ProfileStore> {
        load_or_create_json(Self::profiles_path()?)
    }

    fn update<R>(f: impl FnOnce(&mut ProfileStore) -> Result<R>) -> Result<R> {
        let mut guard = STORE.write().map_err(|_| anyhow!("store lock poisoned"))?;
        let mut next = guard.clone();
        let result = f(&mut next)?;
        save_json(Self::profiles_path()?, &next)?;
        *guard = next;
        Ok(result)
    }

    pub fn list() -> Result<Vec<Profile>> {
        let guard = STORE.read().map_err(|_| anyhow!("store lock poisoned"))?;
        Ok(guard.profiles.clone())
    }

    pub fn current() -> Result<Option<Profile>> {
        let guard = STORE.read().map_err(|_| anyhow!("store lock poisoned"))?;
        Ok(guard
            .current
            .and_then(|id| guard.profiles.iter().find(|p| p.id == id).cloned()))
    }

    pub fn create(base_url: String, token: String) -> Result<Profile> {
        let profile = Profile {
            id: Uuid::new_v4(),
            base_url,
            token,
        };

        Self::update(|s| {
            s.profiles.push(profile.clone());
            if s.current.is_none() {
                s.current = Some(profile.id);
            }
            Ok(())
        })?;

        Ok(profile)
    }

    pub fn set_current(id: Uuid) -> Result<()> {
        Self::update(|s| {
            if !s.profiles.iter().any(|p| p.id == id) {
                bail!("profile {id} not found");
            }
            s.current = Some(id);
            Ok(())
        })
    }

    pub fn delete(id: Uuid) -> Result<()> {
        Self::update(|s| {
            s.profiles.retain(|p| p.id != id);
            if s.current == Some(id) {
                s.current = s.profiles.first().map(|p| p.id);
            }
            Ok(())
        })
    }
}

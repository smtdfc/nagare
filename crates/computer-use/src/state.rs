use std::{
    collections::HashMap,
    sync::{Arc, RwLock},
};

use crate::ui_tree::AppUIData;

#[derive(Clone, Default)]
pub struct PluginState {
    inner: Arc<RwLock<HashMap<String, AppUIData>>>,
}

impl PluginState {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn set_app(&self, name: impl Into<String>, data: AppUIData) {
        self.inner.write().unwrap().insert(name.into(), data);
    }

    pub fn replace_apps(&self, apps: HashMap<String, AppUIData>) {
        *self.inner.write().unwrap() = apps;
    }

    pub fn clear(&self) {
        self.inner.write().unwrap().clear();
    }

    pub fn app_names(&self) -> Vec<String> {
        let mut names: Vec<String> = self.inner.read().unwrap().keys().cloned().collect();
        names.sort();
        names
    }

    pub fn with_app<R>(&self, name: &str, f: impl FnOnce(&AppUIData) -> R) -> Option<R> {
        let guard = self.inner.read().unwrap();
        guard.get(name).map(f)
    }

    pub fn with_app_mut<R>(&self, name: &str, f: impl FnOnce(&mut AppUIData) -> R) -> Option<R> {
        let mut guard = self.inner.write().unwrap();
        guard.get_mut(name).map(f)
    }
}

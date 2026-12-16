use std::sync::{RwLock, atomic::AtomicBool};

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Emitter, Manager};

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(tag = "state", rename_all = "snake_case")]
pub enum PreloadStatus {
    Checking,
    Starting,
    Waiting,
    Ready,
    Error { message: String },
}

pub struct AppState {
    pub(crate) preload_status: RwLock<PreloadStatus>,
    pub(crate) in_preload_progress: AtomicBool,
}

impl Default for AppState {
    fn default() -> Self {
        Self {
            preload_status: RwLock::new(PreloadStatus::Checking),
            in_preload_progress: AtomicBool::new(false),
        }
    }
}

pub fn set_core_proc_spawn_status(app: &AppHandle, status: PreloadStatus) {
    if let Ok(mut guard) = app.state::<AppState>().preload_status.write() {
        *guard = status.clone();
    }
    let _ = app.emit_to("splashscreen", "spawn-core-status", &status);
}

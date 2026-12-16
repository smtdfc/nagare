use tauri::{AppHandle, Manager};
use tauri_plugin_opener::OpenerExt;

use crate::{
    preload::start_preload,
    profile::{manager::ProfileManager, profile::Profile},
    state::{AppState, PreloadStatus},
};

#[tauri::command]
fn get_preload_status(state: tauri::State<AppState>) -> PreloadStatus {
    state
        .preload_status
        .read()
        .map(|s| s.clone())
        .unwrap_or(PreloadStatus::Checking)
}

#[tauri::command]
fn retry_preload(app: AppHandle) {
    tauri::async_runtime::spawn(start_preload(app));
}

#[tauri::command]
fn quit_app(app: AppHandle) {
    app.exit(0);
}

#[tauri::command]
fn get_profiles() -> Result<Vec<Profile>, String> {
    let list = ProfileManager::list().map_err(|e| e.to_string())?;
    Ok(list)
}

#[tauri::command]
fn kv_set(name: &str, value: &str) -> Result<(), String> {
    kv::KvStorage::set(name, &value).map_err(|e| e.to_string())?;
    Ok(())
}

#[tauri::command]
fn kv_get(name: &str) -> Result<Option<String>, String> {
    let value: Option<String> = kv::KvStorage::get(name).map_err(|e| e.to_string())?;
    Ok(value)
}

#[tauri::command]
fn open_logs_dir(app: AppHandle) -> Result<String, String> {
    let home = dirs::home_dir().ok_or_else(|| "cannot resolve home directory".to_string())?;
    let logs = home.join(".nagare/logs");
    std::fs::create_dir_all(&logs).map_err(|e| e.to_string())?;
    app.opener()
        .open_path(logs.to_string_lossy(), None::<&str>)
        .map_err(|e| e.to_string())?;
    Ok(logs.to_string_lossy().into_owned())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .manage(AppState::default())
        .setup(|app| {
            if let Some(window) = app.get_webview_window("main") {
                let _ = window.set_zoom(1.25);
            }
            let handle = app.handle().clone();
            tauri::async_runtime::spawn(start_preload(handle));
            Ok(())
        })
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_dialog::init())
        .invoke_handler(tauri::generate_handler![
            get_profiles,
            kv_set,
            kv_get,
            open_logs_dir,
            get_preload_status,
            retry_preload,
            quit_app
        ])
        .run(tauri::generate_context!())
        .expect("error while running application");
}

pub mod caller;
pub mod kv;
pub mod preload;
pub mod profile;
pub mod state;
pub mod utils;

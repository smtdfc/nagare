use std::io::ErrorKind;
use std::sync::atomic::Ordering;

use std::time::Duration;

use tauri::Manager;
use tauri::{AppHandle, WebviewUrl, WebviewWindowBuilder, WindowEvent};

use crate::caller::{get_core_port, is_core_proc_running, spawn_core_proc, try_get_token};
use crate::kv::KvStorage;
use crate::state::{AppState, PreloadStatus, set_core_proc_spawn_status};

pub fn ensure_splashscreen(app: &AppHandle) {
    if let Some(window) = app.get_webview_window("splashscreen") {
        let _ = window.show();
        let _ = window.set_focus();
        return;
    }

    if let Ok(window) = WebviewWindowBuilder::new(
        app,
        "splashscreen",
        WebviewUrl::App("splashscreen.html".into()),
    )
    .title("Nagare")
    .inner_size(360.0, 210.0)
    .resizable(false)
    .decorations(false)
    .center()
    .build()
    {
        let app_handle = app.clone();
        window.on_window_event(move |event| {
            if let WindowEvent::Destroyed = event {
                let main_visible = app_handle
                    .get_webview_window("main")
                    .and_then(|w| w.is_visible().ok())
                    .unwrap_or(false);
                if !main_visible {
                    app_handle.exit(0);
                }
            }
        });
    }
}

pub async fn start_preload(app: AppHandle) {
    let state = app.state::<AppState>();
    if state
        .in_preload_progress
        .compare_exchange(false, true, Ordering::SeqCst, Ordering::SeqCst)
        .is_err()
    {
        return;
    }

    set_core_proc_spawn_status(&app, PreloadStatus::Checking);

    let gateway_url = format!("http://localhost:{}", get_core_port());
    let token = match try_get_token() {
        Ok(t) => t,
        Err(err) => {
            let message = if err.kind() == ErrorKind::NotFound {
                "Could not get token".to_string()
            } else {
                format!("Failed to get token: {err}")
            };
            set_core_proc_spawn_status(&app, PreloadStatus::Error { message });
            // The main window starts hidden, so failures need the splash to
            // be visible at all.
            ensure_splashscreen(&app);
            state.in_preload_progress.store(false, Ordering::SeqCst);
            return;
        }
    };

    let _ = KvStorage::set("nagare:token", &token);
    let _ = KvStorage::set("nagare:gateway", &gateway_url);

    if is_core_proc_running().await {
        set_core_proc_spawn_status(&app, PreloadStatus::Ready);
        show_main_and_close_splash(&app);
        state.in_preload_progress.store(false, Ordering::SeqCst);
        return;
    }

    ensure_splashscreen(&app);

    let mut child = match spawn_core_proc() {
        Ok(child) => child,
        Err(err) => {
            let message = if err.kind() == ErrorKind::NotFound {
                "Could not find 'nagare-core' binary in PATH or ~/.local/bin.".to_string()
            } else {
                format!("Failed to start Nagare Core: {err}")
            };
            set_core_proc_spawn_status(&app, PreloadStatus::Error { message });
            state.in_preload_progress.store(false, Ordering::SeqCst);
            return;
        }
    };

    set_core_proc_spawn_status(&app, PreloadStatus::Waiting);

    const MAX_ATTEMPTS: usize = 60;
    for _ in 0..MAX_ATTEMPTS {
        tokio::time::sleep(Duration::from_millis(250)).await;

        if is_core_proc_running().await {
            set_core_proc_spawn_status(&app, PreloadStatus::Ready);
            show_main_and_close_splash(&app);
            state.in_preload_progress.store(false, Ordering::SeqCst);
            return;
        }

        if let Ok(Some(exit_status)) = child.try_wait() {
            set_core_proc_spawn_status(
                &app,
                PreloadStatus::Error {
                    message: format!("Nagare Core exited unexpectedly ({exit_status})."),
                },
            );
            state.in_preload_progress.store(false, Ordering::SeqCst);
            return;
        }
    }

    set_core_proc_spawn_status(
        &app,
        PreloadStatus::Error {
            message: format!(
                "Timed out waiting for Nagare Core on port {}.",
                get_core_port()
            ),
        },
    );
    state.in_preload_progress.store(false, Ordering::SeqCst);
}

fn show_main_and_close_splash(app: &AppHandle) {
    if let Some(main) = app.get_webview_window("main") {
        let _ = main.show();
        let _ = main.set_focus();
    }
    if let Some(splash) = app.get_webview_window("splashscreen") {
        let _ = splash.close();
    }
}

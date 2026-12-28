use std::{
    env,
    io::ErrorKind,
    path::PathBuf,
    process::{Child, Command, Stdio},
    time::Duration,
};

use reqwest::StatusCode;

pub fn get_core_port() -> String {
    env::var("NAGARE_PORT").unwrap_or_else(|_| "9832".to_string())
}

pub async fn is_core_proc_running() -> bool {
    let port = get_core_port();
    let Ok(client) = reqwest::Client::builder()
        .timeout(Duration::from_millis(800))
        .build()
    else {
        return false;
    };

    let health_url = format!("http://127.0.0.1:{}/health", port);
    match client.get(&health_url).send().await {
        Ok(response) if response.status().is_success() => true,
        Ok(response) if response.status() == StatusCode::NOT_FOUND => {
            let fallback_url = format!("http://127.0.0.1:{}/api/v1/settings/conversation", port);
            matches!(client.get(&fallback_url).send().await, Ok(r) if r.status().is_success())
        }
        _ => false,
    }
}

fn spawn(program: &std::ffi::OsStr) -> std::io::Result<Child> {
    let mut cmd = Command::new(program);
    cmd.stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null());

    #[cfg(target_os = "windows")]
    {
        // Hide the child console window: without this flag the spawned
        // nagare-core attaches to its own console and flashes a terminal
        // on Windows at every startup.
        use std::os::windows::process::CommandExt;
        cmd.creation_flags(0x08000000); // CREATE_NO_WINDOW
    }

    cmd.spawn()
}

fn local_bin(name: &str) -> Option<PathBuf> {
    dirs::home_dir()
        .map(|home| home.join(".local/bin").join(name))
        .filter(|path| path.is_file())
}

pub fn try_get_token() -> std::io::Result<String> {
    let output = match Command::new("nagare").args(["auth", "token"]).output() {
        Ok(output) => output,
        Err(err) if err.kind() == ErrorKind::NotFound => {
            // Session launchers (GNOME Shell, app grid, systemd) do not put
            // ~/.local/bin on PATH, so fall back to the installed location.
            let fallback = local_bin("nagare").ok_or(err)?;
            Command::new(fallback).args(["auth", "token"]).output()?
        }
        Err(err) => return Err(err),
    };

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        return Err(std::io::Error::other(format!(
            "`nagare auth token` exited with {}: {}",
            output.status,
            stderr.trim()
        )));
    }

    let token = String::from_utf8_lossy(&output.stdout).trim().to_string();
    if token.is_empty() {
        return Err(std::io::Error::other(
            "`nagare auth token` returned an empty token",
        ));
    }

    Ok(token)
}

pub fn spawn_core_proc() -> std::io::Result<Child> {
    match spawn("nagare-core".as_ref()) {
        Ok(child) => Ok(child),
        Err(err) if err.kind() == ErrorKind::NotFound => {
            let fallback = local_bin("nagare-core").ok_or(err)?;
            spawn(fallback.as_os_str())
        }
        Err(err) => Err(err),
    }
}

//! Tests for `state::PreloadStatus` serde shape and `caller::get_core_port`.
//!
//! `is_core_proc_running` is exercised via a real local HTTP server on
//! 127.0.0.1 to avoid the env-var override in `get_core_port` from leaking
//! across tests.

use std::io::Write;
use std::sync::Mutex;

use nagare_desktop_app_lib::state::PreloadStatus;

/// Serializes the two `core_port` tests: they mutate the process-wide
/// `NAGARE_PORT` env var, and Rust runs tests concurrently by default.
static ENV_MUTEX: Mutex<()> = Mutex::new(());

/// Spawn a 1-shot HTTP server on 127.0.0.1:0 (ephemeral port) that replies
/// to each connection with `status` + `body`, and keep the listener bound
/// so the test can read back the assigned port. Returns `(port, listener)`;
/// drop the listener to stop accepting.
fn spawn_http(status: u16, body: &str) -> (u16, std::net::TcpListener) {
    let body = body.to_string();
    let listener = std::net::TcpListener::bind(("127.0.0.1", 0)).unwrap();
    let port = listener.local_addr().unwrap().port();
    let spawn = listener.try_clone().unwrap();
    std::thread::spawn(move || {
        loop {
            let mut stream = match spawn.accept() {
                Ok((stream, _)) => stream,
                Err(_) => return,
            };
            let reason = match status {
                200 => "OK",
                404 => "Not Found",
                _ => "Status",
            };
            let _ = stream.write_all(
                format!(
                    "HTTP/1.1 {} {}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                    status,
                    reason,
                    body.len()
                )
                .as_bytes(),
            );
            let _ = stream.write_all(body.as_bytes());
        }
    });
    (port, listener)
}

#[test]
fn core_status_serializes_with_tag() {
    let json = serde_json::to_string(&PreloadStatus::Ready).unwrap();
    assert_eq!(json, r#"{"state":"ready"}"#);

    let json = serde_json::to_string(&PreloadStatus::Error {
        message: "boom".into(),
    })
    .unwrap();
    assert_eq!(json, r#"{"state":"error","message":"boom"}"#);
}

#[test]
fn core_status_deserializes_with_tag() {
    let s: PreloadStatus = serde_json::from_str(r#"{"state":"waiting"}"#).unwrap();
    assert!(matches!(s, PreloadStatus::Waiting));

    let s: PreloadStatus = serde_json::from_str(r#"{"state":"error","message":"m"}"#).unwrap();
    match s {
        PreloadStatus::Error { message } => assert_eq!(message, "m"),
        _ => panic!("expected Error"),
    }
}

#[test]
fn core_port_uses_default_when_unset() {
    let _g = ENV_MUTEX.lock().unwrap();
    // SAFETY: test process owns the env for its duration; mutex serializes.
    unsafe { std::env::remove_var("NAGARE_PORT") };
    assert_eq!(nagare_desktop_app_lib::caller::get_core_port(), "9832");
}

#[test]
fn core_port_honors_env_override() {
    let _g = ENV_MUTEX.lock().unwrap();
    unsafe { std::env::set_var("NAGARE_PORT", "12345") };
    assert_eq!(nagare_desktop_app_lib::caller::get_core_port(), "12345");
}

#[test]
fn is_core_running_returns_true_when_health_ok() {
    let (port, _l) = spawn_http(200, "ok");
    // Point NAGARE_PORT at our ephemeral scratch port so we don't collide
    // with a real running Nagare Core on the default 9832.
    let _g = ENV_MUTEX.lock().unwrap();
    unsafe { std::env::set_var("NAGARE_PORT", &port.to_string()) };

    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap();
    // reqwest has an 800ms global timeout; the spawn_http thread may not
    // have reached `accept` by the time the first request lands, so retry
    // for up to ~2s.
    let mut attempts = 0;
    while attempts < 10 {
        if rt.block_on(nagare_desktop_app_lib::caller::is_core_proc_running()) {
            break;
        }
        attempts += 1;
        std::thread::sleep(std::time::Duration::from_millis(200));
    }
    assert!(
        attempts < 10,
        "is_core_proc_running never returned true within 2s"
    );
}

#[test]
fn is_core_running_returns_false_on_unreachable() {
    let _g = ENV_MUTEX.lock().unwrap();
    // 1 is the TCP port reserved for tcpmux; on Linux/macOS we can't bind
    // without root, so nothing will ever be listening on it.
    unsafe { std::env::set_var("NAGARE_PORT", "1") };

    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap();
    // Connection refused resolves in <800ms; no retry needed.
    assert!(!rt.block_on(nagare_desktop_app_lib::caller::is_core_proc_running()));
}

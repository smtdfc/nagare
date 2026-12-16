//! Test driver: run every store test in its own subprocess so the static
//! `LazyLock` in `kv` and `profile` is fresh for each test.
//!
//! The real test bodies live in `store_subprocess.rs` (a separate cargo
//! integration test target). Each invocation of `cargo test --test
//! store_subprocess` executes only the test named on the command line,
//! with a freshly redirected HOME, so the statics see a clean state.
//!
//! The driver itself runs concurrently by default (12 tests), but each
//! test spawns a separate process that uses a fresh HOME. No mutex is
//! needed on the driver side.

use std::process::Command;

fn run_scenario(name: &str) {
    let out = Command::new(env!("CARGO"))
        .args([
            "test",
            "--test",
            "store_subprocess",
            "--",
            "--test-threads=1",
            name,
        ])
        .env_remove("HOME")
        .output()
        .expect("failed to spawn cargo subprocess");

    let stdout = String::from_utf8_lossy(&out.stdout);
    let stderr = String::from_utf8_lossy(&out.stderr);
    assert!(
        out.status.success(),
        "scenario `{name}` failed:\n--- stdout ---\n{stdout}\n--- stderr ---\n{stderr}"
    );
}

#[test]
fn kv_set_then_get_round_trip() {
    run_scenario("kv_set_then_get_round_trip");
}
#[test]
fn kv_get_missing_returns_none() {
    run_scenario("kv_get_missing_returns_none");
}
#[test]
fn kv_remove_and_contains() {
    run_scenario("kv_remove_and_contains");
}
#[test]
fn kv_keys_and_clear() {
    run_scenario("kv_keys_and_clear");
}
#[test]
fn kv_get_or_returns_default_when_missing() {
    run_scenario("kv_get_or_returns_default_when_missing");
}

#[test]
fn profile_create_then_list() {
    run_scenario("profile_create_then_list");
}
#[test]
fn profile_create_sets_first_as_current_when_missing() {
    run_scenario("profile_create_sets_first_as_current_when_missing");
}
#[test]
fn profile_set_current_to_existing_then_switch() {
    run_scenario("profile_set_current_to_existing_then_switch");
}
#[test]
fn profile_delete_current_falls_back_to_first_remaining() {
    run_scenario("profile_delete_current_falls_back_to_first_remaining");
}
#[test]
fn profile_delete_last_current_becomes_none() {
    run_scenario("profile_delete_last_current_becomes_none");
}
#[test]
fn profile_delete_missing_is_noop() {
    run_scenario("profile_delete_missing_is_noop");
}
#[test]
fn profile_persistence_across_instances() {
    run_scenario("profile_persistence_across_instances");
}

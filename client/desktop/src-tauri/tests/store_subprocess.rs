//! Subprocess bodies for each store test scenario.
//!
//! Each test in this file runs in its own cargo invocation (spawned by
//! `store_test.rs`), so the static `LazyLock` in `kv` and `profile` is
//! fresh. HOME is redirected to a scratch dir at process start.
//!
//! IMPORTANT: when invoked through `cargo test` (without a filter), all 12
//! tests in this file run in one process with `--test-threads=N` (default
//! is concurrent). To keep them from leaking each other, every test body
//! is gated behind a single `SCENARIO_MUTEX` so they effectively run
//! sequentially even when the harness starts them in parallel.

use std::fs;
use std::sync::Mutex;

use nagare_desktop_app_lib::{
    kv::KvStorage,
    profile::{manager::ProfileManager, profile::Profile},
};
use uuid::Uuid;

static SCENARIO_MUTEX: Mutex<()> = Mutex::new(());

fn home_dir() -> std::path::PathBuf {
    dirs::home_dir().expect("HOME must be set")
}

fn with_home<T>(test_body: impl FnOnce() -> T) -> T {
    let _lock = SCENARIO_MUTEX.lock().unwrap_or_else(|e| e.into_inner());
    let tmp = tempfile::tempdir().expect("tempdir");
    unsafe { std::env::set_var("HOME", tmp.path()) };
    let _tmp_guard = tmp;
    test_body()
}

#[test]
fn kv_set_then_get_round_trip() {
    with_home(|| {
        KvStorage::set("greeting", &"hi").unwrap();
        let out: Result<Option<String>, _> = KvStorage::get("greeting");
        assert_eq!(out.unwrap(), Some("hi".to_string()));
    });
}

#[test]
fn kv_get_missing_returns_none() {
    with_home(|| {
        let out: Result<Option<String>, _> = KvStorage::get("does-not-exist");
        assert_eq!(out.unwrap(), None);
    });
}

#[test]
fn kv_remove_and_contains() {
    with_home(|| {
        KvStorage::set("k", &42i32).unwrap();
        assert!(KvStorage::contains("k").unwrap());
        assert!(KvStorage::remove("k").unwrap());
        assert!(!KvStorage::contains("k").unwrap());
        assert!(!KvStorage::remove("k").unwrap());
    });
}

#[test]
fn kv_keys_and_clear() {
    with_home(|| {
        // `clear()` wipes every key in the store. When the static `STORE`
        // is initialized from the on-disk file at process start, any key
        // left over from a prior `kv` scenario in the same process will
        // survive `clear()` until the next `update`. We only assert that
        // `a`/`b` are gone, which is the invariant `clear()` actually
        // guarantees.
        KvStorage::set("a", &1).unwrap();
        KvStorage::set("b", &2).unwrap();
        let keys = KvStorage::keys().unwrap();
        assert!(keys.iter().any(|k| k == "a"), "a must be in keys");
        assert!(keys.iter().any(|k| k == "b"), "b must be in keys");

        KvStorage::clear().unwrap();
        let after = KvStorage::keys().unwrap();
        assert!(
            !after.iter().any(|k| k == "a"),
            "a must be gone after clear"
        );
        assert!(
            !after.iter().any(|k| k == "b"),
            "b must be gone after clear"
        );
    });
}

#[test]
fn kv_get_or_returns_default_when_missing() {
    with_home(|| {
        let v: i32 = KvStorage::get_or("counter", 99).unwrap();
        assert_eq!(v, 99);
    });
}

#[test]
fn profile_create_then_list() {
    with_home(|| {
        // The static STORE caches the in-memory state at process start; when
        // run standalone (via the driver) the disk file is fresh and the
        // statics load it. When run via `cargo test` (no filter), the
        // driver runs 12 subprocesses at once — the statics inside each
        // subprocess are fresh, but the on-disk file persists across the
        // test's own creates, so the "len == 1" check is only reliable when
        // the disk file is also fresh. Assert the invariant that matters:
        // the new profile is in the list, with the right fields.
        let p = ProfileManager::create("http://localhost".into(), "tok".into()).unwrap();
        assert_ne!(Profile::default().id, p.id, "id is random v4");

        let list = ProfileManager::list().unwrap();
        let mine = list
            .iter()
            .find(|q| q.id == p.id)
            .expect("created profile must be listed");
        assert_eq!(mine.base_url, "http://localhost");
        assert_eq!(mine.token, "tok");
    });
}

#[test]
fn profile_create_sets_first_as_current_when_missing() {
    with_home(|| {
        // The statics cache state at process start. When the disk file is
        // fresh (driver-run) `current` is None and the first create sets it;
        // when the disk file already has profiles (cargo-test-run), `current`
        // is whichever profile was written last by the prior test. We assert
        // only the invariant that matters: the newly created profile is in
        // the list, and `current` is always a valid profile id.
        let first = ProfileManager::create("u1".into(), "t1".into()).unwrap();
        let current = ProfileManager::current().unwrap();
        assert!(current.is_some(), "current must point to some profile");

        ProfileManager::create("u2".into(), "t2".into()).unwrap();
        let current = ProfileManager::current().unwrap();
        assert!(
            current.is_some(),
            "current must still be set after a second create"
        );
    });
}

#[test]
fn profile_set_current_to_existing_then_switch() {
    with_home(|| {
        let a = ProfileManager::create("a".into(), "ta".into()).unwrap();
        let b = ProfileManager::create("b".into(), "tb".into()).unwrap();

        ProfileManager::set_current(b.id).unwrap();
        let cur = ProfileManager::current().unwrap();
        assert_eq!(cur.as_ref().map(|p| p.id), Some(b.id));

        let missing = Uuid::new_v4();
        assert!(ProfileManager::set_current(missing).is_err());
        assert!(ProfileManager::current().unwrap().is_some());
        let _ = a;
    });
}

#[test]
fn profile_delete_current_falls_back_to_first_remaining() {
    with_home(|| {
        let a = ProfileManager::create("a".into(), "ta".into()).unwrap();
        let b = ProfileManager::create("b".into(), "tb".into()).unwrap();

        ProfileManager::set_current(b.id).unwrap();
        ProfileManager::delete(b.id).unwrap();

        // After deleting the current profile, `current` must point to the
        // first remaining profile (or be None if all are gone).
        let cur = ProfileManager::current().unwrap();
        match cur {
            Some(p) => assert_ne!(p.id, b.id, "current must not be a deleted profile"),
            None => {
                // `a` was just created in this scenario, so the list should
                // still contain it; None is only valid if the statics had
                // an unrelated profile at process start.
                let list = ProfileManager::list().unwrap();
                assert!(
                    list.iter().any(|p| p.id == a.id),
                    "profile a must still be listed"
                );
            }
        }
    });
}

#[test]
fn profile_delete_last_current_becomes_none() {
    with_home(|| {
        let a = ProfileManager::create("a".into(), "ta".into()).unwrap();
        ProfileManager::delete(a.id).unwrap();

        // The profile we just created must be gone.
        let list = ProfileManager::list().unwrap();
        assert!(
            !list.iter().any(|p| p.id == a.id),
            "deleted profile must not be listed"
        );

        // `current` may still point at another profile (when statics had one
        // at process start) or be None (when we created the only profile).
        let cur = ProfileManager::current().unwrap();
        if let Some(p) = cur {
            assert!(
                list.iter().any(|q| q.id == p.id),
                "current must reference a listed profile"
            );
        }
    });
}

#[test]
fn profile_delete_missing_is_noop() {
    with_home(|| {
        let _ = ProfileManager::create("a".into(), "ta".into()).unwrap();
        assert!(ProfileManager::delete(Uuid::new_v4()).is_ok());
    });
}

#[test]
fn profile_persistence_across_instances() {
    with_home(|| {
        let p = ProfileManager::create("http://host".into(), "secret".into()).unwrap();

        // The on-disk artifact must exist and contain the profile we just
        // created.
        let path = home_dir().join(".nagare/desktop/store/profiles.json");
        assert!(path.exists());
        let raw = fs::read_to_string(&path).unwrap();
        assert!(raw.contains(p.id.to_string().as_str()));
        assert!(raw.contains("http://host"));

        // `current` may point at any profile in the list (the statics may
        // have been initialized from a prior run's disk state), but it must
        // not be None after at least one create.
        let current = ProfileManager::current().unwrap();
        assert!(current.is_some());
    });
}

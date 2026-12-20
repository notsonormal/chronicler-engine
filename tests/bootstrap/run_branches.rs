use std::net::{IpAddr, Ipv4Addr};
use std::panic::AssertUnwindSafe;
use std::path::Path;

use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::bootstrap::run;
use chronicler_engine::utils::cli::{scan_worlds, Args, ENGINE_DATA_DIR};
use futures_util::future::FutureExt;

use crate::test_utils::check_reports::CheckReports;
use crate::test_utils::server::{get_available_port, get_config_port, PreservedServerLogs, TestServer};
use crate::test_utils::{CONFIG_PATH, TEST_PERSONA, TEST_SEED_DIR, TEST_WORLD};

fn args_with_own_db(world: &str, persona: &str, port: u16) -> (Args, tempfile::TempDir) {
    let db_dir = tempfile::tempdir().expect("temp folder for the test database");
    let args = Args {
        world: world.to_string(),
        persona: persona.to_string(),
        list_worlds: false,
        port,
        host: IpAddr::V4(Ipv4Addr::LOCALHOST),
        db: db_dir.path().to_path_buf(),
        seed_dirs: vec![TEST_SEED_DIR.into()],
    };
    (args, db_dir)
}

fn held_port() -> (std::net::TcpListener, u16) {
    let listener = std::net::TcpListener::bind("127.0.0.1:0").expect("should bind a real port");
    let port = listener.local_addr().expect("local_addr").port();
    (listener, port)
}

fn first_available_world_key() -> Option<String> {
    let worlds = scan_worlds(Path::new(ENGINE_DATA_DIR)).ok()?;
    worlds.first().map(|(id, _)| id.clone())
}

#[test]
fn test_run_unknown_persona_falls_back_to_fitting_persona() {
    let world_key = match first_available_world_key() {
        Some(k) => k,
        None => {
            panic!(
                "test_run_unknown_persona_falls_back_to_fitting_persona requires at least one seeded world \
                 in data/worlds/; run with `cargo run -- --list-worlds` to verify seed data exists"
            );
        }
    };
    let (listener, port) = held_port();
    let (args, _db_dir) = args_with_own_db(&world_key, "__nonexistent_persona__", port);
    let db_path = args.database_path();
    let err = run(args).expect_err("held listener must stop the boot after data preparation");
    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "unknown persona must fall back and stop only at server bind, got: {err}"
    );
    drop(listener);

    let storage = Storage::new_sqlite(
        DbPool::new(db_path.to_str().expect("UTF-8 path")).expect("open the boot database"),
    );
    let games = storage.list_games().expect("list boot games");
    assert_eq!(games.len(), 1, "boot must create one initial Game");
    assert_eq!(games[0].world_key, world_key);
    assert_ne!(games[0].persona_key, "__nonexistent_persona__");
    let persona = storage
        .require_persona(&games[0].persona_key)
        .expect("chosen boot persona exists");
    assert!(
        persona.fits_world(&world_key),
        "fallback persona '{}' must fit world '{world_key}'",
        persona.card.key
    );
}

#[test]
fn test_run_names_the_database_after_the_port_in_the_db_folder() {
    let (listener, port) = held_port();
    let (mut args, db_dir) = args_with_own_db(TEST_WORLD, TEST_PERSONA, port);
    let folder = db_dir.path().join("not-yet-made");
    args.db = folder.clone();
    let err = run(args).expect_err("held listener must stop the boot after opening the DB");
    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "expected bind error after opening DB, got: {err}"
    );
    drop(listener);
    let expected = folder.join(format!("chronicler_{port}.db"));
    assert!(
        expected.is_file(),
        "the boot must open {}",
        expected.display()
    );
}

#[test]
fn test_run_without_a_seed_dir_seeds_no_test_world_and_no_test_persona() {
    let (listener, port) = held_port();
    let (mut args, _db_dir) = args_with_own_db(TEST_WORLD, TEST_PERSONA, port);
    args.seed_dirs.clear();
    let db_path = args.database_path();
    let err = run(args).expect_err("held listener must stop the boot after seeding");
    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "boot with shipped Worlds must fall back cleanly until bind error, got: {err}"
    );
    drop(listener);
    let storage = Storage::new_sqlite(
        DbPool::new(db_path.to_str().expect("UTF-8 path")).expect("open the boot database"),
    );
    let worlds: Vec<String> = storage
        .list_worlds()
        .expect("list the seeded Worlds")
        .into_iter()
        .map(|world| world.key)
        .collect();
    assert!(
        !worlds.is_empty() && !worlds.iter().any(|key| key == TEST_WORLD),
        "a normal boot seeds the shipped Worlds and not the test World: {worlds:?}"
    );
    assert!(
        storage
            .get_persona(TEST_PERSONA)
            .expect("query the test Persona")
            .is_none(),
        "a normal boot must not seed the test Persona '{TEST_PERSONA}'"
    );
    assert!(
        !storage
            .list_personas()
            .expect("list the seeded Personas")
            .is_empty(),
        "a normal boot still seeds the shipped Personas"
    );
}

#[test]
fn test_run_opens_the_database_file_the_db_flag_names() {
    let (listener, port) = held_port();
    let (mut args, db_dir) = args_with_own_db(TEST_WORLD, TEST_PERSONA, port);
    let named = db_dir.path().join("probe-copy.db");
    args.db = named.clone();
    let err = run(args).expect_err("held listener must stop the boot after opening the DB");
    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "expected bind error after opening DB, got: {err}"
    );
    drop(listener);
    assert!(named.is_file(), "the boot must open {}", named.display());
    let others: Vec<_> = std::fs::read_dir(db_dir.path())
        .expect("read the test folder")
        .filter_map(|entry| entry.ok())
        .map(|entry| entry.file_name().to_string_lossy().into_owned())
        .filter(|name| name.starts_with("chronicler_"))
        .collect();
    assert!(
        others.is_empty(),
        "no port-named database beside it: {others:?}"
    );
}

#[test]
fn test_run_refuses_a_port_that_a_listener_holds() {
    let (listener, port) = held_port();
    let (args, _db_dir) = args_with_own_db(TEST_WORLD, TEST_PERSONA, port);

    let err = run(args).expect_err(&format!(
        "expected a bind error when port {port} is already in use"
    ));

    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "expected a clear bind error naming port {port}, got: {err}"
    );
    drop(listener);
}

#[tokio::test]
async fn test_engine_output_teed_to_file() {
    let port = get_config_port(CONFIG_PATH).expect("Failed to get config port");
    let _server = TestServer::new_with_mock(port, TEST_WORLD, TEST_PERSONA).await;

    let tee_path = format!("tmp/test_server_logs/{port}_stdout.log");
    let content = std::fs::read_to_string(&tee_path)
        .unwrap_or_else(|e| panic!("engine stdout tee missing at {tee_path}: {e}"));
    assert!(
        content.contains("HTMX Dashboard running"),
        "tee should contain the engine boot line, tail: {}",
        content.lines().last().unwrap_or("")
    );
}

#[tokio::test]
async fn test_failing_check_preserves_server_log_across_port_reuse() {
    let port = get_config_port("tests/test_config.json").expect("Failed to get config port");
    let mut reports = CheckReports::new("Bootstrap");
    let target = PreservedServerLogs::new("simulated_failing_check");
    let server_target = target.clone();

    let passed = reports
        .record("simulated_failing_check".to_string(), async {
            let _server = TestServer::new_with_mock_preserving_logs(
                port,
                TEST_WORLD,
                TEST_PERSONA,
                server_target,
            )
            .await;
            let resp = reqwest::Client::new()
                .get(format!(
                    "http://127.0.0.1:{port}/?probe=failing_check_unique_marker"
                ))
                .send()
                .await
                .expect("probe request to failing server should succeed");
            assert!(resp.status().is_success());
            panic!("simulated check failure");
        })
        .await;
    assert!(!passed, "the simulated check must fail");
    reports.attach_failure_notes(target.preserved_notes());

    let preserved_paths = target.preserved_paths();
    assert_eq!(
        preserved_paths.len(),
        2,
        "expected both stdout and stderr logs to be preserved, got {preserved_paths:?}"
    );

    let reused_port = get_available_port(port, port)
        .expect("port lock must be released after the failing TestServer drops");
    assert_eq!(reused_port, port);
    let passing_target = PreservedServerLogs::new("passing_check");
    let mut second_server = TestServer::new_with_mock_preserving_logs(
        port,
        TEST_WORLD,
        TEST_PERSONA,
        passing_target.clone(),
    )
    .await;

    let live_stdout_path = format!("tmp/test_server_logs/{port}_stdout.log");
    let live_stdout = std::fs::read_to_string(&live_stdout_path)
        .unwrap_or_else(|e| panic!("second server tee missing at {live_stdout_path}: {e}"));
    assert!(
        live_stdout.contains("HTMX Dashboard running"),
        "live tee should reflect the second server"
    );
    assert!(
        !live_stdout.contains("failing_check_unique_marker"),
        "port reuse must overwrite the live tee file"
    );

    second_server.disarm_failure_log_preservation();
    drop(second_server);
    assert!(
        passing_target.preserved_paths().is_empty(),
        "passing check disarmed via disarm_failure_log_preservation must not write failure logs"
    );

    let preserved_stdout_path = preserved_paths
        .iter()
        .find(|path| path.to_string_lossy().ends_with("_stdout.log"))
        .expect("preserved stdout log path");
    let preserved_stdout = std::fs::read_to_string(preserved_stdout_path).unwrap_or_else(|e| {
        panic!(
            "preserved failure stdout missing at {}: {e}",
            preserved_stdout_path.display()
        )
    });
    assert!(
        preserved_stdout.contains("HTMX Dashboard running")
            && preserved_stdout.contains("failing_check_unique_marker"),
        "preserved failure log must retain the failing server trace, got: {preserved_stdout}"
    );
    let preserved_stderr_path = preserved_paths
        .iter()
        .find(|path| path.to_string_lossy().ends_with("_stderr.log"))
        .expect("preserved stderr log path");
    assert!(
        preserved_stderr_path.is_file(),
        "preserved stderr log must exist at {}",
        preserved_stderr_path.display()
    );

    let finish_err = AssertUnwindSafe(reports.finish(async {}))
        .catch_unwind()
        .await
        .expect_err("CheckReports::finish must panic when a check failed");
    let panic_msg = if let Some(s) = finish_err.downcast_ref::<String>() {
        s.as_str()
    } else if let Some(s) = finish_err.downcast_ref::<&str>() {
        s
    } else {
        ""
    };
    assert!(
        panic_msg.contains("simulated_failing_check")
            && panic_msg.contains(&preserved_stdout_path.display().to_string()),
        "finish panic should name the failing check and preserved log path, got: {panic_msg}"
    );

    for path in preserved_paths {
        let _ = std::fs::remove_file(path);
    }
}

fn write_bootstrap_seed_world(seed_dir: &Path, key: &str, name: &str) {
    let world_dir = seed_dir.join("worlds").join(key);
    std::fs::create_dir_all(&world_dir).expect("create seed world dir");
    std::fs::write(
        world_dir.join("world.json"),
        format!(
            r#"{{"id": "{key}", "name": "{name}", "description": "Seed world", "global_rules": [], "map_file": "map.json"}}"#
        ),
    )
    .expect("write world.json");
    std::fs::write(
        world_dir.join("map.json"),
        r#"{"overworld": {"id": "m", "name": "M", "regions": [{"id": "r", "name": "R", "rooms": [{"id": "start", "name": "Start", "description": "d", "exits": {}}]}]}}"#,
    )
    .expect("write map.json");
}

#[test]
fn test_run_keeps_deleted_seeded_world_deleted_across_restarts_and_seeds_new_world() {
    let boot_world = first_available_world_key().expect("shipped worlds exist in data/worlds/");
    let seed_dir = tempfile::tempdir().expect("temp seed dir");
    write_bootstrap_seed_world(seed_dir.path(), "boot_deleted_world", "Boot Deleted");
    let persona_dir = seed_dir.path().join("personas").join("boot_deleted_world");
    std::fs::create_dir_all(&persona_dir).expect("create world persona dir");
    std::fs::write(
        persona_dir.join("boot_resident.json"),
        r#"{"name": "Boot Resident", "description": "d", "personality": "p", "scenario": "s", "example_dialogue": "e", "inventory": []}"#,
    )
    .expect("write world persona");

    let db_dir = tempfile::tempdir().expect("temp db dir");
    let (listener_one, port_one) = held_port();
    let args_one = Args {
        world: boot_world.clone(),
        persona: "__fallback__".to_string(),
        list_worlds: false,
        port: port_one,
        host: IpAddr::V4(Ipv4Addr::LOCALHOST),
        db: db_dir.path().join("restarts.db"),
        seed_dirs: vec![seed_dir.path().to_path_buf()],
    };
    let db_path = args_one.database_path();
    let err_one = run(args_one).expect_err("held listener must stop first boot at bind");
    assert!(
        err_one
            .to_string()
            .contains(&format!("Failed to bind to port {port_one}"))
    );
    drop(listener_one);

    {
        let storage = Storage::new_sqlite(
            DbPool::new(db_path.to_str().expect("UTF-8 path")).expect("open DB after boot 1"),
        );
        assert!(storage.get_world("boot_deleted_world").unwrap().is_some());
        assert!(storage.get_persona("boot_resident").unwrap().is_some());
        storage.delete_world("boot_deleted_world").unwrap();
    }

    write_bootstrap_seed_world(seed_dir.path(), "boot_new_world", "Boot New");

    let (listener_two, port_two) = held_port();
    let args_two = Args {
        world: boot_world,
        persona: "__fallback__".to_string(),
        list_worlds: false,
        port: port_two,
        host: IpAddr::V4(Ipv4Addr::LOCALHOST),
        db: db_path.clone(),
        seed_dirs: vec![seed_dir.path().to_path_buf()],
    };
    let err_two = run(args_two).expect_err("held listener must stop second boot at bind");
    assert!(
        err_two
            .to_string()
            .contains(&format!("Failed to bind to port {port_two}"))
    );
    drop(listener_two);

    let storage = Storage::new_sqlite(
        DbPool::new(db_path.to_str().expect("UTF-8 path")).expect("open DB after boot 2"),
    );
    assert!(
        storage.get_world("boot_deleted_world").unwrap().is_none(),
        "deleted seeded World must remain absent after restart"
    );
    assert!(
        storage.get_persona("boot_resident").unwrap().is_none(),
        "World Persona of deleted seeded World must remain absent after restart"
    );
    assert!(
        storage.get_world("boot_new_world").unwrap().is_some(),
        "new World seed file must be seeded after restart"
    );
}

#[test]
fn test_run_seeds_the_objectives_of_a_world_from_its_objectives_file() {
    let boot_world = first_available_world_key().expect("shipped worlds exist in data/worlds/");
    let seed_dir = tempfile::tempdir().expect("temp seed dir");
    write_bootstrap_seed_world(seed_dir.path(), "boot_story_world", "Boot Story");
    write_bootstrap_seed_world(seed_dir.path(), "boot_plain_world", "Boot Plain");
    std::fs::write(
        seed_dir.path().join("worlds/boot_story_world/objectives.json"),
        r#"[{"key": "arrive", "direction": "The storm presses.", "done_when": "The Persona sat down."},
            {"key": "leave", "direction": "The door waits."}]"#,
    )
    .expect("write objectives.json");

    let db_dir = tempfile::tempdir().expect("temp db dir");
    let (listener, port) = held_port();
    let args = Args {
        world: boot_world,
        persona: "__fallback__".to_string(),
        list_worlds: false,
        port,
        host: IpAddr::V4(Ipv4Addr::LOCALHOST),
        db: db_dir.path().join("objectives.db"),
        seed_dirs: vec![seed_dir.path().to_path_buf()],
    };
    let db_path = args.database_path();
    run(args).expect_err("held listener must stop the boot at bind");
    drop(listener);

    let storage = Storage::new_sqlite(
        DbPool::new(db_path.to_str().expect("UTF-8 path")).expect("open DB after boot"),
    );
    let story = storage
        .get_world("boot_story_world")
        .unwrap()
        .expect("the story World is seeded")
        .world_card;
    let keys: Vec<&str> = story.objectives.iter().map(|o| o.key.as_str()).collect();
    assert_eq!(keys, ["arrive", "leave"]);
    assert_eq!(
        story.objectives[0].done_when.as_deref(),
        Some("The Persona sat down.")
    );
    assert_eq!(story.objectives[1].done_when, None);
    let plain = storage
        .get_world("boot_plain_world")
        .unwrap()
        .expect("the plain World is seeded")
        .world_card;
    assert!(
        plain.objectives.is_empty(),
        "a World without the file plays as today"
    );
}

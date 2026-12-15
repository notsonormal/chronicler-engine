use std::net::{IpAddr, Ipv4Addr};
use std::panic::AssertUnwindSafe;
use std::path::Path;

use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::bootstrap::run;
use chronicler_engine::error::EngineError;
use chronicler_engine::utils::cli::{scan_worlds, Args, ENGINE_DATA_DIR};
use futures_util::future::FutureExt;

use crate::test_utils::check_reports::CheckReports;
use crate::test_utils::server::{
    get_available_port, get_config_port, ServerFailureLogTarget, TestServer,
};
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

fn free_port() -> u16 {
    get_available_port(3010, 3050).expect("port allocation failed for run_branches test")
}

fn first_available_world_key() -> Option<String> {
    let worlds = scan_worlds(Path::new(ENGINE_DATA_DIR)).ok()?;
    worlds.first().map(|(id, _)| id.clone())
}

#[test]
fn test_run_persona_not_found_errors_cleanly() {
    let world_key = match first_available_world_key() {
        Some(k) => k,
        None => {
            panic!(
                "test_run_persona_not_found_errors_cleanly requires at least one seeded world \
                 in data/worlds/; run with `cargo run -- --list-worlds` to verify seed data exists"
            );
        }
    };
    let (args, _db_dir) = args_with_own_db(&world_key, "__nonexistent_persona__", free_port());
    let result = run(args);
    assert!(result.is_err(), "bogus persona must error; got Ok");
    let err = result.unwrap_err();
    assert!(
        matches!(
            &err,
            EngineError::PersonaNotFound(key) if key == "__nonexistent_persona__"
        ),
        "expected EngineError::PersonaNotFound(\"__nonexistent_persona__\"), got: {err:?}"
    );
    let msg = err.to_string();
    assert!(
        msg.contains("Persona not found: __nonexistent_persona__"),
        "expected canonical display, got: {msg}"
    );
}

#[test]
fn test_run_names_the_database_after_the_port_in_the_db_folder() {
    let port = free_port();
    let (mut args, db_dir) = args_with_own_db(TEST_WORLD, "__nonexistent_persona__", port);
    let folder = db_dir.path().join("not-yet-made");
    args.db = folder.clone();
    assert!(run(args).is_err(), "a bogus persona must stop the boot");
    let expected = folder.join(format!("chronicler_{port}.db"));
    assert!(
        expected.is_file(),
        "the boot must open {}",
        expected.display()
    );
}

#[test]
fn test_run_without_a_seed_dir_seeds_no_test_world_and_no_test_persona() {
    let (mut args, _db_dir) = args_with_own_db(TEST_WORLD, TEST_PERSONA, free_port());
    args.seed_dirs.clear();
    let db_path = args.database_path();
    let err = run(args).expect_err("the test Persona must not be seeded");
    assert!(
        matches!(&err, EngineError::PersonaNotFound(key) if key == TEST_PERSONA),
        "a normal boot holds no test Persona, got: {err:?}"
    );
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
}

#[test]
fn test_run_opens_the_database_file_the_db_flag_names() {
    let (mut args, db_dir) = args_with_own_db(TEST_WORLD, "__nonexistent_persona__", free_port());
    let named = db_dir.path().join("probe-copy.db");
    args.db = named.clone();
    assert!(run(args).is_err(), "a bogus persona must stop the boot");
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

// The engine boots on a port that it takes, so a taken port is a startup branch
// that no spec scenario reaches.
#[test]
fn test_run_refuses_a_port_that_a_listener_holds() {
    let listener = std::net::TcpListener::bind("127.0.0.1:0").expect("should bind a real port");
    let port = listener.local_addr().expect("local_addr").port();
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

// Not a spec scenario, so no tag. It needs a real spawned engine but no browser,
// so it lives in this binary and not in `tests/browser/`.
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
    // Allocate outside 3010..=3050 so concurrent bootstrap tests cannot claim this port between runs.
    let port = get_available_port(3060, 3099).expect("Failed to get isolated test port");
    let mut reports = CheckReports::new("Bootstrap");
    let target = ServerFailureLogTarget::new("simulated_failing_check");
    let server_target = target.clone();

    let passed = reports
        .record("simulated_failing_check".to_string(), async {
            let _server =
                TestServer::new_with_mock_logging_to(port, TEST_WORLD, TEST_PERSONA, server_target)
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
    let passing_target = ServerFailureLogTarget::new("passing_check");
    let mut second_server = TestServer::new_with_mock_logging_to(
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

    second_server.mark_passed();
    drop(second_server);
    assert!(
        passing_target.preserved_paths().is_empty(),
        "passing check marked via mark_passed must not write failure logs"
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

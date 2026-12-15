use std::collections::HashMap;
use std::fs;
use std::io::{Read, Write};
use std::net::TcpListener;
use std::process::{Child, Command};
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::sync::{Arc, Mutex, OnceLock};
use std::thread::JoinHandle;
use std::time::{SystemTime, UNIX_EPOCH};

use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use serde::{Deserialize, Serialize};

use super::html::part_of_screen;
use super::wait::POLL_INTERVAL;
use super::TEST_SEED_DIR;

/// A machine under load can take longer than 10 s to start the engine.
const SERVER_START_TIMEOUT: std::time::Duration = std::time::Duration::from_secs(30);

static SERVER_MANAGED: AtomicBool = AtomicBool::new(false);

/// Lets `kill_existing_server` terminate only the servers this process spawned.
static PORT_PIDS: OnceLock<Mutex<HashMap<u16, u32>>> = OnceLock::new();

fn port_pids() -> &'static Mutex<HashMap<u16, u32>> {
    PORT_PIDS.get_or_init(|| Mutex::new(HashMap::new()))
}

/// `Drop` deregisters a server, so a later test in this process never reads a dead
/// server's logs.
static SERVER_LOG_REGISTRY: OnceLock<Mutex<HashMap<u16, ServerLogBuffers>>> = OnceLock::new();

#[derive(Clone)]
pub struct ServerLogBuffers {
    pub stdout: Arc<Mutex<Vec<u8>>>,
    pub stderr: Arc<Mutex<Vec<u8>>>,
}

fn server_log_registry() -> &'static Mutex<HashMap<u16, ServerLogBuffers>> {
    SERVER_LOG_REGISTRY.get_or_init(|| Mutex::new(HashMap::new()))
}

fn register_server_logs(port: u16, buffers: ServerLogBuffers) {
    server_log_registry()
        .lock()
        .unwrap_or_else(|poisoned| poisoned.into_inner())
        .insert(port, buffers);
}

fn unregister_server_logs(port: u16) {
    server_log_registry()
        .lock()
        .unwrap_or_else(|poisoned| poisoned.into_inner())
        .remove(&port);
}

pub fn registered_server_logs() -> Vec<(u16, ServerLogBuffers)> {
    server_log_registry()
        .lock()
        .unwrap_or_else(|poisoned| poisoned.into_inner())
        .iter()
        .map(|(port, buffers)| (*port, buffers.clone()))
        .collect()
}

const DRAIN_JOIN_TIMEOUT: std::time::Duration = std::time::Duration::from_millis(500);
const DRAIN_JOIN_POLL: std::time::Duration = std::time::Duration::from_millis(5);

fn lock_recovered<T>(mutex: &Mutex<T>) -> std::sync::MutexGuard<'_, T> {
    mutex
        .lock()
        .unwrap_or_else(|poisoned| poisoned.into_inner())
}

/// Recovers from a poisoned lock, so one panicking test cannot break a later failure dump.
pub fn buffer_text(buffer: &Arc<Mutex<Vec<u8>>>) -> String {
    let bytes = lock_recovered(buffer).clone();
    String::from_utf8_lossy(&bytes).to_string()
}

pub fn tail_lines(text: &str, max_lines: usize) -> String {
    let lines: Vec<&str> = text.lines().collect();
    let start = lines.len().saturating_sub(max_lines);
    lines[start..].join("\n")
}

/// Live output for the latest server on `port`; later runs on the same port overwrite it,
/// while failing runs copy their logs to `tmp/test_server_logs/failures/`.
fn tee_log_path(port: u16, stream: &str) -> Option<std::path::PathBuf> {
    let dir = std::path::PathBuf::from("tmp/test_server_logs");
    fs::create_dir_all(&dir).ok()?;
    Some(dir.join(format!("{port}_{stream}.log")))
}

static FAILURE_LOG_SEQ: AtomicU64 = AtomicU64::new(1);

#[derive(Clone)]
pub struct ServerFailureLogTarget {
    label: String,
    preserved_paths: Arc<Mutex<Vec<(String, std::path::PathBuf)>>>,
}

impl ServerFailureLogTarget {
    pub fn new(label: impl Into<String>) -> Self {
        Self {
            label: label.into(),
            preserved_paths: Arc::new(Mutex::new(Vec::new())),
        }
    }

    pub fn preserved_notes(&self) -> Vec<String> {
        lock_recovered(&self.preserved_paths)
            .iter()
            .map(|(stream, path)| format!("{stream}: {}", path.display()))
            .collect()
    }

    pub fn preserved_paths(&self) -> Vec<std::path::PathBuf> {
        lock_recovered(&self.preserved_paths)
            .iter()
            .map(|(_, path)| path.clone())
            .collect()
    }

    fn record(&self, stream: &str, path: std::path::PathBuf) {
        lock_recovered(&self.preserved_paths).push((stream.to_string(), path));
    }
}

fn preserve_failed_server_logs(
    port: u16,
    buffers: &ServerLogBuffers,
    target: Option<&ServerFailureLogTarget>,
    print_tails: bool,
) {
    let dir = std::path::PathBuf::from("tmp/test_server_logs/failures");
    if let Err(err) = fs::create_dir_all(&dir) {
        eprintln!("⚠️  Failed to create {}: {err}", dir.display());
        return;
    }
    let timestamp_ms = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_millis();
    let pid = std::process::id();
    let seq = FAILURE_LOG_SEQ.fetch_add(1, Ordering::Relaxed);
    let raw_label = target.map(|t| t.label.as_str()).unwrap_or("test_server");
    let safe_label: String = raw_label
        .chars()
        .map(|c| {
            if c.is_ascii_alphanumeric() || c == '_' || c == '-' {
                c
            } else {
                '_'
            }
        })
        .take(80)
        .collect();
    let prefix = format!("{timestamp_ms}_{pid}_{seq}_{safe_label}_port{port}");

    for (stream, buffer) in [("stdout", &buffers.stdout), ("stderr", &buffers.stderr)] {
        let text = buffer_text(buffer);
        let path = dir.join(format!("{prefix}_{stream}.log"));
        match fs::write(&path, text.as_bytes()) {
            Ok(()) => {
                eprintln!(
                    "🧾 Preserved failing server {stream} (port {port}): {}",
                    path.display()
                );
                if print_tails {
                    let tail = tail_lines(&text, 40);
                    if !tail.is_empty() {
                        eprintln!("--- failing server {stream} tail (port {port}) ---\n{tail}");
                    }
                }
                if let Some(target) = target {
                    target.record(stream, path);
                }
            }
            Err(err) => {
                eprintln!(
                    "⚠️  Failed to preserve failing server {stream} (port {port}) at {}: {err}",
                    path.display()
                );
            }
        }
    }
}

/// Written as chunks arrive, so a hung or timed-out test still leaves a log file.
fn drain_to_buffer_and_tee(
    stream: &mut impl Read,
    buffer: Arc<Mutex<Vec<u8>>>,
    tee_path: Option<std::path::PathBuf>,
) {
    let mut tee = tee_path.and_then(|path| fs::File::create(&path).ok());
    let mut chunk = [0u8; 4096];
    loop {
        match stream.read(&mut chunk) {
            Ok(0) | Err(_) => break,
            Ok(n) => {
                if let Ok(mut guard) = buffer.lock() {
                    guard.extend_from_slice(&chunk[..n]);
                }
                if let Some(file) = tee.as_mut() {
                    if file.write_all(&chunk[..n]).is_err() {
                        tee = None;
                    }
                }
            }
        }
    }
}

fn register_port_pid(port: u16, pid: u32) {
    if let Ok(mut g) = port_pids().lock() {
        g.insert(port, pid);
    }
}

fn take_port_pid(port: u16) -> Option<u32> {
    port_pids().lock().ok().and_then(|mut g| g.remove(&port))
}

static HTTP_PROBE: OnceLock<reqwest::Client> = OnceLock::new();

fn http_probe_client() -> &'static reqwest::Client {
    HTTP_PROBE.get_or_init(|| {
        reqwest::Client::builder()
            .timeout(std::time::Duration::from_millis(200))
            .build()
            .expect("reqwest client build")
    })
}

async fn probe_http(port: u16) -> bool {
    let client = http_probe_client();
    match client.get(format!("http://127.0.0.1:{port}/")).send().await {
        Ok(resp) => resp.status().is_success(),
        Err(_) => false,
    }
}

fn terminate_pid(pid: u32) {
    #[cfg(not(target_os = "windows"))]
    {
        // SAFETY: SIGTERM is the standard graceful-termination signal. `pid`
        // was inserted by `register_port_pid` from a `Child::id()` for a
        // server we ourselves spawned.
        unsafe {
            libc::kill(pid as i32, libc::SIGTERM);
        }
    }
    #[cfg(target_os = "windows")]
    {
        let _ = Command::new("taskkill")
            .args(["/F", "/PID", &pid.to_string()])
            .output();
    }
}

pub fn port_in_use(port: u16) -> bool {
    std::net::TcpStream::connect(format!("127.0.0.1:{port}")).is_ok()
}

pub fn kill_existing_server(port: u16) {
    if !SERVER_MANAGED.load(Ordering::SeqCst) {
        return;
    }
    if let Some(pid) = take_port_pid(port) {
        terminate_pid(pid);
    }
    for _ in 0..40 {
        if !port_in_use(port) {
            return;
        }
        // Polls a port of a child process from sync test setup, outside any runtime.
        #[allow(clippy::disallowed_methods)]
        std::thread::sleep(std::time::Duration::from_millis(50));
    }
}

type ChildOutputBuffer = Arc<Mutex<Vec<u8>>>;

struct SpawnedServer {
    child: Child,
    stdout_buf: ChildOutputBuffer,
    stderr_buf: ChildOutputBuffer,
    stdout_drain: Option<JoinHandle<()>>,
    stderr_drain: Option<JoinHandle<()>>,
}

fn spawn_server_with_env(
    port: u16,
    world: &str,
    persona: &str,
    db_file: &std::path::Path,
) -> SpawnedServer {
    let mut cmd = Command::new(env!("CARGO_BIN_EXE_chronicler_engine"));
    cmd.env("RUST_LOG", "chronicler_engine=debug,tower_http=debug")
        .env("CHRONICLER_LOG_CONSOLE", "1")
        .arg("--world")
        .arg(world)
        .arg("--persona")
        .arg(persona)
        .arg("--port")
        .arg(port.to_string())
        .arg("--db")
        .arg(db_file)
        .arg("--seed-dir")
        .arg(TEST_SEED_DIR)
        .current_dir(".")
        .stdout(std::process::Stdio::piped())
        .stderr(std::process::Stdio::piped());
    let mut child = cmd.spawn().expect("Failed to start server");
    register_port_pid(port, child.id());

    let stdout_buf = Arc::new(Mutex::new(Vec::<u8>::new()));
    let stderr_buf = Arc::new(Mutex::new(Vec::<u8>::new()));

    let stdout_drain = child.stdout.take().map(|mut out| {
        let buf = Arc::clone(&stdout_buf);
        let tee = tee_log_path(port, "stdout");
        // Drains a pipe of the child server, a blocking read outside any runtime.
        #[allow(clippy::disallowed_methods)]
        std::thread::spawn(move || {
            drain_to_buffer_and_tee(&mut out, buf, tee);
        })
    });
    let stderr_drain = child.stderr.take().map(|mut err| {
        let buf = Arc::clone(&stderr_buf);
        let tee = tee_log_path(port, "stderr");
        // Drains a pipe of the child server, a blocking read outside any runtime.
        #[allow(clippy::disallowed_methods)]
        std::thread::spawn(move || {
            drain_to_buffer_and_tee(&mut err, buf, tee);
        })
    });

    SpawnedServer {
        child,
        stdout_buf,
        stderr_buf,
        stdout_drain,
        stderr_drain,
    }
}

/// Runs before the engine starts: the engine writes Settings only when no row
/// exists, so the seeded row wins. A running engine holds the file for its lifetime
/// and `DbPool::new` replays migrations on open, so a second writer collides with it.
fn seed_mock_connections(database: &std::path::Path) {
    let seed_text = fs::read_to_string("data/settings.json")
        .unwrap_or_else(|e| panic!("read data/settings.json to seed the mock Connection: {e}"));
    let mut settings: AppSettings = serde_json::from_str(&seed_text)
        .unwrap_or_else(|e| panic!("parse data/settings.json to seed the mock Connection: {e}"));
    let mut mock = LlmConnection::new("conn-test-mock", "test-mock", LlmBackendType::Mock);
    mock.model = "mock-model".into();
    settings.narration_connection_id = mock.id.clone();
    settings.quantifier_connection_id = mock.id.clone();
    settings.connections.push(mock);

    let path = database.to_str().expect("the test database path is UTF-8");
    let pool = DbPool::new(path).expect("open the new test database to seed the mock Connection");
    Storage::new_sqlite(pool)
        .save_settings(&settings)
        .expect("seed the mock Connection");
}

/// Never answers, so a Job sits at its model call until a stop ends it; the mock
/// model answers at once, so a test that must hold a Game narrates here.
pub struct SilentModel {
    listener_task: tokio::task::JoinHandle<()>,
}

impl Drop for SilentModel {
    fn drop(&mut self) {
        self.listener_task.abort();
    }
}

pub async fn inject_silent_narrator(port: u16) -> SilentModel {
    let listener = tokio::net::TcpListener::bind(("127.0.0.1", 0))
        .await
        .expect("bind the silent model");
    let model_port = listener.local_addr().expect("silent model address").port();
    let listener_task = tokio::spawn(async move {
        let mut open_requests = Vec::new();
        while let Ok((stream, _)) = listener.accept().await {
            open_requests.push(stream);
        }
    });
    let base_url = format!("http://127.0.0.1:{model_port}");
    let id = add_connection(port, "test-silent", "ollama", "silent-model", &base_url).await;
    set_connection_role(port, "set-narrator", &id).await;
    SilentModel { listener_task }
}

pub async fn add_connection(
    port: u16,
    name: &str,
    provider: &str,
    model: &str,
    base_url: &str,
) -> String {
    let resp = reqwest::Client::new()
        .post(format!("http://127.0.0.1:{port}/connections/add"))
        .form(&[
            ("conn_name", name),
            ("conn_provider", provider),
            ("conn_model", model),
            ("conn_api_key", ""),
            ("conn_base_url", base_url),
            ("single_user_message", "false"),
        ])
        .send()
        .await
        .unwrap_or_else(|e| panic!("add the {name} connection should reach the engine: {e}"));
    assert!(
        resp.status().is_success(),
        "adding the {name} connection returned {}",
        resp.status()
    );
    let body = reqwest::Client::new()
        .get(format!("http://127.0.0.1:{port}/screen?parts=settings"))
        .send()
        .await
        .unwrap_or_else(|e| panic!("load the settings panel for the {name} connection: {e}"))
        .text()
        .await
        .expect("settings panel body");
    let body = part_of_screen(&body, "settings")
        .unwrap_or_else(|| panic!("the screen answer has no settings part: {body}"));
    extract_connection_id(body, name).unwrap_or_else(|| {
        panic!("could not find the {name} connection in the rendered settings panel")
    })
}

pub async fn set_connection_role(port: u16, action: &str, id: &str) {
    let resp = reqwest::Client::new()
        .post(format!("http://127.0.0.1:{port}/connections/{action}"))
        .form(&[("connection_id", id)])
        .send()
        .await
        .unwrap_or_else(|e| panic!("{action} for {id}: {e}"));
    assert!(
        resp.status().is_success(),
        "{action} for {id} returned {}",
        resp.status()
    );
    let body = resp.text().await.expect("set role body");
    assert!(
        !body.contains("error-message"),
        "{action} reported an error: {body}"
    );
}

fn extract_connection_id(html: &str, name: &str) -> Option<String> {
    let marker = format!("<span class=\"connection-name\">{name}</span>");
    let after_name = &html[html.find(&marker)? + marker.len()..];
    let route = "hx-post=\"/connections/";
    let after_route = &after_name[after_name.find(route)? + route.len()..];
    let end = after_route.find(['"', '/'])?;
    Some(after_route[..end].to_string())
}

pub async fn wait_for_server(port: u16, timeout: std::time::Duration) -> bool {
    let deadline = std::time::Instant::now() + timeout;
    loop {
        if probe_http(port).await {
            return true;
        }
        if std::time::Instant::now() >= deadline {
            return false;
        }
        tokio::time::sleep(POLL_INTERVAL).await;
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TestConfig {
    pub port_range: PortRange,
    pub default_backend: String,
    #[serde(default)]
    pub test_specific: HashMap<String, TestSpecificConfig>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PortRange {
    pub min: u16,
    pub max: u16,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TestSpecificConfig {
    #[serde(default)]
    pub backend: Option<String>,
}

impl TestConfig {
    pub fn from_file(path: &str) -> Result<Self, String> {
        let content =
            fs::read_to_string(path).map_err(|e| format!("Failed to read config file: {e}"))?;
        serde_json::from_str(&content).map_err(|e| format!("Failed to parse config: {e}"))
    }

    pub fn get_backend(&self, test_name: &str) -> String {
        self.test_specific
            .get(test_name)
            .and_then(|c| c.backend.clone())
            .unwrap_or_else(|| self.default_backend.clone())
    }
}

pub fn get_available_port(min: u16, max: u16) -> Result<u16, String> {
    let lock_dir = std::env::temp_dir().join("chronicler_test_ports");
    let _ = std::fs::create_dir_all(&lock_dir);

    let mut attempts = 20;
    let mut delay_ms = 50;

    while attempts > 0 {
        for port in min..=max {
            let lock_path = lock_dir.join(format!("port_{port}.lock"));

            if std::fs::OpenOptions::new()
                .write(true)
                .create_new(true)
                .open(&lock_path)
                .is_err()
            {
                continue;
            }

            match TcpListener::bind(format!("127.0.0.1:{port}")) {
                Ok(listener) => {
                    drop(listener);
                    let _ = std::fs::write(&lock_path, format!("{}", std::process::id()));
                    return Ok(port);
                }
                Err(_) => {
                    let _ = std::fs::remove_file(&lock_path);
                    continue;
                }
            }
        }

        if let Ok(entries) = std::fs::read_dir(&lock_dir) {
            for entry in entries.flatten() {
                let path = entry.path();
                if let Ok(content) = std::fs::read_to_string(&path) {
                    if let Ok(pid) = content.trim().parse::<u32>() {
                        if !is_process_alive(pid) {
                            let _ = std::fs::remove_file(&path);
                        }
                    }
                }
            }
        }

        if attempts > 1 {
            attempts -= 1;
            // Sync test setup, outside any runtime.
            #[allow(clippy::disallowed_methods)]
            std::thread::sleep(std::time::Duration::from_millis(delay_ms));
            delay_ms = (delay_ms * 2).min(500);
        }
    }
    Err(format!(
        "No available ports in range {}-{} after {} attempts",
        min, max, 20
    ))
}

pub fn release_port_lock(port: u16) {
    let lock_dir = std::env::temp_dir().join("chronicler_test_ports");
    let lock_path = lock_dir.join(format!("port_{port}.lock"));
    let _ = std::fs::remove_file(&lock_path);
}

fn is_process_alive(pid: u32) -> bool {
    #[cfg(target_os = "windows")]
    {
        let output = std::process::Command::new("tasklist")
            .args(["/FI", &format!("PID eq {pid}"), "/NH"])
            .output();
        if let Ok(output) = output {
            let stdout = String::from_utf8_lossy(&output.stdout);
            stdout.contains(&pid.to_string())
        } else {
            false
        }
    }
    #[cfg(not(target_os = "windows"))]
    {
        // SAFETY: signal 0 is POSIX no-op — only checks process existence / permission.
        // Does not deliver a signal or modify process state. `pid` is bounded to u32
        // range by the caller; cast to i32 is sound for valid PIDs.
        unsafe { libc::kill(pid as i32, 0) == 0 }
    }
}

pub fn get_config_port(config_path: &str) -> Result<u16, String> {
    let config = TestConfig::from_file(config_path)?;
    get_available_port(config.port_range.min, config.port_range.max)
}

pub struct TestServer {
    child: Child,
    port: u16,
    _db_dir: tempfile::TempDir,
    log_buffers: ServerLogBuffers,
    stdout_drain: Option<JoinHandle<()>>,
    stderr_drain: Option<JoinHandle<()>>,
    failure_target: Option<ServerFailureLogTarget>,
    preserve_unless_disarmed: bool,
    print_tails_on_failure: bool,
    stopped: bool,
}

impl TestServer {
    pub async fn with_config(port: u16, world: &str, persona: &str, use_mock: bool) -> Self {
        Self::start(port, world, persona, use_mock, None).await
    }

    pub async fn from_config(
        world: &str,
        persona: &str,
        config_path: &str,
        test_name: &str,
    ) -> Result<(Self, u16), String> {
        let config = TestConfig::from_file(config_path)?;
        let port = get_available_port(config.port_range.min, config.port_range.max)?;
        let use_mock = config.get_backend(test_name) == "mock";
        let server = Self::start(port, world, persona, use_mock, None).await;
        Ok((server, port))
    }

    async fn start(
        port: u16,
        world: &str,
        persona: &str,
        use_mock: bool,
        failure_target: Option<ServerFailureLogTarget>,
    ) -> Self {
        if port_in_use(port) {
            kill_existing_server(port);
        }
        let db_dir = tempfile::tempdir().expect("temp folder for the test server database");
        let db_file = db_dir.path().join("chronicler_test.db");
        if use_mock {
            seed_mock_connections(&db_file);
        }
        let spawned = spawn_server_with_env(port, world, persona, &db_file);
        let log_buffers = ServerLogBuffers {
            stdout: spawned.stdout_buf,
            stderr: spawned.stderr_buf,
        };
        register_server_logs(port, log_buffers.clone());
        let preserve_unless_disarmed = failure_target.is_some();
        let mut server = TestServer {
            child: spawned.child,
            port,
            _db_dir: db_dir,
            log_buffers,
            stdout_drain: spawned.stdout_drain,
            stderr_drain: spawned.stderr_drain,
            failure_target,
            preserve_unless_disarmed,
            print_tails_on_failure: true,
            stopped: false,
        };
        let started = wait_for_server(port, SERVER_START_TIMEOUT).await;
        if !started {
            server.stop_and_drain();
            server.print_tails_on_failure = false;
            eprintln!(
                "🛑 Server failed to start on port {port} within {}s. Draining child output for diagnostics:",
                SERVER_START_TIMEOUT.as_secs()
            );
            for (label, buffer) in [
                ("stdout", &server.log_buffers.stdout),
                ("stderr", &server.log_buffers.stderr),
            ] {
                let text = buffer_text(buffer);
                if text.is_empty() {
                    eprintln!(
                        "--- child {label} empty (binary may not have written anything yet) ---"
                    );
                } else {
                    eprintln!("--- child {label} ({} bytes) ---", text.len());
                    eprintln!("{text}");
                }
            }
            panic!("Server failed to start on port {port}");
        }
        SERVER_MANAGED.store(true, Ordering::SeqCst);

        server
    }

    pub async fn new(port: u16, world: &str, persona: &str) -> Self {
        Self::start(port, world, persona, false, None).await
    }

    pub async fn new_with_mock(port: u16, world: &str, persona: &str) -> Self {
        Self::start(port, world, persona, true, None).await
    }

    pub async fn new_with_mock_logging_to(
        port: u16,
        world: &str,
        persona: &str,
        failure_target: ServerFailureLogTarget,
    ) -> Self {
        Self::start(port, world, persona, true, Some(failure_target)).await
    }

    /// Disarms failure-log preservation after the enclosing check completes without error.
    pub fn mark_passed(&mut self) {
        self.preserve_unless_disarmed = false;
    }

    fn stop_and_drain(&mut self) {
        if self.stopped {
            return;
        }
        self.stopped = true;
        let _ = self.child.kill();
        let _ = self.child.wait();
        if let Some(handle) = self.stdout_drain.take() {
            join_drain_bounded(handle);
        }
        if let Some(handle) = self.stderr_drain.take() {
            join_drain_bounded(handle);
        }
    }
}

fn join_drain_bounded(handle: JoinHandle<()>) {
    let deadline = std::time::Instant::now() + DRAIN_JOIN_TIMEOUT;
    while !handle.is_finished() {
        if std::time::Instant::now() >= deadline {
            return;
        }
        // Sync test teardown waiting briefly for the pipe drain thread to see EOF.
        #[allow(clippy::disallowed_methods)]
        std::thread::sleep(DRAIN_JOIN_POLL);
    }
    let _ = handle.join();
}

impl Drop for TestServer {
    fn drop(&mut self) {
        unregister_server_logs(self.port);
        // Drain before preserving or releasing the port lock so the next server cannot race the tee file.
        self.stop_and_drain();
        if std::thread::panicking() || self.preserve_unless_disarmed {
            preserve_failed_server_logs(
                self.port,
                &self.log_buffers,
                self.failure_target.as_ref(),
                self.print_tails_on_failure,
            );
        }
        // A later `kill_existing_server` must not SIGTERM the pid this drop just terminated.
        let _ = take_port_pid(self.port);
        SERVER_MANAGED.store(false, Ordering::SeqCst);
        release_port_lock(self.port);
    }
}

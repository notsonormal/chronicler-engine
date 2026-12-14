use std::net::{IpAddr, Ipv4Addr};
use std::sync::Arc;

use chronicler_engine::adapters::driving::http::ServerConfig;
use chronicler_engine::adapters::driving::http::bootstrap::run_server_with_config;
use chronicler_engine::bootstrap::wiring::{WiredApp, build_app_graph_for_tests};
use chronicler_engine::test_support::empty_sqlite_storage;

fn build_test_wired_app() -> WiredApp {
    build_app_graph_for_tests(Arc::new(empty_sqlite_storage()), None, None, Vec::new())
        .expect("build_app_graph_for_tests should succeed")
}

// The engine boots on a port that it takes, so a taken port is a startup branch
// that no spec scenario reaches.
#[tokio::test]
async fn run_server_refuses_a_port_that_a_listener_holds() {
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0")
        .await
        .expect("should bind a real port");
    let port = listener.local_addr().expect("local_addr").port();

    let config = ServerConfig {
        host: IpAddr::V4(Ipv4Addr::LOCALHOST),
        port,
    };

    let result = run_server_with_config(build_test_wired_app(), config).await;

    let err = result.expect_err(&format!(
        "expected bind error when port {port} is already in use"
    ));
    assert!(
        err.to_string()
            .contains(&format!("Failed to bind to port {port}")),
        "expected a clear bind error naming port {port}, got: {err}"
    );

    drop(listener);
}

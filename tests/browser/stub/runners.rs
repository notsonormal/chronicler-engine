use super::support::StubRunner;
use super::*;

#[tokio::test]
async fn run_stub_batch_1() {
    let mut runner = StubRunner::launch().await;
    screen::run_checks(&mut runner).await;
    screen_morph::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_2() {
    let mut runner = StubRunner::launch().await;
    layout::run_checks(&mut runner).await;
    layout_dialog::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_3() {
    let mut runner = StubRunner::launch().await;
    story_log_edit::run_checks(&mut runner).await;
    screen_keeps::run_checks(&mut runner).await;
    screen_saves::run_checks(&mut runner).await;
    swipes::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_4() {
    let mut runner = StubRunner::launch().await;
    failure_display::run_checks(&mut runner).await;
    rewrite::run_checks(&mut runner).await;
    announcements::run_checks(&mut runner).await;
    options::run_checks(&mut runner).await;
    htmx_events::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_5() {
    let mut runner = StubRunner::launch().await;
    story_log::run_checks(&mut runner).await;
    reports::run_checks(&mut runner).await;
    llm_messages::run_checks(&mut runner).await;
    job_lifecycle::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_6() {
    let mut runner = StubRunner::launch().await;
    dialog::run_checks(&mut runner).await;
    room::run_checks(&mut runner).await;
    action_controls::run_checks(&mut runner).await;
    personas::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_7() {
    let mut runner = StubRunner::launch().await;
    games::run_checks(&mut runner).await;
    game_header::run_checks(&mut runner).await;
    game_settings::run_checks(&mut runner).await;
    drafts::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_stub_batch_8() {
    let mut runner = StubRunner::launch().await;
    dashboard::run_checks(&mut runner).await;
    autoplay::run_checks(&mut runner).await;
    slash_menu::run_checks(&mut runner).await;
    settings::run_checks(&mut runner).await;
    worlds::run_checks(&mut runner).await;
    characters::run_checks(&mut runner).await;
    runner.finish().await;
}

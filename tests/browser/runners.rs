use super::*;

#[tokio::test]
async fn run_full_stack_batch_1() {
    let mut runner = FullStackRunner::launch().await;
    rewrite::run_panel_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_full_stack_batch_2() {
    let mut runner = FullStackRunner::launch().await;
    rewrite::run_draft_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_full_stack_batch_3() {
    let mut runner = FullStackRunner::launch().await;
    rewrite::run_message_gone_checks(&mut runner).await;
    settings::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_full_stack_batch_4() {
    let mut runner = FullStackRunner::launch().await;
    autoplay::run_checks(&mut runner).await;
    dashboard::run_checks(&mut runner).await;
    options::run_checks(&mut runner).await;
    room::run_checks(&mut runner).await;
    runner.finish().await;
}

#[tokio::test]
async fn run_full_stack_batch_5() {
    let mut runner = FullStackRunner::launch().await;
    games::run_checks(&mut runner).await;
    prompt_presets::run_checks(&mut runner).await;
    worlds::run_checks(&mut runner).await;
    runner.finish().await;
}

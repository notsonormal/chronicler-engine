use crate::domain::model::generation::JobRequest;
use crate::test_support::{TestAppBuilder, active_game_of};

#[test]
fn test_busy_snapshot_reports_a_plain_job_as_not_held_by_autoplay() {
    let app = TestAppBuilder::default_test().build_service();
    let game = active_game_of(&app);
    let _accepted = app
        .game_writer
        .accept(game, JobRequest::Action("look".to_string()))
        .unwrap();

    let snapshot = app.game_writer.screen_snapshot(Some(game)).busy;

    assert!(snapshot.is_busy(Some(game)));
    assert!(!snapshot.autoplay_holds(game));
}

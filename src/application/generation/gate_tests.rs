use crate::application::generation::gate::NotAccepted;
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

#[test]
fn test_refused_accept_on_a_deleted_game_leaves_the_revision() {
    let app = TestAppBuilder::default_test().build_service();
    let deleted = active_game_of(&app);
    app.game_writer.delete(deleted).expect("delete the Game");
    let before = app.job_deps.storage.changes().snapshot().revision;

    let refused = app
        .game_writer
        .accept(deleted, JobRequest::Action("look".to_string()))
        .err();

    assert!(
        matches!(refused, Some(NotAccepted::Failed(_))),
        "expected refused accept on deleted Game, got {refused:?}"
    );
    assert_eq!(
        app.job_deps.storage.changes().snapshot().revision,
        before,
        "a refused accept on a deleted Game must not raise the revision"
    );
}

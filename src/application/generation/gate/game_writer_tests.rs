use crate::adapters::driving::http::AppState;
use crate::application::generation::gate::{AcceptedJob, NotAccepted, OptionsResult};
use crate::domain::model::game::GameId;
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

#[test]
fn test_guided_options_accepts_during_send_free_and_fences_tail_options() {
    let app = TestAppBuilder::default_test().build_service();
    let game = active_game_of(&app);
    let target_at = app
        .job_deps
        .storage
        .stories()
        .tail(game)
        .expect("tail reads")
        .expect("opening tail exists")
        .current_at();

    let first = app
        .game_writer
        .accept(game, JobRequest::Action("look".to_string()))
        .expect("first Job accepts");
    first.writer.release_send().expect("send frees");

    let second = app
        .game_writer
        .accept(game, JobRequest::Options(Some("stealth".to_string())))
        .expect("guided /options accepts during send_free");

    first
        .writer
        .save_options(target_at, OptionsResult::Offered(vec!["stale".to_string()]))
        .expect("fenced tail save returns Ok");
    assert!(
        app.game_view_query
            .dock(game)
            .expect("dock reads")
            .offered
            .is_empty(),
        "guided /options must fence out the tail Job's Options"
    );

    second
        .writer
        .save_options(
            target_at,
            OptionsResult::Offered(vec!["sneak past".to_string()]),
        )
        .expect("guided /options save lands");
    assert_eq!(
        app.game_view_query.dock(game).expect("dock reads").offered,
        vec!["sneak past"]
    );
}

/// A first Job that freed Send, then a second Job accepted over it: the first sits in the tail.
fn game_with_a_job_in_the_tail() -> (AppState, GameId, AcceptedJob, AcceptedJob) {
    let app = TestAppBuilder::default_test().build_service();
    let game = active_game_of(&app);
    let first = app
        .game_writer
        .accept(game, JobRequest::Action("look".to_string()))
        .expect("first Job accepts");
    first.writer.release_send().expect("send frees");
    let second = app
        .game_writer
        .accept(game, JobRequest::Options(None))
        .expect("second Job accepts during send_free");
    (app, game, first, second)
}

#[test]
fn test_game_stays_held_until_the_last_of_the_active_and_tail_jobs_ends() {
    let (app, game, first, second) = game_with_a_job_in_the_tail();

    drop(second);
    assert!(
        app.game_writer.busy(game).is_some(),
        "the first Job still finishes in the tail"
    );
    assert!(app.game_writer.is_job_live(game, first.writer.job_id()));

    drop(first);
    assert!(
        app.game_writer.busy(game).is_none(),
        "the Game is free once the tail is empty"
    );
}

#[test]
fn test_ending_the_tail_job_first_keeps_the_game_held_by_the_active_job() {
    let (app, game, first, second) = game_with_a_job_in_the_tail();

    drop(first);

    assert!(app.game_writer.is_job_live(game, second.writer.job_id()));
    drop(second);
    assert!(app.game_writer.busy(game).is_none());
}

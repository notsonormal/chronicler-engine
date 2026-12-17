use axum::http::StatusCode;
use serde_json::json;

use super::drafts::{long_draft, REQUEST, TIGHT};
use super::write_ahead::{edit_history_space, INPUT_LONGER_THAN_THE_STAND_IN};
use super::*;
use crate::support::app_wiring::{INPUT_SHORTER_THAN_THE_STAND_IN, NEAR_A_CUT_NARRATION};
use crate::support::http_fixtures::post_create_game;
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, fetch_part, post_action, post_empty,
    post_on_last_message,
};

const CHARACTER_NAME: &str = "Test Character";
const PERSONA_NAME: &str = "Test Player";

fn scene_with_changes(took_part: &[&str], what: &str, card_changes: serde_json::Value) -> String {
    json!({
        "entries": [{
            "from": 1,
            "to": 1,
            "time": "Day 1, evening",
            "place": "The inn",
            "took_part": took_part,
            "others": [],
            "what_happened": what,
        }],
        "card_changes": card_changes,
    })
    .to_string()
}

fn multi_scene_with_changes(scenes: serde_json::Value, card_changes: serde_json::Value) -> String {
    json!({
        "entries": scenes,
        "card_changes": card_changes,
    })
    .to_string()
}

fn scenario_change(card: &str, replaces: &str, text: &str, message: u64) -> serde_json::Value {
    json!({
        "card": card,
        "field": "scenario",
        "with": "",
        "replaces": replaces,
        "text": text,
        "message": message,
    })
}

fn relationship_change(card: &str, with: &str, text: &str, message: u64) -> serde_json::Value {
    json!({
        "card": card,
        "field": "relationship",
        "with": with,
        "replaces": "",
        "text": text,
        "message": message,
    })
}

fn next_uncovered_id(story: &StoryApp, cut_calls: &[ModelCall]) -> u64 {
    let last_covered = *story
        .transcribed_ids(&of_role(cut_calls, Role::StoryMemory))
        .last()
        .expect("cut transcribed messages");
    last_covered + 1
}

// [docs/specs/story_memory.md] SCENARIO: 46.36
#[tokio::test]
async fn test_history_cut_overlays_card_change_onto_narrator_and_keeps_world_untouched() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME, PERSONA_NAME],
                FIRST_ENTRY,
                json!([scenario_change(
                    CHARACTER_NAME,
                    "Test scenario.",
                    "Test Character guards the east vault.",
                    1
                )]),
            ))
            .turn("You look around."),
        ONE_CUT,
    );

    let calls = story.calls_of_action("look").await;
    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier]
    );
    let narrator = of_role(&calls, Role::Narrator);
    assert!(
        narrator
            .user_prompt()
            .contains("Scenario: Test Character guards the east vault."),
        "narrator prompt receives overlaid card change: {}",
        narrator.user_prompt()
    );
    assert!(
        !narrator.user_prompt().contains("Scenario: Test scenario."),
        "replaced passage does not remain in <CharacterCards>: {}",
        narrator.user_prompt()
    );

    let char_editor = fetch_body(
        &story.app,
        "/fragment/worlds/test/characters/character_1/edit",
    )
    .await;
    assert!(
        char_editor.contains("Test scenario.")
            && !char_editor.contains("Test Character guards the east vault."),
        "Character editor reads unchanged World Character: {char_editor}"
    );
    let persona_preview = fetch_body(
        &story.app,
        "/screen?parts=worlds&worlds_selection=free%3Apersona%3Atest_player",
    )
    .await;
    assert!(
        persona_preview.contains("Test Player")
            && persona_preview.contains("Test scenario.")
            && !persona_preview.contains("Test Character guards the east vault."),
        "Worlds preview reads unchanged Persona: {persona_preview}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.37
#[tokio::test]
async fn test_write_ahead_card_change_waits_for_cut_in_narration_and_impersonate() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene_with_changes(
                &[PERSONA_NAME],
                FIRST_ENTRY,
                json!([scenario_change(
                    PERSONA_NAME,
                    "Test scenario.",
                    "Test Player carries the forged ledger.",
                    1
                )]),
            ))
            .turn("Still before the cut.")
            .story_memory(scene(SECOND_ENTRY))
            .optional()
            .turn("Speaking in character before the cut.")
            .story_memory(scene(THIRD_ENTRY))
            .optional()
            .story_memory(scene(NEXT_ENTRY))
            .optional()
            .turn("Now past the cut.")
            .story_memory(scene(NEXT_ENTRY))
            .optional()
            .turn("Speaking in character past the cut.")
            .story_memory(scene(NEXT_ENTRY))
            .optional(),
    );
    let mut imp_preset = story
        .storage
        .get_preset("impersonate_default")
        .expect("preset reads")
        .expect("impersonate preset exists");
    imp_preset.instructions = Some("Backstory: {{persona_background}}".to_string());
    story
        .storage
        .save_preset(&imp_preset)
        .expect("updated impersonate preset saves");

    let first_calls = story.calls_of_action("look").await;
    assert_eq!(
        roles(&first_calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory]
    );

    // While #1 stays in history, both Narration and Impersonate hold the change back.
    let short_calls = story.calls_of_action("glance at the door").await;
    let short_narrator = of_role(&short_calls, Role::Narrator).user_prompt();
    assert!(short_narrator.contains("Background: Test scenario."));
    assert!(!short_narrator.contains("forged ledger"));

    let short_imp_calls = story.calls_of_action("/impersonate").await;
    let short_imp = of_role(&short_imp_calls, Role::Narrator);
    assert!(short_imp.system_prompt().contains("Test scenario."));
    assert!(!short_imp.system_prompt().contains("forged ledger"));

    // Shrink history budget so the next Action drops #1 and surfaces the Persona edit.
    edit_history_space(&story, 600).await;
    let cut_calls = story.calls_of_action("check the lock").await;
    let cut_narrator = of_role(&cut_calls, Role::Narrator).user_prompt();
    assert!(
        cut_narrator.contains("Background: Test Player carries the forged ledger."),
        "cut shows held-back Persona scenario change: {cut_narrator}"
    );

    let imp_calls = story.calls_of_action("/impersonate").await;
    let imp_after = of_role(&imp_calls, Role::Narrator);
    assert!(
        imp_after.system_prompt().contains("forged ledger"),
        "impersonate system prompt also receives the updated background: {}",
        imp_after.system_prompt()
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.38
#[tokio::test]
async fn test_persona_relationship_reaches_narration_impersonate_and_options() {
    let model = ScriptedModel::new()
        .story_memory(scene_with_changes(
            &[CHARACTER_NAME, PERSONA_NAME],
            FIRST_ENTRY,
            json!([relationship_change(
                PERSONA_NAME,
                CHARACTER_NAME,
                "Test Player trusts Test Character with the key.",
                1
            )]),
        ))
        .turn("You look around.")
        .turn("You check the ledger.")
        .turn("I glance at Test Character.")
        .options("<suggestion>Ask carefully</suggestion><suggestion>Wait</suggestion><suggestion>Leave</suggestion>")
        .turn("A fresh game opens.");

    let story = StoryApp::new(model, ONE_CUT);
    let _ = story.calls_of_action("look").await;

    let narration_calls = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    assert_eq!(roles(&narration_calls), [Role::Narrator, Role::Quantifier]);
    assert!(
        of_role(&narration_calls, Role::Narrator)
            .user_prompt()
            .contains(
                "Relationships:\n- Test Character: Test Player trusts Test Character with the key."
            ),
        "narration renders Persona relationship"
    );

    let imp_calls = story.calls_of_action("/impersonate").await;
    assert!(
        of_role(&imp_calls, Role::Narrator).user_prompt().contains(
            "Relationships:\n- Test Character: Test Player trusts Test Character with the key."
        ),
        "impersonate renders Persona relationship"
    );

    let opt_calls = story.calls_of_action("/options").await;
    assert!(
        of_role(&opt_calls, Role::Options).user_prompt().contains(
            "Relationships:\n- Test Character: Test Player trusts Test Character with the key."
        ),
        "options renders Persona relationship"
    );

    let persona_preview = fetch_body(
        &story.app,
        "/screen?parts=worlds&worlds_selection=free%3Apersona%3Atest_player",
    )
    .await;
    assert!(
        persona_preview.contains("Test Player")
            && !persona_preview.contains("Test Player trusts Test Character with the key."),
        "Worlds preview shows shared Persona with no Game relationship: {persona_preview}"
    );

    let created = post_create_game(&story.app, &story.state, "test", "test_player").await;
    assert_answers_nothing(created).await;
    let new_game_calls = story.calls_of_action("look").await;
    let new_game_prompt = of_role(&new_game_calls, Role::Narrator).user_prompt();
    let new_persona_block = between(&new_game_prompt, "<Persona>\n", "\n</Persona>")
        .expect("new Game narration includes <Persona>");
    assert!(
        !new_persona_block.contains("Relationships:")
            && !new_persona_block.contains("Test Player trusts Test Character with the key."),
        "new Game starts from shared Persona without Game 1's relationships: {new_persona_block}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.39
#[tokio::test]
async fn test_retry_swipe_switch_and_delete_follow_swipe_card_changes() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                FIRST_ENTRY,
                json!([scenario_change(
                    CHARACTER_NAME,
                    "Test scenario.",
                    "First cut scenario.",
                    1
                )]),
            ))
            .turn("You look around."),
        ONE_CUT,
    );
    let cut1_calls = story.calls_of_action("look").await;
    let cut2_msg = next_uncovered_id(&story, &cut1_calls);

    story.pad();
    story.model.reset_script(
        ScriptedModel::new()
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                SECOND_ENTRY,
                json!([scenario_change(
                    CHARACTER_NAME,
                    "First cut scenario.",
                    "Second cut swipe zero.",
                    cut2_msg
                )]),
            ))
            .turn("You wait.")
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                THIRD_ENTRY,
                json!([scenario_change(
                    CHARACTER_NAME,
                    "First cut scenario.",
                    "Second cut swipe one.",
                    cut2_msg
                )]),
            ))
            .turn("You wait again."),
    );
    let _ = story.calls_of_action("wait").await;

    // Retry on the last Message replaces Swipe 0's card change with Swipe 1's change.
    let retry_seen = story.model.calls().len();
    assert!(
        post_on_last_message(&story.app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    story.settle().await;
    let retry_calls = story.calls_since(retry_seen);
    let retry_prompt = of_role(&retry_calls, Role::Narrator).user_prompt();
    assert!(retry_prompt.contains("Scenario: Second cut swipe one."));
    assert!(!retry_prompt.contains("Second cut swipe zero."));

    // Switching back to Swipe 0 restores Swipe 0's change on the next Action without adding a third cut.
    let (message, index) = switch_target(&fetch_part(&story.app, "story-log").await);
    assert_eq!(index, 0);
    assert!(
        post_empty(&story.app, &format!("/message/{message}/swipe/{index}"))
            .await
            .status()
            .is_success()
    );
    story
        .model
        .reset_script(ScriptedModel::new().turn(NEXT_NARRATION));
    let after_switch = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    assert_eq!(roles(&after_switch), [Role::Narrator, Role::Quantifier]);
    let switch_prompt = of_role(&after_switch, Role::Narrator).user_prompt();
    assert!(switch_prompt.contains("Scenario: Second cut swipe zero."));

    // Deleting the listen turn and cut-2's wait turn removes cut 2's card change while keeping cut 1.
    for _ in 0..4 {
        assert!(
            post_on_last_message(&story.app, "/history/delete")
                .await
                .status()
                .is_success()
        );
    }
    story.model.reset_script(
        ScriptedModel::new()
            .story_memory(scene(NEXT_ENTRY))
            .turn("After delete."),
    );
    let after_delete = story.calls_of_action("step back").await;
    let delete_prompt = of_role(&after_delete, Role::Narrator).user_prompt();
    assert!(
        delete_prompt.contains("Scenario: First cut scenario."),
        "first cut change stays after deleting second cut message: {delete_prompt}"
    );
    assert!(!delete_prompt.contains("Second cut"));
}

// [docs/specs/story_memory.md] SCENARIO: 46.40
#[tokio::test]
async fn test_used_draft_keeps_early_card_changes_and_rewrites_last_scene_changes() {
    let draft = long_draft();
    let story = StoryApp::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY)),
        TIGHT,
    );
    let _ = story.calls_of_action("look").await;
    let narration = story.read().ids().last().copied().unwrap();
    let last_input = story.read().ids()[story.read().ids().len() - 2];

    // Write a multi-scene batch on Swipe 0: scene [1..last_input-1] has `early`, scene [last_input..narration] has `late`.
    let draft_app = StoryApp::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(multi_scene_with_changes(
                json!([
                    {"from": 1, "to": last_input - 1, "time": "Day 1", "place": "Inn",
                     "took_part": [CHARACTER_NAME], "others": [], "what_happened": FIRST_ENTRY},
                    {"from": last_input, "to": narration, "time": "Day 1", "place": "Gate",
                     "took_part": [CHARACTER_NAME], "others": [], "what_happened": SECOND_ENTRY}
                ]),
                json!([
                    scenario_change(CHARACTER_NAME, "Test scenario.", "Early before draft.", 1),
                    relationship_change(
                        CHARACTER_NAME,
                        PERSONA_NAME,
                        "Late inside rewritten scene.",
                        last_input
                    )
                ]),
            ))
            .narration(draft.clone())
            .after_narration(analysis_report(&[], None))
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                THIRD_ENTRY,
                json!([relationship_change(
                    CHARACTER_NAME,
                    PERSONA_NAME,
                    "Rewritten from Draft text.",
                    narration
                )]),
            ))
            .turn("After use draft.")
            .story_memory(scene(NEXT_ENTRY))
            .optional(),
        TIGHT,
    );
    let wa_calls = draft_app.calls_of_action("look").await;
    assert_eq!(
        roles(&wa_calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory]
    );
    let saved_narration = draft_app.read().ids().last().copied().unwrap();
    let draft_calls = draft_app.calls_of_draft(saved_narration, REQUEST).await;
    assert_eq!(roles(&draft_calls), [Role::Narrator]);

    let use_calls = draft_app.calls_of_use(saved_narration, &draft).await;
    assert_eq!(roles(&use_calls), [Role::Quantifier, Role::StoryMemory]);
    let writer_prompt = of_role(&use_calls, Role::StoryMemory).user_prompt();
    assert!(
        writer_prompt.contains("Scenario: Early before draft."),
        "earlier card change stays over Draft swipe: {writer_prompt}"
    );
    assert!(
        !writer_prompt.contains("Late inside rewritten scene."),
        "card change inside rewritten Message scene is dropped before re-writing: {writer_prompt}"
    );
    assert!(writer_prompt.contains(&draft));

    draft_app.settle().await;
    let next_calls = draft_app
        .calls_of_action(INPUT_LONGER_THAN_THE_STAND_IN)
        .await;
    let next_prompt = of_role(&next_calls, Role::Narrator).user_prompt();
    assert!(
        next_prompt.contains("Scenario: Early before draft."),
        "follow-up Action preserves earlier card change: {next_prompt}"
    );
    assert!(
        next_prompt.contains("- Test Player: Rewritten from Draft text."),
        "follow-up Action applies draft write-ahead change: {next_prompt}"
    );
    assert!(
        !next_prompt.contains("Late inside rewritten scene."),
        "follow-up Action omits dropped scene change: {next_prompt}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.41
#[tokio::test]
async fn test_split_cut_chains_card_changes_from_first_call_to_second() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                FIRST_ENTRY,
                json!([scenario_change(
                    CHARACTER_NAME,
                    "Test scenario.",
                    "Mid-cut scenario from call 1.",
                    1
                )]),
            ))
            .story_memory(scene(SECOND_ENTRY))
            .turn("You look around."),
        SPLITTING,
    );

    let calls = story.calls_of_action("look").await;
    let writers = writer_calls(&calls);
    assert_eq!(writers.len(), 2, "split cut runs two writer calls");
    let second_writer = writers[1].user_prompt();
    assert!(
        second_writer.contains("Scenario: Mid-cut scenario from call 1."),
        "second writer call sees first call's scenario change: {second_writer}"
    );
    let char_section = between(&second_writer, "--- Test Character ---", "--- Test Player")
        .expect("character section precedes persona in second call");
    assert!(
        !char_section.contains("Scenario: Test scenario."),
        "stale author passage is already replaced in second call: {char_section}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.42
#[tokio::test]
async fn test_try2_card_refusal_keeps_entries_and_absent_character_change_drops() {
    let absent_drop = scene_with_changes(
        &[PERSONA_NAME],
        FIRST_ENTRY,
        json!([scenario_change(
            CHARACTER_NAME,
            "Test scenario.",
            "Should drop silently.",
            1
        )]),
    );
    let story_absent = StoryApp::new(
        ScriptedModel::new()
            .story_memory(absent_drop)
            .turn("You look around."),
        ONE_CUT,
    );
    let absent_calls = story_absent.calls_of_action("look").await;
    assert_eq!(
        roles(&absent_calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "absent character change drops cleanly in one call"
    );
    assert!(
        of_role(&absent_calls, Role::Narrator)
            .user_prompt()
            .contains("Scenario: Test scenario.")
    );

    let invalid_cards = scene_with_changes(
        &[CHARACTER_NAME],
        FIRST_ENTRY,
        json!([scenario_change(
            CHARACTER_NAME,
            "passage missing from card",
            "Should fail.",
            1
        )]),
    );
    let story_refused = StoryApp::new(
        ScriptedModel::new()
            .story_memory(invalid_cards.clone())
            .story_memory(invalid_cards)
            .turn("You look around."),
        ONE_CUT,
    );
    let refused_calls = story_refused.calls_of_action("look").await;
    assert_eq!(writer_calls(&refused_calls).len(), 2, "retried once");
    let narrator = of_role(&refused_calls, Role::Narrator).user_prompt();
    assert!(
        narrator.contains(FIRST_ENTRY),
        "valid memory entry survives"
    );
    assert!(
        narrator.contains("Scenario: Test scenario."),
        "cards remain unchanged after try-2 card refusal"
    );

    let banner = fetch_part(&story_refused.app, "failure-banner").await;
    assert!(
        banner.contains("Story memory") && banner.contains("degraded"),
        "role health reports Story memory failure over HTTP: {banner}"
    );
    let llm_panel = fetch_part(&story_refused.app, "llm-messages").await;
    let mut records = Vec::new();
    let mut rest = llm_panel.as_str();
    while let Some(pos) = rest.find("/fragment/llm-messages/") {
        let after = &rest[pos..];
        let end = after.find('"').unwrap_or(after.len());
        let (status, record) = fetch_answer(&story_refused.app, &after[..end]).await;
        assert_eq!(status, StatusCode::OK);
        records.push(record);
        rest = &after[end..];
    }
    assert!(
        records
            .iter()
            .any(|record| record.contains("Story memory") && record.contains("card changes")),
        "llm-messages fragment records the try-2 card-change refusal: {records:?}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.43
#[tokio::test]
async fn test_delayed_write_ahead_skips_duplicate_changes_and_author_edit_conflict_stays_safe() {
    use chronicler_engine::domain::model::card_change::{
        CardChange, CardChangeField, CardChangeOrigin, CardTarget,
    };
    use chronicler_engine::domain::model::message::SwipeAt;

    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                SECOND_ENTRY,
                json!([relationship_change(
                    CHARACTER_NAME,
                    PERSONA_NAME,
                    "Saved by second job.",
                    1
                )]),
            ))
            .story_memory(scene_with_changes(
                &[CHARACTER_NAME],
                FIRST_ENTRY,
                json!([relationship_change(
                    CHARACTER_NAME,
                    PERSONA_NAME,
                    "Late duplicate write ahead.",
                    1
                )]),
            ))
            .turn("Mara nods.")
            .turn("Next turn."),
    );

    // Seed an earlier stale scenario change before the later valid change writes.
    let opening_id = story.read().ids()[0];
    story
        .storage
        .transaction(
            story.game,
            chronicler_engine::test_support::tx_token(),
            |tx| {
                tx.insert_card_changes(
                    SwipeAt {
                        message: opening_id,
                        swipe: 0,
                    },
                    &[CardChange {
                        target: CardTarget::Character("character_1".to_string()),
                        field: CardChangeField::Scenario,
                        replaces: "passage removed by author".to_string(),
                        text: "stale".to_string(),
                        origin: CardChangeOrigin::Writer,
                        source_message: Some(opening_id),
                    }],
                )
            },
        )
        .expect("stale scenario change seeds");

    let hold_wa = story.model.hold(Role::StoryMemory);
    assert!(post_action(&story.app, "look").await.status().is_success());
    assert!(hold_wa.wait_started(2000));

    assert_eq!(
        post_action(&story.app, INPUT_LONGER_THAN_THE_STAND_IN)
            .await
            .status(),
        StatusCode::OK
    );
    let second_saved = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async {
            story
                .model
                .calls()
                .iter()
                .filter(|call| call.role == Role::Narrator)
                .count()
                >= 2
        },
    )
    .await;

    // Always release the held thread before asserting so a failure never blocks runtime drop.
    hold_wa.release();
    assert!(
        second_saved,
        "second Job must finish its before-narration cut before delayed write ahead lands"
    );
    assert!(hold_wa.wait_taken(1000));
    story.settle().await;

    let third = story.calls_of_action("nod cleanly").await;
    let prompt = of_role(&third, Role::Narrator).user_prompt();
    assert!(
        !prompt.contains("stale"),
        "stale scenario change is skipped: {prompt}"
    );
    assert!(
        prompt.contains("Scenario: Test scenario."),
        "author scenario remains intact: {prompt}"
    );
    assert!(
        prompt.contains("- Test Player: Saved by second job."),
        "later valid change applies after skipped stale change: {prompt}"
    );
    assert_eq!(
        prompt
            .matches("- Test Player: Saved by second job.")
            .count(),
        1,
        "delayed write ahead adds no duplicate change: {prompt}"
    );
    assert!(
        !prompt.contains("Late duplicate write ahead."),
        "delayed write ahead card change is skipped: {prompt}"
    );
}

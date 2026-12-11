use std::sync::Arc;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameSettings;
use chronicler_engine::domain::model::prompt_part::PromptRole;
use chronicler_engine::domain::model::settings::NarrativeTense;
use chronicler_engine::test_support::{ModelCall, ScriptedModel};

use crate::support::app_wiring::app_with_script;
use crate::support::http_fixtures::{active_game, game_settings_body};
use crate::support::http_requests::{act, post_form};

const SET_A: &str = "<suggestion>Search the desk</suggestion>\
<suggestion>Question the guard</suggestion><suggestion>Leave the hall</suggestion>";
const OPTIONS_QUESTION: &str = "Based on the scene above";

async fn save_game_settings(
    app: &axum::Router,
    state: &AppState,
    change: impl FnOnce(&mut GameSettings),
) {
    let game = active_game(state);
    let mut settings = game.settings.clone();
    change(&mut settings);
    let response = post_form(
        app,
        &format!("/games/{}/settings", game.id),
        &game_settings_body(&game.display_name, &settings),
    )
    .await;
    assert!(
        response.status().is_success(),
        "the Save of the Game settings should succeed"
    );
}

fn calls_of(model: &ScriptedModel, role: Role) -> Vec<ModelCall> {
    model
        .calls()
        .into_iter()
        .filter(|call| call.role == role)
        .collect()
}

fn last_user_part(call: &ModelCall) -> String {
    let last = call.parts.last().expect("the call has prompt parts");
    assert_eq!(
        last.role,
        PromptRole::User,
        "the call ends with a user part"
    );
    last.text.clone()
}

fn position_of(text: &str, tag: &str) -> usize {
    text.find(tag)
        .unwrap_or_else(|| panic!("{tag} is in the prompt part: {text}"))
}

fn assert_note_between(text: &str, block: &str, before: &str, after: &str) {
    let note = position_of(text, block);
    assert!(
        position_of(text, before) < note && note < position_of(text, after),
        "the note stands after {before} and before {after}: {text}"
    );
}

// [docs/specs/games.md] SCENARIO: 20.74
#[tokio::test]
async fn test_the_authors_note_shows_near_the_end_of_every_narrator_call_and_of_the_options_call_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You say that you cannot lie.")
            .turn("You look around.")
            .options(SET_A),
    );
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    save_game_settings(&app, &state, |settings| {
        settings.authors_note =
            "Nobody in this world can lie, not even {{user}}. Narrate in the {{narrative_tense}} tense."
                .to_string();
        settings.narrative_tense = NarrativeTense::Present;
        settings.options_always_on = false;
    })
    .await;
    let persona_name = active_game(&state).persona_name;
    assert!(
        !persona_name.is_empty(),
        "test setup: the Persona has a name"
    );
    let block = format!(
        "<AuthorsNote>\nNobody in this world can lie, not even {persona_name}. \
         Narrate in the present tense.\n</AuthorsNote>"
    );

    act(&app, &state, "/impersonate").await;
    let impersonate = calls_of(&model, Role::Narrator)
        .pop()
        .expect("the Impersonate call");
    assert_note_between(
        &last_user_part(&impersonate),
        &block,
        "<CharactersPresent>",
        "<writing_style>",
    );

    save_game_settings(&app, &state, |settings| settings.options_always_on = true).await;
    act(&app, &state, "look").await;

    let narration = calls_of(&model, Role::Narrator)
        .pop()
        .expect("the narrator call");
    assert_note_between(
        &last_user_part(&narration),
        &block,
        "<CharactersPresent>",
        "<writing_style>",
    );
    let options = calls_of(&model, Role::Options)
        .pop()
        .expect("the Options call");
    assert_note_between(
        &options.user_prompt(),
        &block,
        "</RecentHistory>",
        OPTIONS_QUESTION,
    );
    let quantifier_calls = calls_of(&model, Role::Quantifier);
    assert!(
        !quantifier_calls.is_empty(),
        "the turn makes a Quantifier call"
    );
    for quantifier in quantifier_calls {
        assert!(
            !quantifier.user_prompt().contains("<AuthorsNote>")
                && !quantifier.system_prompt().contains("<AuthorsNote>"),
            "the Quantifier does not see the note: {:?}",
            quantifier.parts
        );
    }
}

// [docs/specs/games.md] SCENARIO: 20.75
#[tokio::test]
async fn test_a_blank_authors_note_shows_no_block_http() {
    let model = Arc::new(ScriptedModel::new().turn("You look around.").options(SET_A));
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    save_game_settings(&app, &state, |settings| {
        settings.authors_note = "  \n \n ".to_string();
        settings.options_always_on = true;
    })
    .await;
    assert_eq!(
        active_game(&state).settings.authors_note,
        "  \n \n ",
        "test setup: the blank note is stored"
    );

    act(&app, &state, "look").await;

    for role in [Role::Narrator, Role::Options] {
        let call = calls_of(&model, role).pop().expect("the call");
        assert!(
            !call.user_prompt().contains("AuthorsNote"),
            "a blank note shows no block: {}",
            call.user_prompt()
        );
    }
}

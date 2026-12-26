//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    Router,
    extract::DefaultBodyLimit,
    http::{HeaderValue, header},
    middleware,
    routing::{get, post},
};
use tower_http::services::ServeDir;
use tower_http::set_header::SetResponseHeader;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::action;
use crate::adapters::driving::http::autoplay;
use crate::adapters::driving::http::characters;
use crate::adapters::driving::http::builders::card_submission::CARD_FORM_BODY_LIMIT_BYTES;
use crate::adapters::driving::http::chat_window;
use crate::adapters::driving::http::debug;
use crate::adapters::driving::http::games;
use crate::adapters::driving::http::history;
use crate::adapters::driving::http::images;
use crate::adapters::driving::http::layout;
use crate::adapters::driving::http::personas;
use crate::adapters::driving::http::prompt_presets;
use crate::adapters::driving::http::rewrite;
use crate::adapters::driving::http::screen;
use crate::adapters::driving::http::settings;
use crate::adapters::driving::http::triggers;
use crate::adapters::driving::http::utils::current_game::read_active_game_once;
use crate::adapters::driving::http::utils::request_layers::{
    refuse_cross_site_request, refuse_stale_game, stamp_request_answers,
};
use crate::adapters::driving::http::utils::answer_words::describe_answers;
use crate::adapters::driving::http::utils::data_files;
use crate::adapters::driving::http::worlds;

/// axum's default of 2 MB applies to `Multipart`, and a seeded portrait is larger.
fn card_form_body_limit() -> DefaultBodyLimit {
    DefaultBodyLimit::max(CARD_FORM_BODY_LIMIT_BYTES)
}

fn game_bound_routes() -> Router<AppState> {
    with_game_header_check(
        Router::new()
            .route("/swipe/new", post(chat_window::handlers::retry_handler))
            .route(
                "/message/:id/swipe/:index",
                post(chat_window::handlers::switch_swipe_handler),
            )
            .route(
                "/message/:id/room",
                post(chat_window::handlers::set_room_handler),
            )
            .route("/retrigger", post(chat_window::handlers::retrigger_handler))
            .route("/reset", post(chat_window::handlers::reset_handler))
            .route("/action", post(action::handlers::action_handler))
            .route(
                "/action/check",
                post(action::handlers::action_check_handler),
            )
            .route(
                "/autoplay",
                post(autoplay::handlers::start_autoplay_handler),
            )
            .route(
                "/history/:id",
                post(history::handlers::edit_history_handler),
            )
            .route(
                "/history/delete",
                post(history::handlers::delete_history_handler),
            )
            .route("/rewrite", post(rewrite::handlers::rewrite_handler))
            .route(
                "/rewrite/new-draft",
                post(rewrite::handlers::new_draft_handler),
            )
            .route("/rewrite/show", post(rewrite::handlers::show_draft_handler))
            .route("/rewrite/use", post(rewrite::handlers::use_draft_handler))
            .route(
                "/status/reset-busy",
                post(layout::handlers::reset_busy_handler),
            )
            .route(
                "/debug/is_busy",
                get(debug::handlers::debug_is_busy_handler),
            ),
    )
}

fn asset_service() -> SetResponseHeader<ServeDir, HeaderValue> {
    // Revalidate on each page load so `assets/index.html` needs no version query.
    SetResponseHeader::overriding(
        ServeDir::new("assets"),
        header::CACHE_CONTROL,
        HeaderValue::from_static("no-cache"),
    )
}

pub(crate) fn with_game_header_check(router: Router<AppState>) -> Router<AppState> {
    router.route_layer(middleware::from_fn(refuse_stale_game))
}

/// `read_active_game_once` must be innermost: every route layer and handler needs its read of
/// the active Game. `refuse_cross_site_request` sits outside every layer that reads storage, so
/// a refused request reads and writes nothing. Only `stamp_request_answers` is outside it, so a
/// refusal still carries the revision that every `POST` answer carries.
pub(crate) fn with_request_layers(
    router: Router<AppState>,
    app_state: &AppState,
) -> Router<AppState> {
    router
        .layer(middleware::from_fn_with_state(
            app_state.clone(),
            read_active_game_once,
        ))
        .layer(middleware::from_fn(describe_answers))
        .layer(middleware::from_fn(refuse_cross_site_request))
        .layer(middleware::from_fn_with_state(
            app_state.clone(),
            stamp_request_answers,
        ))
}

pub fn build_router(app_state: AppState) -> Router {
    let routes = Router::new()
        .merge(game_bound_routes())
        .route("/", get(chat_window::handlers::index_handler))
        .route("/debug/state", get(debug::handlers::debug_state_handler))
        .route(
            "/debug/backend",
            get(debug::handlers::debug_backend_handler),
        )
        .route("/changes", get(layout::handlers::changes_handler))
        .route("/screen", get(screen::handlers::screen_handler))
        .route(
            "/fragment/llm-messages/:id",
            get(layout::handlers::llm_message_record_fragment),
        )
        .route(
            "/fragment/message/:id/room",
            get(chat_window::handlers::room_form_handler),
        )
        .route("/games", post(games::handlers::create_game_handler))
        .route(
            "/games/:id/switch",
            post(games::handlers::switch_game_handler),
        )
        .route(
            "/games/:id/delete",
            post(games::handlers::delete_game_handler),
        )
        .route(
            "/games/:id/settings",
            post(games::handlers::save_game_settings_handler),
        )
        .route(
            "/fragment/games/new",
            get(games::handlers::new_game_form_handler),
        )
        .route(
            "/fragment/games/:id/settings",
            get(games::handlers::game_settings_form_handler),
        )
        .route("/worlds", post(worlds::handlers::create_world_handler))
        .route("/worlds/:key", post(worlds::handlers::update_world_handler))
        .route(
            "/fragment/worlds/new",
            get(worlds::handlers::new_world_form_handler),
        )
        .route(
            "/worlds/:key/edit",
            get(worlds::handlers::edit_world_form_handler),
        )
        .route(
            "/worlds/:key/delete",
            post(worlds::handlers::delete_world_handler),
        )
        .route(
            "/fragment/worlds/:key/triggers/new",
            get(triggers::handlers::new_trigger_form_handler),
        )
        .route(
            "/fragment/worlds/:key/triggers/:trigger_key/edit",
            get(triggers::handlers::edit_trigger_form_handler),
        )
        .route(
            "/worlds/:key/triggers",
            post(triggers::handlers::create_trigger_handler),
        )
        .route(
            "/worlds/:key/triggers/:trigger_key",
            post(triggers::handlers::update_trigger_handler),
        )
        .route(
            "/worlds/:key/triggers/:trigger_key/delete",
            post(triggers::handlers::delete_trigger_handler),
        )
        .route(
            "/worlds/:key/triggers/:trigger_key/move",
            post(triggers::handlers::move_trigger_handler),
        )
        .route(
            "/fragment/worlds/:world_key/characters/new",
            get(characters::handlers::new_character_form_handler),
        )
        .route(
            "/worlds/:world_key/characters",
            post(characters::handlers::create_character_handler).layer(card_form_body_limit()),
        )
        .route(
            "/fragment/worlds/:world_key/characters/:key/edit",
            get(characters::handlers::edit_character_form_handler),
        )
        .route(
            "/worlds/:world_key/characters/:key",
            post(characters::handlers::update_character_handler).layer(card_form_body_limit()),
        )
        .route(
            "/fragment/worlds/:world_key/characters/:key/delete",
            get(characters::handlers::delete_character_confirm_handler),
        )
        .route(
            "/worlds/:world_key/characters/:key/delete",
            post(characters::handlers::delete_character_handler),
        )
        .route(
            "/fragment/worlds/:world_key/characters/:key/copy",
            get(characters::handlers::copy_character_form_handler),
        )
        .route(
            "/worlds/:world_key/characters/:key/copy",
            post(characters::handlers::copy_character_handler),
        )
        .route(
            "/fragment/worlds/:world_key/personas/new",
            get(personas::handlers::new_world_persona_form_handler),
        )
        .route(
            "/worlds/:world_key/personas",
            post(personas::handlers::create_world_persona_handler).layer(card_form_body_limit()),
        )
        .route(
            "/fragment/worlds/:world_key/personas/:key/edit",
            get(personas::handlers::edit_world_persona_form_handler),
        )
        .route(
            "/worlds/:world_key/personas/:key",
            post(personas::handlers::update_world_persona_handler).layer(card_form_body_limit()),
        )
        .route(
            "/worlds/:world_key/personas/:key/delete",
            post(personas::handlers::delete_world_persona_handler),
        )
        .route(
            "/fragment/personas/new",
            get(personas::handlers::new_free_persona_form_handler),
        )
        .route(
            "/personas",
            post(personas::handlers::create_free_persona_handler).layer(card_form_body_limit()),
        )
        .route(
            "/fragment/worlds/:world_key/personas/:key/copy",
            get(personas::handlers::copy_world_persona_form_handler),
        )
        .route(
            "/fragment/personas/:key/copy",
            get(personas::handlers::copy_free_persona_form_handler),
        )
        .route(
            "/worlds/:world_key/personas/:key/copy",
            post(personas::handlers::copy_world_persona_handler),
        )
        .route(
            "/personas/:key/copy",
            post(personas::handlers::copy_free_persona_handler),
        )
        .route(
            "/fragment/personas/:key/edit",
            get(personas::handlers::edit_free_persona_form_handler),
        )
        .route(
            "/personas/:key",
            post(personas::handlers::update_free_persona_handler).layer(card_form_body_limit()),
        )
        .route(
            "/personas/:key/delete",
            post(personas::handlers::delete_free_persona_handler),
        )
        .route("/images/:hash", get(images::handlers::image_handler))
        .route(
            "/connections/add",
            post(settings::handlers::add_connection_handler),
        )
        .route(
            "/connections/test",
            post(settings::handlers::test_form_connection_handler),
        )
        .route(
            "/connections/:id/test",
            post(settings::handlers::test_saved_connection_handler),
        )
        .route(
            "/fragment/connections/new",
            get(settings::handlers::new_connection_form),
        )
        .route(
            "/fragment/connections/:id/edit",
            get(settings::handlers::edit_connection_form),
        )
        .route(
            "/connections/:id/edit",
            post(settings::handlers::edit_connection_handler),
        )
        .route(
            "/connections/:id/delete",
            post(settings::handlers::delete_connection_handler),
        )
        .route(
            "/connections/set-narrator",
            post(settings::handlers::set_narrator_handler),
        )
        .route(
            "/connections/set-quantifier",
            post(settings::handlers::set_quantifier_handler),
        )
        .route(
            "/connections/set-objective-check",
            post(settings::handlers::set_objective_check_handler),
        )
        .route(
            "/settings/text-check",
            post(settings::handlers::save_text_check_handler),
        )
        .route(
            "/prompt-presets",
            post(prompt_presets::handlers::save_preset_handler),
        )
        .route(
            "/fragment/prompt-presets/new",
            get(prompt_presets::handlers::new_preset_form_handler),
        )
        .route(
            "/fragment/prompt-presets/:id/edit",
            get(prompt_presets::handlers::edit_preset_form_handler),
        )
        .route(
            "/fragment/prompt-presets/:id/view",
            get(prompt_presets::handlers::view_preset_form_handler),
        )
        .route(
            "/prompt-presets/:id",
            post(prompt_presets::handlers::update_preset_handler),
        )
        .route(
            "/prompt-presets/:id/delete",
            post(prompt_presets::handlers::delete_preset_handler),
        )
        .route(
            "/prompt-presets/:id/duplicate",
            post(prompt_presets::handlers::duplicate_preset_handler),
        )
        .route(
            "/prompt-presets/:id/mode-default",
            post(prompt_presets::handlers::set_mode_default_handler),
        )
        .nest_service("/assets", asset_service())
        .nest_service(
            "/data",
            data_files::data_service(app_state.seed_dirs.clone()),
        );
    let routes = data_files::mount_seed_image_routes(routes, &app_state.seed_dirs)
        .fallback_service(asset_service());
    with_request_layers(routes, &app_state)
        .layer(tower_http::trace::TraceLayer::new_for_http())
        .with_state(app_state)
}

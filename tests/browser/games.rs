use std::time::Duration;

use super::*;

const WAIT: Duration = Duration::from_secs(10);
const ACTIVE_GAME_SETTINGS: &str = r#".game-item.active [id^="game-settings-open-"]"#;

async fn create_presets_named(page: &playwright_rs::Page, prefix: &str) {
    let created = page
        .evaluate::<String, bool>(
            r#"async (prefix) => {
                const answers = [];
                for (const [type, label] of [['system', 'System'], ['quantifier', 'Quantifier'],
                        ['impersonate', 'Impersonate'], ['options', 'Options']]) {
                    const body = new URLSearchParams({
                        name: `${prefix} ${label}`,
                        instructions: 'Made by a Game settings check.',
                        preset_type: type,
                        allowed_mode_novel: 'true',
                        allowed_mode_if: 'true',
                    });
                    answers.push(await fetch('/prompt-presets', { method: 'POST', body }));
                }
                return answers.every((answer) => answer.ok);
            }"#,
            Some(&prefix.to_string()),
        )
        .await
        .unwrap();
    assert!(created, "the presets named {prefix:?} are created");
}

async fn open_dialog_with(page: &playwright_rs::Page, opener: &str) {
    click_and_settle(page, opener, "#edit-dialog-body").await;
    assert!(
        page.evaluate::<(), bool>(
            "() => document.getElementById('edit-dialog').open && !!document.querySelector('#edit-dialog .game-settings-form')",
            None,
        )
        .await
        .unwrap(),
        "the edit dialog shows the Game settings form"
    );
}

/// A preset is named by the text of its option.
#[derive(serde::Serialize)]
struct FormValues<'a> {
    display_name: &'a str,
    narrator_mode: &'a str,
    narrative_perspective: &'a str,
    narrative_tense: &'a str,
    options_always_on: bool,
    presets: [&'a str; 4],
}

/// Fills the form the way the player does: the Narrator Mode first, because its change
/// sets the Perspective and the presets, then the other fields. It opens "Advanced"
/// with its summary before it chooses the presets.
const FILL_FORM: &str = r#"(values) => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    const choose = (name, value) => {
        const select = form.elements[name];
        select.value = value;
        select.dispatchEvent(new Event('change', { bubbles: true })); // settle-guard-exempt: the fields of the form carry no hx attribute.
    };
    form.elements.display_name.value = values.display_name;
    choose('narrator_mode', values.narrator_mode);
    choose('narrative_perspective', values.narrative_perspective);
    choose('narrative_tense', values.narrative_tense);
    const toggle = form.elements.options_always_on;
    if (toggle.checked !== values.options_always_on) toggle.click(); // settle-guard-exempt: the checkbox carries no hx attribute.
    const advanced = form.querySelector('details.game-settings-advanced');
    if (!advanced.open) advanced.querySelector('summary').click(); // settle-guard-exempt: the summary carries no hx attribute.
    const names = ['system_preset_id', 'quantifier_preset_id', 'impersonate_preset_id', 'options_preset_id'];
    for (const [index, name] of names.entries()) {
        const option = Array.from(form.elements[name].options)
            .find((each) => each.textContent.trim() === values.presets[index]);
        if (!option) return `no ${name} option is named ${values.presets[index]}`;
        choose(name, option.value);
    }
    return '';
}"#;

const READ_FORM: &str = r#"() => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    const label = (name) => form.elements[name].selectedOptions[0].textContent.trim();
    return JSON.stringify({
        display_name: form.elements.display_name.value,
        narrator_mode: form.elements.narrator_mode.value,
        narrative_perspective: form.elements.narrative_perspective.value,
        narrative_tense: form.elements.narrative_tense.value,
        options_always_on: form.elements.options_always_on.checked,
        presets: ['system_preset_id', 'quantifier_preset_id', 'impersonate_preset_id', 'options_preset_id'].map(label),
    });
}"#;

async fn read_form(page: &playwright_rs::Page) -> serde_json::Value {
    let text = page.evaluate::<(), String>(READ_FORM, None).await.unwrap();
    serde_json::from_str(&text).expect("the form reads as JSON")
}

async fn fill_form(page: &playwright_rs::Page, values: &FormValues<'_>) {
    let filled = page
        .evaluate::<FormValues<'_>, String>(FILL_FORM, Some(values))
        .await
        .unwrap();
    assert_eq!(filled, "", "the form takes the values");
    assert_eq!(
        read_form(page).await,
        serde_json::to_value(values).unwrap(),
        "the form shows the typed values before the Save"
    );
}

/// The dialog closes only when the engine accepted the Save and the screen shows it.
async fn submit_and_wait_for_the_dialog_to_close(page: &playwright_rs::Page) {
    page.locator("#edit-dialog .game-settings-form button[type=submit]")
        .await
        .click(None) // settle-guard-exempt: the Save swaps nothing; the check waits for the dialog to close.
        .await
        .unwrap();
    let closed = wait_for_condition_async(WAIT, Duration::from_millis(50), || async {
        page.evaluate::<(), bool>("() => !document.getElementById('edit-dialog').open", None)
            .await
            .unwrap()
    })
    .await;
    assert!(closed, "an accepted Save closes the dialog");
}

async fn header_name(page: &playwright_rs::Page) -> String {
    page.evaluate::<(), String>(
        "() => { const name = document.querySelector('#header .game-name'); return name ? name.textContent.trim() : ''; }",
        None,
    )
    .await
    .unwrap()
}

async fn wait_for_header_name(page: &playwright_rs::Page, name: &str) {
    let shown = wait_for_condition_async(WAIT, Duration::from_millis(50), || async {
        header_name(page).await == name
    })
    .await;
    assert!(shown, "the header shows the Display name {name:?}");
}

async fn dialog_title(page: &playwright_rs::Page) -> String {
    page.evaluate::<(), String>(
        "() => document.getElementById('edit-dialog-title').textContent.trim()",
        None,
    )
    .await
    .unwrap()
}

async fn fixed_world_and_persona(page: &playwright_rs::Page) -> (Vec<String>, bool) {
    page.evaluate::<(), (Vec<String>, bool)>(
        r#"() => {
            const form = document.querySelector('#edit-dialog .game-settings-form');
            const fixed = Array.from(form.querySelectorAll('.game-settings-fixed'))
                .map((each) => each.textContent.trim());
            const selects = !!form.querySelector('select[name="world_key"], select[name="persona_key"]');
            return [fixed, selects];
        }"#,
        None,
    )
    .await
    .unwrap()
}

async fn cancel_dialog(page: &playwright_rs::Page) {
    page.locator("#edit-dialog [data-close-dialog]")
        .await
        .click(None) // settle-guard-exempt: Cancel carries no hx attribute.
        .await
        .unwrap();
}

/// The Game settings that a Game of the World starts with, as the New Game form carries them:
/// the World option holds their values and the preset selects hold the names of their ids.
const WORLD_DEFAULTS: &str = r#"(world_key) => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    const option = Array.from(form.elements.world_key.options)
        .find((each) => each.value === world_key);
    if (!option) return '';
    const settings = JSON.parse(option.dataset.settings);
    const name_of = (name) => {
        const chosen = Array.from(form.elements[name].options)
            .find((each) => each.value === settings[name]);
        return chosen ? chosen.textContent.trim() : '';
    };
    return JSON.stringify({
        narrator_mode: settings.narrator_mode,
        narrative_perspective: settings.narrative_perspective,
        narrative_tense: settings.narrative_tense,
        options_always_on: settings.options_always_on === 'true',
        presets: ['system_preset_id', 'quantifier_preset_id', 'impersonate_preset_id', 'options_preset_id']
            .map(name_of),
    });
}"#;

async fn world_defaults_of(page: &playwright_rs::Page, world_key: &str) -> serde_json::Value {
    let text = page
        .evaluate::<String, String>(WORLD_DEFAULTS, Some(&world_key.to_string()))
        .await
        .unwrap();
    assert!(
        !text.is_empty(),
        "the New Game form lists the World {world_key:?}"
    );
    let defaults: serde_json::Value = serde_json::from_str(&text)
        .unwrap_or_else(|e| panic!("the World defaults {text:?} read as JSON: {e}"));
    for field in [
        "narrator_mode",
        "narrative_perspective",
        "narrative_tense",
        "options_always_on",
        "presets",
    ] {
        assert!(
            !defaults[field].is_null() && defaults[field] != "",
            "the World defaults carry {field}: {defaults}"
        );
    }
    defaults
}

/// Every Game setting of `chosen` differs from the default of `world`, so a Game that the engine
/// stamped with a World default cannot pass for a Game that carries the chosen value.
fn assert_differs_from_the_world_defaults(
    chosen: &FormValues<'_>,
    world: &serde_json::Value,
    fields: &[&str],
) {
    let chosen = serde_json::to_value(chosen).expect("the chosen values read as JSON");
    for field in fields {
        assert_ne!(
            chosen[*field], world[*field],
            "test setup: the chosen {field} differs from the default of the World {world}"
        );
    }
}

// [docs/specs/browser_games.md] SCENARIO: 27.12
#[tokio::test]
async fn test_the_game_settings_dialog_shows_the_game_settings_and_a_save_writes_each_changed_value()
 {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            create_presets_named(&page, "First").await;
            create_presets_named(&page, "Second").await;
            open_games_tab(&page).await;

            open_dialog_with(&page, "#game-new-open").await;
            let world = world_defaults_of(&page, TEST_WORLD).await;
            cancel_dialog(&page).await;

            // A first Save moves the Game away from the defaults of its World.
            let first = FormValues {
                display_name: "The First Road",
                narrator_mode: "interactive_fiction",
                narrative_perspective: "second",
                narrative_tense: "present",
                options_always_on: true,
                presets: ["First System", "First Quantifier", "First Impersonate", "First Options"],
            };
            assert_differs_from_the_world_defaults(
                &first,
                &world,
                &[
                    "narrator_mode",
                    "narrative_perspective",
                    "narrative_tense",
                    "options_always_on",
                    "presets",
                ],
            );
            open_dialog_with(&page, ACTIVE_GAME_SETTINGS).await;
            fill_form(&page, &first).await;
            submit_and_wait_for_the_dialog_to_close(&page).await;
            wait_for_header_name(&page, first.display_name).await;

            open_dialog_with(&page, ACTIVE_GAME_SETTINGS).await;
            assert_eq!(dialog_title(&page).await, "Game settings");
            let (fixed, has_selects) = fixed_world_and_persona(&page).await;
            assert_eq!(
                fixed,
                ["Test Realm", "Test Player"],
                "the World and the Persona of the Game show as text"
            );
            assert!(!has_selects, "the form of a Game has no World select and no Persona select");
            assert!(
                page.evaluate::<(), bool>(
                    "() => !document.querySelector('#edit-dialog details.game-settings-advanced').open",
                    None,
                )
                .await
                .unwrap(),
                "the Advanced section opens closed"
            );
            assert_eq!(
                read_form(&page).await,
                serde_json::to_value(&first).unwrap(),
                "the form shows the Game settings of the Game"
            );

            let second = FormValues {
                display_name: "The Second Road",
                narrator_mode: "novel",
                narrative_perspective: "second",
                narrative_tense: "past",
                options_always_on: false,
                presets: ["Second System", "Second Quantifier", "Second Impersonate", "Second Options"],
            };
            fill_form(&page, &second).await;
            submit_and_wait_for_the_dialog_to_close(&page).await;
            wait_for_header_name(&page, second.display_name).await;

            open_dialog_with(&page, ACTIVE_GAME_SETTINGS).await;
            assert_eq!(
                read_form(&page).await,
                serde_json::to_value(&second).unwrap(),
                "the Save wrote each changed value"
            );
            cancel_dialog(&page).await;
        },
    )
    .await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.13
#[tokio::test]
async fn test_start_new_game_makes_the_active_game_with_the_typed_name_and_the_chosen_game_settings()
 {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            create_presets_named(&page, "Chosen").await;
            open_games_tab(&page).await;

            open_dialog_with(&page, "#game-new-open").await;
            assert_eq!(dialog_title(&page).await, "New Game");
            // The last World and the last Persona, so the choice is not the default one
            // when there are several.
            let (world, persona) = page
                .evaluate::<(), (String, String)>(
                    r#"() => {
                        const form = document.querySelector('#edit-dialog .game-settings-form form');
                        if (form.elements.display_name.value !== '') return ['', 'the Display name field is not empty'];
                        const choose = (select) => {
                            select.selectedIndex = select.options.length - 1;
                            select.dispatchEvent(new Event('change', { bubbles: true })); // settle-guard-exempt: the selects of the form carry no hx attribute.
                            return select.selectedOptions[0].textContent.trim();
                        };
                        return [choose(form.elements.world_key), choose(form.elements.persona_key)];
                    }"#,
                    None,
                )
                .await
                .unwrap();
            assert!(!world.is_empty(), "the New Game form opens: {persona}");
            let world_key = page
                .evaluate::<(), String>(
                    "() => document.querySelector('#edit-dialog .game-settings-form form').elements.world_key.value",
                    None,
                )
                .await
                .unwrap();
            let defaults = world_defaults_of(&page, &world_key).await;

            let chosen = FormValues {
                display_name: "A Chosen Start",
                narrator_mode: "interactive_fiction",
                narrative_perspective: "third",
                narrative_tense: "present",
                options_always_on: true,
                presets: ["Chosen System", "Chosen Quantifier", "Chosen Impersonate", "Chosen Options"],
            };
            assert_ne!(
                chosen.narrative_perspective, "second",
                "test setup: the shipped Worlds start at the third-person Perspective, so the \
                 chosen Perspective differs from the default of Interactive Fiction, not of the World"
            );
            assert_differs_from_the_world_defaults(
                &chosen,
                &defaults,
                &["narrator_mode", "narrative_tense", "options_always_on", "presets"],
            );
            fill_form(&page, &chosen).await;
            submit_and_wait_for_the_dialog_to_close(&page).await;
            wait_for_header_name(&page, chosen.display_name).await;

            open_games_tab(&page).await;
            open_dialog_with(&page, ACTIVE_GAME_SETTINGS).await;
            let (fixed, _) = fixed_world_and_persona(&page).await;
            assert_eq!(fixed, vec![world, persona], "the Game has the chosen World and Persona");
            assert_eq!(
                read_form(&page).await,
                serde_json::to_value(&chosen).unwrap(),
                "the Game has the chosen Game settings"
            );
            cancel_dialog(&page).await;
        },
    )
    .await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.17
#[tokio::test]
async fn test_start_new_game_with_an_empty_display_name_makes_the_active_game_with_the_generated_name()
 {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            open_games_tab(&page).await;
            let previous = header_name(&page).await;

            open_dialog_with(&page, "#game-new-open").await;
            let (name, world) = page
                .evaluate::<(), (String, String)>(
                    r#"() => {
                        const form = document.querySelector('#edit-dialog .game-settings-form form');
                        return [form.elements.display_name.value,
                            form.elements.world_key.selectedOptions[0].textContent.trim()];
                    }"#,
                    None,
                )
                .await
                .unwrap();
            assert_eq!(name, "", "the New Game form opens with an empty Display name");
            submit_and_wait_for_the_dialog_to_close(&page).await;

            let changed = wait_for_condition_async(WAIT, Duration::from_millis(50), || async {
                header_name(&page).await != previous
            })
            .await;
            assert!(changed, "the header shows the new active Game, not {previous:?}");
            let shown = header_name(&page).await;
            let generated = shown
                .strip_prefix(&format!("{world} — "))
                .unwrap_or_else(|| panic!("the Display name {shown:?} starts with the World name {world:?}"));
            let (date, number) = generated
                .split_once(" (")
                .unwrap_or_else(|| panic!("the Display name {shown:?} ends with a number"));
            chrono::NaiveDate::parse_from_str(date, "%d %b %Y")
                .unwrap_or_else(|_| panic!("the Display name {shown:?} holds a date, got {date:?}"));
            assert!(
                number.strip_suffix(')').is_some_and(|digits| digits.parse::<u32>().is_ok()),
                "the Display name {shown:?} ends with a number"
            );

            open_games_tab(&page).await;
            open_dialog_with(&page, ACTIVE_GAME_SETTINGS).await;
            assert_eq!(
                read_form(&page).await["display_name"],
                shown,
                "the Game settings form shows the generated Display name"
            );
            cancel_dialog(&page).await;
        },
    )
    .await;
}

async fn create_games_named(page: &playwright_rs::Page, names: &[&str]) -> Vec<u64> {
    let names: Vec<String> = names.iter().map(|name| name.to_string()).collect();
    page.evaluate::<Vec<String>, Vec<u64>>(
        r#"async (names) => {
            const form = await (await fetch('/fragment/games/new', { cache: 'no-store' })).text();
            const world = new DOMParser().parseFromString(form, 'text/html')
                .querySelector('#game-settings-world option[value="test"]');
            const settings = Object.entries(JSON.parse(world.dataset.settings))
                .filter(([, value]) => value !== null);
            const ids = [];
            for (const name of names) {
                const body = new URLSearchParams([
                    ['world_key', 'test'], ['persona_key', 'test_player'], ['display_name', name], ...settings,
                ]);
                const answer = await fetch('/games', { method: 'POST', body });
                if (!answer.ok) throw new Error(`POST /games answered ${answer.status}`);
                const changes = await (await fetch('/changes', { cache: 'no-store' })).json();
                ids.push(Number(changes.game));
            }
            return ids;
        }"#,
        Some(&names),
    )
    .await
    .unwrap()
}

async fn wait_for_the_game_tab_with(page: &playwright_rs::Page, name: &str, id: Option<u64>) {
    wait_for_header_name(page, name).await;
    assert_eq!(active_tab(page).await, "game", "the Game tab is active");
    if let Some(id) = id {
        assert_eq!(
            page.evaluate::<(), String>("() => document.documentElement.dataset.game", None)
                .await
                .unwrap(),
            id.to_string(),
            "the page shows the Game {name:?}"
        );
    }
}

async fn open_game_menu(page: &playwright_rs::Page) {
    page.locator("#game-menu-button")
        .await
        .click(None) // settle-guard-exempt: the Game menu button carries no hx attribute.
        .await
        .unwrap();
    wait_until_visible(page, "#game-menu", WAIT).await;
}

async fn press_item_that_swaps_nothing(page: &playwright_rs::Page, selector: &str) {
    page.locator(selector)
        .await
        .click(None) // settle-guard-exempt: the request swaps nothing; the check waits for the screen it changes.
        .await
        .unwrap();
}

// [docs/specs/browser_games.md] SCENARIO: 27.23
#[tokio::test]
async fn test_a_switch_from_the_games_tab_shows_the_chosen_game_on_the_game_tab() {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            create_games_named(&page, &["Tab One", "Tab Two", "Tab Three"]).await;
            open_games_tab(&page).await;
            let (id, name) = page
                .evaluate::<(), (String, String)>(
                    r#"() => {
                        const row = document.querySelectorAll('.games-list .game-item')[1];
                        const id = row.querySelector('button[hx-post$="/switch"]').getAttribute('hx-post').split('/')[2];
                        return [id, row.querySelector('.game-name').textContent.trim()];
                    }"#,
                    None,
                )
                .await
                .unwrap();
            press_item_that_swaps_nothing(&page, &format!(r#".games-list button[hx-post="/games/{id}/switch"]"#)).await;
            wait_for_the_game_tab_with(&page, &name, Some(id.parse().unwrap())).await;
        },
    )
    .await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.24
#[tokio::test]
async fn test_a_reset_from_the_game_menu_or_from_the_games_tab_keeps_the_name_and_shows_the_game_tab()
 {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            let asked = std::sync::Arc::new(std::sync::Mutex::new(Vec::<String>::new()));
            let record = std::sync::Arc::clone(&asked);
            page.on_dialog(move |dialog| {
                record.lock().unwrap().push(dialog.message().to_string());
                async move { dialog.accept(None).await }
            })
            .await
            .unwrap();
            let ids = create_games_named(&page, &["Keeps This Name"]).await;
            open_prompt_presets_tab(&page).await;

            open_game_menu(&page).await;
            press_item_that_swaps_nothing(&page, "#game-menu-reset").await;
            let after_menu_reset = wait_for_a_new_game(&page, ids[0]).await;
            wait_for_the_game_menu_of(&page, after_menu_reset).await;
            wait_for_the_game_tab_with(&page, "Keeps This Name", Some(after_menu_reset)).await;
            assert_eq!(
                asked.lock().unwrap().as_slice(),
                [RESET_CONFIRMATION],
                "the Reset from the Game menu asks the Reset confirmation"
            );

            open_games_tab(&page).await;
            press_item_that_swaps_nothing(&page, ".game-item.active .btn-reset-small").await;
            let after_tab_reset = wait_for_a_new_game(&page, after_menu_reset).await;
            wait_for_the_game_menu_of(&page, after_tab_reset).await;
            wait_for_the_game_tab_with(&page, "Keeps This Name", Some(after_tab_reset)).await;
            assert_eq!(
                asked.lock().unwrap().as_slice(),
                [RESET_CONFIRMATION, RESET_CONFIRMATION],
                "the Reset from the Games tab asks the Reset confirmation"
            );
        },
    )
    .await;
}

/// The Display name stays through a Reset, so the Rename item, which names the Game id,
/// shows that the header renders the new Game.
async fn wait_for_the_game_menu_of(page: &playwright_rs::Page, game: u64) {
    let wanted = format!("/fragment/games/{game}/settings");
    let shown = wait_for_condition_async(WAIT, Duration::from_millis(50), || async {
        page.evaluate::<(), String>(
            "() => document.getElementById('game-menu-rename')?.getAttribute('hx-get') || ''",
            None,
        )
        .await
        .unwrap()
            == wanted
    })
    .await;
    assert!(shown, "the Game menu names the new Game {game}");
}

/// A Reset makes a new Game in place of the active Game, so the page shows another id.
async fn wait_for_a_new_game(page: &playwright_rs::Page, before: u64) -> u64 {
    let read = || async {
        page.evaluate::<(), String>("() => document.documentElement.dataset.game || ''", None)
            .await
            .unwrap()
    };
    let changed = wait_for_condition_async(WAIT, Duration::from_millis(50), || async {
        read().await.parse::<u64>().is_ok_and(|id| id != before)
    })
    .await;
    assert!(changed, "the page shows a new Game after the Reset");
    read().await.parse().unwrap()
}

async fn start_new_game_named(page: &playwright_rs::Page, opener: &str, name: &str) {
    open_dialog_with(page, opener).await;
    page.evaluate::<String, ()>(
        "(name) => { document.querySelector('#edit-dialog input[name=\"display_name\"]').value = name; }",
        Some(&name.to_string()),
    )
    .await
    .unwrap();
    submit_and_wait_for_the_dialog_to_close(page).await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.25
#[tokio::test]
async fn test_start_new_game_from_the_game_menu_or_from_the_games_tab_shows_the_new_game_on_the_game_tab()
 {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, _port| async move {
            open_worlds_tab(&page).await;
            open_game_menu(&page).await;
            start_new_game_named(&page, "#game-menu-new", "Menu Start").await;
            wait_for_the_game_tab_with(&page, "Menu Start", None).await;

            open_games_tab(&page).await;
            start_new_game_named(&page, "#game-new-open", "Tab Start").await;
            wait_for_the_game_tab_with(&page, "Tab Start", None).await;
        },
    )
    .await;
}

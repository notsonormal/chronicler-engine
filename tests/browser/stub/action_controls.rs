use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::Step;

use super::support::{
    NOTICE, active_element_is, eval_string, hold_requests_ending_with, hold_screen_loads,
    read_command_input, release_held_requests_and_wait_for_answers, release_screen_loads,
    wait_for_held_screen_load, StubRunner,
};
use super::*;

async fn read_controls(page: &playwright_rs::Page) -> (bool, bool, String, String) {
    page.evaluate::<(), (bool, bool, String, String)>(
        r#"(() => {
            const send = document.getElementById('submit-btn');
            const input = document.getElementById('command-input');
            const area = document.getElementById('action-area');
            return [
                send ? send.disabled : true,
                input.disabled,
                send ? (send.getAttribute('title') || '') : '',
                area.dataset.state || '',
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn read_bar_parts(page: &playwright_rs::Page) -> (bool, bool, bool, String) {
    page.evaluate::<(), (bool, bool, bool, String)>(
        r#"(() => {
            const submit = document.getElementById('submit-btn');
            const stop = document.querySelector('#send-control #stop-btn');
            const more = document.getElementById('more-actions-btn');
            return [
                !!submit,
                !!stop,
                !!more && more.disabled,
                more ? (more.getAttribute('title') || '') : '',
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn wait_for_controls(
    page: &playwright_rs::Page,
    shows: &str,
    wanted: impl Fn(&(bool, bool, String, String)) -> bool,
) {
    let reached = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        wanted(&read_controls(page).await)
    })
    .await;
    assert!(
        reached,
        "{shows}; the controls read {:?}",
        read_controls(page).await
    );
}

async fn send_takes_clicks(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        "() => getComputedStyle(document.getElementById('submit-btn')).pointerEvents !== 'none'",
        None,
    )
    .await
    .unwrap()
}

async fn press_send(page: &playwright_rs::Page, command: &str) {
    fill_command_input(page, command).await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.62
async fn check_a_check_request_shows_send_as_busy_and_leaves_the_input_enabled_until_it_ends(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    hold_requests_ending_with(&page, "/action/check").await;

    press_send(&page, "look around").await;

    wait_for_controls(&page, "the area is checking", |(.., state)| {
        state == "checking"
    })
    .await;
    let (send_disabled, input_disabled, ..) = read_controls(&page).await;
    assert!(
        !send_disabled,
        "no script and no request disables Send, the server renders it enabled"
    );
    assert!(
        !input_disabled,
        "no request disables the Action input, so it keeps its focus"
    );
    assert!(
        !send_takes_clicks(&page).await,
        "Send looks busy and takes no click while its form has a request in flight"
    );

    release_held_requests_and_wait_for_answers(&page).await;
    wait_for_controls(
        &page,
        "the end of the request leaves the area not checking",
        |(send, input, _, state)| !send && !input && state != "checking",
    )
    .await;
    assert!(
        send_takes_clicks(&page).await,
        "Send takes clicks again when the request has ended"
    );
    assert_eq!(
        read_command_input(&page).await,
        "look around",
        "the engine refused the command, so the input keeps it"
    );
}

async fn held_requests_seen(page: &playwright_rs::Page) -> f64 {
    page.evaluate::<(), f64>("() => window.heldRequestsSeen", None)
        .await
        .unwrap()
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.84
async fn check_the_action_input_keeps_focus_through_a_send(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    hold_requests_ending_with(&page, "/action/check").await;
    page.locator("#command-input")
        .await
        .fill("look around", None)
        .await
        .unwrap();
    page.locator("#command-input")
        .await
        .press("Enter", None)
        .await
        .unwrap();
    let held = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        held_requests_seen(&page).await >= 1.0
    })
    .await;
    assert!(held, "the send leaves the page and is held");
    // A disabled input loses focus within 50 ms of the send, and no event marks the
    // absence of that loss, so the check gives it time to show.
    tokio::time::sleep(Duration::from_millis(200)).await;
    assert!(
        active_element_is(&page, "#command-input").await,
        "focus stays in the Action input while the request runs"
    );

    release_held_requests_and_wait_for_answers(&page).await;
    wait_for_screen_current(&page).await;
    assert!(
        active_element_is(&page, "#command-input").await,
        "focus stays in the Action input after the request ends"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.63
async fn check_a_send_while_a_check_request_runs_is_not_sent_twice(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    hold_requests_ending_with(&page, "/action/check").await;

    press_send(&page, "look around").await;
    let first_held = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        held_requests_seen(&page).await >= 1.0
    })
    .await;
    assert!(first_held, "the first send leaves the page and is held");

    page.evaluate::<(), ()>(
        r#"() => {
            document.getElementById('submit-btn').click();
            document.getElementById('command-form').requestSubmit();
            document.getElementById('command-input').focus();
        }"#,
        None,
    )
    .await
    .unwrap();
    page.keyboard().press("Enter", None).await.unwrap();

    assert_eq!(
        held_requests_seen(&page).await,
        1.0,
        "a click, a submit and Enter while the request runs send nothing more"
    );

    release_held_requests_and_wait_for_answers(&page).await;
    wait_for_screen_current(&page).await;
    assert_eq!(
        held_requests_seen(&page).await,
        1.0,
        "the end of the request sends no second request that htmx queued"
    );
    page.evaluate::<(), ()>("() => window.releaseHeldRequests()", None)
        .await
        .unwrap();
    wait_for_screen_current(&page).await;
    assert_eq!(
        stub.action_handle().count(),
        1,
        "the engine received one request that checks a command"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.64
async fn check_a_load_during_a_check_request_renders_send_as_the_server_does(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    hold_requests_ending_with(&page, "/action/check").await;
    press_send(&page, "look around").await;
    wait_for_controls(&page, "the area is checking", |(.., state)| {
        state == "checking"
    })
    .await;

    stub.status_handle().set(StubStatus::Step(Step::Narrating));
    let reached = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        let (has_submit, has_stop, more_disabled, _) = read_bar_parts(&page).await;
        !has_submit && has_stop && more_disabled
    })
    .await;
    assert!(
        reached,
        "the load that lands during the request swaps Send for Stop and locks More actions"
    );

    release_held_requests_and_wait_for_answers(&page).await;
    wait_for_screen_current(&page).await;
    let (has_submit, has_stop, more_disabled, _) = read_bar_parts(&page).await;
    let (_, input_disabled, ..) = read_controls(&page).await;
    assert!(
        !has_submit && has_stop && more_disabled && !input_disabled,
        "the end of the request leaves Stop in Send's place, More actions disabled, and input enabled"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.65
async fn check_a_check_request_never_writes_disabled_on_send(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.status_handle().set(StubStatus::Step(Step::Narrating));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (has_submit, has_stop, more_disabled, _) = read_bar_parts(&page).await;
            !has_submit && has_stop && more_disabled
        })
        .await,
        "the server renders Stop in Send's place and disables More actions"
    );
    page.evaluate::<(), ()>(
        r#"() => {
            window.__disabledWrites = 0;
            new MutationObserver((records) => { window.__disabledWrites += records.length; })
                .observe(document.getElementById('action-area'), {
                    attributes: true,
                    attributeFilter: ['disabled'],
                    subtree: true,
                });
        }"#,
        None,
    )
    .await
    .unwrap();

    fill_command_input(&page, "look around").await;
    page.evaluate::<(), ()>(
        "() => document.getElementById('command-form').requestSubmit()",
        None,
    )
    .await
    .unwrap();
    let sent = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        stub.action_handle().count() == 1
    })
    .await;
    assert!(
        sent,
        "the engine receives the one request that checks a command"
    );
    wait_for_screen_current(&page).await;

    let (has_submit, has_stop, more_disabled, _) = read_bar_parts(&page).await;
    assert!(
        !has_submit && has_stop && more_disabled,
        "the end of the request leaves Stop in Send's place and More actions disabled"
    );
    assert_eq!(
        page.evaluate::<(), f64>("() => window.__disabledWrites", None)
            .await
            .unwrap(),
        0.0,
        "the request wrote `disabled` on no action-area control at its start or end"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.66
async fn check_the_action_area_is_in_the_preview_state_while_the_preview_is_open(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;

    press_send(&page, "look at the casle").await;
    wait_until_visible(&page, ".text-check-preview", Duration::from_secs(5)).await;
    wait_for_controls(&page, "the area is in the preview state", |(.., state)| {
        state == "preview"
    })
    .await;

    page.locator(".text-check-preview .btn-original")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_hidden(&page, ".text-check-preview", Duration::from_secs(5)).await;
    wait_for_controls(&page, "the area leaves the preview state", |(.., state)| {
        state != "preview"
    })
    .await;
}

async fn tab_order_from(page: &playwright_rs::Page, start_id: &str, presses: usize) -> Vec<String> {
    page.evaluate::<String, ()>(
        "(id) => document.getElementById(id).focus()",
        Some(&start_id.to_string()),
    )
    .await
    .unwrap();
    let mut reached = Vec::new();
    for _ in 0..presses {
        page.keyboard().press("Tab", None).await.unwrap();
        reached.push(
            page.evaluate::<(), String>("() => document.activeElement.id", None)
                .await
                .unwrap(),
        );
    }
    reached
}

async fn visual_order_of_the_controls(page: &playwright_rs::Page) -> Vec<String> {
    page.evaluate::<(), Vec<String>>(
        r#"(() => {
            const ids = ['more-actions-btn', 'command-input', 'submit-btn'];
            return ids
                .map((id) => [id, document.getElementById(id).getBoundingClientRect().left])
                .sort((a, b) => a[1] - b[1])
                .map((entry) => entry[0]);
        })()"#,
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.67
async fn check_tab_follows_the_visual_order_of_the_action_controls(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    wait_for_controls(&page, "the screen shows Send", |_| true).await;

    assert_eq!(
        visual_order_of_the_controls(&page).await,
        ["more-actions-btn", "command-input", "submit-btn"],
        "from left to right: More actions, the Action input, Send"
    );
    assert_eq!(
        tab_order_from(&page, "more-actions-btn", 2).await,
        ["command-input", "submit-btn"],
        "Tab from More actions reaches the Action input, then Send"
    );

    super::support::open_autoplay_menu(&page).await;
    assert!(
        active_element_is(&page, "#autoplay-cycles").await,
        "opening Autoplay focuses #autoplay-cycles"
    );
    assert_eq!(
        tab_order_from(&page, "autoplay-cycles", 1).await,
        ["autoplay-btn"],
        "Tab from #autoplay-cycles reaches #autoplay-btn"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.68
async fn check_a_swap_that_throws_leaves_the_command_form_dead_and_the_screen_loading(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    wait_for_screen_current(&page).await;
    page.evaluate::<(), ()>(
        r#"() => {
            window.__loadErrors = 0;
            document.body.addEventListener('htmx:beforeSwap', (evt) => {
                if (evt.detail.requestConfig.path === '/action/check') {
                    evt.detail.shouldSwap = true;
                    evt.detail.target = null;
                }
            });
            document.body.addEventListener('htmx:onLoadError', () => { window.__loadErrors += 1; });
        }"#,
        None,
    )
    .await
    .unwrap();
    let loads_before = changes.loads("/screen");

    press_send(&page, "look around").await;
    let failed = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), f64>("() => window.__loadErrors", None)
            .await
            .unwrap_or(0.0)
            >= 1.0
    })
    .await;
    assert!(
        failed,
        "the swap of the check answer throws, and htmx says so"
    );

    let loaded = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        changes.loads("/screen") > loads_before
    })
    .await;
    assert!(
        loaded,
        "the end of the failed request forgets the stamp, so the screen loads again with no change"
    );
    wait_for_screen_current(&page).await;
    wait_for_controls(
        &page,
        "a load after the failed swap renders Send enabled, the area is not checking, and the Action input stays enabled",
        |(send, input, label, state)| {
            !send && !input && label.starts_with("Send") && state != "checking"
        },
    )
    .await;
    assert!(
        !send_takes_clicks(&page).await,
        "the form keeps its request, so Send still looks busy and takes no click"
    );

    page.evaluate::<(), ()>(
        "() => document.getElementById('command-form').requestSubmit()",
        None,
    )
    .await
    .unwrap();
    // A submit that the dead form let through would reach the stub within a few
    // milliseconds; the window only has to outlast that.
    tokio::time::sleep(Duration::from_millis(500)).await;
    assert_eq!(
        stub.action_handle().count(),
        1,
        "the dead form drops every later submit until the page reloads"
    );
}

/// Retry and Retrigger share one path in the client, and each has its own control.
#[derive(Clone, Copy, Debug)]
enum PendingStarter {
    Send,
    PreviewSend,
    AutoplayStart,
    Retry,
    Retrigger,
    NewOptions,
}

/// Send, PreviewSend, and AutoplayStart start pending only once the engine accepts the request, so
/// a refusal leaves nothing to clear.
const STARTERS_BEFORE_THE_ANSWER: [PendingStarter; 3] = [
    PendingStarter::Retry,
    PendingStarter::Retrigger,
    PendingStarter::NewOptions,
];

const PENDING_STARTERS: [PendingStarter; 6] = [
    PendingStarter::Send,
    PendingStarter::PreviewSend,
    PendingStarter::AutoplayStart,
    PendingStarter::Retry,
    PendingStarter::Retrigger,
    PendingStarter::NewOptions,
];

async fn start_pending_request(page: &playwright_rs::Page, starter: PendingStarter) {
    match starter {
        PendingStarter::Send => press_send(page, "look around").await,
        PendingStarter::PreviewSend => {
            press_send(page, "look at the casle").await;
            wait_until_visible(page, ".text-check-preview", Duration::from_secs(5)).await;
            page.locator(".text-check-preview .btn-original")
                .await
                .click(None)
                .await
                .unwrap();
        }
        PendingStarter::AutoplayStart => {
            super::support::open_autoplay_menu(page).await;
            page.locator("#autoplay-btn")
                .await
                .click(None)
                .await
                .unwrap();
        }
        PendingStarter::Retry => {
            eval_string(
                page,
                "() => { document.querySelector(\".swipe-btn[title='Retry']\").click(); return ''; }",
            )
            .await;
        }
        PendingStarter::Retrigger => {
            eval_string(
                page,
                "() => { document.querySelector('.log-entry.narration .retrigger-btn').click(); return ''; }",
            )
            .await;
        }
        PendingStarter::NewOptions => {
            eval_string(
                page,
                "() => { document.querySelector('.options-regen-form button').click(); return ''; }",
            )
            .await;
        }
    }
}

async fn action_status_text(page: &playwright_rs::Page) -> String {
    eval_string(
        page,
        "() => document.getElementById('action-status').textContent.trim()",
    )
    .await
}

async fn wait_for_action_status(page: &playwright_rs::Page, starter: PendingStarter, shows: &str) {
    let reached = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        action_status_text(page).await == shows
    })
    .await;
    assert!(
        reached,
        "{starter:?}: #action-status must read {shows:?}, it reads {:?}",
        action_status_text(page).await
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.69
async fn check_a_pending_state_ends_when_the_screen_shows_the_answer_of_its_request(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_generation_requests_accepted(true);
    wait_for_screen_current(&page).await;
    hold_screen_loads(&page).await;
    for starter in PENDING_STARTERS {
        eval_string(
            &page,
            "() => { window.__holdScreen = true; window.__screenHeld = []; return ''; }",
        )
        .await;
        start_pending_request(&page, starter).await;

        wait_for_action_status(&page, starter, "Thinking...").await;
        wait_for_held_screen_load(&page).await;
        assert_eq!(
            action_status_text(&page).await,
            "Thinking...",
            "{starter:?}: the screen has not shown the answer, so the action area keeps its own state"
        );

        release_screen_loads(&page).await;
        wait_for_action_status(&page, starter, "").await;
        wait_for_screen_current(&page).await;

        stub.status_handle().set(StubStatus::Idle);
        ask_once(&page).await;
    }
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.70
async fn check_a_pending_state_ends_at_once_when_the_engine_does_not_take_its_request(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_story_writes_refused_as_busy(true);
    wait_for_screen_current(&page).await;
    for starter in STARTERS_BEFORE_THE_ANSWER {
        start_pending_request(&page, starter).await;

        wait_for_error_disclosure(
            &page,
            NOTICE,
            "the request that the engine does not take is reported in the notice",
        )
        .await;
        assert_eq!(
            action_status_text(&page).await,
            "",
            "{starter:?}: the engine did not take the request, so no pending state is left"
        );
    }
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.71
async fn check_a_409_on_the_options_regen_form_shows_exactly_one_refusal_report_in_the_notice(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_story_writes_refused_as_busy(true);
    wait_for_screen_current(&page).await;
    eval_string(
        &page,
        r#"() => {
            window.__reportsWritten = 0;
            new MutationObserver((records) => {
                for (const record of records) {
                    for (const node of record.addedNodes) {
                        if (node.nodeType === 1 && node.matches('.error-disclosure')) {
                            window.__reportsWritten += 1;
                        }
                    }
                }
            }).observe(document.getElementById('notice'), { childList: true, subtree: true });
            return '';
        }"#,
    )
    .await;
    start_pending_request(&page, PendingStarter::NewOptions).await;
    wait_for_error_disclosure(
        &page,
        NOTICE,
        "the refused request is reported in the notice",
    )
    .await;
    wait_for_screen_current(&page).await;

    let (_, line, _) = read_error_disclosure(&page, NOTICE).await;
    assert!(
        line.contains("the Action was not sent"),
        "the server words the refusal, got {line:?}"
    );
    assert_eq!(
        eval_string(&page, "() => String(window.__reportsWritten)").await,
        "1",
        "one refusal is one report"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => String(document.querySelectorAll('#options-dock [data-error-slot], #options-dock .error-disclosure').length)"
        )
        .await,
        "0",
        "the options dock holds no report"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.95
async fn check_a_refused_second_send_keeps_the_pending_state_of_the_first(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_generation_requests_accepted(true);
    wait_for_screen_current(&page).await;
    hold_screen_loads(&page).await;

    start_pending_request(&page, PendingStarter::Retry).await;
    wait_for_action_status(&page, PendingStarter::Retry, "Thinking...").await;
    wait_for_held_screen_load(&page).await;

    stub.save_handle().set_story_writes_refused_as_busy(true);
    start_pending_request(&page, PendingStarter::Retry).await;

    wait_for_error_disclosure(&page, NOTICE, "the refused second Retry reports in #notice").await;
    assert_eq!(
        action_status_text(&page).await,
        "Thinking...",
        "a refused second send must not end the pending state of the accepted first send"
    );
    assert_eq!(
        read_controls(&page).await.3,
        "generating",
        "the action area stays generating until the screen shows the first send"
    );

    release_screen_loads(&page).await;
    wait_for_action_status(&page, PendingStarter::Retry, "").await;
    wait_for_screen_current(&page).await;

    stub.status_handle().set(StubStatus::Idle);
    ask_once(&page).await;
}

async fn read_submit_button_state(page: &playwright_rs::Page) -> (String, String, bool, bool) {
    page.evaluate::<(), (String, String, bool, bool)>(
        r#"(() => {
            const btn = document.getElementById('submit-btn');
            const sendIcon = btn && btn.querySelector('.send-icon-send');
            const continueIcon = btn && btn.querySelector('.send-icon-continue');
            return [
                btn ? (btn.getAttribute('title') || '') : '',
                btn ? (btn.getAttribute('aria-label') || '') : '',
                !!sendIcon && getComputedStyle(sendIcon).display !== 'none',
                !!continueIcon && getComputedStyle(continueIcon).display !== 'none',
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn read_input_focus_and_selection(
    page: &playwright_rs::Page,
) -> (String, bool, usize, usize) {
    page.evaluate::<(), (String, bool, usize, usize)>(
        r#"(() => {
            const input = document.getElementById('command-input');
            return [
                input ? input.value : '',
                !!input && document.activeElement === input,
                input ? (input.selectionStart ?? 0) : 0,
                input ? (input.selectionEnd ?? 0) : 0,
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn select_more_menu_item(page: &playwright_rs::Page, item_selector: &str) {
    page.locator("#more-actions-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(page, "#more-actions-menu", Duration::from_secs(2)).await;
    page.locator(item_selector).await.click(None).await.unwrap();
    wait_until_hidden(page, "#more-actions-menu", Duration::from_secs(2)).await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.103
async fn check_more_actions_menu_entries_and_prefix_actions(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    const CONTINUE_LABEL: &str = "Continue — the narrator writes what happens next (Enter)";
    const SEND_LABEL: &str = "Send your action (Enter)";

    wait_for_screen_current(&page).await;
    wait_until_visible(&page, "#more-actions-btn", Duration::from_secs(5)).await;
    wait_until_visible(&page, "#submit-btn", Duration::from_secs(5)).await;

    let (title, aria_label, send_visible, continue_visible) = read_submit_button_state(&page).await;
    assert_eq!(title, CONTINUE_LABEL);
    assert_eq!(aria_label, CONTINUE_LABEL);
    assert!(
        continue_visible && !send_visible,
        "empty input shows Continue icon and hides Send icon"
    );

    page.locator("#more-actions-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#more-actions-menu", Duration::from_secs(2)).await;

    let menu_info: (Vec<String>, Vec<String>, bool) = page
        .evaluate::<(), (Vec<String>, Vec<String>, bool)>(
            r#"(() => {
                const items = Array.from(document.querySelectorAll('#more-actions-menu [role="menuitem"]'));
                const names = items.map((el) => el.querySelector('.more-menu-name').textContent.trim());
                const cmds = items
                    .map((el) => el.querySelector('.more-menu-cmd'))
                    .filter(Boolean)
                    .map((el) => el.textContent.trim());
                const autoplayHidden = document.getElementById('autoplay-form').hidden;
                return [names, cmds, autoplayHidden];
            })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        menu_info.0,
        vec!["Options", "Impersonate", "Guide", "Autoplay…"],
        "More actions menu lists its four actions in order"
    );
    assert_eq!(
        menu_info.1,
        vec!["/options", "/impersonate", "/guide"],
        "the command-backed menu entries show their slash commands"
    );
    assert!(
        menu_info.2,
        "#autoplay-form starts collapsed inside the menu"
    );

    let actions = stub.action_handle();
    page.locator("#menu-action-options")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_hidden(&page, "#more-actions-menu", Duration::from_secs(2)).await;
    assert_eq!(
        read_input_focus_and_selection(&page).await,
        ("/options ".to_string(), true, 9, 9),
        "Options on empty input inserts /options with a trailing space and focuses at the end"
    );
    let (title, aria_label, send_visible, continue_visible) = read_submit_button_state(&page).await;
    assert_eq!(title, SEND_LABEL);
    assert_eq!(aria_label, SEND_LABEL);
    assert!(
        send_visible && !continue_visible,
        "prefixing /options flips Continue icon to Send icon"
    );
    assert_eq!(
        actions.count(),
        0,
        "clicking Options sends no request immediately"
    );

    page.locator("#command-input")
        .await
        .fill("open the chest", None)
        .await
        .unwrap();
    for (item_selector, expected) in [
        ("#menu-action-options", "/options open the chest"),
        ("#menu-action-impersonate", "/impersonate open the chest"),
        ("#menu-action-guide", "/guide open the chest"),
    ] {
        select_more_menu_item(&page, item_selector).await;
        let expected_len = expected.len();
        assert_eq!(
            read_input_focus_and_selection(&page).await,
            (expected.to_string(), true, expected_len, expected_len),
            "{item_selector} prefixes {expected:?} cleanly and focuses at the end"
        );
    }

    page.locator("#command-input")
        .await
        .fill("/GUIDE", None)
        .await
        .unwrap();
    select_more_menu_item(&page, "#menu-action-impersonate").await;
    assert_eq!(
        read_input_focus_and_selection(&page).await,
        ("/impersonate ".to_string(), true, 13, 13),
        "replacing a bare leading command keeps a single trailing space"
    );

    page.locator("#command-input")
        .await
        .fill("", None)
        .await
        .unwrap();
    let (title, aria_label, send_visible, continue_visible) = read_submit_button_state(&page).await;
    assert_eq!(title, CONTINUE_LABEL);
    assert_eq!(aria_label, CONTINUE_LABEL);
    assert!(
        continue_visible && !send_visible,
        "clearing the input returns to Continue icon and tooltip"
    );

    // Outlast any async htmx submit if a menu click regressed into posting.
    tokio::time::sleep(Duration::from_millis(100)).await;
    assert_eq!(
        actions.count(),
        0,
        "prefix items never post /action/check on click"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.104
async fn check_more_actions_menu_keyboard_and_dismiss(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    wait_until_visible(&page, "#more-actions-btn", Duration::from_secs(5)).await;

    let aria_closed: (String, String) = page
        .evaluate::<(), (String, String)>(
            r#"(() => {
                const btn = document.getElementById('more-actions-btn');
                const menu = document.getElementById('more-actions-menu');
                return [
                    btn.getAttribute('aria-haspopup') || '',
                    btn.getAttribute('aria-expanded') || '',
                ];
            })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(aria_closed.0, "menu");
    assert_eq!(aria_closed.1, "false");

    page.locator("#more-actions-btn")
        .await
        .focus()
        .await
        .unwrap();
    page.keyboard().press("ArrowDown", None).await.unwrap();
    wait_until_visible(&page, "#more-actions-menu", Duration::from_secs(2)).await;
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('more-actions-btn').getAttribute('aria-expanded')"
        )
        .await,
        "true"
    );
    assert!(active_element_is(&page, "#menu-action-options").await);

    page.keyboard().press("ArrowDown", None).await.unwrap();
    assert!(active_element_is(&page, "#menu-action-impersonate").await);

    page.keyboard().press("End", None).await.unwrap();
    assert!(active_element_is(&page, "#menu-action-autoplay").await);

    page.keyboard().press("Home", None).await.unwrap();
    assert!(active_element_is(&page, "#menu-action-options").await);

    page.keyboard().press("ArrowUp", None).await.unwrap();
    assert!(active_element_is(&page, "#menu-action-autoplay").await);

    page.keyboard().press("Enter", None).await.unwrap();
    wait_until_visible(&page, "#autoplay-form", Duration::from_secs(2)).await;
    assert!(
        active_element_is(&page, "#autoplay-cycles").await,
        "pressing Enter on Autoplay… opens the panel and focuses #autoplay-cycles"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('autoplay-cycles').value"
        )
        .await,
        "10"
    );

    page.keyboard().press("ArrowDown", None).await.unwrap();
    page.keyboard().press("ArrowUp", None).await.unwrap();
    page.locator("#autoplay-cycles")
        .await
        .press_sequentially("5", None)
        .await
        .unwrap();
    assert!(
        is_menu_open(&page).await,
        "arrow keys and typing inside #autoplay-cycles keep the menu open"
    );
    assert!(active_element_is(&page, "#autoplay-cycles").await);

    page.keyboard().press("Escape", None).await.unwrap();
    wait_until_hidden(&page, "#more-actions-menu", Duration::from_secs(2)).await;
    assert!(
        active_element_is(&page, "#more-actions-btn").await,
        "Escape closes the menu and returns focus to #more-actions-btn"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('more-actions-btn').getAttribute('aria-expanded')"
        )
        .await,
        "false"
    );

    page.locator("#more-actions-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#more-actions-menu", Duration::from_secs(2)).await;
    page.locator("#story-log").await.click(None).await.unwrap();
    wait_until_hidden(&page, "#more-actions-menu", Duration::from_secs(2)).await;
}

async fn is_menu_open(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        "() => !document.getElementById('more-actions-menu').hidden",
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.105
async fn check_job_replaces_send_with_stop_and_disables_more_actions(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.status_handle().set(StubStatus::Step(Step::Narrating));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (has_submit, has_stop, more_disabled, _) = read_bar_parts(&page).await;
            !has_submit && has_stop && more_disabled
        })
        .await,
        "Stop replaces Send and More actions is disabled while a Job runs at narrator"
    );

    let (stop_icon, stop_title, more_title) = page
        .evaluate::<(), (bool, String, String)>(
            r#"(() => {
                const stop = document.querySelector('#send-control #stop-btn');
                const use = stop && stop.querySelector('use');
                const more = document.getElementById('more-actions-btn');
                return [
                    !!use && use.getAttribute('href') === '#i-square',
                    stop ? (stop.getAttribute('title') || '') : '',
                    more ? (more.getAttribute('title') || '') : '',
                ];
            })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(stop_icon, "Stop uses #i-square in Send's place");
    assert_eq!(stop_title, "Stop the generation");
    assert_eq!(
        more_title,
        "More actions — unavailable while the narrator is writing"
    );

    page.evaluate::<(), ()>(
        "() => document.getElementById('more-actions-btn').click()",
        None,
    )
    .await
    .unwrap();
    assert!(
        !is_menu_open(&page).await,
        "a disabled #more-actions-btn cannot open the menu"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_check_request_shows_send_as_busy_and_leaves_the_input_enabled_until_it_ends,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_action_input_keeps_focus_through_a_send,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_send_while_a_check_request_runs_is_not_sent_twice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_load_during_a_check_request_renders_send_as_the_server_does,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_check_request_never_writes_disabled_on_send,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_action_area_is_in_the_preview_state_while_the_preview_is_open,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_tab_follows_the_visual_order_of_the_action_controls,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_swap_that_throws_leaves_the_command_form_dead_and_the_screen_loading,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_pending_state_ends_when_the_screen_shows_the_answer_of_its_request,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_pending_state_ends_at_once_when_the_engine_does_not_take_its_request,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_409_on_the_options_regen_form_shows_exactly_one_refusal_report_in_the_notice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_refused_second_send_keeps_the_pending_state_of_the_first,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_more_actions_menu_entries_and_prefix_actions,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_more_actions_menu_keyboard_and_dismiss,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_job_replaces_send_with_stop_and_disables_more_actions,
        )
        .await;
}

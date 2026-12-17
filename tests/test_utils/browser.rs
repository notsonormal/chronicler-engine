use std::time::Duration;

use playwright_rs::LaunchOptions;
use playwright_rs::Playwright;

use super::htmx_settle::{await_panel_ready, click_and_settle, install_htmx_settle};
use super::html::{part_of_screen, preset_card_html_slice};
use super::server::{buffer_text, registered_server_logs, tail_lines};
use super::screen::{wait_for_screen_current, WAIT_FOR_SCREEN_INIT_SCRIPT};
use super::stub_server::StubServer;
#[allow(unused_imports)]
pub use super::wait::wait_for_element_children;
use super::wait::{POLL_INTERVAL, wait_for_condition_async, wait_until_visible};
#[allow(unused_imports)]
pub use super::wait::wait_for_status_ready;
use super::wait::wait_for_action_acknowledged;
pub use super::wait::wait_for_story_log;

#[derive(Debug, serde::Deserialize)]
pub struct RecordedRequest {
    pub method: String,
    pub path: String,
    pub body: String,
}

pub async fn start_counting_requests(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        r#"() => {
            window.__requestsSent = 0;
            window.__recordedRequests = [];
            if (window.__requestCounterInstalled) return;
            window.__requestCounterInstalled = true;
            const counts = (url) => !String(url).split('?')[0].endsWith('/changes');
            const encodeBody = (body) => {
                if (body == null) return '';
                if (body instanceof FormData || body instanceof URLSearchParams) {
                    return new URLSearchParams(body).toString();
                }
                return String(body);
            };
            const open = XMLHttpRequest.prototype.open;
            XMLHttpRequest.prototype.open = function (method, url, ...rest) {
                this.__recordedMethod = String(method).toUpperCase();
                this.__recordedUrl = String(url);
                if (counts(url)) window.__requestsSent += 1;
                return open.call(this, method, url, ...rest);
            };
            const xhrSend = XMLHttpRequest.prototype.send;
            XMLHttpRequest.prototype.send = function (body, ...rest) {
                if (this.__recordedUrl && counts(this.__recordedUrl)) {
                    window.__recordedRequests.push({
                        method: this.__recordedMethod || 'GET',
                        path: this.__recordedUrl.split('?')[0],
                        body: encodeBody(body),
                    });
                }
                return xhrSend.call(this, body, ...rest);
            };
            const send = window.fetch;
            window.fetch = function (input, init, ...rest) {
                const url = typeof input === 'string' ? input : input.url;
                if (counts(url)) {
                    window.__requestsSent += 1;
                    const method = (init && init.method)
                        ? String(init.method).toUpperCase()
                        : (typeof input !== 'string' && input.method ? String(input.method).toUpperCase() : 'GET');
                    window.__recordedRequests.push({
                        method,
                        path: String(url).split('?')[0],
                        body: encodeBody(init && init.body),
                    });
                }
                return send.call(this, input, init, ...rest);
            };
        }"#,
        None,
    )
    .await
    .unwrap();
}

pub async fn requests_counted(page: &playwright_rs::Page) -> u64 {
    page.evaluate::<(), u64>("() => window.__requestsSent", None)
        .await
        .unwrap()
}

pub async fn recorded_requests(page: &playwright_rs::Page) -> Vec<RecordedRequest> {
    page.evaluate::<(), Vec<RecordedRequest>>("() => window.__recordedRequests", None)
        .await
        .unwrap()
}

pub async fn goto_with_connection_check(
    page: &playwright_rs::Page,
    port: u16,
) -> Result<(), String> {
    let url = format!("http://127.0.0.1:{port}");

    install_htmx_settle(page).await;

    let _: Option<_> = page.goto(&url, None).await.map_err(|e| {
        let err_str = e.to_string();
        if err_str.contains("ERR_CONNECTION_REFUSED") {
            format!(
                "CONNECTION REFUSED: Server not running on port {port}. \
                 Likely causes: port conflict (another process using port {port}), \
                 server failed to start, or server crashed. \
                 Check whether another process is listening on port {port}",
            )
        } else {
            format!("Navigation failed to {url}: {err_str}")
        }
    })?;
    Ok(())
}

pub async fn launch_chrome() -> (playwright_rs::Playwright, playwright_rs::Browser) {
    let headed = std::env::var("HEADED").map(|v| v == "1").unwrap_or(false);
    let slow_mo = std::env::var("SLOW_MO")
        .ok()
        .and_then(|v| v.parse::<f64>().ok());

    let playwright = Playwright::launch().await.unwrap();
    let mut options = LaunchOptions {
        channel: Some("chrome".to_string()),
        ..Default::default()
    };
    if headed {
        options.headless = Some(false);
        println!("🖥️  Running browser in headed mode (HEADED=1)");
    }
    if let Some(ms) = slow_mo {
        options.slow_mo = Some(ms);
        println!("⏱️  Slowing operations by {ms}ms (SLOW_MO={ms})");
    }
    let browser = playwright
        .chromium()
        .launch_with_options(options)
        .await
        .unwrap();
    (playwright, browser)
}

/// The driver process inherits the test's stdio, so it has to be gone before the
/// test returns: nextest reports a child that outlives it as a leak.
async fn close_chrome(playwright: &playwright_rs::Playwright, browser: &playwright_rs::Browser) {
    let _ = browser.close().await;
    let _ = playwright.shutdown().await;
}

const DEFAULT_VIEWPORT: (u32, u32) = (1280, 720);

pub struct SharedBrowser {
    _playwright: playwright_rs::Playwright,
    browser: playwright_rs::Browser,
}

impl SharedBrowser {
    pub async fn launch() -> Self {
        let (playwright, browser) = launch_chrome().await;
        Self {
            _playwright: playwright,
            browser,
        }
    }

    pub async fn close(&self) {
        close_chrome(&self._playwright, &self.browser).await;
    }

    pub async fn open_full_stack_page(&self, port: u16) -> playwright_rs::Page {
        let page = self.browser.new_page().await.unwrap();
        goto_with_connection_check(&page, port)
            .await
            .expect("Failed to connect to server");
        page
    }

    pub async fn open_page(&self, stub: &StubServer) -> playwright_rs::Page {
        let page = self.browser.new_page().await.unwrap();
        install_htmx_settle(&page).await;
        page.add_init_script(WAIT_FOR_SCREEN_INIT_SCRIPT)
            .await
            .expect("add_init_script for the screen waiter");
        self.show_stub(&page, stub).await;
        page
    }

    pub async fn show_stub(&self, page: &playwright_rs::Page, stub: &StubServer) {
        let url = stub.url();
        page.goto(&url, None)
            .await
            .unwrap_or_else(|e| panic!("navigate to stub at {url}: {e}"));
        wait_for_story_log(page).await;
        wait_for_screen_current(page).await;
    }

    /// A navigation keeps the viewport, emulated media, origin storage and mouse
    /// position; the next stub may take the port and so the same origin, and the
    /// old document's timers would ask the next stub.
    pub async fn reset_page(&self, page: &playwright_rs::Page) -> Result<(), String> {
        page.set_viewport_size(playwright_rs::Viewport {
            width: DEFAULT_VIEWPORT.0,
            height: DEFAULT_VIEWPORT.1,
        })
        .await
        .map_err(|e| format!("reset the viewport: {e}"))?;
        page.emulate_media(Some(
            playwright_rs::EmulateMediaOptions::builder()
                .media(playwright_rs::Media::NoOverride)
                .color_scheme(playwright_rs::ColorScheme::NoOverride)
                .reduced_motion(playwright_rs::ReducedMotion::NoOverride)
                .forced_colors(playwright_rs::ForcedColors::NoOverride)
                .build(),
        ))
        .await
        .map_err(|e| format!("reset the emulated media: {e}"))?;
        page.mouse()
            .move_to(-1, -1, None)
            .await
            .map_err(|e| format!("move the mouse off the page: {e}"))?;
        page.evaluate::<(), ()>(
            "() => { try { sessionStorage.clear(); localStorage.clear(); } catch (_) {} }",
            None,
        )
        .await
        .map_err(|e| format!("clear the stored data: {e}"))?;
        page.goto("about:blank", None)
            .await
            .map_err(|e| format!("leave the old document: {e}"))?;
        Ok(())
    }
}

/// `await_panel_ready` searches the whole recorded list, so the click that
/// starts the load has to come first.
async fn open_tab(page: &playwright_rs::Page, tab: &str, gate_target: &str) {
    page.locator(&format!(r#"[data-tab="{tab}"]"#))
        .await
        .click(None)
        .await
        .unwrap_or_else(|e| panic!("click tab '{tab}' failed: {e}"));
    await_panel_ready(page, gate_target)
        .await
        .expect_settled(tab);
}

pub async fn active_tab(page: &playwright_rs::Page) -> String {
    page.evaluate::<(), String>(
        "() => document.querySelector('.tab.active').dataset.tab",
        None,
    )
    .await
    .unwrap()
}

pub async fn open_worlds_tab(page: &playwright_rs::Page) {
    open_tab(page, "worlds", ".worlds-panel").await;
    wait_for_element_children(page, "#worlds-tab .world-tree", 1).await;
}

pub async fn open_games_tab(page: &playwright_rs::Page) {
    open_tab(page, "games", ".games-panel").await;
    wait_until_visible(page, "#game-new-open", Duration::from_millis(5000)).await;
}

pub async fn open_prompt_presets_tab(page: &playwright_rs::Page) {
    open_tab(page, "prompt-presets", ".prompt-presets-panel").await;
}

pub async fn open_settings_tab(page: &playwright_rs::Page) {
    open_tab(page, "settings", ".settings-panel").await;
    wait_until_visible(page, "#subtab-connections", Duration::from_secs(5)).await;
}

/// Select the World in the tree first so its preview pane offers `Edit World`.
pub async fn open_world_edit(page: &playwright_rs::Page) {
    open_worlds_tab(page).await;
    let world_label = r#"#worlds-tab .world-tree-label:text-is("Test Realm")"#;
    page.locator(world_label)
        .await
        .click(None) // settle-guard-exempt: selecting a tree item refreshes via screen polling.
        .await
        .unwrap();
    wait_until_visible(page, "#world-edit-open-test", Duration::from_millis(5000)).await;
    click_and_settle(page, "#world-edit-open-test", "#edit-dialog-body").await;
    wait_until_visible(
        page,
        r#"#edit-dialog select[name="narrator_mode"]"#,
        Duration::from_millis(5000),
    )
    .await;
}

/// Cards carry no `data-id`, so `card_selector` is the caller's stable anchor,
/// e.g. `.preset-card:has(.card-title:text-is("My Preset"))`.
pub async fn open_preset_editor(page: &playwright_rs::Page, card_selector: &str) {
    let edit_selector = format!("{card_selector} button:has-text('Edit')");
    click_and_settle(page, &edit_selector, "#edit-dialog-body").await;
    wait_until_visible(page, "#edit-dialog .edit-form", Duration::from_millis(5000)).await;
}

/// An empty answer fires no htmx settle, so the "Saved" line on `#flag_id` is
/// the observable end of the save.
pub async fn select_option_and_await_saved(
    page: &playwright_rs::Page,
    selector: &str,
    value: &str,
    flag_id: &str,
) {
    page.locator(selector)
        .await
        .select_option(value, None)
        .await
        .unwrap_or_else(|e| panic!("select_option('{selector}' -> '{value}') failed: {e}"));
    let script = format!(
        "() => {{ const flag = document.getElementById('{flag_id}'); return getComputedStyle(flag, '::before').content === '\"Saved\"'; }}"
    );
    let saved = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>(&script, None)
            .await
            .unwrap_or(false)
    })
    .await;
    assert!(
        saved,
        "select_option('{selector}' -> '{value}'): #{flag_id} never showed the text Saved"
    );
}

/// For Cancel or an empty-response submit, which close the dialog without an htmx settle.
pub async fn click_and_close_dialog(page: &playwright_rs::Page, selector: &str) {
    page.locator(selector)
        .await
        .click(None)
        .await
        .unwrap_or_else(|e| panic!("click('{selector}') failed: {e}"));
    let closed = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>("() => !document.getElementById('edit-dialog').open", None)
            .await
            .unwrap_or(false)
    })
    .await;
    assert!(closed, "click('{selector}') never closed the edit dialog");
}

pub async fn game_settings_save_state(page: &playwright_rs::Page) -> (bool, String) {
    let state = page
        .evaluate::<(), Option<(bool, String)>>(
            r#"() => {
                const save = document.querySelector('#edit-dialog .game-settings-form form button[type=submit]');
                if (!save) return null;
                const reason = document.getElementById('game-settings-held');
                const shown = !!reason && reason.getClientRects().length > 0;
                return [save.disabled, shown ? reason.textContent.trim() : ''];
            }"#,
            None,
        )
        .await
        .unwrap();
    state.expect("the open dialog shows the Game settings form with its Save")
}

pub async fn seed_system_preset(port: u16, name: &str, instructions: &str) {
    let client = reqwest::Client::new();
    let form = [
        ("preset_type", "system"),
        ("name", name),
        ("instructions", instructions),
        // Both mode flags absent would fall back to `default_allowed_modes()`
        // (Novel + IF) and render both activation buttons before the guard's
        // edit, making its post-save assertion vacuous.
        ("allowed_mode_novel", "true"),
    ];
    let response = client
        .post(format!("http://127.0.0.1:{port}/prompt-presets"))
        .form(&form)
        .send()
        .await
        .unwrap_or_else(|e| panic!("seed_system_preset('{name}') request failed: {e}"));
    let status = response.status();
    let body = response.text().await.unwrap_or_default();
    assert!(
        status.is_success(),
        "seed_system_preset('{name}') returned {status}: {body}"
    );
    assert!(
        body.is_empty(),
        "seed_system_preset('{name}') must answer nothing: {body}"
    );
    let panel = client
        .get(format!(
            "http://127.0.0.1:{port}/screen?parts=prompt-presets"
        ))
        .send()
        .await
        .unwrap_or_else(|e| panic!("load the preset panel after seeding '{name}': {e}"))
        .text()
        .await
        .unwrap_or_default();
    let panel = part_of_screen(&panel, "prompt-presets").unwrap_or_else(|| {
        panic!("load the preset panel after seeding '{name}' gave no part: {panel}")
    });
    assert!(
        preset_card_rendered(panel, name),
        "seed_system_preset('{name}') found no card for the new preset in the panel: {panel}"
    );
}

fn preset_card_rendered(body: &str, name: &str) -> bool {
    let title_anchor = format!(r#"<span class="card-title">{name}</span>"#);
    preset_card_html_slice(body, &title_anchor).is_some_and(|card| {
        card.contains(r#"hx-post="/prompt-presets/"#) && card.contains("/duplicate")
    })
}

pub fn preset_card_selector(name: &str) -> String {
    format!(r#".preset-card:has(.card-title:text-is("{name}"))"#)
}

pub async fn fill_command_input(page: &playwright_rs::Page, command: &str) {
    let command = command.to_string();
    let _: Result<(), _> = page
        .evaluate::<String, ()>(
            r#"
            (command) => {
                const input = document.querySelector('#command-form input[name="command"]');
                if (input) {
                    input.value = command;
                }
            }
            "#,
            Some(&command),
        )
        .await;
}

async fn wait_for_send_button(page: &playwright_rs::Page) {
    let shown = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>("() => !!document.getElementById('submit-btn')", None)
            .await
            .unwrap_or(false)
    })
    .await;
    assert!(shown, "the screen load shows the Send button within 5s");
}

pub async fn send_action(page: &playwright_rs::Page, text: &str) {
    wait_for_send_button(page).await;
    fill_command_input(page, text).await;
    let _: Result<(), _> = page
        .evaluate::<(), ()>(
            r#"
            () => {
                const btn = document.querySelector('#submit-btn');
                if (btn) {
                    btn.click();
                }
            }
            "#,
            None,
        )
        .await;

    // The action area consumes the input of a command the engine took; without
    // this wait, a following `wait_for_status_ready` can return on the stale
    // pre-action "Ready".
    wait_for_action_acknowledged(page).await;

    dismiss_text_check_if_present(page).await;
}

pub async fn dismiss_text_check_if_present(page: &playwright_rs::Page) {
    let locator = page.locator(".text-check-preview .btn-original").await;
    if let Ok(true) = locator.is_visible().await {
        eprintln!("⚠️  Text check dialog detected — clicking 'Send Original'");
        let _ = locator.click(None).await;
        let _ = locator
            .wait_for(Some(playwright_rs::WaitForOptions {
                state: Some(playwright_rs::WaitForState::Hidden),
                timeout: Some(5000.0),
            }))
            .await;
    }
}

pub async fn count_log_entries(page: &playwright_rs::Page) -> usize {
    page.query_selector_all("#story-log .log-entry")
        .await
        .unwrap_or_default()
        .len()
}

pub async fn read_error_disclosure(
    page: &playwright_rs::Page,
    selector: &str,
) -> (bool, String, String) {
    page.evaluate::<String, (bool, String, String)>(
        r#"(selector) => {
            const container = document.querySelector(selector);
            if (!container) return [false, '', ''];
            const message = container.querySelector('.error-disclosure-message');
            const raw = container.querySelector('.error-detail-raw');
            return [
                !container.hidden && !!message,
                message ? message.textContent.trim() : '',
                raw ? raw.textContent.trim() : '',
            ];
        }"#,
        Some(&selector.to_string()),
    )
    .await
    .unwrap()
}

pub async fn wait_for_error_disclosure(page: &playwright_rs::Page, selector: &str, shows: &str) {
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            read_error_disclosure(page, selector).await.0
        })
        .await,
        "{shows}"
    );
}

pub async fn error_details_open(page: &playwright_rs::Page, selector: &str) -> bool {
    page.evaluate::<String, bool>(
        r#"(selector) => {
            const container = document.querySelector(selector);
            if (!container) return false;
            const popover = container.querySelector('.error-detail-popover');
            return !!popover && !popover.hidden;
        }"#,
        Some(&selector.to_string()),
    )
    .await
    .unwrap()
}

pub async fn capture_failure_state(page: &playwright_rs::Page, test_name: &str) {
    let timestamp = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap_or_default()
        .as_secs();
    let safe_name = test_name.replace(|c: char| !c.is_alphanumeric() && c != '_', "_");

    let screenshots_dir = std::path::PathBuf::from("tmp/screenshots");
    let diagnostics_dir = std::path::PathBuf::from("tmp/test_diagnostics");
    let _ = std::fs::create_dir_all(&screenshots_dir);
    let _ = std::fs::create_dir_all(&diagnostics_dir);

    let screenshot_path = screenshots_dir.join(format!("{timestamp}_{safe_name}.png"));
    match page.screenshot_to_file(&screenshot_path, None).await {
        Ok(_) => println!("📸 Screenshot saved: {}", screenshot_path.display()),
        Err(e) => println!("⚠️  Failed to capture screenshot: {e}"),
    }

    let html_path = diagnostics_dir.join(format!("{safe_name}.html"));
    match page.content().await {
        Ok(html) => {
            if let Err(e) = std::fs::write(&html_path, html) {
                println!("⚠️  Failed to write DOM dump: {e}");
            } else {
                println!("📄 DOM dump saved: {}", html_path.display());
            }
        }
        Err(e) => println!("⚠️  Failed to get page content: {e}"),
    }

    let logs = registered_server_logs();
    if logs.is_empty() {
        println!("⚠️  No engine logs registered (server already dropped?)");
    }
    for (port, buffers) in logs {
        for (label, buffer) in [("stdout", &buffers.stdout), ("stderr", &buffers.stderr)] {
            let text = buffer_text(buffer);
            let log_path = diagnostics_dir.join(format!("{safe_name}_{port}_{label}.log"));
            if let Err(e) = std::fs::write(&log_path, &text) {
                println!("⚠️  Failed to write engine {label} dump: {e}");
            } else {
                println!(
                    "🧾 Engine {label} (port {port}) saved: {}",
                    log_path.display()
                );
            }
            let tail = tail_lines(&text, 30);
            if !tail.is_empty() {
                eprintln!("--- engine {label} tail (port {port}) ---\n{tail}");
            }
        }
    }
}

pub async fn status_display_text(page: &playwright_rs::Page) -> String {
    page.locator("#status-display")
        .await
        .inner_text()
        .await
        .unwrap_or_default()
        .trim()
        .to_string()
}

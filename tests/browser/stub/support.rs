use std::time::Duration;

use super::*;

/// The page is reset between checks, because the next stub may reuse the port of the last.
/// A runner dropped without `finish` panics: the failures of its checks would go unreported.
pub(super) struct StubRunner {
    browser: SharedBrowser,
    shared_page: Option<playwright_rs::Page>,
    reports: CheckReports,
}

#[derive(Clone, Copy, PartialEq)]
enum PageUse {
    Shared,
    /// For a check that adds a page-level listener or route: a navigation does not
    /// remove those.
    Own,
}

impl StubRunner {
    pub(super) async fn launch() -> Self {
        Self {
            browser: SharedBrowser::launch().await,
            shared_page: None,
            reports: CheckReports::new("Stub"),
        }
    }

    pub(super) async fn run<Fut>(
        &mut self,
        outcome: StubActionOutcome,
        check: impl FnOnce(playwright_rs::Page, StubServer) -> Fut,
    ) where
        Fut: std::future::Future<Output = ()>,
    {
        self.run_checked(PageUse::Shared, true, outcome, check)
            .await;
    }

    /// The check's dialog listener is page-level, and a navigation does not remove it.
    pub(super) async fn run_accepting_delete_confirmation<Fut>(
        &mut self,
        outcome: StubActionOutcome,
        check: impl FnOnce(playwright_rs::Page, StubServer) -> Fut,
    ) where
        Fut: std::future::Future<Output = ()>,
    {
        self.run_checked(PageUse::Own, true, outcome, check).await;
    }

    pub(super) async fn run_accepting_delete_confirmation_without_convergence<Fut>(
        &mut self,
        outcome: StubActionOutcome,
        check: impl FnOnce(playwright_rs::Page, StubServer) -> Fut,
    ) where
        Fut: std::future::Future<Output = ()>,
    {
        self.run_checked(PageUse::Own, false, outcome, check).await;
    }

    pub(super) async fn run_without_convergence<Fut>(
        &mut self,
        outcome: StubActionOutcome,
        check: impl FnOnce(playwright_rs::Page, StubServer) -> Fut,
    ) where
        Fut: std::future::Future<Output = ()>,
    {
        self.run_checked(PageUse::Shared, false, outcome, check)
            .await;
    }

    async fn run_checked<Fut>(
        &mut self,
        page_use: PageUse,
        converges: bool,
        outcome: StubActionOutcome,
        check: impl FnOnce(playwright_rs::Page, StubServer) -> Fut,
    ) where
        Fut: std::future::Future<Output = ()>,
    {
        let name = check_name(&check);
        let mut stub = None;
        let mut used_page = None;
        let Self {
            browser,
            shared_page,
            reports,
        } = self;
        let passed = reports
            .record(name, async {
                let stub = stub.insert(StubServer::start(outcome).await);
                let page = page_for(browser, shared_page, page_use, stub).await;
                let page = used_page.insert(page).clone();
                check(page.clone(), stub.lent()).await;
                if converges {
                    assert_screen_converged(&page).await;
                }
            })
            .await;
        if let Some(page) = used_page {
            self.keep_or_close(page, page_use, passed).await;
        }
    }

    async fn keep_or_close(&mut self, page: playwright_rs::Page, page_use: PageUse, passed: bool) {
        if page_use == PageUse::Shared && passed {
            match self.browser.reset_page(&page).await {
                Ok(()) => {
                    self.shared_page = Some(page);
                    return;
                }
                Err(why) => eprintln!("the shared page is not reusable ({why}); opening a new one"),
            }
        }
        let _ = page.close().await;
    }

    /// Closes the browser before the panic, so no driver process outlives the test.
    pub(super) async fn finish(self) {
        self.reports.finish(self.browser.close()).await;
    }
}

async fn page_for(
    browser: &SharedBrowser,
    shared_page: &mut Option<playwright_rs::Page>,
    page_use: PageUse,
    stub: &StubServer,
) -> playwright_rs::Page {
    let reusable = match page_use {
        PageUse::Shared => shared_page.take(),
        PageUse::Own => None,
    };
    match reusable {
        Some(page) => {
            browser.show_stub(&page, stub).await;
            page
        }
        None => browser.open_page(stub).await,
    }
}

pub(super) async fn eval_string(page: &playwright_rs::Page, script: &str) -> String {
    page.evaluate::<(), String>(script, None)
        .await
        .unwrap_or_else(|e| panic!("evaluate failed: {e}\n{script}"))
}

pub(super) async fn open_section(page: &playwright_rs::Page, tab: &str, part: &str) {
    page.locator(&format!(r#"[data-tab="{tab}"]"#))
        .await
        .click(None)
        .await
        .unwrap_or_else(|e| panic!("click tab '{tab}' failed: {e}"));
    wait_for_screen_current(page).await;
    await_panel_ready(page, part).await.expect_settled(tab);
}

pub(super) async fn open_settings(page: &playwright_rs::Page) {
    page.locator(r#"[data-tab="settings"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(page, "#subtab-connections", Duration::from_secs(5)).await;
}

pub(super) async fn dialog_is_open(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        "() => { const d = document.getElementById('edit-dialog'); return !!d && d.open && d.matches(':modal'); }",
        None,
    )
    .await
    .unwrap_or(false)
}

pub(super) async fn dialog_body_is_empty(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        "() => { const b = document.getElementById('edit-dialog-body'); return !!b && b.childElementCount === 0 && b.textContent.trim() === ''; }",
        None,
    )
    .await
    .unwrap_or(false)
}

/// The `close` event comes after the dialog stops being open, and it is the event
/// that empties the body, so closed means both.
pub(super) async fn wait_until_dialog_closed(page: &playwright_rs::Page, why: &str) {
    let closed = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        !dialog_is_open(page).await && dialog_body_is_empty(page).await
    })
    .await;
    assert!(closed, "{why}");
}

pub(super) async fn ask_once_without_waiting(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        "() => { document.dispatchEvent(new Event('visibilitychange')); }",
        None,
    )
    .await
    .unwrap();
}

pub(super) async fn start_current(page: &playwright_rs::Page) {
    stop_page_timer(page).await;
}

pub(super) async fn hold_screen_loads(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        r#"() => {
            const realFetch = window.fetch;
            window.__holdScreen = true;
            window.__screenHeld = [];
            window.fetch = function (url, init) {
                if (window.__holdScreen && String(url).startsWith('/screen')) {
                    return new Promise((resolve) => {
                        window.__screenHeld.push(() => resolve(realFetch.call(window, url, init)));
                    });
                }
                return realFetch.apply(this, arguments);
            };
            window.__releaseScreen = () => {
                window.__holdScreen = false;
                window.__screenHeld.splice(0).forEach((resume) => resume());
            };
        }"#,
        None,
    )
    .await
    .unwrap();
}

pub(super) async fn record_requests_to(page: &playwright_rs::Page, prefix: &str) {
    page.evaluate::<String, ()>(
        r#"(prefix) => {
            window.__recordedRequests = [];
            const open = XMLHttpRequest.prototype.open;
            XMLHttpRequest.prototype.open = function (method, url) {
                if (String(url).startsWith(prefix)) {
                    window.__recordedRequests.push(method + ' ' + url);
                }
                return open.apply(this, arguments);
            };
        }"#,
        Some(&prefix.to_string()),
    )
    .await
    .unwrap();
}

pub(super) async fn recorded_requests(page: &playwright_rs::Page) -> Vec<String> {
    page.evaluate::<(), Vec<String>>("() => window.__recordedRequests", None)
        .await
        .unwrap()
}

pub(super) async fn wait_for_held_screen_load(page: &playwright_rs::Page) {
    let held = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>("() => window.__screenHeld.length > 0", None)
            .await
            .unwrap_or(false)
    })
    .await;
    assert!(held, "a screen load must be held in the page");
}

pub(super) async fn release_screen_loads(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>("() => window.__releaseScreen()", None)
        .await
        .unwrap();
}

pub(super) async fn hold_requests_ending_with(page: &playwright_rs::Page, suffix: &str) {
    page.evaluate::<String, ()>(
        r#"(suffix) => {
            const open = XMLHttpRequest.prototype.open;
            const send = XMLHttpRequest.prototype.send;
            const held = [];
            window.heldRequestsAnswered = 0;
            window.heldRequestsSeen = 0;
            XMLHttpRequest.prototype.open = function (method, url) {
                this.heldUrl = String(url);
                return open.apply(this, arguments);
            };
            XMLHttpRequest.prototype.send = function (body) {
                if (this.heldUrl.endsWith(suffix)) {
                    window.heldRequestsSeen += 1;
                    this.addEventListener('loadend', () => { window.heldRequestsAnswered += 1; });
                    held.push(() => send.call(this, body));
                    return;
                }
                return send.call(this, body);
            };
            window.releaseHeldRequests = () => held.splice(0).forEach((resume) => resume());
        }"#,
        Some(&suffix.to_string()),
    )
    .await
    .unwrap();
}

pub(super) async fn release_held_requests_and_wait_for_answers(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        "() => { window.expectedHeldAnswers = window.heldRequestsAnswered + 1; window.releaseHeldRequests(); }",
        None,
    )
    .await
    .unwrap();
    let answered = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>(
            "() => window.heldRequestsAnswered >= window.expectedHeldAnswers",
            None,
        )
        .await
        .unwrap_or(false)
    })
    .await;
    assert!(
        answered,
        "the held request must be answered after its release"
    );
}

pub(super) async fn wait_until_focused(
    page: &playwright_rs::Page,
    selector: &str,
    timeout: Duration,
) -> bool {
    wait_for_condition_async(timeout, POLL_INTERVAL, || async {
        active_element_is(page, selector).await
    })
    .await
}

pub(super) async fn wait_until_focus_within(
    page: &playwright_rs::Page,
    selector: &str,
    timeout: Duration,
) -> bool {
    wait_for_condition_async(timeout, POLL_INTERVAL, || async {
        page.evaluate::<String, bool>(
            r#"(selector) => {
                const el = document.querySelector(selector);
                return !!el && el.contains(document.activeElement);
            }"#,
            Some(&selector.to_string()),
        )
        .await
        .unwrap()
    })
    .await
}

pub(super) async fn active_element_is(page: &playwright_rs::Page, selector: &str) -> bool {
    page.evaluate::<String, bool>(
        r#"(selector) => {
            const el = document.querySelector(selector);
            return !!el && document.activeElement === el;
        }"#,
        Some(&selector.to_string()),
    )
    .await
    .unwrap()
}

pub(super) async fn wait_for_count(
    page: &playwright_rs::Page,
    selector: &str,
    expected: usize,
) -> bool {
    wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async move {
        page.query_selector_all(selector)
            .await
            .expect("count the elements the selector names")
            .len()
            == expected
    })
    .await
}

pub(super) async fn accept_delete_confirmation(page: &playwright_rs::Page) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();
}

pub(super) async fn read_command_input(page: &playwright_rs::Page) -> String {
    page.evaluate::<(), String>(
        r#"() => {
            const input = document.querySelector('#command-form input[name="command"]');
            return input ? input.value : '';
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(super) async fn read_banner(page: &playwright_rs::Page) -> (bool, String, String) {
    page.evaluate::<(), (bool, String, String)>(
        r#"() => {
            const banner = document.getElementById('failure-banner');
            if (!banner) return [false, '', ''];
            return [
                !banner.hidden,
                banner.getAttribute('role') || '',
                banner.textContent.trim(),
            ];
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(super) async fn story_load_count(page: &playwright_rs::Page) -> f64 {
    page.evaluate::<(), f64>("(() => window.__storyLoads || 0)()", None)
        .await
        .unwrap_or(0.0)
}

pub(super) async fn install_story_load_counter(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        r#"(() => {
            window.__storyLoads = 0;
            document.addEventListener('screen:loaded', (evt) => {
                if (evt.detail.parts.includes('story-log')) window.__storyLoads += 1;
            });
        })()"#,
        None,
    )
    .await
    .unwrap();
}

pub(super) const NOTICE: &str = "#notice";

pub(super) const CANCEL_DIALOG: &str = r#"async () => {
    const dialog = document.getElementById('edit-dialog');
    if (!dialog.open) return 'the dialog is not open';
    const closed = new Promise((resolve) =>
        dialog.addEventListener('close', resolve, { once: true }));
    dialog.querySelector('[data-close-dialog]').click();
    await closed;
    await window.__waitForScreen();
    if (dialog.open) return 'the dialog is still open';
    return document.getElementById('edit-dialog-body').children.length === 0
        ? '' : 'the dialog body still holds the form';
}"#;

pub(super) async fn assert_busy_refusal(page: &playwright_rs::Page, slot: &str, shows: &str) {
    wait_for_error_disclosure(page, slot, shows).await;
    let (_, line, detail) = read_error_disclosure(page, slot).await;
    assert!(
        line.contains("busy"),
        "the line names the busy Game, got {line:?}"
    );
    assert!(
        detail.ends_with("Still thinking..."),
        "the details carry the engine's answer, got {detail:?}"
    );
    if slot == NOTICE {
        assert_eq!(
            detail, "Still thinking...",
            "the notice's Details hold only the line after the sentence"
        );
    }
}

pub(super) async fn submit_intercepted_command(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        r#"(() => {
            const input = document.querySelector('#command-form input[name="command"]');
            input.value = 'look at the casle';
            document.querySelector('#submit-btn').click();
        })()"#,
        None,
    )
    .await
    .unwrap();

    wait_until_visible(page, ".text-check-preview", Duration::from_secs(5)).await;
}

/// htmx settles a swap 20 ms after it lands and moves focus into a new editor then,
/// so an editor check waits for that settle.
macro_rules! after_settle {
    () => {
        r#"const afterSettle = (action) => new Promise((resolve) => {
        document.body.addEventListener('htmx:afterSettle', function once(evt) {
                        document.body.removeEventListener('htmx:afterSettle', once);
            resolve();
        });
        action();
    });"#
    };
}

pub(super) use after_settle;

pub(super) async fn measure_action_area(page: &playwright_rs::Page) -> (f64, f64) {
    page.evaluate::<(), (f64, f64)>(
        r#"() => {
            const input = document.getElementById('command-input');
            const area = document.getElementById('action-area');
            return [
                input ? input.getBoundingClientRect().width : 0,
                area ? area.getBoundingClientRect().height : 0,
            ];
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(super) async fn wait_for_viewport_width(page: &playwright_rs::Page, width: u32) {
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            (read_viewport_width(page).await - f64::from(width)).abs() < 1.0
        })
        .await,
        "the viewport should reflow to {width}px before the check measures"
    );
}

async fn read_viewport_width(page: &playwright_rs::Page) -> f64 {
    page.evaluate::<(), f64>("() => window.innerWidth", None)
        .await
        .unwrap_or_default()
}

pub(super) async fn open_autoplay_menu(page: &playwright_rs::Page) {
    wait_until_visible(page, "#more-actions-btn", Duration::from_secs(5)).await;
    page.locator("#more-actions-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(page, "#menu-action-autoplay", Duration::from_secs(2)).await;
    page.locator("#menu-action-autoplay")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(page, "#autoplay-btn", Duration::from_secs(2)).await;
}

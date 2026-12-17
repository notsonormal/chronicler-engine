use std::time::Duration;

use serde::Deserialize;

use super::*;

pub(crate) const LAST_REWRITE_CONTROL: &str = "#story-log .rewrite-btn";

pub(crate) async fn wait_for_within<Fut>(
    timeout: Duration,
    description: &str,
    condition: impl Fn() -> Fut,
) where
    Fut: std::future::Future<Output = bool>,
{
    assert!(
        wait_for_condition_async(timeout, POLL_INTERVAL, condition).await,
        "timed out waiting for: {description}"
    );
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct RewriteEntry {
    pub(crate) request: String,
    pub(crate) draft: Option<String>,
    pub(crate) pending: Option<String>,
    pub(crate) failed: Option<String>,
    pub(crate) counter: Option<String>,
    pub(crate) used: bool,
    pub(crate) offers_use: bool,
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct PanelView {
    pub(crate) open: bool,
    pub(crate) message: String,
    pub(crate) current: Option<String>,
    pub(crate) gone: Option<String>,
    pub(crate) part_children: u32,
    pub(crate) entries: Vec<RewriteEntry>,
    pub(crate) request: String,
    pub(crate) form_shown: bool,
    pub(crate) request_read_only: bool,
    pub(crate) request_disabled: bool,
    pub(crate) send_disabled: bool,
    pub(crate) sidebar_shown: bool,
}

impl PanelView {
    pub(crate) fn chat(&self) -> Vec<(String, Option<String>)> {
        self.entries
            .iter()
            .map(|entry| (entry.request.clone(), entry.draft.clone()))
            .collect()
    }

    pub(crate) fn last_entry(&self) -> &RewriteEntry {
        self.entries.last().expect("the panel shows a request")
    }
}

pub(crate) async fn rewrite_panel(page: &playwright_rs::Page) -> PanelView {
    page.evaluate::<(), PanelView>(
        r#"() => {
            const shown = (element) => !!element && element.getClientRects().length > 0;
            const text = (element) => (element ? element.textContent.trim() : null);
            const panel = document.getElementById('rewrite-panel');
            const part = panel.querySelector('[data-part="rewrite-panel"]');
            const request = document.getElementById('rewrite-request');
            return {
                open: shown(panel),
                message: part.dataset.rewriteMessage || '',
                current: text(part.querySelector('.rewrite-current')),
                gone: text(part.querySelector('.rewrite-gone')),
                part_children: part.children.length,
                entries: Array.from(part.querySelectorAll('.rewrite-turn')).map((item) => {
                    const draft = item.querySelector('.rewrite-draft');
                    const failed = item.querySelector('.rewrite-failed');
                    return {
                        request: text(item.querySelector('.rewrite-request')),
                        draft: draft ? text(draft.querySelector('.rewrite-draft-text')) : null,
                        pending: text(item.querySelector('.rewrite-pending')),
                        failed: failed ? failed.firstChild.textContent.trim() : null,
                        counter: text(item.querySelector('.rewrite-draft-counter')),
                        used: !!draft && draft.classList.contains('rewrite-used'),
                        offers_use: !!item.querySelector('.rewrite-use'),
                    };
                }),
                request: request.value,
                form_shown: shown(document.getElementById('rewrite-form')),
                request_read_only: request.readOnly,
                request_disabled: request.getAttribute('aria-disabled') === 'true',
                send_disabled:
                    document.getElementById('rewrite-send').getAttribute('aria-disabled') === 'true',
                sidebar_shown: shown(document.querySelector('.visual-sidebar')),
            };
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(crate) async fn refusal_line(page: &playwright_rs::Page) -> String {
    let (shown, line, _) = read_error_disclosure(page, "#rewrite-panel .rewrite-refusal").await;
    if shown { line } else { String::new() }
}

pub(crate) async fn sidebar_shows_the_pictures(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        r#"() => {
            const shown = (element) => !!element && element.getClientRects().length > 0;
            const sidebar = document.querySelector('.visual-sidebar');
            return shown(sidebar)
                && shown(sidebar.querySelector('.location-image img'))
                && Array.from(sidebar.querySelectorAll('.character-portrait img')).some(shown);
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(crate) async fn send_rewrite_request(page: &playwright_rs::Page, request: &str) {
    let field = page.locator("#rewrite-request").await;
    field.fill(request, None).await.unwrap();
    field.press("Enter", None).await.unwrap();
}

pub(crate) async fn ask_for_rewrite_draft(
    page: &playwright_rs::Page,
    timeout: Duration,
    request: &str,
) {
    let requests = rewrite_panel(page).await.entries.len();
    send_rewrite_request(page, request).await;
    wait_for_within(
        timeout,
        &format!("a Draft under the request {request:?}"),
        || async {
            let view = rewrite_panel(page).await;
            view.entries.len() == requests + 1
                && view.entries.last().is_some_and(|entry| {
                    entry.request == request && entry.draft.is_some() && entry.pending.is_none()
                })
        },
    )
    .await;
}

pub(crate) async fn close_rewrite_panel(page: &playwright_rs::Page, timeout: Duration) {
    page.locator("#rewrite-panel .rewrite-close")
        .await
        .click(None) // settle-guard-exempt: the close control sends no request.
        .await
        .unwrap();
    wait_for_within(timeout, "the panel closes", || async {
        !rewrite_panel(page).await.open
    })
    .await;
}

/// Each check starts its own engine because Settings, Connections, role health, and
/// Autoplay runs are engine-wide.
pub(super) struct FullStackRunner {
    browser: SharedBrowser,
    reports: CheckReports,
}

impl FullStackRunner {
    pub(super) async fn launch() -> Self {
        Self {
            browser: SharedBrowser::launch().await,
            reports: CheckReports::new("Full-stack"),
        }
    }

    pub(super) async fn run<Fut>(&mut self, check: impl FnOnce(playwright_rs::Page, u16) -> Fut)
    where
        Fut: std::future::Future<Output = ()>,
    {
        let name = check_name(&check);
        let browser = &self.browser;
        let mut used_page = None;
        let failure_target = PreservedServerLogs::new(&name);
        let server_target = failure_target.clone();
        let passed = self
            .reports
            .record(name, async {
                let port = get_config_port(CONFIG_PATH).expect("Failed to get config port");
                let mut server = TestServer::new_with_mock_preserving_logs(
                    port,
                    TEST_WORLD,
                    TEST_PERSONA,
                    server_target,
                )
                .await;
                let page = used_page
                    .insert(browser.open_full_stack_page(port).await)
                    .clone();
                check(page.clone(), port).await;
                assert_screen_converged(&page).await;
                server.disarm_failure_log_preservation();
            })
            .await;
        if !passed {
            self.reports
                .attach_failure_notes(failure_target.preserved_notes());
        }
        if let Some(page) = used_page {
            let _ = page.close().await;
        }
    }

    pub(super) async fn finish(self) {
        self.reports.finish(self.browser.close()).await;
    }
}

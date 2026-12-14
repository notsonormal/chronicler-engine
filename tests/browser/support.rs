use std::panic::AssertUnwindSafe;
use std::time::Instant;

use futures_util::future::FutureExt;

use super::*;

/// Each check gets its own engine server and its own page, so one check's server
/// state cannot reach the next. The browser launch is paid once per runner instead
/// of once per check. Nothing of an engine is shared: Settings, Connections, role
/// health and Autoplay runs are engine-wide.
///
/// A runner that is dropped without `finish` panics, because the failures of its
/// checks would then go unreported.
pub(super) struct FullStackRunner {
    browser: SharedBrowser,
    reports: CheckReports,
    finished: bool,
}

impl FullStackRunner {
    pub(super) async fn launch() -> Self {
        Self {
            browser: SharedBrowser::launch().await,
            reports: CheckReports::new("Full-stack"),
            finished: false,
        }
    }

    /// After the check, the page must converge: each visible part equals a fresh
    /// `GET /screen` of that part.
    pub(super) async fn run<Fut>(&mut self, check: impl FnOnce(playwright_rs::Page, u16) -> Fut)
    where
        Fut: std::future::Future<Output = ()>,
    {
        let name = check_name(&check);
        let start = Instant::now();
        let browser = &self.browser;
        let result = AssertUnwindSafe(async {
            let port = get_config_port(CONFIG_PATH).expect("Failed to get config port");
            let _server = TestServer::new_with_mock(port, TEST_WORLD, TEST_PERSONA).await;
            let page = browser.open_full_stack_page(port).await;
            check(page.clone(), port).await;
            assert_screen_converged(&page).await;
            let _ = page.close().await;
        })
        .catch_unwind()
        .await;
        self.reports.push(name, start.elapsed(), result.is_ok());
    }

    /// The browser is closed before the panic so no driver process outlives the
    /// test.
    pub(super) async fn finish(mut self) {
        self.finished = true;
        let failure = self.reports.summarize();
        self.browser.close().await;
        if let Some(failure) = failure {
            panic!("{failure}");
        }
    }
}

impl Drop for FullStackRunner {
    fn drop(&mut self) {
        if !self.finished && !std::thread::panicking() {
            panic!(
                "a FullStackRunner was dropped without `finish`, so no failed check was reported"
            );
        }
    }
}

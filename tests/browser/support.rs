use super::*;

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

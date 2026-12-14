use std::future::Future;
use std::panic::AssertUnwindSafe;
use std::time::{Duration, Instant};

use futures_util::future::FutureExt;

struct CheckReport {
    name: String,
    duration: Duration,
    passed: bool,
}

/// Deferred failures, so a later check still runs and each failed check is reported
/// by its own name.
pub struct CheckReports {
    tier: &'static str,
    reports: Vec<CheckReport>,
    summarized: bool,
}

impl CheckReports {
    pub fn new(tier: &'static str) -> Self {
        Self {
            tier,
            reports: Vec::new(),
            summarized: false,
        }
    }

    /// Runs `check`, keeps its panic as a failed report and returns whether it
    /// passed. The caller releases what the check used (its page) afterwards.
    pub async fn record(&mut self, name: String, check: impl Future<Output = ()>) -> bool {
        let start = Instant::now();
        let passed = AssertUnwindSafe(check).catch_unwind().await.is_ok();
        self.reports.push(CheckReport {
            name,
            duration: start.elapsed(),
            passed,
        });
        passed
    }

    /// Prints the reports, runs `shutdown`, and only then panics on a failed check,
    /// so nothing that `shutdown` closes outlives the test.
    pub async fn finish(mut self, shutdown: impl Future<Output = ()>) {
        let failure = self.summarize();
        shutdown.await;
        if let Some(failure) = failure {
            panic!("{failure}");
        }
    }

    fn summarize(&mut self) -> Option<String> {
        self.summarized = true;
        eprintln!("--- {} checks ({}) ---", self.tier, self.reports.len());
        for report in &self.reports {
            let status = if report.passed { "OK" } else { "FAIL" };
            eprintln!(
                "  {:>7.3}s  [{status}]  {}",
                report.duration.as_secs_f64(),
                report.name
            );
        }
        let total: f64 = self.reports.iter().map(|r| r.duration.as_secs_f64()).sum();
        eprintln!("  {total:>7.3}s  total (shared browser)");

        let failed: Vec<&str> = self
            .reports
            .iter()
            .filter(|report| !report.passed)
            .map(|report| report.name.as_str())
            .collect();
        if failed.is_empty() {
            None
        } else {
            Some(format!(
                "{} {} check(s) failed: {}",
                failed.len(),
                self.tier.to_lowercase(),
                failed.join(", ")
            ))
        }
    }
}

/// A runner that is dropped before `finish` would hide the failures of its checks.
impl Drop for CheckReports {
    fn drop(&mut self) {
        if !self.summarized && !std::thread::panicking() {
            panic!(
                "the {} runner was dropped without `finish`, so no failed check was reported",
                self.tier
            );
        }
    }
}

/// The name cannot drift from the `check_*` function it reports.
pub fn check_name<Check>(_check: &Check) -> String {
    let full = std::any::type_name::<Check>();
    full.rsplit("::").next().unwrap_or(full).to_string()
}

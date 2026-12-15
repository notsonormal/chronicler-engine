use std::future::Future;
use std::panic::AssertUnwindSafe;
use std::time::{Duration, Instant};

use futures_util::future::FutureExt;

struct CheckReport {
    name: String,
    duration: Duration,
    passed: bool,
}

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

    /// Returns rather than unwinds, so the caller still releases what the check used (its page).
    pub async fn record(&mut self, name: String, check: impl Future<Output = ()>) -> bool {
        eprintln!("start {name}");
        let start = Instant::now();
        let passed = AssertUnwindSafe(check).catch_unwind().await.is_ok();
        self.reports.push(CheckReport {
            name,
            duration: start.elapsed(),
            passed,
        });
        passed
    }

    /// Panics only after `shutdown` has run, so nothing `shutdown` closes outlives the test.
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
        let entries: Vec<_> = self
            .reports
            .iter()
            .map(|report| (report.name.as_str(), report.duration, report.passed))
            .collect();
        eprintln!("{}", format_timings_line(&entries));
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

pub fn format_timings_line(reports: &[(&str, Duration, bool)]) -> String {
    let entries: Vec<String> = reports
        .iter()
        .map(|(name, duration, passed)| {
            let status = if *passed { "OK" } else { "FAIL" };
            let secs = duration.as_secs_f64();
            format!("{name} {secs:.3} {status}")
        })
        .collect();
    format!("  timings: {}", entries.join(" "))
}

/// The name cannot drift from the `check_*` function it reports.
pub fn check_name<Check>(_check: &Check) -> String {
    let full = std::any::type_name::<Check>();
    full.rsplit("::").next().unwrap_or(full).to_string()
}

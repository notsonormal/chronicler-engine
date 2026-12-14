use std::time::Duration;

struct CheckReport {
    name: String,
    duration: Duration,
    passed: bool,
}

/// What the runners of the browser tiers keep per check, so that one failed
/// check is reported by its name after the others have run.
pub struct CheckReports {
    tier: &'static str,
    reports: Vec<CheckReport>,
}

impl CheckReports {
    pub fn new(tier: &'static str) -> Self {
        Self {
            tier,
            reports: Vec::new(),
        }
    }

    pub fn push(&mut self, name: String, duration: Duration, passed: bool) {
        self.reports.push(CheckReport {
            name,
            duration,
            passed,
        });
    }

    /// Prints the timing of each check, and returns the failure message when a
    /// check failed.
    pub fn summarize(&self) -> Option<String> {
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

/// The summary and the failed-check list cannot drift from the `check_*` function
/// they name.
pub fn check_name<Check>(_check: &Check) -> String {
    let full = std::any::type_name::<Check>();
    full.rsplit("::").next().unwrap_or(full).to_string()
}

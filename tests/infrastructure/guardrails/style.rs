//! Style guardrail tests: long comment runs with separator comments, and per-file `cfg(test)` tracking.

use crate::Violation;

pub struct CfgTestTracker {
    inside_cfg_test: bool,
    brace_depth: i32,
}

impl CfgTestTracker {
    pub fn new() -> Self {
        Self {
            inside_cfg_test: false,
            brace_depth: 0,
        }
    }
}

impl Default for CfgTestTracker {
    fn default() -> Self {
        Self::new()
    }
}

impl CfgTestTracker {
    /// Process a line and return `true` if we are inside a `#[cfg(test)]` block.
    pub fn process_line(&mut self, line: &str) -> bool {
        let trimmed = line.trim();
        if trimmed.starts_with("#[cfg(test)]") {
            self.inside_cfg_test = true;
            self.brace_depth = 0;
            return true;
        }
        if self.inside_cfg_test {
            self.brace_depth += line.matches('{').count() as i32;
            self.brace_depth -= line.matches('}').count() as i32;
            if self.brace_depth <= 0 && trimmed.starts_with('}') {
                self.inside_cfg_test = false;
            }
        }
        self.inside_cfg_test
    }
}

fn is_separator_comment(line: &str) -> bool {
    line.starts_with("// ===") || line.starts_with("//===")
}

fn is_countable_comment(line: &str) -> bool {
    if !line.starts_with("//") {
        return false;
    }
    if line.starts_with("////") {
        return false;
    }
    if line.starts_with("// [DOC:") {
        return false;
    }
    if is_separator_comment(line) {
        return false;
    }
    let after_slashes = if line.starts_with("///") || line.starts_with("//!") {
        &line[3..]
    } else {
        &line[2..]
    };
    !after_slashes.trim().is_empty()
}

/// Warns when five or more countable comment lines appear consecutively, and on each
/// visual separator comment such as `// === ... ===`, which counts as no comment line.
pub fn check_long_comment_runs(path: &str, content: &str) -> Vec<Violation> {
    let mut violations = Vec::new();
    let mut tracker = CfgTestTracker::new();

    let mut run_start: Option<usize> = None;
    let mut run_count = 0;

    for (line_num, line) in content.lines().enumerate() {
        if is_separator_comment(line.trim()) {
            violations.push(Violation::warn(
                path,
                line_num + 1,
                "Separator comment // === ... === has no semantic value. Organize code with named functions and types instead.",
            ));
        }
        if tracker.process_line(line) {
            run_start = None;
            run_count = 0;
            continue;
        }

        if is_countable_comment(line.trim_start()) {
            if run_start.is_none() {
                run_start = Some(line_num + 1);
            }
            run_count += 1;
            if run_count == 5 {
                violations.push(Violation::warn(
                    path,
                    run_start.unwrap(),
                    "Long comment run: 5+ consecutive comment lines starting here. \
                     Consider replacing with semantic naming or a doc anchor // [DOC: docs/...]",
                ));
            }
        } else {
            run_start = None;
            run_count = 0;
        }
    }

    violations
}

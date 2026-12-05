use std::sync::LazyLock;

use regex::Regex;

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

static TASK_REFERENCE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(
        r"(?i)\b(?:(?:TODO|FIXME|XXX|issue #?\d+|ticket #?\d+|from review|per review|wayfinder)\b|work/issues/)",
    )
    .unwrap()
});

/// The comment part of one line: the text from the first `//` that is outside a
/// string literal. The scan sees one line only and knows `"` and `\"`, so a `//`
/// inside a raw string, a multi-line string or a `'"'` char literal can be misread.
fn comment_part(line: &str) -> Option<&str> {
    let bytes = line.as_bytes();
    let mut inside_string = false;
    let mut index = 0;
    while index < bytes.len() {
        match bytes[index] {
            b'\\' if inside_string => index += 1,
            b'"' => inside_string = !inside_string,
            b'/' if !inside_string && bytes.get(index + 1) == Some(&b'/') => {
                return Some(&line[index..]);
            }
            _ => {}
        }
        index += 1;
    }
    None
}

/// Rejects a comment that names the task the code came from, such as a TODO, an
/// issue or ticket number, a review, or a one-off issue path under `work/issues/`.
/// A comment is a whole `//`, `///` or `//!` line, or the trailing comment of a code
/// line.
pub fn check_task_references(path: &str, content: &str) -> Vec<Violation> {
    content
        .lines()
        .enumerate()
        .filter_map(|(index, line)| {
            let found = TASK_REFERENCE.find(comment_part(line)?)?;
            Some(Violation::error(
                path,
                index + 1,
                format!(
                    "comment references a task (`{}`): a task reference rots once the task \
                     closes. Put it in the commit message or the issue under `work/`, and \
                     keep only the lasting reason in the comment",
                    found.as_str()
                ),
            ))
        })
        .collect()
}

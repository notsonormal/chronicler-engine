use std::sync::LazyLock;

use regex::Regex;

use crate::Violation;

/// Rejects a `sleep(..)` call in a test that has no `//` comment on the line above it.
/// The sweep picks the test files and exempts the wait helpers in `tests/test_utils/`.
///
/// It reads the text, not the syntax tree, so it also finds a call inside a macro body. A
/// `sleep(` in a string literal, in a comment, as a method or as a function name is no
/// call.
pub fn check_sleep_has_reason(path: &str, content: &str) -> Vec<Violation> {
    static SLEEP_CALL: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"(?m)(?:^|[^\w.])sleep\(").expect("sleep call pattern"));
    let code = blank_comments_and_literals(content);
    let lines: Vec<&str> = content.lines().collect();
    let mut calls: Vec<usize> = SLEEP_CALL
        .find_iter(&code)
        .filter(|found| {
            let before = &code[..found.end() - "sleep(".len()];
            !before.trim_end().ends_with("fn")
        })
        .map(|found| code[..found.end()].matches('\n').count() + 1)
        .filter(|&line| !has_comment_above(&lines, line))
        .collect();
    calls.dedup();
    calls
        .into_iter()
        .map(|line| {
            Violation::error(
                path,
                line,
                "Bare sleep in a test. Wait on the condition with a helper in \
                 `tests/test_utils/` (`wait.rs`, `browser.rs`, `server.rs`, \
                 `htmx_settle.rs`), or put a `//` comment with the reason on the line above.",
            )
        })
        .collect()
}

/// The source with each comment, string and char literal blanked to spaces, so that
/// offsets and line numbers stay those of the source.
fn blank_comments_and_literals(content: &str) -> String {
    static TOKEN: LazyLock<Regex> = LazyLock::new(|| {
        Regex::new(
            r##"(?s)//[^\n]*|/\*.*?\*/|r#".*?"#|r".*?"|"(?:[^"\\]|\\.)*"|'(?:[^'\\\n]|\\[^\n]{1,10}?)'"##,
        )
        .expect("comment and literal pattern")
    });
    TOKEN
        .replace_all(content, |found: &regex::Captures| {
            found[0]
                .chars()
                .map(|character| if character == '\n' { '\n' } else { ' ' })
                .collect::<String>()
        })
        .into_owned()
}

/// `line` is 1-based; the line above it must be a `//` comment.
fn has_comment_above(lines: &[&str], line: usize) -> bool {
    line >= 2
        && lines
            .get(line - 2)
            .is_some_and(|above| above.trim_start().starts_with("//"))
}

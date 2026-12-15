#!/usr/bin/env python3
"""
Comment finder for chronicler-comment-fixer skill.
Finds and filters comment patterns in Rust, Python, JavaScript/TypeScript, HTML and CSS files.
"""

import argparse
import ast
import bisect
import io
import re
import subprocess
import tokenize
from dataclasses import dataclass
from pathlib import Path
from typing import Optional

# Fix Windows stdout encoding for Unicode support
import sys as _sys
if _sys.platform == "win32":
    import io
    _sys.stdout = io.TextIOWrapper(_sys.stdout.buffer, encoding="utf-8", errors="replace")
    _sys.stderr = io.TextIOWrapper(_sys.stderr.buffer, encoding="utf-8", errors="replace")


# Words that narrate a change instead of stating the code's current state.
# The finder only flags them; the fixer judges each flagged line.
CHANGE_WORDS = (
    "rename", "renamed", "became", "stays", "no longer", "used to", "was changed",
)
CHANGE_WORD_PATTERN = re.compile(
    r"\b(" + "|".join(re.escape(word).replace(r"\ ", r"\s+") for word in CHANGE_WORDS) + r")\b",
    re.IGNORECASE,
)


def change_words_in(text: str) -> list[str]:
    """Return the distinct change words of `text`, lowercase, in order of first use."""
    found: list[str] = []
    for match in CHANGE_WORD_PATTERN.finditer(text):
        word = re.sub(r"\s+", " ", match.group(1).lower())
        if word not in found:
            found.append(word)
    return found


@dataclass
class CommentMatch:
    """Represents a single comment match."""
    file_path: str
    line_number: int
    content: str

    def format_rich(self) -> str:
        """Format match as path:line - comment, plus a change-word flag when one is found."""
        line = f"{self.file_path}:{self.line_number} - {self.content}"
        words = change_words_in(self.content)
        if words:
            line += f"  [change-word: {', '.join(words)}]"
        return line


SCRIPT_DIR = Path(__file__).parent.resolve()
WORKSPACE_ROOT = SCRIPT_DIR.parent.parent.parent.parent  # repo root
JS_EXTENSIONS = {".js", ".mjs", ".ts"}
UNCOMMITTED_EXTENSIONS = {".rs", ".py", *JS_EXTENSIONS, ".html", ".css"}
SCENARIO_TAG_PATTERN = re.compile(
    r"^//\s*\[docs/specs/[^\]\s]+\.md\]\s*SCENARIO:\s*\d+\.\d+$"
)


def _is_source(path: str | Path) -> bool:
    """Minified vendor bundles have a `.js` suffix but no comments of ours."""
    path = Path(path)
    return path.suffix in UNCOMMITTED_EXTENSIONS and not path.name.endswith(".min.js")


def _git_lines(*args: str) -> Optional[list[str]]:
    """The output lines of a git command, or None when git fails."""
    try:
        result = subprocess.run(
            ["git", *args], capture_output=True, text=True, cwd=WORKSPACE_ROOT
        )
    except OSError:
        return None
    if result.returncode != 0:
        return None
    return [line for line in result.stdout.split("\n") if line]


def _changed_source_files(diff_base: str) -> list[Path]:
    """Source files that differ from `diff_base` in the working tree, plus untracked source files."""
    tracked = _git_lines("diff", "--name-only", "--diff-filter=ACM", diff_base)
    if tracked is None:
        return []
    untracked = _git_lines("ls-files", "--others", "--exclude-standard") or []
    return [WORKSPACE_ROOT / f for f in tracked + untracked if _is_source(f)]


def get_uncommitted_files() -> list[Path]:
    """Get list of uncommitted/new files with relevant extensions."""
    return _changed_source_files("HEAD")


def get_branch_files(base_branch: Optional[str] = None) -> list[Path]:
    """Source files this branch changed since it left the base branch, committed or not.

    The diff starts at the merge base, not at the base branch's tip: a base
    that moved on after the branch point would otherwise list its own changes.
    """
    merge_base = _git_lines("merge-base", base_branch or "main", "HEAD")
    if not merge_base:
        return []
    return _changed_source_files(merge_base[0])


def get_all_source_files() -> list[Path]:
    """Get all Rust, Python, JavaScript/TypeScript, HTML and CSS files in the workspace."""
    source_files = []
    for pattern in [
        "src/**/*.rs",
        "tests/**/*.rs",
        "*.py",
        "scripts/**/*.py",
        "*.mjs",
        "*.ts",
        "scripts/**/*.mjs",
        "scripts/**/*.ts",
        "assets/*.js",
        "assets/*.mjs",
        "assets/*.ts",
        "assets/*.html",
        "assets/*.css",
        ".agents/**/*.mjs",
        ".agents/**/*.ts",
        ".pi/**/*.mjs",
        ".pi/**/*.ts",
    ]:
        source_files.extend(f for f in WORKSPACE_ROOT.glob(pattern) if _is_source(f))
    return sorted(set(source_files))


def get_files_by_pattern(pattern: str) -> list[Path]:
    """Get files matching a glob pattern."""
    try:
        matches = list(WORKSPACE_ROOT.glob(pattern))
        return [f for f in matches if _is_source(f)]
    except Exception:
        return []


def _block_comment_lines(lines: list[str]) -> list[tuple[int, str]]:
    """Return every non-blank line inside a `/* ... */` block.

    Continuation lines count as comments. A rule violation often sits on the
    middle line of a multi-line block, so prefix matching alone would miss it.
    """
    found = []
    inside = False
    for i, line in enumerate(lines, 1):
        stripped = line.strip()
        if inside:
            if stripped:
                found.append((i, stripped))
            if "*/" in stripped:
                inside = False
            continue
        if "/*" in stripped:
            if stripped:
                found.append((i, stripped))
            inside = "*/" not in stripped.split("/*", 1)[1]
    return found


_JS_REGEX_AFTER_WORDS = {
    "return", "typeof", "instanceof", "in", "of", "new", "delete", "void",
    "throw", "case", "do", "else", "yield", "await",
}
_JS_REGEX_AFTER_PUNCT = set("(,=:[!&|?{};+-*%<>~^")


def _js_comment_spans(text: str) -> list[tuple[int, int]]:
    """Return `(start, end)` offsets of every `//` and `/* */` comment.

    A `//` or `/*` inside a string, a template literal or a regex literal is
    code, so the scanner tracks those tokens. A `/` starts a regex only where
    an operand cannot end, judged from the previous token.
    """
    spans = []
    template_depths = []
    depth = 0
    prev = ""
    i, n = 0, len(text)

    def skip_quoted(i: int, quote: str) -> int:
        i += 1
        while i < n and text[i] != quote and text[i] != "\n":
            i += 2 if text[i] == "\\" else 1
        return i + 1

    def skip_template(i: int) -> tuple[int, bool]:
        while i < n:
            if text[i] == "\\":
                i += 2
            elif text[i] == "`":
                return i + 1, False
            elif text.startswith("${", i):
                return i + 2, True
            else:
                i += 1
        return n, False

    def skip_regex(i: int) -> int:
        i += 1
        in_class = False
        while i < n and text[i] != "\n":
            c = text[i]
            if c == "\\":
                i += 2
                continue
            if c == "[":
                in_class = True
            elif c == "]":
                in_class = False
            elif c == "/" and not in_class:
                i += 1
                while i < n and (text[i].isalnum() or text[i] == "_"):
                    i += 1
                return i
            i += 1
        return i

    def enter_template(i: int) -> tuple[int, str]:
        i, opened = skip_template(i)
        if opened:
            template_depths.append(depth)
            return i, "{"
        return i, "`"

    while i < n:
        c = text[i]
        if c.isspace():
            i += 1
        elif text.startswith("//", i):
            end = text.find("\n", i)
            end = n if end < 0 else end
            spans.append((i, end))
            i = end
        elif text.startswith("/*", i):
            end = text.find("*/", i + 2)
            end = n if end < 0 else end + 2
            spans.append((i, end))
            i = end
        elif c in "'\"":
            i = skip_quoted(i, c)
            prev = c
        elif c == "`":
            i, prev = enter_template(i + 1)
        elif c == "/":
            if prev == "" or prev in _JS_REGEX_AFTER_PUNCT or prev in _JS_REGEX_AFTER_WORDS:
                i = skip_regex(i)
                prev = "/re"
            else:
                i += 1
                prev = "/"
        elif c == "}" and template_depths and template_depths[-1] == depth:
            template_depths.pop()
            i, prev = enter_template(i + 1)
        elif c.isalnum() or c in "_$":
            start = i
            while i < n and (text[i].isalnum() or text[i] in "_$"):
                i += 1
            prev = text[start:i]
        else:
            if c == "{":
                depth += 1
            elif c == "}":
                depth -= 1
            prev = c
            i += 1
    return spans


def _js_comment_lines(lines: list[str]) -> list[tuple[int, str]]:
    """Return every non-blank line a JS comment touches, trailing ones included."""
    text = "".join(lines)
    line_starts = [0]
    for line in lines:
        line_starts.append(line_starts[-1] + len(line))
    hit = set()
    for start, end in _js_comment_spans(text):
        first = bisect.bisect_right(line_starts, start)
        last = bisect.bisect_right(line_starts, max(start, end - 1))
        hit.update(range(first, last + 1))
    return [(i, lines[i - 1].strip()) for i in sorted(hit) if lines[i - 1].strip()]


def _html_comment_lines(lines: list[str]) -> list[tuple[int, str]]:
    """Return HTML comments, plus JS and CSS comments inside their blocks."""
    found = []
    in_html_comment = False
    region = None
    for i, line in enumerate(lines, 1):
        stripped = line.strip()
        if in_html_comment:
            if stripped:
                found.append((i, stripped))
            if "-->" in stripped:
                in_html_comment = False
            continue
        if region == "script":
            if stripped.startswith(("//", "/*", "*")):
                found.append((i, stripped))
            if "</script>" in stripped:
                region = None
            continue
        if region == "style":
            if stripped.startswith(("/*", "*")):
                found.append((i, stripped))
            if "</style>" in stripped:
                region = None
            continue
        if "<!--" in stripped:
            found.append((i, stripped))
            in_html_comment = "-->" not in stripped.split("<!--", 1)[1]
            continue
        if "<script" in stripped:
            region = "script"
            continue
        if "<style" in stripped:
            region = "style"
    return found


def _python_docstring_lines(source: str) -> list[tuple[int, str]]:
    try:
        tree = ast.parse(source)
    except (SyntaxError, ValueError):
        return []
    owners = (ast.Module, ast.ClassDef, ast.FunctionDef, ast.AsyncFunctionDef)
    found = []
    for node in ast.walk(tree):
        if not isinstance(node, owners) or not node.body:
            continue
        first = node.body[0]
        if not (
            isinstance(first, ast.Expr)
            and isinstance(first.value, ast.Constant)
            and isinstance(first.value.value, str)
        ):
            continue
        value = first.value
        segment = ast.get_source_segment(source, value)
        if segment is None:
            continue
        for offset, line in enumerate(segment.splitlines()):
            stripped = line.strip()
            if stripped:
                found.append((value.lineno + offset, stripped))
    return found


def _python_hash_comment_lines(source: str) -> list[tuple[int, str]]:
    found = []
    try:
        for token in tokenize.generate_tokens(io.StringIO(source).readline):
            if token.type == tokenize.COMMENT:
                found.append((token.start[0], token.string.strip()))
    except (tokenize.TokenError, IndentationError):
        pass
    return found


def _python_comment_lines(lines: list[str]) -> list[tuple[int, str]]:
    source = "".join(lines)
    comments = _python_docstring_lines(source) + _python_hash_comment_lines(source)
    return sorted(comments, key=lambda item: item[0])


def _is_scenario_tag(content: str) -> bool:
    return SCENARIO_TAG_PATTERN.match(content) is not None


def _comment_lines(suffix: str, lines: list[str]) -> list[tuple[int, str]]:
    """Return `(line_number, text)` for every comment line, by file type."""
    if suffix == ".rs":
        return [
            (i, stripped)
            for i, line in enumerate(lines, 1)
            if (stripped := line.strip()).startswith(("//", "/*", "*/"))
        ]
    if suffix == ".py":
        return _python_comment_lines(lines)
    if suffix in JS_EXTENSIONS:
        return _js_comment_lines(lines)
    if suffix == ".css":
        return _block_comment_lines(lines)
    if suffix == ".html":
        return _html_comment_lines(lines)
    return []


def find_comments_in_file(file_path: Path) -> list[CommentMatch]:
    """Find all comment lines in a file."""
    matches = []
    if not file_path.exists():
        return matches
    try:
        with open(file_path, "r", encoding="utf-8", errors="ignore") as f:
            lines = f.readlines()
        for line_number, content in _comment_lines(file_path.suffix, lines):
            matches.append(CommentMatch(
                file_path=str(file_path.relative_to(WORKSPACE_ROOT)),
                line_number=line_number,
                content=content
            ))
    except Exception as e:
        print(f"Error reading {file_path}: {e}", file=_sys.stderr)
    return matches


def print_results(mode: str, files: list[Path], all_matches: list[tuple[Path, list[CommentMatch]]]) -> None:
    """Print formatted results."""
    printed = []
    skipped_scenarios = 0
    for file_path, matches in all_matches:
        kept = []
        for match in matches:
            if _is_scenario_tag(match.content):
                skipped_scenarios += 1
            else:
                kept.append(match)
        printed.append((file_path, kept))
    total_comments = sum(len(m) for _, m in printed)
    print(f"# {mode}")
    print(f"# Files: {len(files)}, Comments: {total_comments}")
    print(f"# Skipped SCENARIO: {skipped_scenarios}\n")
    for file_path, matches in printed:
        for match in matches:
            print(match.format_rich())


def main():
    parser = argparse.ArgumentParser(
        description="Find AI slop, verbose docs, and convention violations in comments"
    )
    parser.add_argument("--files", "-f", nargs="*", help="Specific files to check")
    parser.add_argument("--pattern", "-p", help="Glob pattern to match files")
    parser.add_argument("--uncommitted", "-u", action="store_true", help="Check uncommitted files")
    parser.add_argument("--all", "-a", action="store_true", help="Check all Rust, Python, JavaScript/TypeScript, HTML and CSS files")
    parser.add_argument("--branch", "-b", nargs="?", const="main", metavar="BASE", help="Check files changed in branch vs BASE (default: main)")
    parser.add_argument("--mode", "-m", default="default", help="Output mode (for testing)")
    args = parser.parse_args()

    # Determine files to check
    if args.files:
        files = [WORKSPACE_ROOT / Path(f) for f in args.files]
    elif args.pattern:
        files = get_files_by_pattern(args.pattern)
    elif args.uncommitted:
        files = get_uncommitted_files()
        args.mode = "uncommitted"
    elif args.all:
        files = get_all_source_files()
        args.mode = "all-source"
    elif args.branch is not None:
        files = get_branch_files(args.branch)
        args.mode = f"branch-{args.branch or 'main'}"
    else:
        files = get_uncommitted_files()
        args.mode = "uncommitted"
    all_matches = []
    for f in files:
        matches = find_comments_in_file(f)
        if matches:
            all_matches.append((f, matches))

    print_results(args.mode, files, all_matches)


if __name__ == "__main__":
    main()
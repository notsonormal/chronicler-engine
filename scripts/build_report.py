"""Readers for the structured output of cargo, nextest and rustfmt, used by ``build.py``.

``build.py`` runs cargo and nextest with machine-readable output and reads these formats:

- the nextest JUnit report (``logs/nextest/<profile>/junit.xml`` under the workspace root, the
  store that ``.config/nextest.toml`` names): the failing tests
  with the first line of their message, the duration of every test, and the check start lines
  and timings line that a browser runner prints (nextest keeps the output of passing tests
  there, see ``store-success-output`` in ``.config/nextest.toml``);
- the cargo JSON message stream (``--message-format json``): the compile errors, and the
  rendered compiler output that goes to the build log;
- the nextest ``Summary`` line: the test counts. The JUnit report has no count of ignored
  tests and does not mark a test that leaked a process, so the Summary line and the
  ``LEAK``/``FLAKY`` result lines stay the source for both;
- the ``cargo fmt --check -- -l`` output: one path per unformatted file; and the text of a
  rustfmt syntax error (``error:`` header and ``-->`` location), because rustfmt has no JSON mode;
- the Vale text report: the alerts of level ``error`` with their file, the flagged text that
  ``vale_lint.py`` prints under an error, and the summary line;
- the workspace test output: the ``Counts`` of a nextest run, its stress summaries, the error
  line of a run that failed with no failed test, and the ``FAIL:``/``ERROR:`` lines of unittest.

Every function is pure: it takes text or a path and returns plain values, so the tests feed
it recorded output from ``scripts/tests/fixtures/build_output/``.
"""

from __future__ import annotations

import json
import os
import re
import xml.etree.ElementTree as ET
from pathlib import Path
from typing import NamedTuple

MESSAGE_LIMIT = 200

# nextest Summary line, e.g. "Summary [1.0s] 5 tests run: 3 passed (1 leaky), 1 failed, 1 skipped".
# A run that stopped early reads "2/5 tests run": 2 tests reached, 5 selected.
_SUMMARY_RE = re.compile(r"^\s*Summary \[[^\]]*\]\s+(\d+)(?:/(\d+))? tests? run:(.*)$")
# A LEAK or FLAKY result line, e.g. "LEAK [ 0.208s] (4/5) probe::leak leaks_a_child".
# The progress counter is optional.
_LEAK_RE = re.compile(r"^\s*(LEAK|FLAKY)\s*\[[^\]]*\]\s*(?:\([^)]*\))?\s*(\S.*)$")
# A browser runner's timings line (`CheckReports::summarize` in
# tests/test_utils/check_reports.rs), e.g. "  timings: check_x 0.902 OK".
_BROWSER_CHECK_TIMINGS_RE = re.compile(r"^\s*timings:\s*(.*)$")
_BROWSER_CHECK_TIMING_RE = re.compile(r"(check_\w+)\s+([0-9]+(?:\.[0-9]+)?)\s+(OK|FAIL)")


class Counts(NamedTuple):
    passed: int
    failed: int
    skipped: int
    leaky: int
    flaky: int
    timed_out: int
    reached: int
    selected: int

    @property
    def size(self) -> int:
        return self.selected + self.skipped

    @property
    def line(self) -> str:
        text = f"nextest: {self.passed} passed, {self.failed} failed"
        for count, word in (
            (self.skipped, "skipped"),
            (self.leaky, "leaky"),
            (self.flaky, "flaky"),
            (self.timed_out, "timed out"),
            (self.selected - self.reached, "not run"),
        ):
            if count > 0:
                text += f", {count} {word}"
                if word == "not run":
                    text += " (add --no-fail-fast to run them)"
        return text


class StressRuns(NamedTuple):
    passed: int
    failed: int
    completed: int
    total: int

    @property
    def line(self) -> str:
        return f"repeat: {self.passed} of {self.total} runs passed"


# nextest stress summary, e.g.
# "Summary [ 0.020s] 3/3 stress run iterations: 3 passed, 1 failed".
_STRESS_SUMMARY_RE = re.compile(
    r"^\s*Summary \[[^\]]*\]\s+(\d+)/(\d+) stress run iterations?:(.*)$"
)


def parse_stress_summary(text: str) -> StressRuns | None:
    found = None
    for raw in text.splitlines():
        match = _STRESS_SUMMARY_RE.match(raw)
        if match is None:
            continue
        completed = int(match.group(1))
        rest = match.group(3)
        failed_hit = re.search(r"(\d+) failed", rest)
        failed = int(failed_hit.group(1)) if failed_hit else 0
        passed_hit = re.search(r"(\d+) passed", rest)
        passed = int(passed_hit.group(1)) if passed_hit else max(0, completed - failed)
        found = StressRuns(passed, failed, completed, int(match.group(2)))
    return found


def parse_summary(text: str) -> Counts | None:
    found = None
    for raw in text.splitlines():
        match = _SUMMARY_RE.match(raw)
        if match is None:
            continue
        reached = int(match.group(1))
        rest = match.group(3)

        def count(word: str) -> int:
            hit = re.search(rf"(\d+) {word}", rest)
            return int(hit.group(1)) if hit else 0

        found = Counts(
            passed=count("passed"),
            failed=count("failed"),
            skipped=count("skipped"),
            leaky=count("leaky"),
            flaky=count("flaky"),
            timed_out=count("timed out"),
            reached=reached,
            selected=int(match.group(2)) if match.group(2) else reached,
        )
    return found


def find_leaks(text: str) -> list[tuple[str, str]]:
    """nextest prints a LEAK or FLAKY line live and may print it again in its final list."""
    leaks: list[tuple[str, str]] = []
    for raw in text.splitlines():
        match = _LEAK_RE.match(raw)
        if match and (entry := (match.group(1), match.group(2).strip())) not in leaks:
            leaks.append(entry)
    return leaks


class JunitReport(NamedTuple):
    failures: list[tuple[str, str]]  # (test name, first message line)
    times: list[tuple[float, str]]  # (seconds, test name), every test
    browser_checks: list[tuple[float, str, str, str]]  # (seconds, runner test, check, OK|FAIL)


def _failure_message(failure: ET.Element) -> str:
    """nextest puts a panic body's ``thread 'x' panicked at file:L:C:`` first and the message on
    the second line; a failure without a body, such as a timeout, gives its ``message`` or
    ``type`` attribute.
    """
    lines = [line.strip() for line in (failure.text or "").splitlines() if line.strip()]
    if lines and "panicked at " in lines[0] and len(lines) > 1:
        return lines[1][:MESSAGE_LIMIT]
    if lines:
        return lines[0][:MESSAGE_LIMIT]
    return (failure.get("message") or failure.get("type") or "")[:MESSAGE_LIMIT]


def read_junit(path: Path) -> JunitReport | None:
    """A test is named ``<binary> <test>``, as nextest names it."""
    try:
        root = ET.parse(path).getroot()
    except (OSError, ET.ParseError):
        return None
    failures, times, browser_checks = [], [], []
    for case in root.iter("testcase"):
        name = f"{case.get('classname', '')} {case.get('name', '')}".strip()
        times.append((float(case.get("time", "0")), name))
        failure = case.find("failure")
        if failure is None:
            failure = case.find("error")
        if failure is not None:
            failures.append((name, _failure_message(failure)))
        for stream in ("system-err", "system-out"):
            for line in (case.findtext(stream) or "").splitlines():
                match = _BROWSER_CHECK_TIMINGS_RE.match(line)
                if match is None:
                    continue
                for check, secs, status in _BROWSER_CHECK_TIMING_RE.findall(match.group(1)):
                    browser_checks.append((float(secs), name, check, status))
    return JunitReport(failures, times, browser_checks)


class CargoOutput(NamedTuple):
    text: str  # rendered compiler output and the plain lines, in order, for the log
    errors: list[str]  # the compile errors, each once, in first-seen order


def _error_line(message: dict) -> str:
    rendered = message.get("rendered") or message.get("message") or ""
    line = (rendered.splitlines() or [""])[0].strip()
    for span in message.get("spans", []):
        if span.get("is_primary"):
            return f"{line}  ({span['file_name']}:{span['line_start']}:{span['column_start']})"
    return line


def read_cargo_stream(stdout: str) -> CargoOutput:
    """cargo reports one error once for each target that has it (``--all-targets``), so a
    repeated error line is kept once.
    """
    text: list[str] = []
    errors: list[str] = []
    for raw in stdout.splitlines():
        try:
            record = json.loads(raw) if raw.startswith("{") else None
        except json.JSONDecodeError:
            record = None
        if not isinstance(record, dict) or "reason" not in record:
            text.append(raw)
            continue
        message = record.get("message")
        if record["reason"] != "compiler-message" or not isinstance(message, dict):
            continue
        text.append((message.get("rendered") or message.get("message") or "").rstrip("\n"))
        if message.get("level") == "error":
            line = _error_line(message)
            if line not in errors:
                errors.append(line)
    return CargoOutput("\n".join(text), errors)


def unformatted_files(output: str) -> list[str]:
    files: list[str] = []
    for raw in output.splitlines():
        path = raw.strip()
        if not path.endswith(".rs"):
            continue
        try:
            path = os.path.relpath(path)
        except ValueError:  # another drive on Windows
            pass
        if path not in files:
            files.append(path)
    return files


def text_errors(output: str) -> list[str]:
    """rustfmt has no JSON mode, so a syntax error reads like a compiler error in text, and its
    path is made relative to the working directory, as cargo's own spans are.
    """
    errors: list[str] = []
    lines = output.splitlines()
    for i, raw in enumerate(lines):
        if not raw.startswith("error"):
            continue
        line = raw.strip()[:MESSAGE_LIMIT]
        for follow in lines[i + 1 : i + 4]:
            stripped = follow.strip()
            if stripped.startswith("--> "):
                path, sep, position = stripped[4:].partition(":")
                try:
                    path = os.path.relpath(path)
                except ValueError:  # another drive on Windows
                    pass
                line += f"  ({path}{sep}{position})"
                break
            if not stripped:
                break
        if line not in errors:
            errors.append(line)
    return errors


# One Vale alert, e.g. " 220:1  error  STE 6.3: this sentence has more than 25 words.  Chronicler.SentenceLength".
_VALE_ALERT_RE = re.compile(r"^\s*(\d+:\d+)\s+(error|warning|suggestion)\s+(\S.*)$")
_VALE_SUMMARY_RE = re.compile(r"^\s*[✖✔]\s")
VALE_ERROR_LIMIT = 10


def _vale_error_line(base: str, match: str) -> str:
    if not match:
        return base[:MESSAGE_LIMIT]
    marked = f"{base}  match: {match}"
    if len(marked) <= MESSAGE_LIMIT:
        return marked
    prefix, separator, rest = base.partition(" error ")
    room = MESSAGE_LIMIT - len(prefix) - len(separator) - len(f"  match: {match}")
    if separator and room > 0:
        return f"{prefix}{separator}{rest[:room].rstrip()}  match: {match}"
    return marked[:MESSAGE_LIMIT]


def vale_failure_lines(text: str) -> list[str]:
    """Vale can print a ``warning`` after the ``error`` alert that failed the step, so the last
    lines may hold only the warning; an empty list means the text has no ``error`` alert at all
    (Vale missing or crashed), so the caller shows the tail of the text instead. A ``match:`` line
    under an alert carries the flagged text that ``vale_lint.py`` prints.
    """
    errors: list[str] = []
    matches: dict[int, str] = {}
    summary = ""
    current_file = ""
    active_error: int | None = None
    for raw in text.splitlines():
        line = raw.strip()
        if not line:
            continue
        if _VALE_SUMMARY_RE.match(line):
            summary = line[:MESSAGE_LIMIT]
            active_error = None
        elif alert := _VALE_ALERT_RE.match(line):
            if alert.group(2) == "error":
                where = f"{current_file}:{alert.group(1)}" if current_file else alert.group(1)
                errors.append(f"{where} error {alert.group(3)}")
                active_error = len(errors) - 1
            else:
                active_error = None
        elif active_error is not None and line.startswith("match:"):
            flagged = line[len("match:") :].strip()
            if flagged:
                matches[active_error] = flagged
        else:
            current_file = _relative_path(line)
            active_error = None
    if not errors:
        return []
    formatted = [_vale_error_line(base, matches.get(i, "")) for i, base in enumerate(errors)]
    shown = formatted[:VALE_ERROR_LIMIT]
    if len(formatted) > VALE_ERROR_LIMIT:
        shown.append(f"... {len(formatted) - VALE_ERROR_LIMIT} more errors, see the log")
    return shown + ([summary] if summary else [])


def _bounded_matching_lines(
    text: str, pattern: re.Pattern[str], limit: int, noun: str
) -> list[str]:
    lines: list[str] = []
    for raw in text.splitlines():
        line = raw.strip()
        if pattern.match(line) and line[:MESSAGE_LIMIT] not in lines:
            lines.append(line[:MESSAGE_LIMIT])
    shown = lines[:limit]
    if len(lines) > limit:
        shown.append(f"... {len(lines) - limit} more {noun}, see the log")
    return shown


_UNITTEST_FAILURE_RE = re.compile(r"^(?:FAIL|ERROR):\s+\S")
UNITTEST_FAILURE_LIMIT = 20


def unittest_failure_lines(text: str) -> list[str]:
    return _bounded_matching_lines(
        text, _UNITTEST_FAILURE_RE, UNITTEST_FAILURE_LIMIT, "failures"
    )


_NEXTEST_ERROR_RE = re.compile(r"^error:\s*\S")
NEXTEST_ERROR_LIMIT = 10


def nextest_error_lines(text: str) -> list[str]:
    return _bounded_matching_lines(text, _NEXTEST_ERROR_RE, NEXTEST_ERROR_LIMIT, "errors")


def _relative_path(path: str) -> str:
    try:
        return os.path.relpath(path) if os.path.isabs(path) else path
    except ValueError:  # another drive on Windows
        return path


def tail(text: str, count: int = 3) -> list[str]:
    lines = [line.strip()[:MESSAGE_LIMIT] for line in text.splitlines() if line.strip()]
    return lines[-count:]

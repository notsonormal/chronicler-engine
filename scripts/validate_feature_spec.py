"""Validate that every scenario in a feature spec has a covering integration test and every annotated test references a declared scenario.

It also enforces the SCENARIO-tag rules of `tests/STRATEGY.md`
("SCENARIO tags"): every test under `tests/http/` and `tests/browser/`
carries a `// [spec] SCENARIO: X.Y` tag, unless an exemption constant
below spares it, and tags match their observation surface: `browser_*.md`
specs are tagged only from `tests/browser/`, and non-`browser_*` specs are
never tagged from `tests/browser/`. In `tests/browser/stub/` the tag target
is the `check_*` function a module's `run_*` runner drives, so the tag sits
on the function the runner calls rather than on a test attribute.
A scenario has exactly one
tagged test and a test carries exactly one tag ("SCENARIO tags", the one-test
rule). A spec file declares each scenario number once, and every `Scenario N.N`
mention in `tests/` and `docs/specs/` names a spec file on its own line, apart
from the spec headings. `tests/http/requires_migration/` is the
legacy quarantine: untagged by design, count-pinned by
`REQUIRES_MIGRATION_TEST_COUNT` (the count may only go down, and a lower
count is set in the pin at once).

Exit codes:
    0  all declared scenarios covered, tag rule satisfied
    1  gaps (declared scenario with no test), orphans (annotation with no
       matching declared scenario), untagged tests, unwired stub checks,
       surface mismatches, a quarantine count that differs from the pin,
       a scenario with several tests, a test with several tags, a scenario
       number declared twice in one spec file, or a bare scenario reference
    2  parse error (missing dirs, unreadable files, no specs)

Run from anywhere:
    python scripts/validate_feature_spec.py
"""

from __future__ import annotations

import re
import sys
from pathlib import Path
from typing import NamedTuple

ENGINE_ROOT = Path(__file__).parent.parent
SPECS_DIR = ENGINE_ROOT / "docs" / "specs"
# Per tests/STRATEGY.md, SCENARIO tags live in these two directories. The
# unit tier (src/) and the driven-adapter tier (tests/storage/) carry none.
TEST_DIRS = [
    ENGINE_ROOT / "tests" / "http",
    ENGINE_ROOT / "tests" / "browser",
]

SCENARIO_RE = re.compile(r"^#{1,6}\s+Scenario\s+(\d+\.\d+)\b")

# A mention of a scenario in prose or in a comment. The tag
# `// [spec] SCENARIO: N.N` has a colon after the word, so it does not match.
SCENARIO_MENTION_RE = re.compile(r"Scenarios?\s+\d+\.\d+", re.IGNORECASE)

SCENARIO_COMMENT_RE = re.compile(
    r"^\s*//\s*\[([^\]]+)\]\s*SCENARIO:\s*(\d+\.\d+)\s*$"
)

TEST_ATTR_RE = re.compile(r"^\s*#\[(tokio::)?test\b")

# A stub module's checks carry their scenario tag on the `check_*` function
# itself: the module's one `run_*` test drives them all through the shared
# runner, so the tag cannot sit on a test attribute.
CHECK_FN_RE = re.compile(r"^\s*async\s+fn\s+(check_\w+)")

COMMENT_LOOKAHEAD = 5

STUB_DIR = Path("tests/browser/stub")

# A runner test drives a module's checks; it observes no scenario of its own.
RUNNER_FN_RE = re.compile(r"^run_")

TAG_EXEMPT_DIRS = {
    Path("tests/http/requires_migration"): (
        "legacy quarantine — untagged e2e tests pending spec migration; "
        "count-pinned via REQUIRES_MIGRATION_TEST_COUNT"
    ),
}

TAG_EXEMPT_FILES = {
    Path("tests/browser/stub/htmx_events.rs"): (
        "no spec link — probes of the vendored htmx event contract that the "
        "one answer reader relies on; the test code is the definition"
    ),
    Path("tests/browser/stub/layout.rs"): (
        "no spec link — computed-style and layout checks have no HTTP "
        "surface; the test code is the definition"
    ),
}

# Pins the requires_migration quarantine: the count may only go down, and a
# migration cleanup lowers it deliberately.
REQUIRES_MIGRATION_TEST_COUNT = 66


def quarantine_pin_problem(count: int, pin: int) -> str | None:
    if count > pin:
        return (
            f"Quarantine count exceeded: {count} untagged tests in "
            f"tests/http/requires_migration/ > {pin} pinned. New tests must "
            "carry SCENARIO tags and live outside the quarantine."
        )
    if count < pin:
        return (
            f"Quarantine count fell: {count} untagged tests in "
            f"tests/http/requires_migration/ < {pin} pinned. Set "
            f"REQUIRES_MIGRATION_TEST_COUNT to {count} in scripts/validate_feature_spec.py."
        )
    return None


def parse_spec_scenarios(spec_path: Path) -> list[tuple[int, str]]:
    """Each scenario heading as (1-based line, number), in file order."""
    try:
        text = spec_path.read_text(encoding="utf-8")
    except OSError as exc:
        print(f"Error reading spec {spec_path}: {exc}", file=sys.stderr)
        sys.exit(2)

    scenarios: list[tuple[int, str]] = []
    for lineno, line in enumerate(text.splitlines(), start=1):
        m = SCENARIO_RE.match(line)
        if m:
            scenarios.append((lineno, m.group(1)))
    return scenarios


def find_duplicate_declarations(
    declarations: list[tuple[int, str]],
) -> list[tuple[str, list[int]]]:
    """Scenario numbers that one spec file declares more than once, with their lines."""
    lines_of: dict[str, list[int]] = {}
    for lineno, sid in declarations:
        lines_of.setdefault(sid, []).append(lineno)
    return [(sid, lines) for sid, lines in lines_of.items() if len(lines) > 1]


class TestFileScan(NamedTuple):
    """The facts the tag-rule consumers (coverage, untagged, surface, unwired,
    one-test) derive from, so each test file is parsed once."""

    # (comment line, anchor line, spec path, scenario id), 1-based lines. The
    # anchor is a test attribute, or a `check_*` function in the stub tier.
    annotations: list[tuple[int, int, str, str]]
    attributes: list[tuple[int, str]]
    checks: list[tuple[int, str]]
    # Check names that appear in the file on a line other than their own
    # definition, i.e. that a runner passes to `StubRunner::run`.
    check_refs: frozenset[str]


def scan_test_file(test_path: Path) -> TestFileScan:
    try:
        text = test_path.read_text(encoding="utf-8")
    except OSError as exc:
        print(f"Error reading test {test_path}: {exc}", file=sys.stderr)
        sys.exit(2)

    lines = text.splitlines()
    annotations: list[tuple[int, int, str, str]] = []
    attributes: list[tuple[int, str]] = []
    checks: list[tuple[int, str]] = []

    for i, line in enumerate(lines):
        m = SCENARIO_COMMENT_RE.match(line)
        if m:
            spec_path, scenario_id = m.group(1), m.group(2)
            for j in range(i + 1, min(i + 1 + COMMENT_LOOKAHEAD, len(lines))):
                if TEST_ATTR_RE.match(lines[j]):
                    annotations.append((i + 1, j + 1, spec_path, scenario_id))
                    break
                if CHECK_FN_RE.match(lines[j]):
                    annotations.append((i + 1, j + 1, spec_path, scenario_id))
                    break
        if TEST_ATTR_RE.match(line):
            attributes.append((i + 1, find_test_fn_name(lines, i)))
        check = CHECK_FN_RE.match(line)
        if check:
            checks.append((i + 1, check.group(1)))

    defined = {name: line for line, name in checks}
    check_refs = frozenset(
        name
        for name, def_line in defined.items()
        for i, line in enumerate(lines)
        if i + 1 != def_line and re.search(rf"\b{name}\b", line)
    )
    return TestFileScan(annotations, attributes, checks, check_refs)


FN_NAME_RE = re.compile(r"^\s*(?:pub\s+)?(?:async\s+)?fn\s+(\w+)")


def find_test_fn_name(lines: list[str], attr_index: int) -> str:
    for line in lines[attr_index + 1 : attr_index + 6]:
        m = FN_NAME_RE.match(line)
        if m:
            return m.group(1)
    return "<unnamed>"


def is_tag_exempt(rel: Path) -> bool:
    if rel in TAG_EXEMPT_FILES:
        return True
    return any(rel.is_relative_to(d) for d in TAG_EXEMPT_DIRS)


def find_untagged_tests(
    scans: list[tuple[Path, Path, TestFileScan]],
) -> list[tuple[Path, int, str]]:
    violations: list[tuple[Path, int, str]] = []
    for path, rel, scan in scans:
        if is_tag_exempt(rel):
            continue
        tagged = {attr for _, attr, _, _ in scan.annotations}
        in_stub = rel.is_relative_to(STUB_DIR)
        for attr_line, fn_name in scan.attributes:
            if attr_line in tagged:
                continue
            if in_stub and RUNNER_FN_RE.match(fn_name):
                continue
            violations.append((path, attr_line, fn_name))
        if in_stub:
            for fn_line, fn_name in scan.checks:
                if fn_line in tagged:
                    continue
                violations.append((path, fn_line, fn_name))
    return violations


def find_unwired_checks(
    scans: list[tuple[Path, Path, TestFileScan]],
) -> list[tuple[Path, int, str]]:
    """A `check_*` that no runner calls would still count as covering its scenario."""
    violations: list[tuple[Path, int, str]] = []
    for path, rel, scan in scans:
        if not rel.is_relative_to(STUB_DIR):
            continue
        for fn_line, fn_name in scan.checks:
            if fn_name not in scan.check_refs:
                violations.append((path, fn_line, fn_name))
    return violations


def find_surface_violations(
    scans: list[tuple[Path, Path, TestFileScan]],
) -> list[tuple[Path, int, str, str]]:
    """The per-surface rule: `browser_*.md` specs are tagged only from `tests/browser/`,
    and no other spec is (contract: tests/STRATEGY.md "SCENARIO tags")."""
    violations: list[tuple[Path, int, str, str]] = []
    browser_dir = Path("tests/browser")
    for path, rel, scan in scans:
        in_browser = rel.is_relative_to(browser_dir)
        for _cmt, _attr, spec_path, _sid in scan.annotations:
            is_browser_spec = Path(spec_path).name.startswith("browser_")
            if is_browser_spec and not in_browser:
                violations.append(
                    (
                        path,
                        _cmt,
                        spec_path,
                        "browser_* spec tagged outside tests/browser/",
                    )
                )
            elif not is_browser_spec and in_browser:
                violations.append(
                    (
                        path,
                        _cmt,
                        spec_path,
                        "non-browser_* spec tagged from tests/browser/",
                    )
                )
    return violations


def find_multi_tag_tests(
    scans: list[tuple[Path, Path, TestFileScan]],
) -> list[tuple[Path, int, list[tuple[str, str]]]]:
    """A test or check that carries more than one tag: (file, anchor line, its tags)."""
    violations: list[tuple[Path, int, list[tuple[str, str]]]] = []
    for path, _rel, scan in scans:
        tags_of: dict[int, list[tuple[str, str]]] = {}
        for _cmt, anchor, spec_path, scenario_id in scan.annotations:
            tags_of.setdefault(anchor, []).append((spec_path, scenario_id))
        for anchor, tags in sorted(tags_of.items()):
            if len(tags) > 1:
                violations.append((path, anchor, tags))
    return violations


def find_scenarios_with_several_tests(
    scans: list[tuple[Path, Path, TestFileScan]],
) -> list[tuple[str, str, list[tuple[Path, int]]]]:
    """Scenarios that more than one test carries the tag of: (spec, number, tests)."""
    tests_of: dict[tuple[str, str], set[tuple[Path, int]]] = {}
    for path, _rel, scan in scans:
        for _cmt, anchor, spec_path, scenario_id in scan.annotations:
            tests_of.setdefault((spec_path, scenario_id), set()).add((path, anchor))
    return [
        (spec_path, sid, sorted(tests))
        for (spec_path, sid), tests in sorted(tests_of.items())
        if len(tests) > 1
    ]


def find_bare_scenario_references(
    texts: list[tuple[Path, str]],
    spec_names: frozenset[str],
) -> list[tuple[Path, int, str]]:
    """`Scenario N.N` mentions with no spec file name on the same line.

    `spec_names` are the file names of the specs, such as `games.md`.

    A spec heading `#### Scenario N.N:` is the declaration, not a reference.
    """
    violations: list[tuple[Path, int, str]] = []
    for path, text in texts:
        for lineno, line in enumerate(text.splitlines(), start=1):
            if not SCENARIO_MENTION_RE.search(line):
                continue
            if SCENARIO_RE.match(line) or any(name in line for name in spec_names):
                continue
            violations.append((path, lineno, line.strip()))
    return violations


def read_reference_texts() -> list[tuple[Path, str]]:
    """The files that the reference rule covers: all of `tests/` and `docs/specs/`."""
    texts: list[tuple[Path, str]] = []
    for root in (ENGINE_ROOT / "tests", SPECS_DIR):
        for path in sorted(p for p in root.rglob("*") if p.is_file()):
            if "__pycache__" in path.parts:
                continue
            try:
                texts.append((path, path.read_text(encoding="utf-8")))
            except UnicodeDecodeError:
                continue
            except OSError as exc:
                print(f"Error reading {path}: {exc}", file=sys.stderr)
                sys.exit(2)
    return texts


def count_quarantine_tests() -> int:
    total = 0
    for path in sorted(
        (ENGINE_ROOT / "tests" / "http" / "requires_migration").rglob("*.rs")
    ):
        try:
            text = path.read_text(encoding="utf-8")
        except OSError as exc:
            print(f"Error reading test {path}: {exc}", file=sys.stderr)
            sys.exit(2)
        total += sum(1 for line in text.splitlines() if TEST_ATTR_RE.match(line))
    return total


def main() -> int:
    if not SPECS_DIR.exists():
        print(f"Error: specs directory not found: {SPECS_DIR}", file=sys.stderr)
        return 2
    for test_dir in TEST_DIRS:
        if not test_dir.exists():
            rel = test_dir.relative_to(ENGINE_ROOT)
            print(f"Error: test directory not found: {rel}", file=sys.stderr)
            return 2

    spec_files = sorted(SPECS_DIR.glob("*.md"))
    if not spec_files:
        print(f"No spec files found in {SPECS_DIR}", file=sys.stderr)
        return 2

    # Keyed by (spec_path, scenario_id): the same ID in two specs is two keys
    # that must each be covered.
    declared: set[tuple[str, str]] = set()
    duplicates: list[tuple[str, str, list[int]]] = []
    for spec in spec_files:
        spec_rel = str(spec.relative_to(ENGINE_ROOT))
        declarations = parse_spec_scenarios(spec)
        for sid, lines in find_duplicate_declarations(declarations):
            duplicates.append((spec_rel, sid, lines))
        for _lineno, sid in declarations:
            declared.add((spec_rel, sid))

    covered: dict[tuple[str, str], list[tuple[Path, int]]] = {}
    orphans: list[tuple[Path, int, str, str]] = []

    test_files = sorted(
        f for test_dir in TEST_DIRS for f in test_dir.rglob("*.rs")
    )
    scans = [
        (path, path.relative_to(ENGINE_ROOT), scan_test_file(path))
        for path in test_files
    ]
    for _path, _rel, scan in scans:
        for _cmt, _attr, spec_path, scenario_id in scan.annotations:
            pair = (spec_path, scenario_id)
            if pair in declared:
                covered.setdefault(pair, []).append((_path, _cmt))
            else:
                orphans.append((_path, _cmt, spec_path, scenario_id))

    gaps = sorted(declared - set(covered.keys()))
    declared_count = len(declared)
    covered_count = len(covered)
    gap_count = len(gaps)
    orphan_count = len(orphans)
    untagged = find_untagged_tests(scans)
    surface = find_surface_violations(scans)
    unwired = find_unwired_checks(scans)
    quarantine = count_quarantine_tests()
    pin_problem = quarantine_pin_problem(quarantine, REQUIRES_MIGRATION_TEST_COUNT)

    print(
        f"{declared_count} declared, {covered_count} covered, "
        f"{gap_count} gap(s), {orphan_count} orphan(s), "
        f"{len(untagged)} untagged, {len(unwired)} unwired, "
        f"{len(surface)} surface mismatch(es), "
        f"quarantine {quarantine}/{REQUIRES_MIGRATION_TEST_COUNT}"
    )

    multi_tag = find_multi_tag_tests(scans)
    with_several_tests = find_scenarios_with_several_tests(scans)
    bare_references = find_bare_scenario_references(
        read_reference_texts(), frozenset(spec.name for spec in spec_files)
    )
    print(
        f"{len(with_several_tests)} scenario(s) with several tests, "
        f"{len(multi_tag)} multi-tag test(s), "
        f"{len(duplicates)} duplicate declaration(s), "
        f"{len(bare_references)} bare scenario reference(s)"
    )

    if with_several_tests:
        print(
            "\nScenarios with several tests (a scenario has one test: merge the "
            "tests, or split the scenario; see STRATEGY.md \"SCENARIO tags\"):"
        )
        for spec_path, sid, tests in with_several_tests:
            print(f"  [{spec_path}] {sid}")
            for path, lineno in tests:
                print(f"    {path.relative_to(ENGINE_ROOT)}:{lineno}")

    if multi_tag:
        print("\nMulti-tag (a test carries one tag):")
        for path, lineno, tags in multi_tag:
            rel = path.relative_to(ENGINE_ROOT)
            cited = ", ".join(f"[{spec}] {sid}" for spec, sid in tags)
            print(f"  {rel}:{lineno}  {cited}")

    if duplicates:
        print("\nDuplicate declarations (a spec file declares a number once):")
        for spec_rel, sid, lines in duplicates:
            print(f"  {spec_rel}  {sid}  at lines {', '.join(map(str, lines))}")

    if bare_references:
        print(
            "\nBare scenario references (name the spec file, such as "
            "`story_log.md`, on the line of each `Scenario N.N`):"
        )
        for path, lineno, line in bare_references:
            print(f"  {path.relative_to(ENGINE_ROOT)}:{lineno}  {line}")

    if gaps:
        print("\nGaps (declared scenario has no covering test):")
        for spec_rel, sid in gaps:
            print(f"  {spec_rel}  {sid}")

    if orphans:
        print("\nOrphans (test annotation references undeclared scenario):")
        for path, lineno, spec_path, sid in orphans:
            rel = path.relative_to(ENGINE_ROOT)
            print(f"  {rel}:{lineno}  [{spec_path}] {sid}")

    if untagged:
        print(
            "\nUntagged (tag-rule test carries no SCENARIO tag; see "
            "TAG_EXEMPT_* in this script):"
        )
        for path, lineno, fn_name in untagged:
            rel = path.relative_to(ENGINE_ROOT)
            print(f"  {rel}:{lineno}  {fn_name}")

    if unwired:
        print(
            "\nUnwired (stub check that no `run_*` runner in its file calls):"
        )
        for path, lineno, fn_name in unwired:
            rel = path.relative_to(ENGINE_ROOT)
            print(f"  {rel}:{lineno}  {fn_name}")

    if surface:
        print(
            "\nSurface mismatches (tag's spec surface does not match its "
            "test directory; see STRATEGY.md \"SCENARIO tags\"):")
        for path, lineno, spec_path, reason in surface:
            rel = path.relative_to(ENGINE_ROOT)
            print(f"  {rel}:{lineno}  [{spec_path}]  {reason}")

    if pin_problem:
        print(f"\n{pin_problem}")

    if (
        with_several_tests
        or multi_tag
        or duplicates
        or bare_references
        or gap_count > 0
        or orphan_count > 0
        or untagged
        or unwired
        or surface
        or pin_problem
    ):
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())

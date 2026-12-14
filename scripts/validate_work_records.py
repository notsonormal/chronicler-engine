"""Validate the links of the work records under `work/`, and the links and `work/` paths that docs and skills cite.

The rules of the records are in `docs/agents/issue-tracker.md`. Four checks,
all errors:

  BROKEN_RECORD_LINK  — a relative link in a live record does not resolve.
                        The live records are each `map.md`, the other `.md`
                        beside it, the tickets of a map, the one-off issues,
                        the wiki and the plans. Assets and `work/_closed/`
                        are history and are not checked. Links inside fenced
                        code and HTML comments are not links, so the
                        `(link)` placeholder of the wayfinder template
                        passes.
  BROKEN_DOC_LINK     — a relative link in a root `*.md` file, a `.md` under
                        `docs/` or a `.md` under `.agents/skills/` does not
                        resolve.
  STALE_WORK_PATH     — a backticked `work/…` or `old-docs/…` path in a root
                        `*.md` file, `docs/` or `.agents/skills/` does not exist.
                        A path is cut
                        back to its part before a `<placeholder>`, a glob
                        or `…`, so `work/issues/<status>/` checks
                        `work/issues`.

  WORK_RECORD_FIELD   — a live record breaks a field rule of the tracker doc.
                        Assets and the closed maps are not checked, except
                        for one rule on each closed `map.md`. The rules:
                        a map `Status:` is `open` or `closed`; a map in
                        `work/wayfinder-maps/` is not `closed`, because a
                        closed map moves to `work/_closed/`; a map in
                        `work/_closed/` is not `open` (an old-layout map
                        there may have no `Status:` line); a ticket `Status:`
                        is `open`, `claimed` or `resolved`; a one-off issue has
                        no `Status:` line, and its `NN` number is unique across
                        `work/issues/*/`; a ticket or one-off issue file name
                        matches `NN-<slug>.md`; an open map has the headings
                        Destination, Notes, Decisions so far, Not yet specified
                        and Out of scope; a ticket `Type:` starts with research,
                        prototype, grilling, task or build; the leading numbers
                        of a ticket `Blocked by:` line name tickets of the same
                        map.

An issue that changes status moves with `scripts/move_issue.py`, and a map
that closes moves with `scripts/close_map.py`. Each script rewrites the links
to what it moves. A move by hand fails the first check.

Exit codes:
    0  every link and every cited path resolves
    1  a violation above

Run from anywhere:
    python scripts/validate_work_records.py
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path
from typing import NamedTuple

from work_records import (
    BACKTICK_SPAN,
    CLOSED_MAPS,
    STATUS_FOLDERS,
    TextLine,
    citing_files,
    iter_links,
    lines_outside_fences,
    link_resolves,
)

ENGINE_ROOT = Path(__file__).resolve().parent.parent
WORK_DIR_NAME = "work"

# A part that stands for many paths: a placeholder, a glob, an ellipsis, or the `NN` of an issue number.
PATTERN_PART = re.compile(r"[<>*{}\[\]]|\.\.\.|…|^NN")
WORK_PATH_TOKEN = re.compile(r"(?<![\w/.-])((?:work|old-docs)(?:/[^\s`'\"),;:]*)?)")

MAP_STATUSES = ("open", "closed")
TICKET_STATUSES = ("open", "claimed", "resolved")
TICKET_TYPES = ("research", "prototype", "grilling", "task", "build")
# The type is the first word of the value: it ends the value, or a space or `(` follows it.
TICKET_TYPE_VALUE = re.compile(rf"^(?:{'|'.join(TICKET_TYPES)})(?:$|[ (])")
MAP_HEADINGS = ("Destination", "Notes", "Decisions so far", "Not yet specified", "Out of scope")
RECORD_FILE_NAME = re.compile(r"^\d{2,}-[a-z0-9-]+\.md$")
FIELD_LINE = re.compile(r"^(Status|Type|Blocked by):[ \t]*(.*?)\s*$")
HEADING_LINE = re.compile(r"^#{1,6}[ \t]+(.*?)\s*$")
NUMBER_PREFIX = re.compile(r"^(\d+)-")
LEADING_NUMBERS = re.compile(r"^\d+(?:\s*,\s*\d+)*")


class RecordViolation(NamedTuple):
    rule: str
    path: Path
    line: int
    detail: str


def live_record_files(root: Path) -> list[Path]:
    """The live records of `work/`: maps, the files beside them, tickets, one-off issues, the wiki and the plans."""
    work = root / WORK_DIR_NAME
    files: set[Path] = set()
    files.update(work.glob("wayfinder-maps/*/*.md"))
    files.update(work.glob("wayfinder-maps/*/issues/*.md"))
    for folder in STATUS_FOLDERS:
        files.update(work.glob(f"issues/{folder}/*.md"))
    files.update(work.glob("wiki/**/*.md"))
    files.update(work.glob("plans/**/*.md"))
    return sorted(path for path in files if path.is_file())


def check_record_links(file: Path, root: Path, rule: str = "BROKEN_RECORD_LINK") -> list[RecordViolation]:
    text = file.read_text(encoding="utf-8")
    return [
        RecordViolation(rule, file.relative_to(root), link.line, link.target)
        for link in iter_links(text)
        if not link_resolves(file, link.target)
    ]


def checked_prefix(token: str) -> str:
    """The part of a cited path before its first placeholder, glob or ellipsis part, with no trailing `/`."""
    kept: list[str] = []
    for part in token.rstrip("/").split("/"):
        if not part or PATTERN_PART.search(part):
            break
        kept.append(part)
    return "/".join(kept)


def check_cited_work_paths(file: Path, root: Path) -> list[RecordViolation]:
    try:
        text = file.read_text(encoding="utf-8")
    except UnicodeDecodeError:
        return []
    violations: list[RecordViolation] = []
    for line in lines_outside_fences(text):
        for span in BACKTICK_SPAN.finditer(line.text):
            for token in WORK_PATH_TOKEN.finditer(span.group(1)):
                prefix = checked_prefix(token.group(1))
                if not (root / prefix).exists():
                    violations.append(
                        RecordViolation("STALE_WORK_PATH", file.relative_to(root), line.number, token.group(1))
                    )
    return violations


def _starts_outside_comment(line: TextLine) -> bool:
    """True when the line begins with text outside an HTML comment: a visible span of it starts at column 0 and is not empty.

    A field or heading is read only at the start of a line, so a line that opens inside a
    comment, or with a comment, never holds one.
    """
    return any(start == 0 < end for start, end in line.visible)


def _visible_lines(text: str) -> list[TextLine]:
    """The lines outside fenced code that start outside an HTML comment."""
    return [line for line in lines_outside_fences(text) if _starts_outside_comment(line)]


def _fields(text: str) -> dict[str, list[tuple[int, str]]]:
    """Every `Status:`, `Type:` and `Blocked by:` line of a record, as name → [(line, value)] in text order."""
    found: dict[str, list[tuple[int, str]]] = {}
    for line in _visible_lines(text):
        match = FIELD_LINE.match(line.text)
        if match:
            found.setdefault(match.group(1), []).append((line.number, match.group(2)))
    return found


def _check_status(file: Path, root: Path, fields: dict[str, list[tuple[int, str]]], kind: str, allowed: tuple[str, ...]) -> list[RecordViolation]:
    """Every `Status:` line of a map or ticket holds an allowed value, and the record has one."""
    names = ", ".join(f"`{value}`" for value in allowed)
    lines = fields.get("Status") or [(1, "(missing)")]
    return [
        _field_violation(file, root, line, f"{kind} `Status: {value}` must be one of {names}; put other text under `## Comments`")
        for line, value in lines
        if value not in allowed
    ]


def _field_violation(file: Path, root: Path, line: int, detail: str) -> RecordViolation:
    return RecordViolation("WORK_RECORD_FIELD", file.relative_to(root), line, detail)


def _check_name(file: Path, root: Path) -> list[RecordViolation]:
    if RECORD_FILE_NAME.match(file.name):
        return []
    return [_field_violation(file, root, 1, f"file name `{file.name}` must match NN-<slug>.md (lowercase, digits, hyphens)")]


def check_map_fields(file: Path, root: Path) -> list[RecordViolation]:
    text = file.read_text(encoding="utf-8")
    fields = _fields(text)
    violations = _check_status(file, root, fields, "map", MAP_STATUSES)
    violations.extend(
        _field_violation(
            file, root, line, f"a closed map moves to `work/_closed/`: run `python scripts/close_map.py {file.parent.name}`"
        )
        for line, value in fields.get("Status", [])
        if value == "closed"
    )
    if ("Status" in fields) and fields["Status"][0][1] == "open":
        headings = {m.group(1) for line in _visible_lines(text) if (m := HEADING_LINE.match(line.text))}
        for heading in MAP_HEADINGS:
            if heading not in headings:
                violations.append(_field_violation(file, root, 1, f"open map has no `{heading}` heading; add it"))
    return violations


def check_closed_map_fields(root: Path) -> list[RecordViolation]:
    """A map in `work/_closed/` is not `open`; an old-layout map with no `Status:` line passes."""
    violations: list[RecordViolation] = []
    for file in sorted((root / CLOSED_MAPS).glob("*/map.md")):
        for line, value in _fields(file.read_text(encoding="utf-8")).get("Status", []):
            if value == "open":
                violations.append(
                    _field_violation(file, root, line, "a map in `work/_closed/` is closed: set `Status: closed`")
                )
    return violations


def check_ticket_fields(file: Path, root: Path, ticket_numbers: set[int]) -> list[RecordViolation]:
    fields = _fields(file.read_text(encoding="utf-8"))
    violations = _check_name(file, root) + _check_status(file, root, fields, "ticket", TICKET_STATUSES)
    line, value = (fields.get("Type") or [(1, "(missing)")])[0]
    if not TICKET_TYPE_VALUE.match(value):
        violations.append(
            _field_violation(file, root, line, f"ticket `Type: {value}` must start with research, prototype, grilling, task or build")
        )
    if "Blocked by" in fields:
        line, value = fields["Blocked by"][0]
        leading = LEADING_NUMBERS.match(value)
        for number in re.findall(r"\d+", leading.group(0)) if leading else []:
            if int(number) not in ticket_numbers:
                violations.append(
                    _field_violation(file, root, line, f"`Blocked by` names `{number}`, which is no ticket of this map")
                )
    return violations


def check_issue_fields(files: list[Path], root: Path) -> list[RecordViolation]:
    """The one-off issue rules: no `Status:` line, a valid file name and a number that no other issue has."""
    violations: list[RecordViolation] = []
    by_number: dict[int, list[Path]] = {}
    for file in files:
        violations.extend(_check_name(file, root))
        for line, _ in _fields(file.read_text(encoding="utf-8")).get("Status", []):
            violations.append(
                _field_violation(file, root, line, "a one-off issue has no `Status:` line; its folder is its status")
            )
        number = NUMBER_PREFIX.match(file.name)
        if number:
            by_number.setdefault(int(number.group(1)), []).append(file)
    for number, group in sorted(by_number.items()):
        if len(group) > 1:
            names = ", ".join(file.relative_to(root).as_posix() for file in group)
            violations.extend(
                _field_violation(file, root, 1, f"issue number {number:02d} is not unique: {names}; renumber one") for file in group
            )
    return violations


def classify_record(file: Path, root: Path) -> str | None:
    """What kind of record `file` is for the field rules: `map`, `ticket`, `issue`, or None for a record with no field rules."""
    parts = file.relative_to(root / WORK_DIR_NAME).parts
    if parts[0] == "wayfinder-maps" and len(parts) == 3 and parts[2] == "map.md":
        return "map"
    if parts[0] == "wayfinder-maps" and len(parts) == 4 and parts[2] == "issues":
        return "ticket"
    if parts[0] == "issues" and len(parts) == 3:
        return "issue"
    return None


def check_record_fields(root: Path, records: list[Path]) -> list[RecordViolation]:
    """Send each of `records` to the field rules of its kind; a ticket may block only on a ticket of its own map."""
    kinds = {file: classify_record(file, root) for file in records}
    violations: list[RecordViolation] = []
    ticket_numbers: dict[Path, set[int]] = {}
    for file, kind in kinds.items():
        if kind == "ticket" and (m := NUMBER_PREFIX.match(file.name)):
            ticket_numbers.setdefault(file.parent, set()).add(int(m.group(1)))
    for file, kind in sorted(kinds.items()):
        if kind == "map":
            violations.extend(check_map_fields(file, root))
        elif kind == "ticket":
            violations.extend(check_ticket_fields(file, root, ticket_numbers.get(file.parent, set())))
    violations.extend(check_issue_fields(sorted(file for file, kind in kinds.items() if kind == "issue"), root))
    return violations


def validate(root: Path, records: list[Path] | None = None) -> list[RecordViolation]:
    if records is None:
        records = live_record_files(root)
    violations: list[RecordViolation] = []
    for file in records:
        violations.extend(check_record_links(file, root))
    violations.extend(check_record_fields(root, records))
    violations.extend(check_closed_map_fields(root))
    for file in citing_files(root):
        if file.suffix == ".md":
            violations.extend(check_record_links(file, root, "BROKEN_DOC_LINK"))
        violations.extend(check_cited_work_paths(file, root))
    return violations


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=ENGINE_ROOT, help="repo root (default: this checkout)")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    records = live_record_files(root)
    violations = validate(root, records)
    for violation in violations:
        print(f"{violation.path}:{violation.line}: {violation.rule}: {violation.detail}")
    if violations:
        print(f"\n{len(violations)} work-record violation(s).")
        return 1
    print(f"Work records OK ({len(records)} live records checked).")
    return 0


if __name__ == "__main__":
    sys.exit(main())

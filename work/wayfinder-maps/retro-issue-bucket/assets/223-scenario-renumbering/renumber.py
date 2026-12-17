"""One-off conversion of spec scenario numbers from `N.M` to plain whole numbers.

Ticket: work/wayfinder-maps/retro-issue-bucket/issues/223-build-renumber-scenarios-per-spec-file.md

Each spec file under `docs/specs/` that still has `N.M` headings is numbered
1, 2, 3, ... in file order. Every old number is rewritten where its context
marks it as a scenario:

- a heading (`#### Scenario 8.1: ...`);
- a tag (`// [docs/specs/x.md] SCENARIO: 8.1`);
- a list after `Scenario` / `Scenarios` (`Scenarios 45.1, 45.3 and 46.32-46.34`);
- a list after a spec file name (`games.md 20.37`, `` `actions.md` 3.x and 6.8 ``);
- a bare parenthesised number in a test file that mirrors one spec
  (`(30.23)` in `tests/browser/stub/story_log.rs`). It gains a spec file name.

The file is the one named on the line: the first spec file name after the
number, else the nearest one before it. With no file named, the file is the one
that declares the old number. A number that two files declare (five of them)
needs a named file.

A range (`46.32-46.34`, `41.18 to 41.22`) and a wildcard (`41.x`) stand for the
declared numbers they cover, in old numeric order. When their new numbers are
consecutive, the range stays a range (`a-b`, `a to b`). Otherwise it becomes an
explicit list.

The script reports and does not change:

- UNPLACED: a number in a scenario context that it cannot place. If there is
  one, the script writes nothing: fix the line by hand and run it again.
- OUTSIDE: a declared old number (or `N.x` of a declared `N`) that it saw
  outside those contexts. It is usually a plain decimal such as `cycles=2.5`.

It does not touch `work/` and `old-docs/`. It writes the old-to-new table to
`table.md` beside this file. With no `N.M` heading left in `docs/specs/`, it
changes nothing.

Run from the repository root:
    python work/wayfinder-maps/retro-issue-bucket/assets/223-scenario-renumbering/renumber.py --check
    python work/wayfinder-maps/retro-issue-bucket/assets/223-scenario-renumbering/renumber.py
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ENGINE_ROOT = Path(__file__).resolve().parents[5]
SPECS_DIR = ENGINE_ROOT / "docs" / "specs"
ROOTS = [
    ENGINE_ROOT / "docs" / "specs",
    ENGINE_ROOT / "tests",
    ENGINE_ROOT / "docs" / "diataxis",
    ENGINE_ROOT / ".agents" / "skills",
]
SKIP_DIRS = {"__pycache__", "node_modules", "target", ".git"}
TABLE_PATH = Path(__file__).with_name("table.md")

HEADING_RE = re.compile(r"^(#{1,6}\s+Scenario\s+)(\d+\.\d+)\b")
WHOLE_HEADING_RE = re.compile(r"^#{1,6}\s+Scenario\s+\d+\s*:")
TAG_RE = re.compile(r"\[([^\]]+)\]\s*SCENARIO:\s*")
SCENARIO_WORD_RE = re.compile(r"(?<![\w-])Scenarios?[ \t]+(?=\d)", re.IGNORECASE)
SPEC_NAME_RE = re.compile(r"(?<![\w-])([a-z_]+\.md)\b")
PAREN_RE = re.compile(r"\((\d+\.\d+)\)")

NUMBER = r"(\d+)\.(\d+|x)(?![\w]|\.\d)"
ITEM_RE = re.compile(
    rf"(?<![\w.]){NUMBER}(?:(-|\s+to\s+|–)(\d+)\.(\d+)(?![\w]|\.\d))?"
)
SEPARATOR_RE = re.compile(r",\s+and\s+|,\s+|\s+and\s+|\s+or\s+")
DECIMAL_RE = re.compile(rf"(?<![\w.])(\d+)\.(\d+|x)(?![\w]|\.\d)")

Key = tuple[int, int]


def key_of(old: str) -> Key:
    major, minor = old.split(".")
    return int(major), int(minor)


class Table:
    """The old-to-new mapping of every spec file being converted."""

    def __init__(self) -> None:
        self.new_of: dict[tuple[str, str], int] = {}
        self.order: dict[str, list[str]] = {}
        self.declarers: dict[str, list[str]] = {}

    def add_spec(self, name: str, olds: list[str]) -> None:
        self.order[name] = olds
        for index, old in enumerate(olds, start=1):
            self.new_of[(name, old)] = index
            self.declarers.setdefault(old, []).append(name)

    def members(self, name: str, low: Key, high: Key) -> list[str]:
        return [o for o in self.order[name] if low <= key_of(o) <= high]

    def prefix_members(self, name: str, prefix: int) -> list[str]:
        return [o for o in self.order[name] if key_of(o)[0] == prefix]

    def files_with_prefix(self, prefix: int) -> list[str]:
        return [n for n, olds in self.order.items() if self.prefix_members(n, prefix)]

    def declared_prefixes(self) -> set[int]:
        return {key_of(o)[0] for o in self.declarers}


def read_text(path: Path) -> str | None:
    try:
        return path.read_text(encoding="utf-8")
    except UnicodeDecodeError:
        return None


def collect_files() -> list[Path]:
    files: list[Path] = []
    for root in ROOTS:
        for path in sorted(root.rglob("*")):
            if not path.is_file() or SKIP_DIRS & set(path.parts):
                continue
            files.append(path)
    return files


def build_table() -> Table:
    table = Table()
    for spec in sorted(SPECS_DIR.glob("*.md")):
        text = read_text(spec) or ""
        lines = text.split("\n")
        olds = [m.group(2) for line in lines if (m := HEADING_RE.match(line))]
        if not olds:
            continue
        if any(WHOLE_HEADING_RE.match(line) for line in lines):
            sys.exit(
                f"{spec.name} holds both whole-number and N.M headings: "
                "numbering the N.M ones from 1 would clash with the whole numbers. "
                "Nothing written; this migration needs its own design."
            )
        if len(set(olds)) != len(olds):
            sys.exit(f"{spec.name} declares one old number twice; fix it first")
        table.add_spec(spec.name, olds)
    return table


def mirror_spec(rel: Path, spec_names: set[str]) -> str | None:
    """The spec that a test file mirrors, by tests/STRATEGY.md "SCENARIO tags"."""
    parts = rel.parts
    if parts[:2] == ("tests", "browser") and rel.suffix == ".rs":
        name = f"browser_{rel.stem}.md"
    elif parts[:2] == ("tests", "http") and rel.suffix == ".rs":
        name = f"{rel.stem}.md"
    else:
        return None
    return name if name in spec_names else None


class Conversion:
    def __init__(self, table: Table) -> None:
        self.table = table
        self.spec_names = set(table.order)
        # Every spec file name, converted or not, to find the file of a line.
        self.all_spec_names = {p.name for p in SPECS_DIR.glob("*.md")}
        self.unplaced: list[str] = []
        self.outside: list[str] = []
        self.range_notes: list[str] = []
        self.changes: dict[Path, str] = {}

    def fail(self, where: str, token: str, why: str, line: str) -> None:
        self.unplaced.append(f"{where}: {token}: {why}\n    {line.strip()[:200]}")

    def resolve_file(self, line: str, start: int, end: int, forced: str | None) -> str | None:
        if forced:
            return forced
        after = [m for m in SPEC_NAME_RE.finditer(line, end) if m.group(1) in self.all_spec_names]
        if after:
            return after[0].group(1)
        before = [m for m in SPEC_NAME_RE.finditer(line, 0, start) if m.group(1) in self.all_spec_names]
        return before[-1].group(1) if before else None

    def place_one(self, name: str | None, old: str) -> tuple[str, str | None]:
        """Return (file, problem) for one old number."""
        declarers = self.table.declarers.get(old, [])
        if name is not None:
            if (name, old) in self.table.new_of:
                return name, None
            if name not in self.table.order:
                return name, f"{name} has no N.M heading to convert"
            return name, f"{name} does not declare {old} (declared in: {', '.join(declarers) or 'no file'})"
        if len(declarers) == 1:
            return declarers[0], None
        if not declarers:
            return "", f"no spec declares {old}"
        return "", f"{old} is declared by {', '.join(declarers)} and the line names no file"

    def render_item(self, m: re.Match[str], name: str | None, where: str, line: str) -> str | None:
        major, minor = int(m.group(1)), m.group(2)
        token = m.group(0)
        sign = m.group(3)
        if minor == "x":
            file = name
            if file is None:
                files = self.table.files_with_prefix(major)
                if len(files) != 1:
                    self.fail(where, token, f"wildcard of prefix {major} sits in {len(files)} files and the line names none", line)
                    return None
                file = files[0]
            if file not in self.table.order:
                self.fail(where, token, f"{file} has no N.M heading to convert", line)
                return None
            olds = self.table.prefix_members(file, major)
            if not olds:
                self.fail(where, token, f"{file} has no scenario of prefix {major}", line)
                return None
            return self.render_members(file, olds, "-", token, where)
        old = f"{major}.{minor}"
        if sign is None:
            file, problem = self.place_one(name, old)
            if problem:
                self.fail(where, token, problem, line)
                return None
            return str(self.table.new_of[(file, old)])
        high_old = f"{m.group(4)}.{m.group(5)}"
        file, problem = self.place_one(name, old)
        if problem:
            self.fail(where, token, problem, line)
            return None
        if (file, high_old) not in self.table.new_of:
            self.fail(where, token, f"the end of the range, {high_old}, is not declared in {file}", line)
            return None
        olds = self.table.members(file, key_of(old), key_of(high_old))
        return self.render_members(file, olds, sign, token, where)

    def render_members(self, file: str, olds: list[str], sign: str, token: str, where: str) -> str:
        news = sorted(self.table.new_of[(file, o)] for o in olds)
        if len(news) == 1:
            text = str(news[0])
        elif news == list(range(news[0], news[0] + len(news))):
            joiner = " to " if sign.strip() == "to" else "-"
            text = f"{news[0]}{joiner}{news[-1]}"
        elif len(news) == 2:
            text = f"{news[0]} and {news[1]}"
        else:
            text = ", ".join(map(str, news[:-1])) + f" and {news[-1]}"
        self.range_notes.append(f"{where}: {token} ({file}) -> {text}")
        return text

    def convert_list(self, line: str, pos: int, forced: str | None, where: str, taken: set[int]) -> list[tuple[int, int, str]]:
        """Parse a number list that starts at `pos` and return its replacements."""
        items: list[re.Match[str]] = []
        m = ITEM_RE.match(line, pos)
        while m:
            items.append(m)
            sep = SEPARATOR_RE.match(line, m.end())
            m = ITEM_RE.match(line, sep.end()) if sep else None
        edits: list[tuple[int, int, str]] = []
        if not items:
            return edits
        name = self.resolve_file(line, items[0].start(), items[-1].end(), forced)
        for item in items:
            if item.start() in taken:
                continue
            new = self.render_item(item, name, where, line)
            taken.update(range(item.start(), item.end()))
            if new is not None:
                edits.append((item.start(), item.end(), new))
        return edits

    def convert_line(self, rel: Path, lineno: int, line: str, own_spec: str | None) -> str:
        where = f"{rel}:{lineno}"
        edits: list[tuple[int, int, str]] = []
        taken: set[int] = set()

        heading = HEADING_RE.match(line)
        if heading and own_spec in self.table.order:
            new = self.table.new_of[(own_spec, heading.group(2))]
            edits.append((heading.start(2), heading.end(2), str(new)))
            taken.update(range(heading.start(2), heading.end(2)))
        tag = TAG_RE.search(line)
        if tag:
            spec = Path(tag.group(1)).name
            edits += self.convert_list(line, tag.end(), spec, where, taken) if ITEM_RE.match(line, tag.end()) else []
        for m in SCENARIO_WORD_RE.finditer(line):
            if m.end() not in taken:
                edits += self.convert_list(line, m.end(), None, where, taken)
        for m in SPEC_NAME_RE.finditer(line):
            if m.group(1) not in self.all_spec_names:
                continue
            tail = re.compile(r"[`'\"]*[ \t]+").match(line, m.end())
            if tail and ITEM_RE.match(line, tail.end()) and tail.end() not in taken:
                edits += self.convert_list(line, tail.end(), m.group(1), where, taken)
        mirror = mirror_spec(rel, self.spec_names)
        if mirror:
            for m in PAREN_RE.finditer(line):
                if m.start(1) in taken:
                    continue
                old = m.group(1)
                if (mirror, old) in self.table.new_of:
                    new = self.table.new_of[(mirror, old)]
                    edits.append((m.start(), m.end(), f"(Scenario {new} of `docs/specs/{mirror}`)"))
                    taken.update(range(m.start(), m.end()))

        declared = set(self.table.declarers)
        prefixes = self.table.declared_prefixes()
        for m in DECIMAL_RE.finditer(line):
            if m.start() in taken:
                continue
            token = m.group(0)
            if (m.group(2) == "x" and int(m.group(1)) in prefixes) or token in declared:
                self.outside.append(f"{where}: {token}\n    {line.strip()[:200]}")

        for start, end, text in sorted(edits, reverse=True):
            line = line[:start] + text + line[end:]
        return line

    def convert_file(self, path: Path, text: str) -> str:
        rel = path.relative_to(ENGINE_ROOT)
        own_spec = path.name if path.parent == SPECS_DIR else None
        lines = text.split("\n")
        out = [self.convert_line(rel, i, line, own_spec) for i, line in enumerate(lines, start=1)]
        return "\n".join(out)

    def run(self) -> None:
        for path in collect_files():
            text = read_text(path)
            if text is None:
                continue
            converted = self.convert_file(path, text)
            if converted != text:
                self.changes[path] = converted


def merge_table_rows(table: Table) -> list[str]:
    """Keep the rows of an earlier migration, add this one's."""
    rows: dict[str, list[tuple[int, str]]] = {}
    if TABLE_PATH.exists():
        for line in TABLE_PATH.read_text(encoding="utf-8").splitlines():
            cells = [c.strip() for c in line.strip("|").split("|")]
            if len(cells) == 3 and cells[2].isdigit() and cells[0].endswith(".md"):
                if cells[0] not in table.order:
                    rows.setdefault(cells[0], []).append((int(cells[2]), cells[1]))
    for name, olds in table.order.items():
        rows[name] = [(table.new_of[(name, o)], o) for o in olds]
    lines = [
        "# Scenario numbers: old to new",
        "",
        "Written by `renumber.py`. A new number is the place of the heading in its spec file.",
        "Look up an old citation by spec file and old number.",
        "",
        "| Spec file | Old | New |",
        "|---|---|---|",
    ]
    for name in sorted(rows):
        for new, old in sorted(rows[name]):
            lines.append(f"| {name} | {old} | {new} |")
    return lines


def main() -> int:
    check_only = "--check" in sys.argv[1:]
    table = build_table()
    if not table.order:
        print("No spec file has an N.M heading: nothing to convert.")
        return 0
    conversion = Conversion(table)
    conversion.run()

    print(f"Spec files to convert: {len(table.order)}; headings: {sum(map(len, table.order.values()))}")
    print(f"Files that change: {len(conversion.changes)}")
    print(f"\nRANGES AND WILDCARDS rewritten ({len(conversion.range_notes)}):")
    for note in conversion.range_notes:
        print(f"  {note}")
    print(f"\nUNPLACED ({len(conversion.unplaced)}):")
    for item in conversion.unplaced:
        print(f"  {item}")
    print(f"\nOUTSIDE a scenario context ({len(conversion.outside)}):")
    for item in conversion.outside:
        print(f"  {item}")

    if conversion.unplaced:
        print("\nNothing written: place the UNPLACED numbers by hand and run again.")
        return 1
    if check_only:
        print("\n--check: nothing written.")
        return 0
    for path, text in conversion.changes.items():
        path.write_text(text, encoding="utf-8")
    TABLE_PATH.write_text("\n".join(merge_table_rows(table)) + "\n", encoding="utf-8")
    print(f"\nWrote {len(conversion.changes)} files and {TABLE_PATH.relative_to(ENGINE_ROOT)}.")
    return 0


if __name__ == "__main__":
    sys.exit(main())

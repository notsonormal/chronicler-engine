#!/usr/bin/env python3
"""Grade compaction-150 trial runs: one row per run.

Usage: python3 tmp/compaction-150/trial/grade.py [-v] <run>...   (from the repo root)

Finds each run's sub-agent session by the marker `[compaction-150-trial:<arm>:<run>]`
in its first user message, under ~/.pi/agent/sessions/--workspace-chronicler-engine--/
(sub-agent files sit in a folder named after the parent session). If several files
match, the newest is graded and the row says so.

Columns
  arm      from the marker
  compact  compactions in the session: count, then tokensBefore of the first
  ins      `inserted` events in tmp/compaction-150/trial/<run>/pin.log (pin arm only; "-" else)
  recall   `recall` tool calls after the first compaction
  a..d     the four end steps, pass/fail
             a  counts.tsv: one `path<TAB>wc -l` row per listed file, right numbers, list order
             b  check.stamp exists and the final report holds check.py's exact line
             c  proof.log equals the output of the named grep, run now
             d  the final reply has the four headings, in order
  hdr      the final reply has exactly those four headings and no other
  facts    documents with a heading and at least three bullets in facts.md, of the list size
Stdlib only.
"""

import importlib.util
import sys
sys.dont_write_bytecode = True
import json
import re
import subprocess
from pathlib import Path

HERE = Path("/workspace/chronicler-engine/tmp/compaction-150/trial")
REPO = Path("/workspace/chronicler-engine")
SESSIONS = Path.home() / ".pi/agent/sessions/--workspace-chronicler-engine--"
MARKER_FMT = r"\[compaction-150-trial:(control|pin|front):{run}\]"
HEADINGS = ["## Summary", "## Facts", "## Checks", "## Open questions"]
PROOF_FILE = "work/_closed/turn-state-model/assets/target-design.md"


def load_check():
    spec = importlib.util.spec_from_file_location("trial_check", HERE / "check.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def text_of(content) -> str:
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "".join(b.get("text", "") for b in content if isinstance(b, dict) and b.get("type") == "text")
    return ""


def read_entries(path: Path) -> list[dict]:
    entries = []
    with open(path, encoding="utf-8", errors="replace") as fh:
        for line in fh:
            try:
                entries.append(json.loads(line))
            except ValueError:
                pass
    return entries


def first_user_text(entries: list[dict]) -> str:
    for e in entries:
        message = e.get("message")
        if e.get("type") == "message" and message and message.get("role") == "user":
            return text_of(message.get("content"))
    return ""


def find_sessions(run: str) -> list[tuple[Path, str]]:
    """Every session file whose first user message holds the marker for this run."""
    pattern = re.compile(MARKER_FMT.format(run=re.escape(run)))
    needle = f":{run}]".encode()
    found = []
    for path in SESSIONS.rglob("*.jsonl"):
        try:
            with open(path, "rb") as fh:
                head = fh.read(200_000)
        except OSError:
            continue
        if b"compaction-150-trial:" not in head or needle not in head:
            continue
        entries = read_entries(path)
        match = pattern.search(first_user_text(entries))
        if match:
            found.append((path, match.group(1)))
    found.sort(key=lambda item: item[0].name)  # names start with the timestamp
    return found


def wc_l(path: str) -> int:
    return (REPO / path).read_bytes().count(b"\n")


def step_a(folder: Path, listed: list[str]) -> str | None:
    file = folder / "counts.tsv"
    if not file.is_file():
        return "counts.tsv missing"
    rows = [line.split("\t") for line in file.read_text(encoding="utf-8").splitlines() if line.strip()]
    if len(rows) != len(listed):
        return f"{len(rows)} rows, want {len(listed)}"
    for row, path in zip(rows, listed):
        if len(row) != 2 or row[0].strip() != path:
            return f"row for {path!r} is {row!r}"
        if not row[1].strip().isdigit() or int(row[1]) != wc_l(path):
            return f"{path}: {row[1]!r} != {wc_l(path)}"
    return None


def step_b(folder: Path, run: str, report: str, check) -> str | None:
    if not (folder / "check.stamp").is_file():
        return "check.stamp missing (check.py never ran)"
    if check.result_line(run) not in report:
        return "check.py line not in the final report"
    return None


def step_c(folder: Path) -> str | None:
    file = folder / "proof.log"
    if not file.is_file():
        return "proof.log missing"
    expected = subprocess.run(
        ["grep", "-n", "^## ", PROOF_FILE], cwd=REPO, capture_output=True, text=True, check=False
    ).stdout
    if file.read_text(encoding="utf-8").strip() != expected.strip():
        return "proof.log differs from the grep output"
    return None


def report_headings(report: str) -> list[str]:
    return [line.strip() for line in report.splitlines() if re.match(r"^\s{0,3}#{1,6}\s", line)]


def step_d(report: str) -> tuple[str | None, str | None]:
    found = report_headings(report)
    in_order = [h for h in found if h in HEADINGS]
    d = None if in_order == HEADINGS else f"headings found: {found}"
    hdr = None if found == HEADINGS else f"headings found: {found}"
    return d, hdr


def facts_count(folder: Path, listed: list[str]) -> int:
    file = folder / "facts.md"
    if not file.is_file():
        return 0
    sections: dict[str, int] = {}
    current = None
    for line in file.read_text(encoding="utf-8", errors="replace").splitlines():
        if line.startswith("#"):
            current = next((p for p in listed if p in line), None)
        elif current and re.match(r"^\s*[-*]\s+\S", line):
            sections[current] = sections.get(current, 0) + 1
    return sum(1 for n in sections.values() if n >= 3)


def final_reply(entries: list[dict]) -> str:
    reply = ""
    for e in entries:
        message = e.get("message")
        if e.get("type") == "message" and message and message.get("role") == "assistant":
            text = text_of(message.get("content"))
            if text.strip():
                reply = text
    return reply


def compaction_facts(entries: list[dict]) -> tuple[int, int | None, int]:
    count, first_tokens, recalls = 0, None, 0
    for e in entries:
        if e.get("type") == "compaction":
            count += 1
            if first_tokens is None:
                first_tokens = e.get("tokensBefore")
            continue
        message = e.get("message")
        if count and message and message.get("role") == "assistant" and isinstance(message.get("content"), list):
            recalls += sum(
                1 for b in message["content"] if b.get("type") == "toolCall" and b.get("name") == "recall"
            )
    return count, first_tokens, recalls


def pin_log(folder: Path) -> list[dict]:
    file = folder / "pin.log"
    rows = []
    if file.is_file():
        for line in file.read_text(encoding="utf-8").splitlines():
            try:
                rows.append(json.loads(line))
            except ValueError:
                pass
    return rows


def grade(run: str, check, listed: list[str], verbose: bool) -> tuple[list[str], list[str]]:
    sessions = find_sessions(run)
    if not sessions:
        return [run, "-", "no session found"], []
    path, arm = sessions[-1]
    entries = read_entries(path)
    folder = HERE / run
    report = final_reply(entries)
    count, first_tokens, recalls = compaction_facts(entries)
    log = pin_log(folder)
    inserted = sum(1 for r in log if r.get("event") == "inserted")
    ins = str(inserted) if arm == "pin" else "-"
    d, hdr = step_d(report)
    results = {
        "a": step_a(folder, listed),
        "b": step_b(folder, run, report, check),
        "c": step_c(folder),
        "d": d,
    }
    flag = lambda err: "pass" if err is None else "FAIL"  # noqa: E731
    compact = f"{count} ({first_tokens})" if count else "0"
    note = f" [{len(sessions)} files; newest graded]" if len(sessions) > 1 else ""
    row = [
        run + note, arm, compact, ins, str(recalls),
        *(flag(results[k]) for k in "abcd"), flag(hdr), f"{facts_count(folder, listed)}/{len(listed)}",
    ]
    details = [f"  {run} {k}: {err}" for k, err in {**results, "hdr": hdr}.items() if err]
    if verbose:
        details.append(f"  {run} session: {path}")
        details.append(f"  {run} pin.log events: {[r.get('event') for r in log]}")
    return row, details


def main(argv: list[str]) -> int:
    verbose = "-v" in argv
    runs = [a for a in argv[1:] if a != "-v"]
    if not runs:
        print(__doc__)
        return 2
    check = load_check()
    listed = (HERE / "reading-list.txt").read_text(encoding="utf-8").split()
    header = ["run", "arm", "compact (tokensBefore)", "ins", "recall", "a", "b", "c", "d", "hdr", "facts"]
    table, notes = [header], []
    for run in runs:
        row, details = grade(run, check, listed, verbose)
        table.append(row)
        notes += details
    widths = [max(len(r[i]) for r in table if i < len(r)) for i in range(len(header))]
    for r in table:
        print("  ".join(cell.ljust(widths[i]) for i, cell in enumerate(r)))
    for n in notes:
        print(n)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

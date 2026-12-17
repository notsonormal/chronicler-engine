"""Prepare the inputs of a drift-check window: patches per area, sizes, and the records and tests it closed or removed.

Usage (from any checkout of the repo):

    python .agents/skills/drift-check/prepare_window.py <base> <head> --out <folder>

Writes into <folder>:
    p-<area>.patch         production changes per area, without the *_tests.rs files and src/test_support/.
                           PATCH_AREAS below names the paths of each area. p-application-and-rest.patch
                           holds every file of src/ that no other area holds
    t-<area>.patch         test changes per area
    facts.md               lines per module of src/ and assets/, the largest and most-changed files, test counts
    resolved-tickets.txt   each map ticket that reached an end status in the window: "<Type> <Status> <path at head>"
    deleted-tickets.txt    each map ticket file that the window deleted (the retro bucket deletes a ticket
                           when it resolves): "<commit> <path> <first line>"
    closed-issues.txt      each one-off issue added to work/issues/closed/ in the window
    deleted-tests.txt      each function of a Rust test file that a commit in the window removed and that is
                           not back in that file at head: "<commit> <path> <name> (<origin>)". The origin is
                           "in base", or "added and removed in the window" for work that one branch built
                           and a later branch removed.
                           When a function of that name exists at head in another file, the line says where.
                           That is most often a moved or renamed test file, and seldom a lost test.
    deleted-scenarios.txt  the same for spec scenario numbers in docs/specs/
    commits.txt            every commit in the window, oldest first

Test helpers and browser checks are functions too, so they appear beside tests.
Reads git objects only, so no checkout has to be at <base> or <head>.
"""

import argparse
import collections
import pathlib
import re
import subprocess

LARGE_FILE_LINES = 700
TOP_FILES = 15
END_STATUSES = ("resolved", "closed", "completed", "wontfix", "out-of-scope")
TICKET_PATH = re.compile(r"^work/(?:wayfinder-maps|_closed)/([^/]+)/issues/([^/]+\.md)$")
TEST_ATTRIBUTE_ERE = r"#\[(tokio::)?test[](]"
TEST_FILES = ["src/*_tests.rs", "src/test_support/*.rs", "tests/*.rs"]
SPEC_FILES = ["docs/specs/*.md"]
PRODUCTION_EXCLUDES = [":(exclude)src/*_tests.rs", ":(exclude)src/test_support"]
PATCH_AREAS = {
    "p-storage.patch": ["src/adapters/driven"],
    "p-http.patch": ["src/adapters/driving", "assets"],
    "p-domain.patch": ["src/domain"],
    "p-application-and-rest.patch": [
        "src",
        ":(exclude)src/adapters/driven",
        ":(exclude)src/adapters/driving",
        ":(exclude)src/domain",
    ],
    "p-data.patch": ["data"],
    "p-tooling.patch": ["build.py", ":(glob)scripts/**/*.py", ":(exclude)scripts/tests"],
    "t-unit.patch": ["src/*_tests.rs", "src/test_support"],
    "t-integration.patch": ["tests/http", "tests/storage", "tests/bootstrap", "tests/llm"],
    "t-browser-guardrails.patch": ["tests/browser", "tests/infrastructure", "tests/test_utils", "tests/helpers", "scripts/tests"],
}
FUNCTION = (re.compile(r"\s*(?:pub(?:\([a-z]+\))?\s+)?(?:const\s+)?(?:async\s+)?(?:unsafe\s+)?fn\s+(\w+)"), r"fn [A-Za-z0-9_]+")
SCENARIO = (re.compile(r"#+ Scenario ([0-9]+\.[0-9]+)"), r"^#+ Scenario [0-9]+\.[0-9]+")


def git(*args: str) -> str:
    return subprocess.run(["git", "-c", "core.quotepath=false", *args], check=True, capture_output=True, text=True).stdout


def git_grep(*args: str) -> str:
    """`git grep`, where no match is an empty answer, not an error."""
    result = subprocess.run(["git", "-c", "core.quotepath=false", "grep", *args], capture_output=True, text=True)
    if result.returncode not in (0, 1):
        raise RuntimeError(result.stderr)
    return result.stdout


def line_counts(ref: str) -> dict[str, int]:
    counts: dict[str, int] = {}
    for line in git_grep("-I", "-c", "", ref, "--", "src/*.rs", "assets").splitlines():
        _, path, count = line.rsplit(":", 2)
        counts[path] = int(count)
    return counts


def is_test_code(path: str) -> bool:
    return path.endswith("_tests.rs") or "/test_support/" in path


def module_of(path: str) -> str:
    parts = path.split("/")
    if parts[0] == "assets":
        return "assets"
    depth = 4 if parts[1] == "adapters" else 3 if parts[1] in ("application", "domain") else 2
    return "/".join(parts[:depth])


def test_counts(ref: str) -> collections.Counter:
    counts: collections.Counter = collections.Counter()
    for line in git_grep("-c", "-E", TEST_ATTRIBUTE_ERE, ref, "--", "src/*.rs", "tests/*.rs").splitlines():
        _, path, count = line.rsplit(":", 2)
        place = "src (unit)" if path.startswith("src/") else "/".join(path.split("/")[:2])
        counts[place] += int(count)
    return counts


def names_at(ref: str, pathspecs: list[str], kind: tuple[re.Pattern, str]) -> dict[str, set[str]]:
    """Name -> the paths that hold it at ref."""
    pattern, ere = kind
    found: dict[str, set[str]] = collections.defaultdict(set)
    for line in git_grep("-E", ere, ref, "--", *pathspecs).splitlines():
        _, path, text = line.split(":", 2)
        if match := pattern.match(text):
            found[match.group(1)].add(path)
    return found


def removed_in_window(base: str, head: str, pathspecs: list[str], kind: tuple[re.Pattern, str]) -> list[str]:
    """Each name a commit of the window removed from a file and that is not back in that file at head."""
    pattern, _ = kind
    last_removal: dict[tuple[str, str], str] = {}
    commit = path = ""
    log = git("log", "--reverse", "-p", "-U0", "--no-renames", "--format=@@commit %h", f"{base}..{head}", "--", *pathspecs)
    for line in log.splitlines():
        if line.startswith("@@commit "):
            commit = line.split()[1]
        elif line.startswith("--- a/"):
            path = line[len("--- a/"):]
        elif line.startswith("-") and not line.startswith("---") and (match := pattern.match(line[1:])):
            last_removal[(path, match.group(1))] = commit
    at_head, at_base = names_at(head, pathspecs, kind), names_at(base, pathspecs, kind)
    entries = []
    for (path, name), commit in sorted(last_removal.items()):
        if path in at_head.get(name, ()):
            continue
        origin = "in base" if path in at_base.get(name, ()) else "added and removed in the window"
        elsewhere = sorted(at_head.get(name, ()))
        if elsewhere:
            more = f" and {len(elsewhere) - 1} more" if len(elsewhere) > 1 else ""
            origin += f"; name also at head in {elsewhere[0]}{more}"
        entries.append(f"{commit} {path} {name} ({origin})")
    return entries


def deleted_tickets(base: str, head: str, at_head: dict) -> list[str]:
    """Each map ticket file that a commit of the window deleted and that no map holds at head."""
    entries = []
    commit = ""
    log = git("log", "--reverse", "--diff-filter=D", "--no-renames", "--name-only", "--format=@@commit %h", f"{base}..{head}", "--", "work")
    for line in log.splitlines():
        if line.startswith("@@commit "):
            commit = line.split()[1]
        elif (match := TICKET_PATH.match(line)) and match.groups() not in at_head:
            title = git("show", f"{commit}^:{line}").partition("\n")[0]
            entries.append(f"{commit} {line} {title}")
    return entries


def ticket_statuses(ref: str) -> dict[tuple[str, str], tuple[str, str, str]]:
    """(map, file name) -> (path, Status, Type), so a ticket keeps its key when its map closes."""
    tickets = {}
    paths = git("ls-tree", "-r", "--name-only", ref, "--", "work/wayfinder-maps", "work/_closed").splitlines()
    for path in paths:
        match = TICKET_PATH.match(path)
        if not match:
            continue
        text = git("show", f"{ref}:{path}")
        status = re.search(r"^Status:\s*(\S+)", text, re.M)
        kind = re.search(r"^Type:\s*(\S+)", text, re.M)
        tickets[match.groups()] = (path, status.group(1) if status else "", kind.group(1) if kind else "?")
    return tickets


def write_patches(base: str, head: str, out: pathlib.Path) -> None:
    for name, pathspecs in PATCH_AREAS.items():
        excludes = PRODUCTION_EXCLUDES if name.startswith("p-") else []
        (out / name).write_text(git("diff", "--no-renames", base, head, "--", *pathspecs, *excludes))


def write_facts(base: str, head: str, out: pathlib.Path) -> None:
    then, now = line_counts(base), line_counts(head)
    sums: collections.Counter = collections.Counter()
    for counts, when in ((then, "then"), (now, "now")):
        for path, lines in counts.items():
            sums[(module_of(path), "test" if is_test_code(path) else "prod", when)] += lines

    def total(kind: str, when: str) -> int:
        return sum(value for (_, k, w), value in sums.items() if k == kind and w == when)

    changes = collections.Counter(
        path
        for path in git("log", "--format=", "--name-only", f"{base}..{head}", "--", "src", "assets").splitlines()
        if path and not is_test_code(path)
    )
    tests_then, tests_now = test_counts(base), test_counts(head)

    lines = [f"# Window facts: `{base}` → `{head}`", ""]
    lines += ["## Lines per module of `src/` (Rust) and `assets/`", ""]
    lines += ["| Module | Production then | Production now | Test then | Test now |", "|---|---|---|---|---|"]
    for module in sorted({module for module, _, _ in sums}):
        row = [sums[(module, kind, when)] for kind in ("prod", "test") for when in ("then", "now")]
        lines.append(f"| `{module}` | " + " | ".join(str(value) for value in row) + " |")
    lines.append(f"| **total** | {total('prod', 'then')} | {total('prod', 'now')} | {total('test', 'then')} | {total('test', 'now')} |")

    large = {path for path in {**then, **now} if not is_test_code(path) and max(then.get(path, 0), now.get(path, 0)) >= LARGE_FILE_LINES}
    lines += ["", f"## Production files of {LARGE_FILE_LINES} lines or more, then or now", ""]
    lines += ["| File | Lines then | Lines now | Commits in window |", "|---|---|---|---|"]
    for path in sorted(large, key=lambda path: -now.get(path, 0)):
        lines.append(f"| `{path}` | {then.get(path, 'new')} | {now.get(path, 'gone')} | {changes[path]} |")

    lines += ["", f"## The {TOP_FILES} files in `src/` and `assets/` that the most commits changed (test code left out)", ""]
    lines += ["| File | Commits | Lines then | Lines now |", "|---|---|---|---|"]
    for path, count in changes.most_common(TOP_FILES):
        lines.append(f"| `{path}` | {count} | {then.get(path, '-')} | {now.get(path, '-')} |")

    lines += ["", "## Rust test functions (`#[test]` and `#[tokio::test]`)", "", "| Where | Then | Now |", "|---|---|---|"]
    for place in sorted(set(tests_then) | set(tests_now)):
        lines.append(f"| `{place}` | {tests_then[place]} | {tests_now[place]} |")
    lines.append(f"| **total** | {sum(tests_then.values())} | {sum(tests_now.values())} |")
    (out / "facts.md").write_text("\n".join(lines) + "\n")


def write_records(base: str, head: str, out: pathlib.Path) -> None:
    before, after = ticket_statuses(base), ticket_statuses(head)
    resolved = [
        f"{kind} {status} {path}"
        for key, (path, status, kind) in sorted(after.items())
        if status in END_STATUSES and before.get(key, ("", "", ""))[1] not in END_STATUSES
    ]
    closed = git("diff", "--name-only", "--diff-filter=A", base, head, "--", "work/issues/closed/").splitlines()
    files = {
        "resolved-tickets.txt": resolved,
        "deleted-tickets.txt": deleted_tickets(base, head, after),
        "closed-issues.txt": closed,
        "deleted-tests.txt": removed_in_window(base, head, TEST_FILES, FUNCTION),
        "deleted-scenarios.txt": removed_in_window(base, head, SPEC_FILES, SCENARIO),
    }
    for name, entries in files.items():
        (out / name).write_text("".join(f"{entry}\n" for entry in entries))
    (out / "commits.txt").write_text(git("log", "--reverse", "--format=%h %ad %s", "--date=short", f"{base}..{head}"))


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("base", help="the commit the window starts at")
    parser.add_argument("head", help="the commit the window ends at")
    parser.add_argument("--out", required=True, type=pathlib.Path, help="the folder to write into")
    args = parser.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    write_patches(args.base, args.head, args.out)
    write_facts(args.base, args.head, args.out)
    write_records(args.base, args.head, args.out)
    print(f"Wrote the window inputs to {args.out}")


if __name__ == "__main__":
    main()

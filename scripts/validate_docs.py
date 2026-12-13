"""Validate markdown docs + DOC anchors under docs/.

Role-aware deterministic checks. Each .md file is classified into one of two
roles which determine which rules apply:

  STANDARD  — canonical spec docs (reference/explanation/how-to/tutorials
              under docs/diataxis/). All rules enforced.
  EXCLUDED  — archives, process notes
              (AGENTS.md, _PILOT_NOTES.md). Exempt from all checks.

Rules (only enforced on STANDARD docs):

  Link rules — where a doc may point at another doc. Fenced code blocks are
  exempt, and so are external URIs and in-page `#anchors`:

  BROKEN_MARKDOWN_LINK     — [text](relative/path.md) inside the docs tree
                              whose target file is missing. The `#anchor` of
                              a link is not checked.
  STANDARD_PLAN_LINK       — link into `work/` or `old-docs/`. Standards must
                              be self-contained; work records and archived
                              plans are transient.
  STANDARD_DOC_BODY_REFERENCE — reference to a doc of the docs tree in body
                              prose (before the file's `## Document References`
                              section), in one of three forms:
                                (a) `[text](relative/path.md)` markdown link
                                (b) backtick form `` `path.md` `` where the content
                                    is a path-like token ending in `.md`
                                (c) plain §Section text on a line whose earlier text
                                    contains a `.md` path
                              A line reports only its first form that matches,
                              in that order: (c) can report each § token.
  LINE_CITATION            — backticked `path:line` citation (e.g. `foo.rs:42`).
                              Line numbers rot; cite the symbol instead. Fenced
                              code blocks are exempt, as are the
                              generated docs (see GENERATED_DOC_DIRS).
  BROKEN_SOURCE_PATH       — backticked `src/`, `tests/`, `scripts/` or
                              `assets/` path whose target does not exist on
                              disk. Renames and moves otherwise leave citations
                              pointing at files that are gone. Fenced code
                              blocks are exempt, as are the
                              generated docs (see GENERATED_DOC_DIRS). `data/`
                              is out of scope: its contents are runtime
                              artifacts, absent from a fresh checkout.
                              This one check also runs on the hand-written
                              root docs (see ROOT_DOCS), which name paths too.

  SPEC_SCENARIO_CITATION   — prose that cites a spec scenario number ("Scenario 3.2").
                              Fenced code blocks are exempt.
  DIAGRAM_KIND             — a ```mermaid block whose first keyword (after an optional
                              `---` config block) is not flowchart, graph,
                              sequenceDiagram or stateDiagram-v2, or a fence in
                              another diagram language (plantuml, dot, ditaa).
  DIAGRAM_TOO_LONG         — a mermaid block of more than MAX_DIAGRAM_LINES lines.
                              The generated folders (GENERATED_DOC_DIRS) are exempt.
  DEFENSIVE_HEADING        — under docs/diataxis/explanation/ only: a heading of any
                              level (# to ######) that starts "Why" or ends in `?`.
  RUST_TYPE_IN_PROSE       — a backtick span outside fences that spells a Rust
                              type (`Option<String>`) or a variant payload
                              (`Variant(String)`).

Route rule (runs on every `docs/**/*.md` and `.agents/skills/**/SKILL.md`):

  UNKNOWN_ROUTE            — an HTTP route string that is not a route of the
                              generated table `docs/diataxis/reference/frontend/
                              http_routes.md`. A route string is a path whose
                              first segment is a first segment of a table route.
                              A `:param` segment of the table matches any one
                              segment. Fenced code blocks are scanned, because
                              `curl` examples there are what an agent copies.
                              Exempt: `old-docs/` and the table itself. A route
                              followed by `…`, `...`, `*`, `<` or a trailing `/`
                              names a family, not a route, and is skipped.

Diátaxis-front-matter rules (only enforced on STANDARD docs under
docs/diataxis/):

  MISSING_FRONTMATTER          — no YAML front-matter (`---` block) at top of file.
  EMPTY_FRONTMATTER            — front-matter block present but parses to empty.
  FRONTMATTER_PARSE_ERROR      — YAML does not parse.
  FRONTMATTER_NOT_MAPPING      — YAML parses but the root is not a mapping.
  FRONTMATTER_MISSING_KEY      — required key (`diataxis:` or `title:`) absent.
  FRONTMATTER_INVALID_MODE     — `diataxis:` value not in the vocabulary.

Mirrors the validator structure (Violation NamedTuple, per-file report,
summary line at bottom). Intentionally decoupled from the
`chronicler-docs-hygiene` skill — skill handles LLM semantic analysis, this
script handles deterministic checks. CI / pre-commit can run this in <1s.

DOC anchor rule (applied to src/**/*.rs, tests/**/*.rs, *.toml):

  BROKEN_DOC_ANCHOR        — `[DOC: <path>.md]` target file missing. Where an
                              anchor may sit and where it may point is the Rust
                              guardrail `tests/infrastructure/guardrails/structure.rs`.

Usage:
    python scripts/validate_docs.py
    python scripts/validate_docs.py --list
    python scripts/validate_docs.py --path reference/data_layer.md
"""

from __future__ import annotations

import argparse
import re
import sys
from collections.abc import Callable
from pathlib import Path
from typing import NamedTuple

import yaml

import extract_http_routes

ERROR = "error"

MARKDOWN_LINK = re.compile(r"(?<!\!)\[[^\]]*\]\(([^)]+)\)")

DOC_REFERENCES_HEADING = re.compile(r"^\s*##\s+Document\s+References\s*$")

# A backtick span that crosses a line is not matched: those are vanishingly rare in body prose.
BACKTICK_SPAN = re.compile(r"`([^`\n]+)`")

SECTION_TOKEN = re.compile(r"§[\w\"]+(?:\s+[\w\-\"]+)*")

# Plain path-shaped .md token on a body-prose line. Used only to find the
# document a § token refers to (the preceding path on the same line). Resolves
# via the same inside-docs_root check as MARKDOWN_LINK.
LINE_MD_TOKEN = re.compile(r"[A-Za-z0-9_./-]+\.md")


# Backticked `path:line` citation: `foo.rs:123`, `foo.rs:12-14`, `foo.rs:12,15`.
LINE_CITATION = re.compile(
    r"`[A-Za-z0-9_][A-Za-z0-9_./-]*\.(?:rs|py|toml|html|css|js|json):[0-9][0-9,\-]*`"
)

# Backticked repo-path token: `src/foo/bar.rs`, `tests/x.rs`, `scripts/y.py`,
# `assets/z.css`. Existence is resolved against the repo root (see
# check_source_paths). The lookbehind keeps the match from starting mid-token.
# `data/` is deliberately absent — its contents are runtime artifacts.
SOURCE_PATH_TOKEN = re.compile(
    r"(?<![\w/.-])((?:src|tests|scripts|assets)/[A-Za-z0-9_][A-Za-z0-9_./-]*)"
)

FRONTMATTER_DELIMITER = re.compile(r"^---\s*$")

FENCE_OPEN = re.compile(r"^\s*(```|~~~)\s*([\w+-]*)")

SPEC_SCENARIO_CITATION = re.compile(r"(?i)\bscenario\s+\d+\.\d+")

DEFENSIVE_HEADING = re.compile(r"^#{1,6}\s+Why\b")
HEADING_LINE = re.compile(r"^#{1,6}\s+\S")

# A generic type (`Option<String>`) or a variant payload (`Variant(String)`) in a backtick span.
RUST_TYPE_SPAN = re.compile(r"[A-Z]\w*<.+>|\w+\((?:String|bool|u\d+|i\d+|usize)\)")

MERMAID_KINDS: frozenset[str] = frozenset(
    {"flowchart", "graph", "sequenceDiagram", "stateDiagram-v2"}
)

# One diagram fits on one screen.
MAX_DIAGRAM_LINES = 40

FOREIGN_DIAGRAM_LANGUAGES: frozenset[str] = frozenset({"plantuml", "dot", "ditaa"})

# Anchored to line start (after an optional comment prefix) so a format string or prose
# doc-comment that mentions `[DOC: ...]` is not read as an anchor.
DOC_ANCHOR = re.compile(r"^\s*(?://!|//|#)?\s*\[DOC:\s+([a-zA-Z0-9_/.\\-]+\.md)\s*\]")

ROUTES_DOC = Path(extract_http_routes.OUTPUT_REL)

# Directories under docs/ whose routes are not checked (see UNKNOWN_ROUTE).
ROUTE_EXEMPT_DIR_NAMES: set[str] = {"old-docs"}

# Repo-root folders of transient records that a standard doc must not link (STANDARD_PLAN_LINK).
TRANSIENT_DIR_NAMES: tuple[str, ...] = ("work", "old-docs")

# Paths whose existence we never check (network, mail, in-page anchors).
URI_SCHEMES = ("http://", "https://", "mailto:")

VALID_DIATAXIS_MODES: frozenset[str] = frozenset(
    {"tutorial", "how-to", "reference", "explanation"}
)

# Files exempt from all checks regardless of tree.
EXCLUDED_FILE_NAMES: set[str] = {
    "AGENTS.md",
    "README.md",
    "_PILOT_NOTES.md",  # process artifact, not a Diátaxis doc
}

# Directories whose entire subtree is exempt (archives, etc.).
EXCLUDED_DIR_NAMES: set[str] = {"old-docs"}

# Docs outside docs/diataxis/ that agents read first. They name source paths,
# and a deletion otherwise leaves them pointing at files that are gone. Only
# BROKEN_SOURCE_PATH applies: the other rules are written for the diataxis tree.
ROOT_DOCS: tuple[str, ...] = (
    "AGENTS.md",
    "tests/AGENTS.md",
    "tests/STRATEGY.md",
    "CODING_STANDARDS.md",
    "CONTEXT.md",
    "ENVIRONMENT.md",
    "VISION.md",
)

# Folders of generated docs, exempt from LINE_CITATION. The check.py of a
# verify skill writes them from its TLA+ model (`.agents/skills/verify-*/diagrams/diagrams.toml`).
GENERATED_DOC_DIRS: tuple[str, ...] = (
    "reference/diagrams/",  # .agents/skills/verify-gate/check.py
)


def is_generated_doc(rel: Path | None) -> bool:
    """True for a doc that a generator writes. `rel` is relative to docs/diataxis/."""
    if rel is None:
        return False
    path = rel.as_posix()
    return path.startswith(GENERATED_DOC_DIRS)

# Standard dir names. docs/diataxis/ uses reference/explanation/how-to/
# (and tutorials/ once content earns it).
STANDARD_DIR_NAMES: set[str] = {
    "reference",
    "explanation",
    "how-to",
    "tutorials",
}


class Violation(NamedTuple):
    severity: str
    rule: str
    message: str


class FileReport:
    """Per-file scan result."""

    __slots__ = ("path", "violations")

    def __init__(self, path: Path) -> None:
        self.path = path
        self.violations: list[Violation] = []


class FrontmatterResult(NamedTuple):
    """Result of front-matter extraction.

    `present`     True if the file has a `---` block at the top.
    `empty`       True if the block exists but parses to nothing.
    `parsed`      The parsed mapping (None on error or absence).
    `error`       Human-readable error message if extraction failed.
    `error_kind`  One of None / "yaml_parse" / "not_mapping" / "unterminated".
                  Lets the caller map errors to specific violation rule
                  names (FRONTMATTER_PARSE_ERROR vs FRONTMATTER_NOT_MAPPING).
    `body_offset` Line index in the original file where the body starts
                  (0 if no front-matter).
    """

    present: bool
    empty: bool
    parsed: dict | None
    error: str | None
    error_kind: str | None
    body_offset: int


def relative_to(path: Path, root: Path) -> Path | None:
    """Return path relative to root, or None if not inside root."""
    try:
        return path.resolve().relative_to(root.resolve())
    except ValueError:
        return None


def classify_file(path: Path, docs_root: Path) -> str:
    """Return one of: 'STANDARD', 'EXCLUDED'.

    Classification rules (first match wins):
      1. File name in EXCLUDED_FILE_NAMES  → EXCLUDED
      2. Any path segment in EXCLUDED_DIR_NAMES → EXCLUDED
      3. First segment in STANDARD_DIR_NAMES → STANDARD
      4. Otherwise → EXCLUDED (unrecognized top-level doc — be permissive)
    """
    rel = relative_to(path, docs_root)
    if rel is None:
        return "EXCLUDED"

    parts = rel.parts
    if not parts:
        return "EXCLUDED"

    if parts[-1] in EXCLUDED_FILE_NAMES:
        return "EXCLUDED"

    if any(part in EXCLUDED_DIR_NAMES for part in parts):
        return "EXCLUDED"

    if parts[0] in STANDARD_DIR_NAMES:
        return "STANDARD"

    return "EXCLUDED"


def is_diataxis_tree_path(rel_to_engine: Path) -> bool:
    """True if `rel_to_engine` lives under engine_root/docs/diataxis/."""
    return (
        len(rel_to_engine.parts) >= 2
        and rel_to_engine.parts[0] == "docs"
        and rel_to_engine.parts[1] == "diataxis"
    )


def collect_markdown_files(targets: list[Path], docs_root: Path) -> list[Path]:
    """Expand targets to a sorted list of .md files under docs_root.

    All files are returned regardless of role; role classification happens at
    scan time. Excluded directories (old-docs/) are pruned here for efficiency.
    """
    files: set[Path] = set()
    for target in targets:
        if target.is_file():
            files.add(target)
            continue
        if target.is_dir():
            for md_file in target.rglob("*.md"):
                rel = relative_to(md_file, docs_root)
                if rel is None:
                    continue
                if any(part in EXCLUDED_DIR_NAMES for part in rel.parts):
                    continue
                files.add(md_file)
            continue
        for md_file in docs_root.glob(target.as_posix()):
            if md_file.is_file():
                rel = relative_to(md_file, docs_root)
                if rel is None:
                    continue
                if any(part in EXCLUDED_DIR_NAMES for part in rel.parts):
                    continue
                files.add(md_file)
    return sorted(files)


def read_text(report: FileReport) -> str | None:
    try:
        return report.path.read_text(encoding="utf-8")
    except OSError as exc:
        report.violations.append(
            Violation(ERROR, "READ_ERROR", f"Could not read file: {exc}")
        )
        return None


def parse_frontmatter(text: str) -> FrontmatterResult:
    """Parse YAML front-matter from the top of `text`.

    Front-matter shape:
        ---
        key: value
        ---
        <body>

    The opening `---` must be on line 0 (line 1 in 1-indexed). Anything else
    means "no front-matter" (caller decides what that implies).
    """
    lines = text.splitlines()
    if not lines or not FRONTMATTER_DELIMITER.match(lines[0]):
        return FrontmatterResult(
            present=False,
            empty=False,
            parsed=None,
            error=None,
            error_kind=None,
            body_offset=0,
        )

    end_idx: int | None = None
    for idx in range(1, len(lines)):
        if FRONTMATTER_DELIMITER.match(lines[idx]):
            end_idx = idx
            break
    if end_idx is None:
        return FrontmatterResult(
            present=True,
            empty=False,
            parsed=None,
            error="front-matter opened with `---` but never closed",
            error_kind="unterminated",
            body_offset=len(lines),
        )

    fm_text = "\n".join(lines[1:end_idx])
    body_offset = end_idx + 1
    if not fm_text.strip():
        return FrontmatterResult(
            present=True,
            empty=True,
            parsed={},
            error=None,
            error_kind=None,
            body_offset=body_offset,
        )

    try:
        parsed = yaml.safe_load(fm_text)
    except yaml.YAMLError as exc:
        return FrontmatterResult(
            present=True,
            empty=False,
            parsed=None,
            error=f"YAML parse error: {exc}",
            error_kind="yaml_parse",
            body_offset=body_offset,
        )

    if parsed is None:
        return FrontmatterResult(
            present=True,
            empty=True,
            parsed={},
            error=None,
            error_kind=None,
            body_offset=body_offset,
        )

    if not isinstance(parsed, dict):
        return FrontmatterResult(
            present=True,
            empty=False,
            parsed=None,
            error=f"front-matter must be a YAML mapping, got {type(parsed).__name__}",
            error_kind="not_mapping",
            body_offset=body_offset,
        )

    return FrontmatterResult(
        present=True,
        empty=False,
        parsed=parsed,
        error=None,
        error_kind=None,
        body_offset=body_offset,
    )


def body_text(text: str, fm: FrontmatterResult) -> str:
    """Return the markdown body (lines after the front-matter)."""
    lines = text.splitlines()
    return "\n".join(lines[fm.body_offset:])


def local_doc_target(raw: str) -> str | None:
    """The path of a link target that names a local `.md` doc, without its title or `#anchor`."""
    path = raw.strip().split(" ", 1)[0].split("#", 1)[0]
    if not path.endswith(".md") or path.startswith(URI_SCHEMES):
        return None
    return path


def is_backticked_doc_path(token: str) -> bool:
    """True if a backtick-wrapped token looks like a `.md` doc path, not code.

    Accepts:
      - paths with explicit prefix: `./foo.md`, `../foo/bar.md`, `/abs/foo.md`
      - bare filenames ending in `.md` whose stem has no dot/slash (so
        `startup.md` and `2026-q3-notes.md` match, but `AppState.foo.md`
        and `example.com/foo.md` do not).
    """
    if not token.endswith(".md") or len(token) < 4:
        return False
    if token.startswith(URI_SCHEMES):
        return False
    if token.startswith(("./", "../", "/")):
        return True
    return all(c.isalnum() or c in "_-" for c in token[:-3])


MOVE_TO_DOC_REFERENCES = "Move to `## Document References` section at the bottom of the file."


def body_references(line: str, in_docs_tree: Callable[[str], bool]) -> list[str]:
    """The doc references on one line of body prose, in the first form that has any.

    The forms are tried in order: markdown link, backticked doc path, then a
    § token after a `.md` path on the same line. One reference is one
    finding, so a line reports a later form only when the earlier ones are absent.
    """
    linked = [
        target
        for target in (local_doc_target(m.group(1)) for m in MARKDOWN_LINK.finditer(line))
        if target is not None and in_docs_tree(target)
    ]
    if linked:
        return [
            f"doc-internal link to {target} appears in body prose. {MOVE_TO_DOC_REFERENCES}"
            for target in linked
        ]

    backticked = [
        token
        for token in (m.group(1).strip() for m in BACKTICK_SPAN.finditer(line))
        if is_backticked_doc_path(token) and in_docs_tree(token)
    ]
    if backticked:
        return [
            f"doc-internal backtick ref `{token}` appears in body prose. {MOVE_TO_DOC_REFERENCES}"
            for token in backticked
        ]

    paths = list(LINE_MD_TOKEN.finditer(line))
    references: list[str] = []
    for section_match in SECTION_TOKEN.finditer(line):
        preceding = [p.group(0) for p in paths if p.start() < section_match.start()]
        if not preceding or not in_docs_tree(preceding[-1]):
            continue
        # The token regex is greedy, so it takes the sentence punctuation after the section name.
        section = section_match.group(0).rstrip(".,;:!?")
        references.append(
            f"body-prose `{section}` cross-ref preceded by `{preceding[-1]}` on the same "
            f"line. {MOVE_TO_DOC_REFERENCES}"
        )
    return references


def check_links(report: FileReport, docs_root: Path) -> None:
    """BROKEN_MARKDOWN_LINK, STANDARD_PLAN_LINK and STANDARD_DOC_BODY_REFERENCE.

    Each rule answers where a STANDARD doc may point at another doc; see the
    module docstring. Fenced code blocks are exempt from all three.
    """
    text = read_text(report)
    if text is None:
        return

    docs_tree = docs_root.resolve()
    transient_roots = [docs_tree.parent.parent / name for name in TRANSIENT_DIR_NAMES]

    def in_docs_tree(path: str) -> bool:
        return (report.path.parent / path).resolve().is_relative_to(docs_tree)

    def add(rule: str, message: str) -> None:
        report.violations.append(Violation(ERROR, rule, message))

    prose, _ = split_fences(text)
    in_body = True
    for lineno, line in prose:
        if DOC_REFERENCES_HEADING.match(line):
            in_body = False
        for match in MARKDOWN_LINK.finditer(line):
            target = local_doc_target(match.group(1))
            if target is None:
                continue
            resolved = (report.path.parent / target).resolve()
            if any(resolved.is_relative_to(root) for root in transient_roots):
                add(
                    "STANDARD_PLAN_LINK",
                    f"Line {lineno}: standards must not link to work records or "
                    f"archived plans: {target}",
                )
            elif resolved.is_relative_to(docs_tree) and not resolved.exists():
                add("BROKEN_MARKDOWN_LINK", f"Line {lineno}: target does not exist: {target}")
        if in_body:
            for message in body_references(line, in_docs_tree):
                add("STANDARD_DOC_BODY_REFERENCE", f"Line {lineno}: {message}")


def check_line_citations(report: FileReport, docs_root: Path) -> None:
    """STANDARD docs cite symbols, not line numbers.

    A backticked `path:line` citation rots the moment the target file gains or
    loses a line. The symbol is the stable identity. Fenced code blocks are
    exempt — they may quote real tool output — and so are auto-generated docs
    whose line numbers are refreshed by their generator.
    """
    if is_generated_doc(relative_to(report.path, docs_root)):
        return

    text = read_text(report)
    if text is None:
        return

    prose, _ = split_fences(text)
    for lineno, line in prose:
        for match in LINE_CITATION.finditer(line):
            citation = match.group(0)[1:-1]  # strip the backticks
            report.violations.append(
                Violation(
                    ERROR,
                    "LINE_CITATION",
                    f"Line {lineno}: `{citation}` pins a line number that goes "
                    f"stale; cite the symbol instead",
                )
            )


class Fence(NamedTuple):
    """A fenced block: the 1-based line of its opening fence, its marker, its language and its body lines."""

    lineno: int
    marker: str
    language: str
    body: list[str]


def split_fences(text: str) -> tuple[list[tuple[int, str]], list[Fence]]:
    """Split `text` into its prose lines, as (lineno, line), and its fenced blocks.

    A fence opens on a line that starts with ``` or ~~~, with an optional language.
    It closes only on a bare line of the same marker. Any other line inside it,
    such as a ```rust line in a ``` block, is body. Every check that needs to
    tell prose from code reads this split, so a line is prose for all of them or for none.
    """
    prose: list[tuple[int, str]] = []
    fences: list[Fence] = []
    current: Fence | None = None
    for lineno, line in enumerate(text.splitlines(), start=1):
        opening = FENCE_OPEN.match(line)
        if current is None:
            if opening:
                current = Fence(lineno, opening.group(1), opening.group(2), [])
            else:
                prose.append((lineno, line))
        elif opening and opening.group(1) == current.marker and not opening.group(2):
            fences.append(current)
            current = None
        else:
            current.body.append(line)
    if current is not None:
        fences.append(current)
    return prose, fences


def check_spec_scenario_citations(report: FileReport) -> None:
    """A Diátaxis doc cites no spec scenario number: the spec renumbers, the doc goes stale."""
    text = read_text(report)
    if text is None:
        return
    prose, _ = split_fences(text)
    for lineno, line in prose:
        for match in SPEC_SCENARIO_CITATION.finditer(line):
            report.violations.append(
                Violation(
                    ERROR,
                    "SPEC_SCENARIO_CITATION",
                    f"Line {lineno}: `{match.group(0)}` cites a spec scenario number; "
                    f"state the behaviour instead",
                )
            )


def mermaid_kind(body: list[str]) -> str:
    """The first keyword of a mermaid block, after an optional `---` config block."""
    lines = iter(body)
    for line in lines:
        stripped = line.strip()
        if not stripped or stripped.startswith("%%"):
            continue
        if FRONTMATTER_DELIMITER.match(stripped):
            for inner in lines:
                if FRONTMATTER_DELIMITER.match(inner.strip()):
                    break
            continue
        return stripped.split()[0]
    return ""


def check_diagrams(report: FileReport, docs_root: Path) -> None:
    """DIAGRAM_KIND and DIAGRAM_TOO_LONG: Mermaid only, in four kinds, one screen each."""
    text = read_text(report)
    if text is None:
        return
    generated = is_generated_doc(relative_to(report.path, docs_root))
    _, fences = split_fences(text)
    for fence in fences:
        if fence.language in FOREIGN_DIAGRAM_LANGUAGES:
            report.violations.append(
                Violation(
                    ERROR,
                    "DIAGRAM_KIND",
                    f"Line {fence.lineno}: `{fence.language}` diagram; draw it in Mermaid instead",
                )
            )
            continue
        if fence.language != "mermaid":
            continue
        kind = mermaid_kind(fence.body)
        if kind not in MERMAID_KINDS:
            allowed = ", ".join(sorted(MERMAID_KINDS))
            report.violations.append(
                Violation(
                    ERROR,
                    "DIAGRAM_KIND",
                    f"Line {fence.lineno}: mermaid kind `{kind or '(none)'}` is not allowed; "
                    f"use one of {allowed}",
                )
            )
        if not generated and len(fence.body) > MAX_DIAGRAM_LINES:
            report.violations.append(
                Violation(
                    ERROR,
                    "DIAGRAM_TOO_LONG",
                    f"Line {fence.lineno}: mermaid block has {len(fence.body)} lines, "
                    f"more than {MAX_DIAGRAM_LINES}; split it into one diagram per cluster",
                )
            )


def check_explanation_headings(report: FileReport, docs_root: Path) -> None:
    """An Explanation heading of any level (# to ######) names what it explains, not a defence ("Why X?")."""
    rel = relative_to(report.path, docs_root)
    if rel is None or rel.parts[0] != "explanation":
        return
    text = read_text(report)
    if text is None:
        return
    prose, _ = split_fences(text)
    for lineno, line in prose:
        if not HEADING_LINE.match(line):
            continue
        heading = line.rstrip()
        if DEFENSIVE_HEADING.match(heading) or heading.endswith("?"):
            report.violations.append(
                Violation(
                    ERROR,
                    "DEFENSIVE_HEADING",
                    f"Line {lineno}: heading `{heading.lstrip('#').strip()}` is a defence; "
                    f"name the section by what it explains (\"How X works\")",
                )
            )


def check_rust_types_in_prose(report: FileReport) -> None:
    """Prose names a seam, not a Rust type or a variant payload."""
    text = read_text(report)
    if text is None:
        return
    prose, _ = split_fences(text)
    for lineno, line in prose:
        for span in BACKTICK_SPAN.finditer(line):
            if RUST_TYPE_SPAN.search(span.group(1)):
                report.violations.append(
                    Violation(
                        ERROR,
                        "RUST_TYPE_IN_PROSE",
                        f"Line {lineno}: `{span.group(1)}` spells a Rust type; "
                        f"name the thing in words or by its bare name",
                    )
                )


def check_source_paths(report: FileReport, engine_root: Path) -> None:
    """Flag backticked repo paths whose target does not exist on disk.

    A STANDARD doc that names `src/`, `tests/`, `scripts/` or `assets/` paths
    must name paths that exist. A rename or move otherwise leaves the citation
    pointing at a file that is gone, and no other rule in this validator
    resolves a non-`.md` path against the tree.

    Fenced code blocks are exempt — they may quote tool output or sketch a
    tree. A backtick span carrying a wildcard, brace, angle bracket, ellipsis
    or `:` is a pattern or a `path:line` citation rather than a path: patterns
    are not paths, and `LINE_CITATION` already rejects the `path:line` form.
    `data/` is out of scope — its contents are runtime artifacts, absent from
    a fresh checkout.
    """
    docs_root = engine_root / "docs" / "diataxis"
    if is_generated_doc(relative_to(report.path, docs_root)):
        return

    text = read_text(report)
    if text is None:
        return

    prose, _ = split_fences(text)
    for lineno, line in prose:
        for span in BACKTICK_SPAN.finditer(line):
            inner = span.group(1)
            if any(char in inner for char in ":*<>{}\u2026"):
                continue
            for match in SOURCE_PATH_TOKEN.finditer(inner):
                token = match.group(1)
                if token.endswith(("_", "-")):
                    continue
                if (engine_root / token).exists():
                    continue
                report.violations.append(
                    Violation(
                        ERROR,
                        "BROKEN_SOURCE_PATH",
                        f"Line {lineno}: `{token}` does not exist",
                    )
                )


def check_diataxis_frontmatter(report: FileReport) -> None:
    """Enforce YAML front-matter conventions on docs/diataxis/ STANDARD docs.

    Emits MISSING_FRONTMATTER, EMPTY_FRONTMATTER, FRONTMATTER_PARSE_ERROR,
    FRONTMATTER_NOT_MAPPING, FRONTMATTER_MISSING_KEY and FRONTMATTER_INVALID_MODE
    violations as appropriate. See module docstring for the rule set.
    """
    text = read_text(report)
    if text is None:
        return

    fm = parse_frontmatter(text)

    if not fm.present:
        report.violations.append(
            Violation(
                ERROR,
                "MISSING_FRONTMATTER",
                "Line 1: file has no YAML front-matter block "
                "(expected `---` on line 1, content, then closing `---`). "
                "Every docs/diataxis/ doc must declare `diataxis:` and `title:`.",
            )
        )
        return
    if fm.error is not None:
        if fm.error_kind == "not_mapping":
            rule = "FRONTMATTER_NOT_MAPPING"
        else:
            rule = "FRONTMATTER_PARSE_ERROR"
        report.violations.append(
            Violation(ERROR, rule, f"Line 1: {fm.error}")
        )
        return
    if fm.empty or not fm.parsed:
        report.violations.append(
            Violation(
                ERROR,
                "EMPTY_FRONTMATTER",
                "Line 1: front-matter block is empty; "
                "must declare at least `diataxis:` and `title:`.",
            )
        )
        return

    parsed = fm.parsed

    for required in ("diataxis", "title"):
        if required not in parsed:
            report.violations.append(
                Violation(
                    ERROR,
                    "FRONTMATTER_MISSING_KEY",
                    f"Line 1: front-matter is missing required key `{required}:`",
                )
            )

    if "diataxis" in parsed:
        mode_value = parsed["diataxis"]
        if not isinstance(mode_value, str):
            report.violations.append(
                Violation(
                    ERROR,
                    "FRONTMATTER_INVALID_MODE",
                    f"Line 1: `diataxis:` must be a string, got "
                    f"{type(mode_value).__name__}",
                )
            )
        elif mode_value not in VALID_DIATAXIS_MODES:
            valid = ", ".join(sorted(VALID_DIATAXIS_MODES))
            report.violations.append(
                Violation(
                    ERROR,
                    "FRONTMATTER_INVALID_MODE",
                    f"Line 1: `diataxis: {mode_value}` is not a valid mode. "
                    f"Valid values: {valid}.",
                )
            )


def check_doc_anchors(report: FileReport, engine_root: Path) -> None:
    """BROKEN_DOC_ANCHOR: a `[DOC: path]` anchor names a file that exists.

    The Rust guardrail `structure.rs` owns where an anchor may sit and where it
    may point. It reads the text only, so the file system check lives here.
    """
    rel = relative_to(report.path, engine_root)
    text = read_text(report)
    if text is None:
        return

    for lineno, line in enumerate(text.splitlines(), start=1):
        for match in DOC_ANCHOR.finditer(line):
            target = match.group(1)
            if not (engine_root / target).is_file():
                report.violations.append(
                    Violation(
                        ERROR,
                        "BROKEN_DOC_ANCHOR",
                        f"Line {lineno}: DOC anchor target file does not exist: `{target}` ({rel})",
                    )
                )


def check_routes(report: FileReport, routes: list[list[str]]) -> None:
    """UNKNOWN_ROUTE: a route string that the generated route table does not list."""
    text = read_text(report)
    if text is None:
        return
    for lineno, route in extract_http_routes.unknown_routes(text, routes):
        report.violations.append(
            Violation(
                ERROR,
                "UNKNOWN_ROUTE",
                f"Line {lineno}: route `{route}` is not listed in {ROUTES_DOC.as_posix()}",
            )
        )


def collect_route_files(engine_root: Path) -> list[Path]:
    """Markdown under docs/ (minus exempt dirs and the table) and every skill SKILL.md."""
    docs_root = engine_root / "docs"
    table_path = (engine_root / ROUTES_DOC).resolve()
    files: set[Path] = set()
    for path in docs_root.rglob("*.md"):
        rel = path.relative_to(docs_root)
        if any(part in ROUTE_EXEMPT_DIR_NAMES for part in rel.parts):
            continue
        if path.resolve() == table_path:
            continue
        files.add(path)
    files.update((engine_root / ".agents" / "skills").glob("*/SKILL.md"))
    return sorted(files)


def scan_routes(files: list[Path], engine_root: Path) -> list[FileReport]:
    """Route check over `files`. A missing route table is one error, not a silent pass."""
    routes = extract_http_routes.load_route_table(engine_root)
    if routes is None:
        report = FileReport(engine_root / ROUTES_DOC)
        report.violations.append(
            Violation(ERROR, "UNKNOWN_ROUTE", "route table missing; run scripts/extract_http_routes.py")
        )
        return [report]
    reports = []
    for path in files:
        report = FileReport(path)
        check_routes(report, routes)
        reports.append(report)
    return reports


def scan_file(
    path: Path,
    engine_root: Path,
) -> FileReport:
    """Scan a single .md file with all checks.

    `engine_root` is the repo root; the file's parent path
    is used to determine which docs root it lives under. This script only
    scans files under `docs/diataxis/`.
    """
    report = FileReport(path)
    rel_to_engine = relative_to(path, engine_root)
    if rel_to_engine is None or not rel_to_engine.parts:
        return report
    if not is_diataxis_tree_path(rel_to_engine):
        return report  # not under docs/diataxis/; nothing to check

    docs_root = engine_root / "docs" / "diataxis"

    role = classify_file(path, docs_root)
    if role != "STANDARD":
        return report

    check_links(report, docs_root)
    check_line_citations(report, docs_root)
    check_source_paths(report, engine_root)
    check_spec_scenario_citations(report)
    check_diagrams(report, docs_root)
    check_explanation_headings(report, docs_root)
    check_rust_types_in_prose(report)

    check_diataxis_frontmatter(report)

    return report


def scan_root_doc(path: Path, engine_root: Path) -> FileReport:
    """Source-path scan for one hand-written doc of ROOT_DOCS."""
    report = FileReport(path)
    check_source_paths(report, engine_root)
    return report


def render_reports(reports: list[FileReport], engine_root: Path) -> tuple[str, int]:
    """Return (rendered_text, error_count)."""
    lines: list[str] = []
    error_count = 0
    files_with_violations = 0

    for report in reports:
        if not report.violations:
            continue
        files_with_violations += 1
        try:
            rel_path = report.path.relative_to(engine_root)
        except ValueError:
            rel_path = report.path
        for v in report.violations:
            lines.append(f"{rel_path} [{v.rule}] ({v.severity}): {v.message}")
            error_count += 1

    summary = f"{error_count} error(s) across {files_with_violations} file(s)"
    lines.append("")
    lines.append("=" * 60)
    lines.append(f"Scanned {len(reports)} file(s)")
    lines.append(f"Summary: {summary}")
    return "\n".join(lines), error_count


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description=(
            "Validate markdown docs under docs/diataxis/."
        ),
    )
    parser.add_argument(
        "--path",
        type=Path,
        help="Validate a single file (relative to repo root or absolute).",
    )
    parser.add_argument(
        "--list",
        action="store_true",
        dest="list_only",
        help="Print violations only, no PASS/FAIL summary. Always exits 0.",
    )
    return parser.parse_args(argv)


def scan_anchor_file(path: Path, engine_root: Path) -> FileReport:
    """Doc-anchor scan for a single .rs/.toml file."""
    report = FileReport(path)
    check_doc_anchors(report, engine_root)
    return report


def collect_anchor_files(engine_root: Path) -> list[Path]:
    """Collect .rs files under src/ and tests/, plus top-level *.toml files."""
    files: set[Path] = set()
    for pat in ("src/**/*.rs", "tests/**/*.rs"):
        files.update(p.resolve() for p in engine_root.glob(pat) if p.is_file())
    for p in engine_root.glob("*.toml"):
        if p.is_file():
            files.add(p.resolve())
    return sorted(files)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)

    engine_root = Path(__file__).parent.parent
    diataxis_root = engine_root / "docs" / "diataxis"

    if not diataxis_root.exists():
        print(f"Error: docs/diataxis/ not found: {diataxis_root}", file=sys.stderr)
        return 2

    if args.path:
        target = args.path.resolve()
        if not target.exists():
            print(f"Error: file not found: {args.path}", file=sys.stderr)
            return 2
        try:
            rel = target.relative_to(engine_root.resolve())
        except ValueError:
            rel = None
        if rel is None or rel.parts[:2] != ("docs", "diataxis"):
            print(
                f"Error: --path file must be under docs/diataxis/: {args.path}",
                file=sys.stderr,
            )
            return 2
        files = [target]
    else:
        files = collect_markdown_files([diataxis_root], diataxis_root)
        if not files:
            print(f"No markdown files found under {diataxis_root}", file=sys.stderr)
            return 0

    reports = [scan_file(f, engine_root) for f in files]
    if not args.path:
        reports += [
            scan_root_doc(engine_root / rel, engine_root)
            for rel in ROOT_DOCS
            if (engine_root / rel).is_file()
        ]
    rendered, error_count = render_reports(reports, engine_root)
    print(rendered)

    route_files = [target] if args.path else collect_route_files(engine_root)
    route_render, route_errors = render_reports(scan_routes(route_files, engine_root), engine_root)
    print(route_render)
    error_count += route_errors

    anchor_files = collect_anchor_files(engine_root)
    if anchor_files:
        anchor_reports = [scan_anchor_file(f, engine_root) for f in anchor_files]
        anchor_render, anchor_errors = render_reports(anchor_reports, engine_root)
        print(anchor_render)
        error_count += anchor_errors

    if args.list_only:
        return 0

    if error_count > 0:
        print("\nFAIL — see violations above.")
        return 1

    print("\nPASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())

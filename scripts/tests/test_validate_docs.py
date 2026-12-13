"""Regression tests for `scripts/validate_docs.py`.

Exercises each rule in isolation by invoking the validator's parser/check
helpers directly with synthetic text. Run from the repo root
directory via ``python -m unittest discover scripts/tests`` or via ``build.py``.

Adding a new rule to the validator without a fixture here will show up in code
review as a missing test.
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import validate_docs as vd  # noqa: E402


class _FakeReport:
    """Stand-in for FileReport so check_* helpers work in isolation.

    The helpers write ``read_text(report)`` to a temp file under ``tmp_path``
    via the real implementation; we only need a path + violations list.
    """

    def __init__(self, path: Path) -> None:
        self.path = path
        self.violations: list[vd.Violation] = []


def _run_check(
    tmp_path: Path,
    text: str,
) -> list[str]:
    """Parse + check synthetic body; return the rule names found."""
    path = tmp_path / "fixture.md"
    path.write_text(text, encoding="utf-8")
    report = _FakeReport(path)
    vd.check_diataxis_frontmatter(
        report,  # type: ignore[arg-type]
    )
    return sorted({v.rule for v in report.violations})


class TestDiataxisValidator(unittest.TestCase):
    """One test per rule plus two clean-doc baselines."""

    def test_missing_frontmatter(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "# A heading\n\nJust body, no front-matter.\n",
        )
        self.assertEqual(rules, ["MISSING_FRONTMATTER"])

    def test_empty_frontmatter(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\n---\n# Body\n",
        )
        self.assertEqual(rules, ["EMPTY_FRONTMATTER"])

    def test_unterminated_frontmatter(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: reference\ntitle: Foo\n# Body without closing fence\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_PARSE_ERROR"])

    def test_yaml_parse_error(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: [unclosed\n---\n# Body\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_PARSE_ERROR"])

    def test_frontmatter_not_mapping(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\n- one\n- two\n---\n# Body\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_NOT_MAPPING"])

    def test_missing_diataxis_key(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ntitle: Foo\n---\n# Body\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_MISSING_KEY"])

    def test_missing_title_key(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: reference\n---\n# Body\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_MISSING_KEY"])

    def test_invalid_mode_vocab(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: walkthrough\ntitle: Foo\n---\n# Body\n",
        )
        self.assertEqual(rules, ["FRONTMATTER_INVALID_MODE"])

    def test_reference_clean(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: reference\ntitle: Foo\n---\n# Body\n\n"
            "Tables exist with these columns. The schema is enumerated below.\n",
        )
        self.assertEqual(rules, [])

    def test_all_clean(self) -> None:
        rules = _run_check(
            self._make_tmp(),
            "---\ndiataxis: reference\ntitle: Foo\n---\n# Body\n\n"
            "Table A: columns are id, key, name.\n",
        )
        self.assertEqual(rules, [])

    @staticmethod
    def _make_tmp() -> Path:
        """Return a fresh tmp directory rooted under the system temp dir."""
        import tempfile

        return Path(tempfile.mkdtemp(prefix="diataxis-fix-"))


class _LineCitationFixture:
    """Builds a synthetic docs/diataxis tree for LINE_CITATION checks."""

    def __init__(self) -> None:
        self.docs_root = Path(tempfile.mkdtemp(prefix="line-cit-")) / "docs" / "diataxis"
        self.docs_root.mkdir(parents=True)

    def write(self, rel: str, text: str) -> Path:
        path = self.docs_root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
        return path

    def scan(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_line_citations(report, self.docs_root)
        return report.violations


class TestLineCitations(unittest.TestCase):
    """LINE_CITATION: flags `path:line`, exempts fenced blocks and generated docs."""

    def test_flags_path_line_citation(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write("reference/foo.md", "See `src/bar.rs:42` for the details.\n")
        rules = [v.rule for v in fix.scan(path)]
        self.assertEqual(rules, ["LINE_CITATION"])

    def test_flags_line_range_and_list(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write(
            "reference/foo.md",
            "A `src/a.rs:12-14`, B `src/b.rs:12,15`.\n",
        )
        self.assertEqual(len(fix.scan(path)), 2)

    def test_clean_symbol_citation(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write(
            "reference/foo.md",
            "See `Storage::get_settings` and `resolve_api_key()`.\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_fenced_block_exempt(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write(
            "reference/foo.md",
            "Real output:\n\n```\nthread 'x' panicked at src/bar.rs:42\n```\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_an_inner_language_fence_line_does_not_close_the_block(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write(
            "reference/foo.md",
            "```\n```rust\nsee `src/bar.rs:42`\n```\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_a_doc_of_a_generated_folder_is_exempt(self) -> None:
        fix = _LineCitationFixture()
        path = fix.write("reference/diagrams/busy_state.md", "From `src/gate.rs:12`.\n")
        self.assertEqual(fix.scan(path), [])


class _SourcePathFixture:
    """Builds a synthetic engine root for BROKEN_SOURCE_PATH checks."""

    def __init__(self) -> None:
        self.engine = Path(tempfile.mkdtemp(prefix="src-path-")) / "engine"
        self.docs_root = self.engine / "docs" / "diataxis"
        self.docs_root.mkdir(parents=True)
        (self.engine / "src").mkdir(parents=True)

    def write_doc(self, rel: str, text: str) -> Path:
        path = self.docs_root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
        return path

    def scan(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_source_paths(report, self.engine)
        return report.violations


class TestSourcePaths(unittest.TestCase):
    """BROKEN_SOURCE_PATH: flags missing repo paths, exempts patterns and fences."""

    def test_flags_missing_src_path(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc(
            "explanation/foo.md", "See `src/gone.rs` for details.\n"
        )
        rules = [v.rule for v in fix.scan(path)]
        self.assertEqual(rules, ["BROKEN_SOURCE_PATH"])

    def test_flags_missing_tests_path(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc("how-to/foo.md", "Run `tests/gone.rs`.\n")
        self.assertEqual(len(fix.scan(path)), 1)

    def test_existing_path_passes(self) -> None:
        fix = _SourcePathFixture()
        (fix.engine / "src" / "here.rs").write_text("", encoding="utf-8")
        path = fix.write_doc("explanation/foo.md", "See `src/here.rs`.\n")
        self.assertEqual(fix.scan(path), [])

    def test_root_doc_flags_missing_path(self) -> None:
        fix = _SourcePathFixture()
        path = fix.engine / "tests" / "AGENTS.md"
        path.parent.mkdir(parents=True)
        path.write_text("Mirror: `src/gone_tests.rs`.\n", encoding="utf-8")
        report = vd.scan_root_doc(path, fix.engine)
        self.assertEqual([v.rule for v in report.violations], ["BROKEN_SOURCE_PATH"])

    def test_root_docs_name_the_hand_written_agent_docs(self) -> None:
        self.assertIn("AGENTS.md", vd.ROOT_DOCS)
        self.assertIn("tests/AGENTS.md", vd.ROOT_DOCS)

    def test_glob_and_line_citation_spans_skipped(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc(
            "explanation/foo.md",
            "`src/domain/**` and `src/gone.rs:42` are not plain paths.\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_fenced_block_exempt(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc(
            "explanation/foo.md",
            "Tree:\n\n```\nsrc/gone.rs\n```\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_data_path_out_of_scope(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc(
            "explanation/foo.md", "Runtime file `data/chronicler.db`.\n"
        )
        self.assertEqual(fix.scan(path), [])

    def test_a_doc_of_a_generated_folder_is_exempt(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc("reference/diagrams/busy_state.md", "See `src/gone.rs`.\n")
        self.assertEqual(fix.scan(path), [])

    def test_a_folder_that_only_starts_like_a_generated_one_is_checked(self) -> None:
        fix = _SourcePathFixture()
        path = fix.write_doc("reference/diagrams_old.md", "See `src/gone.rs`.\n")
        self.assertEqual(len(fix.scan(path)), 1)


class _AnchorFixture:
    """Builds a synthetic engine-root tree under a tmp dir for anchor checks."""

    def __init__(self) -> None:
        self.engine = Path(tempfile.mkdtemp(prefix="anchor-fix-"))
        (self.engine / "docs" / "diataxis" / "reference").mkdir(parents=True)

    def write_storage_md(self) -> Path:
        path = self.engine / "docs" / "diataxis" / "reference" / "storage.md"
        path.write_text("---\ndiataxis: reference\ntitle: Storage\n---\n# Storage\n", encoding="utf-8")
        return path

    def write_src_file(self, rel: str, text: str) -> Path:
        path = self.engine / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
        return path

    def scan(self, path: Path) -> list[vd.Violation]:
        return vd.scan_anchor_file(path, self.engine).violations


class TestDocAnchors(unittest.TestCase):
    """BROKEN_DOC_ANCHOR: an anchor names a file that exists. `structure.rs` owns the path form."""

    def test_a_valid_anchor_passes(self) -> None:
        fix = _AnchorFixture()
        fix.write_storage_md()
        path = fix.write_src_file(
            "src/foo.rs",
            "//! [DOC: docs/diataxis/reference/storage.md]\n//! Summary.\n",
        )
        self.assertEqual(fix.scan(path), [])

    def test_a_missing_target_is_flagged(self) -> None:
        fix = _AnchorFixture()
        path = fix.write_src_file(
            "src/foo.rs",
            "//! [DOC: docs/diataxis/reference/missing.md]\n//! Summary.\n",
        )
        rules = {v.rule for v in fix.scan(path)}
        self.assertEqual(rules, {"BROKEN_DOC_ANCHOR"})

    def test_a_plain_comment_and_a_toml_anchor_are_read(self) -> None:
        fix = _AnchorFixture()
        for rel, text in (
            ("src/lib.rs", "// [DOC: docs/diataxis/reference/missing.md]\n"),
            ("arch-lint.toml", "# [DOC: docs/diataxis/reference/missing.md]\n"),
        ):
            with self.subTest(rel=rel):
                path = fix.write_src_file(rel, text)
                self.assertEqual({v.rule for v in fix.scan(path)}, {"BROKEN_DOC_ANCHOR"})

    def test_there_is_no_opt_out_flag(self) -> None:
        with self.assertRaises(SystemExit):
            vd.parse_args(["--no-anchors"])

    def test_violation_message_has_lineno_and_path(self) -> None:
        fix = _AnchorFixture()
        path = fix.write_src_file(
            "src/foo.rs",
            "//! [DOC: docs/system/storage.md]\n//! Summary.\n",
        )
        violations = fix.scan(path)
        self.assertEqual(len(violations), 1)
        msg = violations[0].message
        self.assertIn("Line 1:", msg)
        self.assertIn("src/foo.rs", msg)

    def test_live_anchor_scan_smoke(self) -> None:
        files = vd.collect_anchor_files(REPO_ROOT)
        self.assertGreater(len(files), 100)
        violations = [v for f in files for v in vd.scan_anchor_file(f, REPO_ROOT).violations]
        self.assertEqual(violations, [])

    def test_format_string_literal_not_detected(self) -> None:
        # A format string that mentions `[DOC: ...]` is not an anchor: the regex
        # anchors to line start with an optional comment prefix only.
        fix = _AnchorFixture()
        path = fix.write_src_file(
            "src/foo.rs",
            "            format!(\"Module `{path}` lacks a module-level DOC anchor. Add `//! [DOC: ...]` at the top of the file.\")\n",
        )
        self.assertEqual(fix.scan(path), [])


class TestRouteScan(unittest.TestCase):
    """UNKNOWN_ROUTE wiring: which files are scanned, and the missing table. `extract_http_routes` owns the matching."""

    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.root = Path(self._tmp.name)
        table = self.root / vd.ROUTES_DOC
        table.parent.mkdir(parents=True)
        table.write_text("| GET | `/status/busy` | `busy_status_handler` |\n", encoding="utf-8")

    def test_an_unknown_route_is_an_error_with_line_and_route(self) -> None:
        path = self.root / "docs" / "specs" / "s.md"
        path.parent.mkdir(parents=True)
        path.write_text("ok `/status/busy`\nstale `/status/generating` here\n", encoding="utf-8")
        (report,) = vd.scan_routes([path], self.root)
        self.assertEqual(
            [(v.rule, v.message) for v in report.violations],
            [
                (
                    "UNKNOWN_ROUTE",
                    "Line 2: route `/status/generating` is not listed in "
                    "docs/diataxis/reference/frontend/http_routes.md",
                )
            ],
        )

    def test_collect_route_files_exempts_old_docs_and_the_table(self) -> None:
        for rel in (
            "docs/old-docs/o.md",
            "docs/specs/s.md",
            ".agents/skills/demo/SKILL.md",
            ".agents/skills/demo/other.md",
        ):
            path = self.root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("x\n", encoding="utf-8")
        found = {p.relative_to(self.root).as_posix() for p in vd.collect_route_files(self.root)}
        self.assertEqual(found, {"docs/specs/s.md", ".agents/skills/demo/SKILL.md"})

    def test_missing_route_table_is_an_error(self) -> None:
        (self.root / vd.ROUTES_DOC).unlink()
        (report,) = vd.scan_routes([], self.root)
        self.assertEqual([v.rule for v in report.violations], ["UNKNOWN_ROUTE"])


class _ProseRuleFixture:
    """Builds a synthetic docs/diataxis tree and runs one prose-rule check on a doc."""

    def __init__(self) -> None:
        self.docs_root = Path(tempfile.mkdtemp(prefix="prose-rule-")) / "docs" / "diataxis"
        self.docs_root.mkdir(parents=True)

    def write(self, rel: str, text: str) -> Path:
        path = self.docs_root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
        return path

    def scenarios(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_spec_scenario_citations(report)
        return report.violations

    def diagrams(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_diagrams(report, self.docs_root)
        return report.violations

    def headings(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_explanation_headings(report, self.docs_root)
        return report.violations

    def rust_types(self, path: Path) -> list[vd.Violation]:
        report = vd.FileReport(path)
        vd.check_rust_types_in_prose(report)
        return report.violations


def _mermaid(*lines: str) -> str:
    return "```mermaid\n" + "\n".join(lines) + "\n```\n"


class TestScanFileRunsTheProseRules(unittest.TestCase):
    """The whole-file scan runs every prose rule, not only the rule functions alone."""

    def test_scan_file_reports_each_prose_rule(self) -> None:
        fix = _ProseRuleFixture()
        body = (
            "---\ndiataxis: explanation\ntitle: Foo\n---\n\n"
            "## Why foo?\n\nScenario 3.2 passes the `Arc<Storage>` in.\n\n"
            + _mermaid("erDiagram", "  A ||--o{ B : has")
            + _mermaid("flowchart TD", *[f"  N{i} --> N{i + 1}" for i in range(vd.MAX_DIAGRAM_LINES)])
        )
        path = fix.write("explanation/foo.md", body)
        report = vd.scan_file(path, fix.docs_root.parent.parent)
        rules = {v.rule for v in report.violations}
        for rule in (
            "SPEC_SCENARIO_CITATION",
            "DIAGRAM_KIND",
            "DIAGRAM_TOO_LONG",
            "DEFENSIVE_HEADING",
            "RUST_TYPE_IN_PROSE",
        ):
            self.assertIn(rule, rules, report.violations)


class TestSpecScenarioCitation(unittest.TestCase):
    """SPEC_SCENARIO_CITATION: prose cites no spec scenario number."""

    def test_flags_a_scenario_number(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "The rule is pinned by Scenario 3.2 of the spec.\n")
        violations = fix.scenarios(path)
        self.assertEqual([v.rule for v in violations], ["SPEC_SCENARIO_CITATION"])
        self.assertIn("Line 1", violations[0].message)

    def test_flags_lowercase(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "See scenario 10.4.\n")
        self.assertEqual(len(fix.scenarios(path)), 1)

    def test_a_fenced_block_is_exempt(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "```\nScenario 3.2\n```\n")
        self.assertEqual(fix.scenarios(path), [])

    def test_scenario_without_a_number_passes(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "A scenario of the spec, version 3.2.\n")
        self.assertEqual(fix.scenarios(path), [])


class TestDiagramKind(unittest.TestCase):
    """DIAGRAM_KIND: a Mermaid block opens with one of four kinds, and no other diagram language."""

    def test_flags_er_diagram(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", _mermaid("erDiagram", "  A ||--o{ B : has"))
        violations = fix.diagrams(path)
        self.assertEqual([v.rule for v in violations], ["DIAGRAM_KIND"])
        self.assertIn("erDiagram", violations[0].message)

    def test_allowed_kinds_pass(self) -> None:
        fix = _ProseRuleFixture()
        for kind in ("flowchart TD", "graph LR", "sequenceDiagram", "stateDiagram-v2"):
            path = fix.write("reference/foo.md", _mermaid(kind, "  A --> B"))
            self.assertEqual(fix.diagrams(path), [], kind)

    def test_a_config_block_before_the_keyword_is_skipped(self) -> None:
        fix = _ProseRuleFixture()
        ok = fix.write("reference/ok.md", _mermaid("---", "title: T", "---", "flowchart TD", "  A --> B"))
        self.assertEqual(fix.diagrams(ok), [])
        bad = fix.write("reference/bad.md", _mermaid("---", "title: T", "---", "erDiagram"))
        self.assertEqual([v.rule for v in fix.diagrams(bad)], ["DIAGRAM_KIND"])

    def test_flags_other_diagram_languages(self) -> None:
        fix = _ProseRuleFixture()
        for language in ("plantuml", "dot", "ditaa"):
            path = fix.write("reference/foo.md", f"```{language}\nA -> B\n```\n")
            self.assertEqual([v.rule for v in fix.diagrams(path)], ["DIAGRAM_KIND"], language)

    def test_other_code_fences_are_ignored(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "```rust\nfn main() {}\n```\n")
        self.assertEqual(fix.diagrams(path), [])


class TestDiagramTooLong(unittest.TestCase):
    """DIAGRAM_TOO_LONG: a Mermaid block fits on one screen; generated folders are exempt."""

    @staticmethod
    def _block(body_lines: int) -> str:
        return _mermaid("flowchart TD", *[f"  A{i} --> B{i}" for i in range(body_lines - 1)])

    def test_flags_a_long_block(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", self._block(vd.MAX_DIAGRAM_LINES + 1))
        violations = fix.diagrams(path)
        self.assertEqual([v.rule for v in violations], ["DIAGRAM_TOO_LONG"])
        self.assertIn("41 lines", violations[0].message)

    def test_a_block_at_the_limit_passes(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", self._block(vd.MAX_DIAGRAM_LINES))
        self.assertEqual(fix.diagrams(path), [])

    def test_the_generated_diagrams_folder_is_exempt(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/diagrams/job_life.md", self._block(vd.MAX_DIAGRAM_LINES + 30))
        self.assertEqual(fix.diagrams(path), [])


class TestDefensiveHeading(unittest.TestCase):
    """DEFENSIVE_HEADING: an Explanation heading names what it explains, not a defence."""

    def test_flags_a_why_heading(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", "# Title\n\n## Why the Job owns the gate\n")
        violations = fix.headings(path)
        self.assertEqual([v.rule for v in violations], ["DEFENSIVE_HEADING"])
        self.assertIn("Line 3", violations[0].message)

    def test_flags_a_why_heading_of_level_one(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", "# Why the Job owns the gate\n")
        self.assertEqual([v.rule for v in fix.headings(path)], ["DEFENSIVE_HEADING"])

    def test_flags_a_question_heading(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", "### Is the gate global?\n")
        self.assertEqual(len(fix.headings(path)), 1)

    def test_a_how_heading_passes(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", "## How the gate works\n\nWhy it works is told here?\n")
        self.assertEqual(fix.headings(path), [])

    def test_a_reference_doc_is_not_checked(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "## Why this table\n")
        self.assertEqual(fix.headings(path), [])

    def test_a_comment_in_a_fence_is_not_a_heading(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("explanation/foo.md", "```bash\n## Why not?\n```\n")
        self.assertEqual(fix.headings(path), [])


class TestRustTypeInProse(unittest.TestCase):
    """RUST_TYPE_IN_PROSE: a backtick span names no Rust type and no variant payload."""

    def test_flags_a_generic_type(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "Pass the `Arc<Storage>` in.\n")
        violations = fix.rust_types(path)
        self.assertEqual([v.rule for v in violations], ["RUST_TYPE_IN_PROSE"])
        self.assertIn("Arc<Storage>", violations[0].message)

    def test_flags_a_variant_payload(self) -> None:
        fix = _ProseRuleFixture()
        for span in ("Variant(String)", "Count(usize)", "Flag(bool)", "Id(u64)", "Delta(i32)"):
            path = fix.write("reference/foo.md", f"The `{span}` form.\n")
            self.assertEqual(len(fix.rust_types(path)), 1, span)

    def test_bare_names_and_calls_pass(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write(
            "reference/foo.md",
            "See `Storage`, `Storage::get_settings` and `resolve_api_key()`.\n",
        )
        self.assertEqual(fix.rust_types(path), [])

    def test_a_fenced_block_is_exempt(self) -> None:
        fix = _ProseRuleFixture()
        path = fix.write("reference/foo.md", "```rust\nlet a: Arc<Storage>;\n```\n")
        self.assertEqual(fix.rust_types(path), [])


LINK_RULES = {"BROKEN_MARKDOWN_LINK", "STANDARD_PLAN_LINK", "STANDARD_DOC_BODY_REFERENCE"}


class _LinkFixture:
    """An engine root with a docs/diataxis tree, a work/ tree and an old-docs/ tree."""

    def __init__(self) -> None:
        self.engine = Path(tempfile.mkdtemp(prefix="link-rule-"))
        self.docs_root = self.engine / "docs" / "diataxis"
        for rel in (
            "docs/diataxis/reference/storage.md",
            "docs/diataxis/explanation/storage_design.md",
            "work/plans/p.md",
            "work/issues/i.md",
            "old-docs/archived-plans/a.md",
        ):
            target = self.engine / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text("# x\n", encoding="utf-8")

    def violations(self, body: str, rel: str = "reference/doc.md") -> list[tuple[str, int]]:
        """Scan a doc with `body`, and return its link violations as (rule, line)."""
        path = self.docs_root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("---\ndiataxis: reference\ntitle: Doc\n---\n" + body, encoding="utf-8")
        report = vd.scan_file(path, self.engine)
        return [
            (v.rule, int(v.message.split(":", 1)[0].removeprefix("Line ")))
            for v in report.violations
            if v.rule in LINK_RULES
        ]


def _references(*lines: str) -> str:
    return "Body.\n\n## Document References\n\n" + "\n".join(lines) + "\n"


class TestBrokenMarkdownLink(unittest.TestCase):
    """BROKEN_MARKDOWN_LINK: a relative `.md` link inside the docs tree names a file that exists."""

    def test_flags_a_missing_target(self) -> None:
        found = _LinkFixture().violations(_references("- [Gone](gone.md)"))
        self.assertEqual(found, [("BROKEN_MARKDOWN_LINK", 9)])

    def test_names_the_target_without_its_anchor(self) -> None:
        fix = _LinkFixture()
        path = fix.docs_root / "reference" / "doc.md"
        fix.violations(_references("- [Gone](../explanation/gone.md#part)"))
        report = vd.scan_file(path, fix.engine)
        (message,) = [v.message for v in report.violations if v.rule == "BROKEN_MARKDOWN_LINK"]
        self.assertIn("target does not exist: ../explanation/gone.md", message)

    def test_an_existing_target_with_any_anchor_passes(self) -> None:
        found = _LinkFixture().violations(
            _references(
                "- [Storage](storage.md)",
                "- [Design](../explanation/storage_design.md#no-such-heading)",
                '- [Titled](storage.md "Storage")',
            )
        )
        self.assertEqual(found, [])

    def test_an_in_page_anchor_passes(self) -> None:
        self.assertEqual(_LinkFixture().violations("See [below](#details).\n"), [])

    def test_external_uri_schemes_are_skipped(self) -> None:
        found = _LinkFixture().violations(
            "[a](https://example.com/gone.md), [b](http://example.com/gone.md), "
            "[c](mailto:gone.md).\n"
        )
        self.assertEqual(found, [])

    def test_a_non_markdown_target_and_an_image_are_skipped(self) -> None:
        found = _LinkFixture().violations(_references("- [Code](gone.rs)", "- ![Pic](gone.md)"))
        self.assertEqual(found, [])

    def test_a_target_outside_the_docs_tree_is_skipped(self) -> None:
        found = _LinkFixture().violations(_references("- [Root](../../../GONE.md)"))
        self.assertEqual(found, [])

    def test_a_link_in_a_code_fence_is_skipped(self) -> None:
        found = _LinkFixture().violations(_references("```md", "[Gone](gone.md)", "```"))
        self.assertEqual(found, [])


class TestStandardPlanLink(unittest.TestCase):
    """STANDARD_PLAN_LINK: a standard doc does not link a work record or an archived plan."""

    def test_flags_a_link_to_a_plan(self) -> None:
        found = _LinkFixture().violations(_references("- [Plan](../../../work/plans/p.md)"))
        self.assertEqual(found, [("STANDARD_PLAN_LINK", 9)])

    def test_flags_a_link_to_an_issue(self) -> None:
        found = _LinkFixture().violations(_references("- [Issue](../../../work/issues/i.md)"))
        self.assertEqual(found, [("STANDARD_PLAN_LINK", 9)])

    def test_flags_a_link_to_an_archived_plan(self) -> None:
        found = _LinkFixture().violations(
            _references("- [Old](../../../old-docs/archived-plans/a.md#step)")
        )
        self.assertEqual(found, [("STANDARD_PLAN_LINK", 9)])

    def test_a_link_to_a_standard_doc_is_allowed(self) -> None:
        found = _LinkFixture().violations(_references("- [Design](../explanation/storage_design.md)"))
        self.assertEqual(found, [])

    def test_a_doc_outside_the_standard_folders_is_not_checked(self) -> None:
        found = _LinkFixture().violations(
            "[Plan](../../work/plans/p.md) and [Gone](gone.md).\n", rel="_PILOT_NOTES.md"
        )
        self.assertEqual(found, [])


class TestStandardDocBodyReference(unittest.TestCase):
    """STANDARD_DOC_BODY_REFERENCE: body prose names no other doc; `## Document References` does."""

    def test_flags_a_link_in_body_prose(self) -> None:
        found = _LinkFixture().violations("See [Design](../explanation/storage_design.md).\n")
        self.assertEqual(found, [("STANDARD_DOC_BODY_REFERENCE", 5)])

    def test_a_missing_link_in_body_prose_is_also_broken(self) -> None:
        found = _LinkFixture().violations("See [Gone](gone.md).\n")
        self.assertEqual(
            sorted(found), [("BROKEN_MARKDOWN_LINK", 5), ("STANDARD_DOC_BODY_REFERENCE", 5)]
        )

    def test_flags_a_backticked_doc_path(self) -> None:
        fix = _LinkFixture()
        for token in ("storage.md", "../explanation/storage_design.md", "2026-q3-notes.md"):
            with self.subTest(token=token):
                self.assertEqual(
                    fix.violations(f"Read `{token}` first.\n"),
                    [("STANDARD_DOC_BODY_REFERENCE", 5)],
                )

    def test_a_backticked_token_that_is_not_a_doc_path_passes(self) -> None:
        found = _LinkFixture().violations(
            "Names `AppState.foo.md`, `example.com/foo.md`, `.md` and `https://x/a.md`.\n"
        )
        self.assertEqual(found, [])

    def test_flags_each_section_mark_after_a_doc_path(self) -> None:
        found = _LinkFixture().violations("Per storage.md §Tables and §Rows.\n")
        self.assertEqual(found, [("STANDARD_DOC_BODY_REFERENCE", 5)] * 2)

    def test_a_section_mark_before_the_doc_path_passes(self) -> None:
        self.assertEqual(_LinkFixture().violations("Per §Tables of storage.md here.\n"), [])

    def test_a_section_mark_without_a_doc_path_passes(self) -> None:
        self.assertEqual(_LinkFixture().violations("Per §Tables here.\n"), [])

    def test_one_line_reports_only_its_first_form(self) -> None:
        fix = _LinkFixture()
        link_first = fix.violations(
            "See [D](../explanation/storage_design.md), `storage.md` and storage.md §Rows.\n"
        )
        self.assertEqual(link_first, [("STANDARD_DOC_BODY_REFERENCE", 5)])
        backtick_first = fix.violations("See `storage.md` §Rows.\n")
        self.assertEqual(backtick_first, [("STANDARD_DOC_BODY_REFERENCE", 5)])

    def test_the_document_references_section_is_allowed(self) -> None:
        found = _LinkFixture().violations(
            _references(
                "- [Design](../explanation/storage_design.md) §Tables",
                "- `storage.md`",
            )
        )
        self.assertEqual(found, [])

    def test_a_code_fence_in_body_prose_is_skipped(self) -> None:
        found = _LinkFixture().violations("```\nsee `storage.md` §Rows\n```\n")
        self.assertEqual(found, [])


class TestPathOption(unittest.TestCase):
    def test_path_accepts_a_diataxis_doc(self) -> None:
        doc = REPO_ROOT / "docs" / "diataxis" / "reference" / "game_flow.md"
        self.assertIn(vd.main(["--path", str(doc), "--list"]), (0, 1))

    def test_path_rejects_a_doc_outside_diataxis(self) -> None:
        self.assertEqual(vd.main(["--path", str(REPO_ROOT / "AGENTS.md")]), 2)


if __name__ == "__main__":
    unittest.main()

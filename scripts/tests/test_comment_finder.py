"""Regression tests for the comment-fixer skill's `comment_finder.py`.

The JavaScript scanner must find every comment form and must not take a `//`
or `/*` inside a string, a template literal or a regex literal for a comment.
The Python scanner must find every `#` comment and only real docstrings, not a
triple-quoted string literal. Spec tag lines are skipped and counted in the
header. Run from the repo root via ``python -m unittest discover scripts/tests``
or via ``build.py``.
"""

from __future__ import annotations

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / ".agents" / "skills" / "chronicler-comment-fixer" / "scripts"))

import comment_finder as cf  # noqa: E402


def js_lines(source: str) -> list[int]:
    return [n for n, _ in cf._js_comment_lines(source.splitlines(keepends=True))]


def python_lines(source: str) -> list[tuple[int, str]]:
    return cf._comment_lines(".py", source.splitlines(keepends=True))


class PythonCommentTests(unittest.TestCase):
    def test_a_multiline_docstring_lists_every_line_including_the_body(self):
        src = '"""\nModule summary.\n"""\nx = 1\n'
        self.assertEqual(python_lines(src), [(1, '"""'), (2, "Module summary."), (3, '"""')])

    def test_class_and_function_docstrings_are_listed(self):
        src = 'class C:\n    """Class doc."""\n\nasync def f():\n    """Function doc."""\n'
        self.assertEqual(python_lines(src), [(2, '"""Class doc."""'), (5, '"""Function doc."""')])

    def test_a_triple_quoted_sql_argument_is_not_a_docstring(self):
        src = 'def load(conn):\n    conn.execute(\n        """\n        SELECT 1\n        """\n    )\n'
        self.assertEqual(python_lines(src), [])

    def test_a_string_expression_after_the_first_statement_is_not_a_docstring(self):
        src = 'def f():\n    x = 1\n    """\n    not a docstring\n    """\n'
        self.assertEqual(python_lines(src), [])

    def test_inline_hash_comments_are_listed(self):
        src = "live = read()  # one snapshot per tree\n# whole line\n"
        self.assertEqual(
            python_lines(src),
            [(1, "# one snapshot per tree"), (2, "# whole line")],
        )

    def test_a_hash_inside_a_string_is_not_a_comment(self):
        self.assertEqual(python_lines('x = "# not a comment"\n'), [])


class ScenarioTagTests(unittest.TestCase):
    def test_scenario_tag_lines_are_not_listed_and_are_counted_in_the_header(self):
        import contextlib
        import io
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "a.rs"
            path.write_text(
                "// [docs/specs/story_log.md] SCENARIO: 8.1\n"
                "// real comment\n"
                "// [docs/specs/browser_story_log.md] SCENARIO: 30.11\n",
                encoding="utf-8",
            )
            old_root = cf.WORKSPACE_ROOT
            cf.WORKSPACE_ROOT = Path(tmp)
            try:
                matches = cf.find_comments_in_file(path)
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    cf.print_results("t", [path], [(path, matches)])
            finally:
                cf.WORKSPACE_ROOT = old_root
        lines = out.getvalue().splitlines()
        self.assertIn("a.rs:2 - // real comment", lines)
        self.assertFalse(any(line.startswith("a.rs:") and "SCENARIO:" in line for line in lines))
        self.assertIn("# Files: 1, Comments: 1", lines)
        self.assertIn("# Skipped SCENARIO: 2", lines)


class JavaScriptCommentTests(unittest.TestCase):
    def test_whole_line_and_trailing_line_comments(self):
        src = "// head\nconst a = 1; // tail\nconst b = 2;\n"
        self.assertEqual(js_lines(src), [1, 2])

    def test_block_comments_cover_every_line_including_jsdoc(self):
        src = "/**\n * Doc.\n */\nfunction f() {}\nlet x = /* inline */ 3;\n"
        self.assertEqual(js_lines(src), [1, 2, 3, 5])

    def test_comment_markers_inside_strings_are_code(self):
        src = "const u = 'http://x';\nconst v = \"/* no */\";\nconst w = 'a\\'// still';\n"
        self.assertEqual(js_lines(src), [])

    def test_comment_markers_inside_template_literals_are_code(self):
        src = "const t = `//${ {a: '/*'}.a }// ${`//`}`;\nconst z = 1; // real\n"
        self.assertEqual(js_lines(src), [2])

    def test_regex_literal_is_code_and_division_is_not_a_regex(self):
        src = "const r = /\\/\\/[/*]/g;\nconst q = a / b; // half\nreturn /x\\//.test(s);\n"
        self.assertEqual(js_lines(src), [2])


class ChangeWordTests(unittest.TestCase):
    def flag(self, text: str) -> str:
        return cf.CommentMatch("src/x.rs", 7, text).format_rich()

    def test_each_change_word_is_flagged(self):
        for word in ("rename", "renamed", "became", "stays", "no longer", "used to", "was changed"):
            self.assertIn(f"[change-word: {word}]", self.flag(f"// the key {word} here"), word)

    def test_flag_is_case_insensitive_and_lowercased(self):
        self.assertTrue(self.flag("// Renamed in v31").endswith("[change-word: renamed]"))

    def test_multiword_phrase_tolerates_extra_whitespace(self):
        self.assertIn("[change-word: no longer]", self.flag("// is no  longer used"))

    def test_words_must_be_whole_words(self):
        self.assertEqual(self.flag("// the renamer unbecame stayside"), "src/x.rs:7 - // the renamer unbecame stayside")

    def test_plain_comment_has_no_flag(self):
        self.assertEqual(self.flag("// keeps order"), "src/x.rs:7 - // keeps order")

    def test_report_keeps_every_comment_and_lists_each_flag(self):
        import io, contextlib, tempfile
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "a.rs"
            path.write_text("// stays and became\n// plain\n", encoding="utf-8")
            old_root = cf.WORKSPACE_ROOT
            cf.WORKSPACE_ROOT = Path(tmp)
            try:
                matches = cf.find_comments_in_file(path)
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    cf.print_results("t", [path], [(path, matches)])
            finally:
                cf.WORKSPACE_ROOT = old_root
        lines = out.getvalue().splitlines()
        self.assertIn("a.rs:1 - // stays and became  [change-word: stays, became]", lines)
        self.assertIn("a.rs:2 - // plain", lines)
        self.assertIn("# Files: 1, Comments: 2", lines)


class FileSelectionTests(unittest.TestCase):
    def test_minified_bundles_are_not_source(self):
        self.assertTrue(cf._is_source("assets/dashboard-panels.js"))
        self.assertFalse(cf._is_source("assets/htmx.min.js"))

    def test_mjs_and_ts_are_source(self):
        self.assertTrue(cf._is_source("scripts/cdp.mjs"))
        self.assertTrue(cf._is_source(".agents/skills/statechart/scripts/ir.ts"))

    def test_mjs_and_ts_use_the_javascript_comment_branch(self):
        for suffix in (".mjs", ".ts"):
            src = "// head\nconst u = 'http://x'; // tail\n"
            lines = cf._comment_lines(suffix, src.splitlines(keepends=True))
            self.assertEqual([n for n, _ in lines], [1, 2], suffix)

    def test_pattern_mode_reads_mjs_and_ts(self):
        mjs = {f.relative_to(cf.WORKSPACE_ROOT).as_posix() for f in cf.get_files_by_pattern("scripts/*.mjs")}
        ts = {f.relative_to(cf.WORKSPACE_ROOT).as_posix() for f in cf.get_files_by_pattern(".agents/skills/statechart/scripts/*.ts")}
        self.assertIn("scripts/cdp.mjs", mjs)
        self.assertIn(".agents/skills/statechart/scripts/ir.ts", ts)

    def test_all_mode_covers_python_and_javascript(self):
        files = {f.relative_to(cf.WORKSPACE_ROOT).as_posix() for f in cf.get_all_source_files()}
        self.assertIn("build.py", files)
        self.assertIn("scripts/validate_docs.py", files)
        self.assertIn("assets/dashboard-panels.js", files)
        self.assertIn("scripts/cdp.mjs", files)
        self.assertIn(".agents/skills/verify-gate/diagrams/scenarios.mjs", files)
        self.assertIn(".agents/skills/statechart/scripts/ir.ts", files)
        self.assertNotIn("assets/htmx.min.js", files)


class BranchFilesTests(unittest.TestCase):
    """`--branch BASE` lists what the branch changed since it left BASE, not what BASE gained later."""

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = Path(tmp.name)
        self.git("init", "-b", "main")
        self.commit("shared.py", "base_file = 1\n")
        self.git("checkout", "-b", "feature")
        self.commit("on_branch.py", "on_branch = 1\n")
        self.git("checkout", "main")
        self.commit("shared.py", "base_file = 99\n")
        self.git("checkout", "feature")

    def git(self, *args):
        subprocess.run(
            ["git", "-c", "user.name=t", "-c", "user.email=t@t", *args],
            cwd=self.repo, check=True, capture_output=True,
        )

    def commit(self, name, text):
        (self.repo / name).write_text(text)
        self.git("add", name)
        self.git("commit", "-m", name)

    def branch_files(self):
        with mock.patch.object(cf, "WORKSPACE_ROOT", self.repo):
            return sorted(f.name for f in cf.get_branch_files("main"))

    def test_a_file_the_base_changed_after_the_branch_point_is_not_listed(self):
        self.assertEqual(self.branch_files(), ["on_branch.py"])

    def test_uncommitted_and_untracked_changes_are_listed(self):
        (self.repo / "on_branch.py").write_text("on_branch = 2\n")
        (self.repo / "shared.py").write_text("base_file = 2\n")
        (self.repo / "untracked.py").write_text("x = 1\n")
        self.assertEqual(
            self.branch_files(), ["on_branch.py", "shared.py", "untracked.py"]
        )

    def test_uncommitted_mjs_and_ts_files_are_listed(self):
        (self.repo / "view.mjs").write_text("// view\n")
        (self.repo / "run.ts").write_text("// runner\n")
        self.assertEqual(self.branch_files(), ["on_branch.py", "run.ts", "view.mjs"])


if __name__ == "__main__":
    unittest.main()

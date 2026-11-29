"""Detection tests for `scripts/check_test_structure.py`: test file naming and pairing, and ignored tests.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import check_test_structure as cts  # noqa: E402


class TreeCase(unittest.TestCase):
    def setUp(self) -> None:
        self._dir = tempfile.TemporaryDirectory()
        self.root = Path(self._dir.name)
        self.src = self.root / "src"
        self.src.mkdir()

    def tearDown(self) -> None:
        self._dir.cleanup()

    def write(self, relative: str, content: str = "") -> Path:
        path = self.root / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
        return path


class TestFileNaming(TreeCase):
    def test_flags_the_singular_suffix(self) -> None:
        self.write("src/game/foo_test.rs")
        errors = cts.check_test_file_naming(self.src)
        self.assertEqual(len(errors), 1)
        self.assertIn("expected foo_tests.rs", errors[0])

    def test_allows_the_plural_suffix_and_a_test_prefix(self) -> None:
        self.write("src/game/foo_tests.rs")
        self.write("src/game/test_helpers_test.rs")
        self.assertEqual(cts.check_test_file_naming(self.src), [])


class TestFilePairing(TreeCase):
    def test_flags_an_orphan_next_to_mod_rs(self) -> None:
        self.write("src/game/mod.rs")
        self.write("src/game/foo_tests.rs")
        errors = cts.check_test_file_pairing(self.src)
        self.assertEqual(len(errors), 1)
        self.assertIn("orphan test file", errors[0])

    def test_allows_a_matching_source_file(self) -> None:
        self.write("src/game/foo.rs")
        self.write("src/game/foo_tests.rs")
        self.assertEqual(cts.check_test_file_pairing(self.src), [])

    def test_allows_a_matching_module_dir(self) -> None:
        self.write("src/game/foo/mod.rs")
        self.write("src/game/foo_tests.rs")
        self.assertEqual(cts.check_test_file_pairing(self.src), [])

    def test_a_module_dir_without_mod_rs_is_no_pair(self) -> None:
        self.write("src/game/foo/inner.rs")
        self.write("src/game/foo_tests.rs")
        self.assertEqual(len(cts.check_test_file_pairing(self.src)), 1)

    def test_skips_the_exempt_base_names(self) -> None:
        for base in ("integration", "mod", "e2e", "system"):
            self.write(f"src/game/{base}_tests.rs")
        self.assertEqual(cts.check_test_file_pairing(self.src), [])


class IgnoredTests(unittest.TestCase):
    def test_finds_every_ignore_form(self) -> None:
        source = (
            "#[cfg(test)]\n"
            "mod tests {\n"
            "    #[test]\n"
            "    #[ignore]\n"
            "    fn bare() {}\n"
            "\n"
            "    #[test]\n"
            '    #[ignore = "flaky"]\n'
            "    fn with_reason() {}\n"
            "\n"
            "    #[test]\n"
            "    #[cfg_attr(windows, ignore)]\n"
            "    fn conditional() {}\n"
            "}\n"
        )
        self.assertEqual(
            cts.find_ignored_tests(source),
            [(4, "bare"), (8, "with_reason"), (12, "conditional")],
        )

    def test_skips_the_word_outside_an_ignore_attribute(self) -> None:
        source = (
            "// #[ignore] in a comment\n"
            "/* #[ignore] in a block comment */\n"
            "#[test]\n"
            '#[cfg_attr(feature = "ignore", allow(dead_code))]\n'
            "fn fixture_text() {\n"
            '    let source = "#[test]\\n#[ignore]\\nfn x() {}";\n'
            '    let raw = r#"#[ignore]"#;\n'
            "    let quote = '\"';\n"
            "    assert!(!source.is_empty());\n"
            "}\n"
        )
        self.assertEqual(cts.find_ignored_tests(source), [])

    def test_names_the_fn_through_further_attributes(self) -> None:
        source = '#[ignore]\n#[should_panic]\n#[tokio::test]\npub async fn slow() {}\n'
        self.assertEqual(cts.find_ignored_tests(source), [(1, "slow")])

    def test_an_ignore_on_an_item_that_is_no_fn_names_that_item(self) -> None:
        source = "#[ignore]\nmod live {\n    fn helper() {}\n}\n\n#[ignore]\nstruct Probe;\n\nfn later() {}\n"
        self.assertEqual(cts.find_ignored_tests(source), [(1, "mod live"), (6, "struct Probe")])

    def test_a_lifetime_is_code(self) -> None:
        source = "fn keep<'a>(text: &'a str) -> &'a str { text }\n#[ignore]\nfn later() {}\n"
        self.assertEqual(cts.find_ignored_tests(source), [(2, "later")])


class IgnoredTestsTree(TreeCase):
    def test_exempts_only_the_named_top_folder(self) -> None:
        tests = self.root / "tests"
        self.write("tests/llm/live.rs", "#[test]\n#[ignore]\nfn live() {}\n")
        self.write("tests/http/llm/flaky.rs", "#[test]\n#[ignore]\nfn flaky() {}\n")
        errors = cts.check_no_ignored_tests(tests, exempt=("llm",))
        self.assertEqual(len(errors), 1)
        self.assertIn("`flaky`", errors[0])


if __name__ == "__main__":
    unittest.main()

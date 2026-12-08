"""Unit tests for scripts/nextest_reuse.py."""

from __future__ import annotations

import re
import subprocess
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import nextest_reuse  # noqa: E402


class SplitRunArgsTests(unittest.TestCase):
    def test_the_cargo_options_of_a_mutant_go_to_the_build_and_the_rest_to_the_run(self):
        args = [
            "--verbose",
            "--package=chronicler_engine@0.1.0",
            "--lib",
            "--test=storage",
            "--fail-fast",
        ]
        self.assertEqual(
            nextest_reuse.split_run_args(args),
            (["--package=chronicler_engine@0.1.0", "--lib", "--test=storage"], ["--verbose", "--fail-fast"]),
        )

    def test_an_option_and_its_separate_value_stay_together(self):
        args = ["-E", "binary(browser)", "--test", "architecture", "--profile", "llm", "it_", "--no-fail-fast"]
        self.assertEqual(
            nextest_reuse.split_run_args(args),
            (["--test", "architecture"], ["-E", "binary(browser)", "--profile", "llm", "it_", "--no-fail-fast"]),
        )

    def test_no_run_goes_to_neither_side(self):
        self.assertEqual(nextest_reuse.split_run_args(["--no-run", "--lib"]), (["--lib"], []))

    def test_everything_after_the_separator_goes_to_the_run(self):
        self.assertEqual(
            nextest_reuse.split_run_args(["--lib", "--", "--exact", "--lib"]),
            (["--lib"], ["--", "--exact", "--lib"]),
        )

    def test_the_run_never_gets_a_cargo_option(self):
        args = ["--release", "--features", "x", "--all-features", "--cargo-message-format", "json", "--locked"]
        build, run = nextest_reuse.split_run_args(args)
        self.assertEqual(run, [])
        self.assertEqual(build, args)


class CommandTests(unittest.TestCase):
    def test_the_build_lists_the_binaries_with_the_build_arguments(self):
        self.assertEqual(
            nextest_reuse.list_binaries_args(["--lib"]),
            ["nextest", "list", "--list-type", "binaries-only", "--message-format", "json", "--lib"],
        )

    def test_the_run_names_the_metadata_before_its_own_arguments(self):
        self.assertEqual(
            nextest_reuse.reuse_run_args(["--fail-fast"], Path("/m.json")),
            ["nextest", "run", "--binaries-metadata", "/m.json", "--fail-fast"],
        )


_CARGO_OPTION_HEADINGS = frozenset(
    {
        "Package selection:",
        "Target selection:",
        "Feature selection:",
        "Compilation options:",
        "Manifest options:",
        "Other Cargo options:",
    }
)
_OPTION_LINE = re.compile(r"^ {2,6}(?:(-[A-Za-z])(?:, | |$))?(--[a-z][a-z-]*)?")


def _cargo_options_in_nextest_help(help_text: str) -> set[str]:
    names: set[str] = set()
    in_cargo_section = False
    for line in help_text.splitlines():
        if line and not line.startswith(" "):
            in_cargo_section = line in _CARGO_OPTION_HEADINGS
        elif in_cargo_section and line.lstrip().startswith("-"):
            match = _OPTION_LINE.match(line)
            names.update(name for name in match.groups() if name)
    return names


def _nextest_run_help() -> str | None:
    try:
        done = subprocess.run(["cargo", "nextest", "run", "--help"], capture_output=True, text=True, timeout=60)
    except (OSError, subprocess.TimeoutExpired):
        return None
    return done.stdout if done.returncode == 0 else None


class OptionTableTests(unittest.TestCase):
    def test_the_build_table_has_every_cargo_option_that_nextest_lists(self):
        help_text = _nextest_run_help()
        if help_text is None:
            self.skipTest("cargo-nextest is not installed, so its help cannot be read")
        listed = _cargo_options_in_nextest_help(help_text)
        self.assertGreater(len(listed), 20, "the parser found too few cargo options; has the help layout changed?")
        known = nextest_reuse._CARGO_FLAGS | nextest_reuse._CARGO_OPTIONS
        self.assertEqual(sorted(listed - known), [])

    def test_the_parser_reads_long_names_short_names_and_skips_other_headings(self):
        help_text = (
            "Package selection:\n"
            "  -p, --package <PACKAGES>\n"
            "          Package to test\n"
            "\n"
            "      --workspace\n"
            "\n"
            "Other Cargo options:\n"
            "      --cargo-quiet...\n"
            "  -Z <FLAG>\n"
            "\n"
            "Runner options:\n"
            "      --no-run\n"
        )
        self.assertEqual(
            _cargo_options_in_nextest_help(help_text), {"-p", "--package", "--workspace", "--cargo-quiet", "-Z"}
        )


class SplitListOutputTests(unittest.TestCase):
    def test_the_metadata_line_leaves_the_cargo_messages(self):
        metadata = '{"rust-build-meta":{},"rust-binaries":{"x":{}}}'
        stdout = f'{{"reason":"compiler-artifact"}}\n{metadata}\n{{"reason":"build-finished"}}\n'
        self.assertEqual(
            nextest_reuse.split_list_output(stdout),
            (metadata, '{"reason":"compiler-artifact"}\n{"reason":"build-finished"}'),
        )

    def test_a_failed_build_has_no_metadata(self):
        stdout = '{"reason":"compiler-message"}\nnot json {\n'
        self.assertEqual(nextest_reuse.split_list_output(stdout), (None, stdout.rstrip("\n")))


class BrowserRunTests(unittest.TestCase):
    def test_the_test_listing_keeps_the_selection_and_drops_the_options_that_only_shape_the_run(self):
        run = ["-E", "binary(browser)", "--no-fail-fast", "-j", "2", "--profile", "llm", "--run-ignored=all", "pattern"]
        self.assertEqual(
            nextest_reuse.list_tests_args(run, Path("/m.json")),
            [
                "nextest", "list", "--binaries-metadata", "/m.json", "--message-format", "json",
                "-E", "binary(browser)", "--profile", "llm", "--run-ignored=all", "pattern",
            ],
        )

    def test_the_test_listing_keeps_everything_after_the_separator(self):
        self.assertEqual(
            nextest_reuse.list_tests_args(["--fail-fast", "--", "--exact", "a::b"], Path("/m.json"))[6:],
            ["--", "--exact", "a::b"],
        )

    def test_the_built_binary_names_come_from_the_binaries_metadata(self):
        metadata = (
            '{"rust-build-meta":{},"rust-binaries":{'
            '"chronicler_engine::browser":{"binary-name":"browser"},'
            '"chronicler_engine":{"binary-name":"chronicler_engine"}}}'
        )
        self.assertEqual(nextest_reuse.built_binary_names(metadata), {"browser", "chronicler_engine"})

    def test_only_a_binary_with_a_matching_test_counts_as_selected(self):
        listing = (
            '{"rust-suites":{'
            '"chronicler_engine::browser":{"binary-name":"browser","testcases":{'
            '"a":{"filter-match":{"status":"mismatch","reason":"expression"}}}},'
            '"chronicler_engine::http":{"binary-name":"http","testcases":{'
            '"b":{"filter-match":{"status":"mismatch","reason":"string"}},'
            '"c":{"filter-match":{"status":"matches"}}}},'
            '"chronicler_engine::architecture":{"binary-name":"architecture","status":"skipped","testcases":{}}}}'
        )
        self.assertEqual(nextest_reuse.binaries_with_selected_tests(listing), {"http"})


if __name__ == "__main__":
    unittest.main()

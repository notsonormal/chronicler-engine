"""Unit tests for scripts/mutation_config.py."""

from __future__ import annotations

import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from mutation_config import (  # noqa: E402
    ConfigError,
    Mutant,
    file_glob_matches,
    load_config,
    mutant_name_regex,
    parse_config,
)

ACCEPTED = """
[[accepted]]
file = "src/error.rs"
function = "LlmFailure::raw_response_body"
mutation = 'replace LlmFailure::raw_response_body -> Option<&str> with Some("")'
reason = "no caller reads an empty body"
"""


def mutant(name: str, function: str) -> Mutant:
    return Mutant.from_cargo_mutants({"name": name, "file": name.split(":")[0], "function": {"function_name": function}})


def outside_mutant(name: str) -> Mutant:
    return Mutant.from_cargo_mutants({"name": name, "file": name.split(":")[0], "function": None})


class ParseConfigTests(unittest.TestCase):
    def test_each_exclusion_kind_becomes_its_cargo_mutants_flag(self):
        config = parse_config(
            """
            [[exclude]]
            file = "**/*_tests.rs"
            reason = "tests"
            [[exclude]]
            function = "Job::record_on_span"
            reason = "log only"
            [[exclude]]
            function_pattern = "<impl Debug for .+>::fmt"
            reason = "debug output"
            """
        )
        args = config.cargo_mutants_args()
        self.assertEqual(args[:2], ["--exclude", "**/*_tests.rs"])
        self.assertEqual(args[2], "--exclude-re")
        self.assertIn(re.escape("Job::record_on_span"), args[3])
        self.assertIn("(?:<impl Debug for .+>::fmt)", args[5])

    def test_an_entry_without_a_reason_is_refused(self):
        for text in (
            '[[exclude]]\nfile = "src/a.rs"\n',
            '[[exclude]]\nfile = "src/a.rs"\nreason = "  "\n',
            ACCEPTED.replace('reason = "no caller reads an empty body"', ""),
        ):
            with self.subTest(text=text), self.assertRaisesRegex(ConfigError, "without a reason"):
                parse_config(text)

    def test_an_exclusion_names_exactly_one_target(self):
        for text in (
            '[[exclude]]\nreason = "r"\n',
            '[[exclude]]\nfile = "a.rs"\nfunction = "f"\nreason = "r"\n',
        ):
            with self.subTest(text=text), self.assertRaisesRegex(ConfigError, "exactly one"):
                parse_config(text)

    def test_unknown_keys_tables_and_bad_regexes_are_refused(self):
        cases = {
            '[[exclude]]\nfile = "a.rs"\nline = "3"\nreason = "r"\n': "unknown keys line",
            '[[skip]]\nfile = "a.rs"\n': "unknown tables skip",
            '[[exclude]]\nfunction_pattern = "(unclosed"\nreason = "r"\n': "not a regex",
            ACCEPTED.replace('file = "src/error.rs"\n', ""): "missing file",
            "[[exclude]\n": "mutation.toml",
        }
        for text, message in cases.items():
            with self.subTest(text=text), self.assertRaisesRegex(ConfigError, message):
                parse_config(text)

    def test_the_repo_config_loads(self):
        config = load_config(Path(__file__).resolve().parents[2])
        self.assertTrue(config.excludes_file("src/foo_tests.rs"))
        self.assertTrue(config.excludes_file("src/test_support/fixtures.rs"))
        self.assertFalse(config.excludes_file("src/error.rs"))


class MutantNameRegexTests(unittest.TestCase):
    def setUp(self):
        self.pattern = re.compile(mutant_name_regex(re.escape("AutoplayRun::log_cycles")))

    def test_matches_a_whole_body_replacement_and_a_mutation_inside(self):
        self.assertRegex(
            "src/application/autoplay/driver.rs:80:9: replace AutoplayRun::log_cycles with ()", self.pattern
        )
        self.assertRegex(
            "src/application/autoplay/driver.rs:81:20: replace + with - in AutoplayRun::log_cycles", self.pattern
        )

    def test_does_not_match_a_function_whose_name_only_starts_alike(self):
        self.assertNotRegex(
            "src/application/autoplay/driver.rs:90:9: replace AutoplayRun::log_cycles_total -> u32 with 0",
            self.pattern,
        )
        self.assertNotRegex("src/a.rs:1:1: replace + with - in AutoplayRun::log_cycles_total", self.pattern)


class FileGlobTests(unittest.TestCase):
    def test_a_glob_with_a_slash_matches_the_whole_path_and_one_without_the_file_name(self):
        self.assertTrue(file_glob_matches("**/*_tests.rs", "src/a/b_tests.rs"))
        self.assertTrue(file_glob_matches("src/test_support/**", "src/test_support/x/y.rs"))
        self.assertFalse(file_glob_matches("src/test_support/**", "src/other/test_support.rs"))
        self.assertTrue(file_glob_matches("mock.rs", "src/adapters/driven/utils/mock.rs"))
        self.assertFalse(file_glob_matches("src/mock.rs", "src/adapters/mock.rs"))


class AcceptedSurvivorTests(unittest.TestCase):
    def setUp(self):
        self.config = parse_config(ACCEPTED)

    def test_an_accepted_entry_matches_its_mutant_on_any_line(self):
        for line in (96, 140):
            moved = mutant(
                f'src/error.rs:{line}:9: replace LlmFailure::raw_response_body -> Option<&str> with Some("")',
                "LlmFailure::raw_response_body",
            )
            self.assertTrue(self.config.is_accepted(moved))
            self.assertEqual(moved.location(), f"src/error.rs:{line}")

    def test_another_mutation_of_the_same_function_is_not_accepted(self):
        other = mutant(
            "src/error.rs:96:9: replace LlmFailure::raw_response_body -> Option<&str> with None",
            "LlmFailure::raw_response_body",
        )
        self.assertFalse(self.config.is_accepted(other))

    def test_the_same_mutation_in_another_file_is_not_accepted(self):
        elsewhere = mutant(
            'src/other.rs:96:9: replace LlmFailure::raw_response_body -> Option<&str> with Some("")',
            "LlmFailure::raw_response_body",
        )
        self.assertFalse(self.config.is_accepted(elsewhere))

    def test_a_mutant_outside_any_function_is_accepted_by_an_entry_without_a_function(self):
        config = parse_config(
            '[[accepted]]\nfile = "src/a.rs"\nmutation = "replace < with =="\nreason = "compile-time check"\n'
        )
        self.assertTrue(config.is_accepted(outside_mutant("src/a.rs:81:17: replace < with ==")))
        self.assertFalse(config.is_accepted(outside_mutant("src/a.rs:81:17: replace < with >")))
        self.assertFalse(config.is_accepted(mutant("src/a.rs:90:5: replace < with == in f", "f")))

    def test_a_name_without_a_location_is_refused(self):
        with self.assertRaises(ValueError):
            mutant("replace f with ()", "f")


if __name__ == "__main__":
    unittest.main()

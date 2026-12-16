"""Unit tests for scripts/vale_lint.py's text report rendering and JSON mode."""

from __future__ import annotations

import contextlib
import io
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import vale_lint  # noqa: E402

FIXTURES = Path(__file__).resolve().parent / "fixtures" / "build_output"


def fixture(name: str) -> str:
    return (FIXTURES / name).read_text(encoding="utf-8")


class RenderTextReportTests(unittest.TestCase):
    def test_each_error_shows_its_match_under_the_alert(self):
        report = vale_lint.render_text_report(fixture("vale_json_errors.json"), 1)
        self.assertIsNotNone(report)
        self.assertIn(" /work/docs/narrator_mode.md\n", report)
        self.assertIn(
            " 31:1  error  STE 6.3: this sentence has more than 25 words. Split it."
            "  Chronicler.SentenceLength\n    match: This\n",
            report,
        )
        self.assertIn(
            " 5:14  error  STE 8.1: do not use a semicolon. Write two sentences."
            "  Chronicler.Semicolon\n    match: ;\n",
            report,
        )
        self.assertTrue(
            report.endswith("✖ 2 errors, 0 warnings and 0 suggestions in 1 file.\n")
        )

    def test_a_clean_report_is_a_tick_with_zero_alerts(self):
        self.assertEqual(
            vale_lint.render_text_report("{}", 1),
            "\n✔ 0 errors, 0 warnings and 0 suggestions in 1 file.\n",
        )

    def test_text_that_is_not_json_returns_none(self):
        self.assertIsNone(vale_lint.render_text_report("not json\n", 1))


class MainReportTests(unittest.TestCase):
    def run_vale_main(self, json_output: str, *, json_flag: bool = False, rc: int = 1):
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp) / "doc.md"
            target.write_text("# Sample\n")
            argv = ["vale_lint.py", "--quiet", str(target)]
            if json_flag:
                argv.append("--json")
            calls = []

            def fake_run(cmd, **kwargs):
                calls.append(cmd)
                if "--output=JSON" in cmd:
                    return subprocess.CompletedProcess(cmd, rc, json_output, "")
                fallback = (
                    "\n /work/docs/narrator_mode.md\n"
                    " 31:26  error  STE 6.3: this sentence has more than 25 words. Split it."
                    "  Chronicler.SentenceLength\n"
                )
                return subprocess.CompletedProcess(cmd, rc, fallback, "")

            stdout = io.StringIO()
            stderr = io.StringIO()
            with (
                mock.patch.object(vale_lint, "find_vale", return_value="/usr/bin/vale"),
                mock.patch.object(vale_lint.subprocess, "run", side_effect=fake_run),
                mock.patch.object(sys, "argv", argv),
                contextlib.redirect_stdout(stdout),
                contextlib.redirect_stderr(stderr),
            ):
                code = vale_lint.main()
            return code, stdout.getvalue(), stderr.getvalue(), calls

    def test_quiet_run_asks_vale_for_json_and_prints_the_match(self):
        code, out, err, calls = self.run_vale_main(fixture("vale_json_errors.json"))
        self.assertEqual(code, 1)
        self.assertIn("--output=JSON", calls[0])
        self.assertIn("    match: This", out)
        self.assertIn("    match: ;", out)
        self.assertNotIn('"Severity"', out)
        self.assertEqual(err, "")

    def test_json_flag_writes_vale_json_unchanged_and_summary_to_stderr(self):
        code, out, err, calls = self.run_vale_main(
            fixture("vale_json_errors.json"), json_flag=True
        )
        self.assertEqual(code, 1)
        self.assertIn("--output=JSON", calls[0])
        self.assertEqual(out, fixture("vale_json_errors.json"))
        self.assertIn("2 alert(s) across 1 file(s); 1 file(s) scanned.", err)


if __name__ == "__main__":
    unittest.main()

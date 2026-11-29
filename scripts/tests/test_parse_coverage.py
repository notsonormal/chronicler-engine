"""Unit tests for scripts/parse_coverage.py."""

from __future__ import annotations

import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import parse_coverage  # noqa: E402
import target_dir  # noqa: E402


class DefaultReportTests(unittest.TestCase):
    def test_a_report_in_the_target_dir_is_found_without_a_flag(self):
        with tempfile.TemporaryDirectory() as targets, mock.patch.dict(
            os.environ, {target_dir.ROOT_ENV: targets}
        ):
            report = target_dir.coverage_report_path(Path.cwd())
            report.parent.mkdir(parents=True)
            report.write_text("{}")
            self.assertEqual(parse_coverage.find_json_file(), str(report))


if __name__ == "__main__":
    unittest.main()

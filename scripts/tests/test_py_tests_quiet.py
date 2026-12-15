"""The known-noisy Python test modules stay quiet when every test passes."""

from __future__ import annotations

import os
import re
import subprocess
import sys
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
TESTS_DIR = Path(__file__).resolve().parent

NOISY_MODULES = (
    "scripts.tests.test_validate_work_records",
    "scripts.tests.test_validate_data",
    "scripts.tests.test_validate_docs",
    "scripts.tests.test_validate_feature_spec",
    "scripts.tests.test_build_cli",
)

FORBIDDEN_LINES = (
    r"BROKEN_RECORD_LINK",
    r"work-record violation\(s\)",
    r"^\s*FAIL:",
    r"Asset not found",
    r": error: ",
    r"^Error: ",
)


class QuietTests(unittest.TestCase):
    def test_a_passing_run_prints_no_validator_argparse_or_unittest_failure_lines(self):
        env = dict(os.environ)
        paths = [str(TESTS_DIR)]
        if env.get("PYTHONPATH"):
            paths.append(env["PYTHONPATH"])
        env["PYTHONPATH"] = os.pathsep.join(paths)
        result = subprocess.run(
            [sys.executable, "-m", "unittest", "-v", *NOISY_MODULES],
            cwd=REPO_ROOT,
            env=env,
            capture_output=True,
            text=True,
            timeout=120,
            check=False,
        )
        output = result.stdout + result.stderr
        self.assertEqual(result.returncode, 0, output)
        noise = [
            line
            for line in output.splitlines()
            if any(re.search(pattern, line) for pattern in FORBIDDEN_LINES)
        ]
        self.assertEqual(noise, [])


if __name__ == "__main__":
    unittest.main()

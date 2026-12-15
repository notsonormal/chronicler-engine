"""Shared fixtures for the build.py CLI unit tests: a log handle that survives close, a context
for running steps against a fake subprocess, and a runner for main()."""

from __future__ import annotations

import io
import shutil
import subprocess
import tempfile
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

import build
import machine_profile
from nextest_support import DEFAULT_BUILD_ANSWER

FIXTURES = Path(__file__).resolve().parent / "fixtures" / "build_output"


def fixture(name: str) -> str:
    return (FIXTURES / name).read_text(encoding="utf-8")


class _MemLog(io.StringIO):
    def close(self):
        self.flush()


def gate_args(**overrides) -> SimpleNamespace:
    defaults = dict(
        command=None,
        cleanup=False,
        llm_only=False,
        no_fmt=False,
        no_browser=False,
        coverage=False,
        include_llm=False,
        test_timings=False,
        fail_fast=None,
    )
    defaults.update(overrides)
    return SimpleNamespace(**defaults)


def make_ctx(testcase, target_dir=None, **args) -> build.Ctx:
    """Nextest writes its JUnit report under the repo root whatever the cargo target dir is, so
    every path here is a temp dir and no test seeds or stamps a real target dir."""
    tmp = tempfile.TemporaryDirectory()
    testcase.addCleanup(tmp.cleanup)
    patcher = mock.patch.object(build, "_NEXTEST_DIR", Path(tmp.name) / "nextest")
    patcher.start()
    testcase.addCleanup(patcher.stop)
    # The machine-wide slots would make the test wait for another checkout's run, or
    # block one; private locks keep it off them.
    slot = mock.patch.dict(
        build.os.environ,
        {
            build.machine_slot.BUILD.lock_env: str(Path(tmp.name) / "slot.lock"),
            build.machine_slot.BROWSER.lock_env: str(Path(tmp.name) / "browser-slot.lock"),
            machine_profile.MACHINE_ENV: machine_profile.DEFAULT_MACHINE,
            build.target_dir.ROOT_ENV: str(Path(tmp.name) / "targets"),
        },
    )
    slot.start()
    testcase.addCleanup(slot.stop)
    env = {"CARGO_TARGET_DIR": target_dir} if target_dir else {}
    return build.Ctx(gate_args(**args), env, [])


def default_compile_nice_prefix(testcase) -> str:
    """Clear any ambient nice override for the test and return the default compile prefix."""
    patcher = mock.patch.dict(build.os.environ, {}, clear=False)
    patcher.start()
    testcase.addCleanup(patcher.stop)
    build.os.environ.pop(build.COMPILE_NICE_ENV, None)
    if build.os.name == "posix" and shutil.which("nice"):
        return f"nice -n {build.DEFAULT_COMPILE_NICE} "
    return ""


def fake_subprocess(stdout="", stderr="", rc=0, junit=None, junit_path=None, build_answer=None, calls=None):
    """The answer of a nextest step's build (``cargo nextest list``) is ``build_answer``, a
    ``CompletedProcess``-like (rc, stdout, stderr) triple; by default a green build that prints the
    binaries metadata. Every other command gets ``stdout``, ``stderr`` and ``rc``; a command run with
    its streams merged gets both in its stdout, as the real ``subprocess.run`` gives it. ``calls``
    collects each command."""

    def run(cmd, **kwargs):
        if calls is not None:
            calls.append(cmd)
        if "cargo nextest list" in cmd:
            build_rc, build_stdout, build_stderr = build_answer or DEFAULT_BUILD_ANSWER
            return subprocess.CompletedProcess(cmd, build_rc, build_stdout, build_stderr)
        if junit is not None:
            junit_path.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(FIXTURES / junit, junit_path)
        if kwargs.get("stderr") == subprocess.STDOUT:
            return subprocess.CompletedProcess(cmd, rc, stdout + stderr, None)
        return subprocess.CompletedProcess(cmd, rc, stdout, stderr)

    return mock.patch.object(build.subprocess, "run", side_effect=run)


def junit_path(profile="default") -> Path:
    return build._junit_path(profile)


def run_main(run_gate=None, baselines=None, staleness=(), **overrides):
    """``staleness`` is the lines of the verify-coverage warning, or an exception to raise.
    Returns (printed lines, log text, exit code, exec argv)."""
    staleness_answer = {"side_effect": staleness} if isinstance(staleness, Exception) else {"return_value": list(staleness)}
    printed = []
    memlog = _MemLog()
    args = gate_args(**overrides)
    with (
        mock.patch.object(build, "parse_args", return_value=args),
        mock.patch.object(build, "run_gate", side_effect=run_gate or (lambda a, r: None)),
        mock.patch.object(build, "clean_old_logs"),
        mock.patch.object(build.build_history, "tree_identity", return_value="abc"),
        mock.patch.object(build.build_history, "append"),
        mock.patch.object(build.build_history, "last_tier_sizes", return_value=baselines or {}),
        mock.patch.object(build.verify_coverage, "warning_lines", **staleness_answer),
        mock.patch("builtins.print", side_effect=lambda msg="": printed.append(msg)),
        mock.patch("builtins.open", return_value=memlog),
    ):
        code, exec_argv = build.main()
    return printed, memlog.getvalue(), code, exec_argv

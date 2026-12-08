"""Split a ``cargo nextest run`` into a build and a run of the built test binaries.

Only the build needs the machine-wide build slot (``scripts/machine_slot.py``). The build is
``cargo nextest list --list-type binaries-only``: it compiles the test binaries and prints their
binaries metadata, the JSON object that names each binary and its path. The run is
``cargo nextest run --binaries-metadata <file>``. With that option nextest never calls cargo to
build, so the run cannot compile, even when a source file changed after the build. It calls
``cargo metadata`` only, which compiles nothing.

nextest refuses the cargo options next to ``--binaries-metadata``, so ``split_run_args`` sends the
cargo options to the build and every other argument to the run. ``build.py`` and the cargo shim of
the mutation run (``scripts/mutation.py``) both use it.

A run of the browser test binary also takes the browser slot. ``build.py`` asks which binaries the
run will execute with ``cargo nextest list --binaries-metadata <file>`` and the run's test selection
(``list_tests_args``), which compiles nothing either. The test selection is the filters and the
options that change which tests run. ``cargo nextest list`` refuses the options that only shape a
run, such as ``--fail-fast``, so ``list_tests_args`` leaves them out.
"""

from __future__ import annotations

import json
from pathlib import Path
from typing import Iterator

# The cargo options of `cargo nextest run --help` (package, target, feature, compilation,
# manifest and other cargo options).
_CARGO_FLAGS = frozenset(
    {
        "--workspace",
        "--all",
        "--lib",
        "--bins",
        "--examples",
        "--tests",
        "--benches",
        "--all-targets",
        "--all-features",
        "--no-default-features",
        "-r",
        "--release",
        "--unit-graph",
        "--frozen",
        "--locked",
        "--offline",
        "--cargo-quiet",
        "--cargo-verbose",
        "--ignore-rust-version",
        "--future-incompat-report",
        "--timings",
    }
)
_CARGO_OPTIONS = frozenset(
    {
        "-p",
        "--package",
        "--exclude",
        "--bin",
        "--example",
        "--test",
        "--bench",
        "-F",
        "--features",
        "--build-jobs",
        "--cargo-profile",
        "--target",
        "--target-dir",
        "--manifest-path",
        "--cargo-message-format",
        "--config",
        "-Z",
    }
)
# nextest options that take a value, so the value is not read as a test-name filter.
_NEXTEST_OPTIONS = frozenset(
    {
        "--color",
        "-P",
        "--profile",
        "-R",
        "--rerun",
        "--run-ignored",
        "--partition",
        "--platform-filter",
        "-E",
        "--filterset",
        "-j",
        "--test-threads",
        "--jobs",
        "--retries",
        "--flaky-result",
        "--max-fail",
        "--debugger",
        "--tracer",
        "--no-tests",
        "--stress-count",
        "--stress-duration",
        "--failure-output",
        "--success-output",
        "--status-level",
        "--final-status-level",
        "--show-progress",
        "--max-progress-running",
        "--message-format",
        "--message-format-version",
        "--config-file",
        "--tool-config-file",
        "--user-config-file",
    }
)

# The nextest options that change which tests run, and the config options that can carry a profile's
# default filter. Every other nextest option only shapes the run.
_SELECTION_OPTIONS = frozenset(
    {
        "-E",
        "--filterset",
        "--run-ignored",
        "--partition",
        "--platform-filter",
        "-P",
        "--profile",
        "--config-file",
        "--tool-config-file",
        "--user-config-file",
    }
)
_SELECTION_FLAGS = frozenset({"--ignore-default-filter"})

NO_RUN = "--no-run"
_SEPARATOR = "--"
BINARIES_METADATA = "--binaries-metadata"
_BINARIES_KEY = "rust-binaries"
_SUITES_KEY = "rust-suites"
_MATCHES = "matches"


def _argument_groups(args: list[str], value_taking: frozenset[str]) -> Iterator[tuple[str, list[str]]]:
    """Each argument with the tokens it owns, then the ``--`` tail as one group.

    A group is named by its argument without the ``=value`` part. An option of ``value_taking``
    owns the token after it, so a value is never read as an argument of its own. The tail group is
    named ``--`` and owns every token of the tail, because nextest hands them to the test harness.
    """
    index = 0
    while index < len(args):
        arg = args[index]
        if arg == _SEPARATOR:
            yield _SEPARATOR, args[index:]
            return
        name = arg.split("=", 1)[0]
        owns_value = arg == name and name in value_taking and index + 1 < len(args)
        yield name, args[index : index + 2] if owns_value else [arg]
        index += 2 if owns_value else 1


def split_run_args(args: list[str]) -> tuple[list[str], list[str]]:
    """The arguments of ``cargo nextest run`` (after ``run``) as (build arguments, run arguments).

    ``--no-run`` goes to neither: the build never runs tests, and the run never builds.
    """
    build: list[str] = []
    run: list[str] = []
    for name, tokens in _argument_groups(args, _CARGO_OPTIONS | _NEXTEST_OPTIONS):
        if name == _SEPARATOR:
            run += tokens
        elif name in _CARGO_FLAGS or name in _CARGO_OPTIONS:
            build += tokens
        elif name in _NEXTEST_OPTIONS:
            run += tokens
        elif tokens[0] != NO_RUN:
            run += tokens
    return build, run


def list_binaries_args(build_args: list[str]) -> list[str]:
    """The cargo arguments of the build: it compiles and prints the binaries metadata on stdout."""
    return ["nextest", "list", "--list-type", "binaries-only", "--message-format", "json", *build_args]


def reuse_run_args(run_args: list[str], metadata: Path) -> list[str]:
    return ["nextest", "run", BINARIES_METADATA, str(metadata), *run_args]


def _binaries_metadata_line(line: str) -> bool:
    if not line.startswith("{"):
        return False
    try:
        record = json.loads(line)
    except json.JSONDecodeError:
        return False
    return isinstance(record, dict) and _BINARIES_KEY in record


def split_list_output(stdout: str) -> tuple[str | None, str]:
    """The stdout of the build as (binaries metadata, the other lines).

    With ``--cargo-message-format json``, cargo's JSON messages share stdout with the metadata.
    The metadata is ``None`` when the build printed none, for example after a compile error.
    """
    metadata = None
    rest: list[str] = []
    for line in stdout.splitlines():
        if _binaries_metadata_line(line):
            metadata = line
        else:
            rest.append(line)
    return metadata, "\n".join(rest)


def built_binary_names(metadata: str) -> set[str]:
    record = json.loads(metadata)
    return {binary["binary-name"] for binary in record[_BINARIES_KEY].values()}


def _selection_args(run_args: list[str]) -> list[str]:
    selection: list[str] = []
    for name, tokens in _argument_groups(run_args, _SELECTION_OPTIONS | _NEXTEST_OPTIONS):
        if name == _SEPARATOR or name in _SELECTION_OPTIONS:
            selection += tokens
        elif name in _NEXTEST_OPTIONS:
            continue  # An option that only shapes the run, with its value.
        elif name in _SELECTION_FLAGS or not name.startswith("-"):
            selection += tokens
    return selection


def list_tests_args(run_args: list[str], metadata: Path) -> list[str]:
    """The cargo arguments that list, as JSON, the tests that ``reuse_run_args`` would run."""
    return ["nextest", "list", BINARIES_METADATA, str(metadata), "--message-format", "json", *_selection_args(run_args)]


def binaries_with_selected_tests(list_stdout: str) -> set[str]:
    """The binary names that have a test the run selects, read from the JSON of ``list_tests_args``."""
    record = json.loads(list_stdout)
    return {
        suite["binary-name"]
        for suite in record[_SUITES_KEY].values()
        if any(case["filter-match"]["status"] == _MATCHES for case in suite.get("testcases", {}).values())
    }

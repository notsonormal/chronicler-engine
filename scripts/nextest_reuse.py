"""Split a ``cargo nextest run`` into a build and a run of the built test binaries.

Only the build needs the machine-wide build slot (``scripts/build_slot.py``). The build is
``cargo nextest list --list-type binaries-only``: it compiles the test binaries and prints their
binaries metadata, the JSON object that names each binary and its path. The run is
``cargo nextest run --binaries-metadata <file>``. With that option nextest never calls cargo to
build, so the run cannot compile, even when a source file changed after the build. It calls
``cargo metadata`` only, which compiles nothing.

nextest refuses the cargo options next to ``--binaries-metadata``, so ``split_run_args`` sends the
cargo options to the build and every other argument to the run. ``build.py`` and the cargo shim of
the mutation run (``scripts/mutation.py``) both use it.
"""

from __future__ import annotations

import json
from pathlib import Path

# The cargo options of `cargo nextest run --help` (package, target, feature, compilation, manifest
# and other cargo options). Any other option is a nextest option and goes to the run.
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

NO_RUN = "--no-run"
BINARIES_METADATA = "--binaries-metadata"
_BINARIES_KEY = "rust-binaries"


def split_run_args(args: list[str]) -> tuple[list[str], list[str]]:
    """The arguments of ``cargo nextest run`` (after ``run``) as (build arguments, run arguments).

    ``--no-run`` goes to neither: the build never runs tests, and the run never builds.
    """
    build: list[str] = []
    run: list[str] = []
    index = 0
    while index < len(args):
        arg = args[index]
        if arg == "--":
            run += args[index:]
            break
        name = arg.split("=", 1)[0]
        takes_value = "=" not in arg and index + 1 < len(args)
        if name in _CARGO_FLAGS:
            build.append(arg)
        elif name in _CARGO_OPTIONS:
            build += args[index : index + 2] if takes_value else [arg]
            index += 1 if takes_value else 0
        elif name in _NEXTEST_OPTIONS:
            run += args[index : index + 2] if takes_value else [arg]
            index += 1 if takes_value else 0
        elif arg != NO_RUN:
            run.append(arg)
        index += 1
    return build, run


def list_binaries_args(build_args: list[str]) -> list[str]:
    """The cargo arguments of the build: it compiles and prints the binaries metadata on stdout."""
    return ["nextest", "list", "--list-type", "binaries-only", "--message-format", "json", *build_args]


def reuse_run_args(run_args: list[str], metadata: Path) -> list[str]:
    """The cargo arguments of the run of the binaries that ``metadata`` names."""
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

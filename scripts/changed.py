#!/usr/bin/env python3
"""Test packages changed against HEAD and every package that depends on them.

    scripts/changed.py [go test flags]       e.g. -race, -run Name

Runs `go test -vet=off` (vet analyzers run in the gate via golangci-lint).
"""

import os
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lib import ROOT, die, setup_env  # noqa: E402


def _changed_files() -> list[str]:
    diff = subprocess.run(
        ["git", "diff", "--name-only", "HEAD"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    )
    untracked = subprocess.run(
        ["git", "ls-files", "--others", "--exclude-standard"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    )
    files = {line for line in (diff.stdout + "\n" + untracked.stdout).splitlines() if line}
    return sorted(files)


def _changed_packages(files: list[str]) -> set[str]:
    proc = subprocess.run(
        ["go", "list", "-f", "{{.ImportPath}} {{.Dir}}", "./..."],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    )
    root_prefix = f"{ROOT}/"
    pkg_by_dir: dict[str, str] = {}
    all_pkgs: list[str] = []
    for line in proc.stdout.splitlines():
        if not line:
            continue
        import_path, pkg_dir = line.split(" ", 1)
        rel_dir = pkg_dir[len(root_prefix):] if pkg_dir.startswith(root_prefix) else pkg_dir
        pkg_by_dir[rel_dir] = import_path
        all_pkgs.append(import_path)

    changed: set[str] = set()
    for path in files:
        if path in ("go.mod", "go.sum"):
            return set(all_pkgs)
        if path.startswith("docs/specs/"):
            path = "internal/guardrails/"
        elif path.startswith("data/"):
            path = "internal/adapters/datafiles/"
        cur = path
        while "/" in cur:
            cur = cur.rpartition("/")[0]
            if cur in pkg_by_dir:
                changed.add(pkg_by_dir[cur])
                break
    return changed


def _dependent_targets(changed: set[str]) -> list[str]:
    # `go list -deps` alone misses reverse test dependencies, so inspect each test binary's Deps.
    proc = subprocess.run(
        ["go", "list", "-test", "-f", "{{.ImportPath}}|{{join .Deps \",\"}}", "./..."],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    )
    targets: set[str] = set()
    for line in proc.stdout.splitlines():
        if "|" not in line:
            continue
        import_path, deps_str = line.split("|", 1)
        if not import_path.endswith(".test"):
            continue
        pkg = import_path[:-len(".test")]
        if pkg in changed:
            targets.add(pkg)
            continue
        for dep in deps_str.split(","):
            if dep.split(" [", 1)[0] in changed:
                targets.add(pkg)
                break
    return sorted(targets)


def main() -> int:
    setup_env()
    os.chdir(ROOT)
    try:
        files = _changed_files()
        if not files:
            print("changed.py: nothing changed against HEAD")
            return 0
        changed = _changed_packages(files)
        if not changed:
            print("changed.py: no package changed")
            return 0
        targets = _dependent_targets(changed)
    except (OSError, subprocess.CalledProcessError) as error:
        die(str(error))

    if not targets:
        print("changed.py: no package changed")
        return 0
    print(f"changed: {len(changed)} packages; to test: {len(targets)}", flush=True)
    os.execvp("go", ["go", "test", "-vet=off", *sys.argv[1:], *targets])


if __name__ == "__main__":
    raise SystemExit(main())

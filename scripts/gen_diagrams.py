#!/usr/bin/env python3
"""Generate and check Mermaid diagrams from TLA+ models via the statechart skill.

Usage:
    python3 scripts/gen_diagrams.py          Generate docs/diagrams/ via TLC (/statechart).
    python3 scripts/gen_diagrams.py --check  Verify docs/diagrams/ hashes and structure (< 1 s).
"""

from __future__ import annotations

import argparse
import hashlib
import os
import re
import subprocess
import sys
import tempfile
import tomllib
from pathlib import Path
from typing import Any

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lib import ROOT, die, java_and_tlc, setup_env  # noqa: E402

MANIFEST_PATH = ROOT / "models" / "diagrams" / "diagrams.toml"
OUT_DIR = ROOT / "docs" / "diagrams"
STATECHART_BIN = ROOT / ".agents" / "skills" / "statechart" / "scripts" / "statechart"

GROUP_COLORS: dict[str, str] = {
    "blue": "#c3e0ff",
    "orange": "#f0d3bf",
    "purple": "#e3d5ff",
    "yellow": "#f0dcbf",
    "teal": "#bfe3df",
    "tan": "#e5d9ce",
    "pink": "#ffcbe6",
}

CLASS_USE_RE = re.compile(r"^\s*class\s+\S+\s+(\w+)\s*$")
MERMAID_BLOCK_RE = re.compile(r"```mermaid\n(.*?)\n```", re.DOTALL)
NAME_RE = re.compile(r"^[a-z0-9_]+$")

STATECHART_KEYS = ("name", "title", "spec", "config", "view", "description")
SCENARIO_KEYS = (
    "name",
    "scenario",
    "title",
    "spec",
    "config",
    "view",
    "scenarios",
    "rule",
    "rule_text",
    "spec_ref",
    "description",
)


def collect_input_paths() -> list[Path]:
    paths: set[Path] = {ROOT / "scripts" / "gen_diagrams.py"}
    for tla in (ROOT / "models").glob("*/*.tla"):
        if tla.parent.name != "toy" and tla.is_file():
            paths.add(tla)
    for folder in (ROOT / "models" / "diagrams", ROOT / ".agents" / "skills" / "statechart" / "scripts"):
        if not folder.is_dir():
            raise ValueError(f"missing diagram input directory: {folder.relative_to(ROOT)}")
        for item in folder.rglob("*"):
            if item.is_file() and "__pycache__" not in item.parts and item.suffix != ".pyc":
                paths.add(item)
    return sorted(paths, key=lambda p: p.relative_to(ROOT).as_posix())


def compute_input_hash(paths: list[Path]) -> str:
    digest = hashlib.sha256()
    for path in paths:
        rel = path.relative_to(ROOT).as_posix()
        data = path.read_bytes()
        digest.update(rel.encode("utf-8"))
        digest.update(b"\0")
        digest.update(str(len(data)).encode("ascii"))
        digest.update(b"\0")
        digest.update(data)
        digest.update(b"\0")
    return digest.hexdigest()[:16]


def _validate_entries(
    raw: Any,
    section: str,
    required_keys: tuple[str, ...],
    seen_names: set[str],
    rel_manifest: Path,
) -> list[dict[str, Any]]:
    if not isinstance(raw, list) or not raw or not all(isinstance(item, dict) for item in raw):
        raise ValueError(f"{rel_manifest}: '{section}' must be a non-empty list of tables")
    validated: list[dict[str, Any]] = []
    for idx, entry in enumerate(raw):
        for key in required_keys:
            val = entry.get(key)
            if not isinstance(val, str) or not val.strip():
                raise ValueError(f"{rel_manifest}: {section}[{idx}].{key} must be a non-empty string")
        name = entry["name"]
        if name == "README" or not NAME_RE.fullmatch(name):
            raise ValueError(f"{rel_manifest}: {section}[{idx}].name {name!r} must match ^[a-z0-9_]+$ and not be 'README'")
        if name in seen_names:
            raise ValueError(f"{rel_manifest}: duplicate entry name {name!r}")
        seen_names.add(name)
        validated.append(entry)
    return validated


def load_manifest() -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    rel_manifest = MANIFEST_PATH.relative_to(ROOT)
    data = tomllib.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
    seen_names: set[str] = set()
    statecharts = _validate_entries(data.get("statechart"), "statechart", STATECHART_KEYS, seen_names, rel_manifest)
    scenarios = _validate_entries(data.get("scenario"), "scenario", SCENARIO_KEYS, seen_names, rel_manifest)
    return statecharts, scenarios


def inject_group_classdefs(mermaid_text: str) -> str:
    lines = mermaid_text.strip().splitlines()
    used: list[str] = []
    first_class_idx: int | None = None
    for idx, line in enumerate(lines):
        match = CLASS_USE_RE.match(line)
        if match:
            if first_class_idx is None:
                first_class_idx = idx
            cls = match.group(1)
            if cls in GROUP_COLORS and cls not in used:
                used.append(cls)
    if not used:
        return "\n".join(lines)
    classdefs = [f"  classDef {cls} fill:{GROUP_COLORS[cls]},color:#1c1c1c" for cls in used]
    insert_at = first_class_idx if first_class_idx is not None else len(lines)
    return "\n".join([*lines[:insert_at], *classdefs, *lines[insert_at:]])


def _has_expected_header(content: str, expected_header: str) -> bool:
    first_line = content.splitlines()[0] if content else ""
    return first_line == expected_header


def validate_mermaid_page(content: str, expected_header: str, expected_kind: str, rel_name: str) -> list[str]:
    errors: list[str] = []
    if not _has_expected_header(content, expected_header):
        errors.append(f"STALE: {rel_name}")
        return errors
    match = MERMAID_BLOCK_RE.search(content)
    if not match:
        errors.append(f"INVALID (missing mermaid block): {rel_name}")
        return errors
    body = match.group(1).strip().splitlines()
    idx = 0
    if body and body[0].strip() == "---":
        idx = 1
        while idx < len(body) and body[idx].strip() != "---":
            idx += 1
        idx += 1
    header = body[idx].strip() if idx < len(body) else ""
    if header != expected_kind or len(body) <= idx + 1:
        errors.append(f"INVALID (expected {expected_kind}): {rel_name}")
    return errors


def _run_statechart(args: list[str], out_dir: Path, env: dict[str, str]) -> None:
    cmd = [str(STATECHART_BIN), *args, "--out", str(out_dir)]
    proc = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True, check=False)
    if proc.returncode != 0:
        detail = (proc.stderr or proc.stdout).strip()
        raise RuntimeError(f"statechart failed ({proc.returncode}): {' '.join(cmd)}\n{detail}")


def _statechart_env() -> dict[str, str]:
    setup_env()
    java_bin, tla_jar = java_and_tlc()
    return {**os.environ, "JAVA": str(java_bin), "TLA2TOOLS": str(tla_jar)}


def render_statechart_page(header: str, entry: dict[str, Any], mermaid_text: str) -> str:
    mmd = inject_group_classdefs(mermaid_text)
    lines = [
        header,
        "",
        f"# {entry['title']}",
        "",
        f"Source: `{entry['spec']}` (`{entry['config']}`, `{entry['view']}`).",
        "",
        entry["description"],
        "",
        "```mermaid",
        mmd,
        "```",
        "",
    ]
    return "\n".join(lines)


def render_scenario_page(header: str, entry: dict[str, Any], mermaid_text: str) -> str:
    lines = [
        header,
        "",
        f"# {entry['title']}",
        "",
        f"Source: `{entry['spec']}`.",
        f"Rule (`{entry['rule']}`): {entry['rule_text']}",
        f"Spec scenario: `{entry['spec_ref']}`.",
        "",
        entry["description"],
        "",
        "```mermaid",
        mermaid_text.strip(),
        "```",
        "",
    ]
    return "\n".join(lines)


def render_readme(header: str, statecharts: list[dict[str, Any]], scenarios: list[dict[str, Any]]) -> str:
    lines = [
        header,
        "",
        "# Model Diagrams",
        "",
        "Statecharts and scenario sequence diagrams generated directly from TLC via `.agents/skills/statechart/scripts/statechart` and `models/diagrams/diagrams.toml`.",
        "",
        "## Statecharts",
        "",
    ]
    for entry in statecharts:
        lines.append(f"- [{entry['title']}]({entry['name']}.md) (`{entry['spec']}`): {entry['description']}")
    lines.extend(["", "## Scenario Sequence Diagrams", ""])
    for entry in scenarios:
        lines.append(
            f"- [{entry['title']}]({entry['name']}.md) (`{entry['rule']}`, `{entry['spec_ref']}`): {entry['description']}"
        )
    lines.extend(
        [
            "",
            "## Regenerating and Verifying",
            "",
            "Regenerate every file in this directory:",
            "",
            "```bash",
            "python3 scripts/gen_diagrams.py",
            "```",
            "",
            "Verify diagram headers and Mermaid blocks without invoking TLC:",
            "",
            "```bash",
            "python3 scripts/gen_diagrams.py --check",
            "```",
            "",
            "Model-check the TLA+ models (`--full` runs all 11 exhaustive configs):",
            "",
            "```bash",
            "python3 scripts/tla_verify.py",
            "```",
            "",
        ]
    )
    return "\n".join(lines)


def generate_all(header: str, statecharts: list[dict[str, Any]], scenarios: list[dict[str, Any]]) -> int:
    env = _statechart_env()
    pages: dict[str, str] = {"README.md": render_readme(header, statecharts, scenarios)}

    with tempfile.TemporaryDirectory(prefix="chronicler-diagrams-") as tmp_root:
        tmp = Path(tmp_root)
        for idx, entry in enumerate(statecharts):
            out_dir = tmp / f"chart-{idx}"
            _run_statechart(
                [entry["spec"], "--config", entry["config"], "--view", entry["view"]],
                out_dir,
                env,
            )
            chart_mmd = (out_dir / "chart.mmd").read_text(encoding="utf-8")
            content = render_statechart_page(header, entry, chart_mmd)
            issues = validate_mermaid_page(content, header, "stateDiagram-v2", f"docs/diagrams/{entry['name']}.md")
            if issues:
                raise ValueError("; ".join(issues))
            pages[f"{entry['name']}.md"] = content

        batch_cache: dict[tuple[str, str, str, str], Path] = {}
        for idx, entry in enumerate(scenarios):
            key = (entry["spec"], entry["config"], entry["view"], entry["scenarios"])
            out_dir = batch_cache.get(key)
            if out_dir is None:
                out_dir = tmp / f"scen-{idx}"
                _run_statechart(
                    [
                        entry["spec"],
                        "--config",
                        entry["config"],
                        "--view",
                        entry["view"],
                        "--scenarios",
                        entry["scenarios"],
                    ],
                    out_dir,
                    env,
                )
                batch_cache[key] = out_dir
            scen_mmd = (out_dir / f"{entry['scenario']}.mmd").read_text(encoding="utf-8")
            content = render_scenario_page(header, entry, scen_mmd)
            issues = validate_mermaid_page(content, header, "sequenceDiagram", f"docs/diagrams/{entry['name']}.md")
            if issues:
                raise ValueError("; ".join(issues))
            pages[f"{entry['name']}.md"] = content

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for filename, content in sorted(pages.items()):
        target = OUT_DIR / filename
        target.parent.mkdir(parents=True, exist_ok=True)
        fd, tmp_name = tempfile.mkstemp(prefix=f".{target.name}.", dir=target.parent)
        tmp_path = Path(tmp_name)
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as handle:
                handle.write(content)
            os.replace(tmp_path, target)
        except BaseException:
            tmp_path.unlink(missing_ok=True)
            raise
    for stale_path in sorted(OUT_DIR.rglob("*")):
        if stale_path.is_file() and stale_path.relative_to(OUT_DIR).as_posix() not in pages:
            stale_path.unlink()
    for folder in sorted((p for p in OUT_DIR.rglob("*") if p.is_dir()), reverse=True):
        if not any(folder.iterdir()):
            folder.rmdir()
    print(f"Generated {len(pages)} files under docs/diagrams/.")
    return 0


def check_all(header: str, statecharts: list[dict[str, Any]], scenarios: list[dict[str, Any]]) -> int:
    expected_kinds: dict[str, str | None] = {"README.md": None}
    for entry in statecharts:
        expected_kinds[f"{entry['name']}.md"] = "stateDiagram-v2"
    for entry in scenarios:
        expected_kinds[f"{entry['name']}.md"] = "sequenceDiagram"

    existing: set[str] = set()
    if OUT_DIR.is_dir():
        for path in sorted(OUT_DIR.rglob("*")):
            if path.is_file():
                existing.add(path.relative_to(OUT_DIR).as_posix())

    problems: list[str] = []
    for filename, kind in sorted(expected_kinds.items()):
        rel = f"docs/diagrams/{filename}"
        if filename not in existing:
            problems.append(f"MISSING: {rel}")
            continue
        actual = (OUT_DIR / filename).read_text(encoding="utf-8")
        if kind is None:
            if not _has_expected_header(actual, header):
                problems.append(f"STALE: {rel}")
        else:
            problems.extend(validate_mermaid_page(actual, header, kind, rel))

    for filename in sorted(existing - set(expected_kinds)):
        problems.append(f"EXTRA: docs/diagrams/{filename}")

    if problems:
        for line in problems:
            print(line, file=sys.stderr)
        print("Run: python3 scripts/gen_diagrams.py", file=sys.stderr)
        return 1

    print(f"OK: {len(expected_kinds)} diagram files are up to date.")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Generate and check Mermaid diagrams from TLA+ models via /statechart.")
    parser.add_argument(
        "--check",
        action="store_true",
        help="Verify docs/diagrams/ hashes and structure without invoking TLC.",
    )
    args = parser.parse_args(argv)
    try:
        statecharts, scenarios = load_manifest()
        digest = compute_input_hash(collect_input_paths())
        header = f"<!-- Generated by scripts/gen_diagrams.py, inputs {digest}. Do not edit. -->"
        if args.check:
            return check_all(header, statecharts, scenarios)
        return generate_all(header, statecharts, scenarios)
    except (OSError, ValueError, RuntimeError, tomllib.TOMLDecodeError, KeyError, TypeError) as error:
        die(str(error))


if __name__ == "__main__":
    raise SystemExit(main())

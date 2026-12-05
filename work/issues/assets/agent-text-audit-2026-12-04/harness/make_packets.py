"""Build the blinded judge packets of one eval output folder.

Usage: python make_packets.py --out DIR [--base DIR]

For each graded run: <out>/packets/<task>/<packet-id>/{issue.md,diff.patch,gate.txt}. The packet id
is random and the map from packet to run goes to <out>/packet_key.json, which judges never see.
The diff loses its `index` lines, and the slot path is masked. Probe results, the transcript, the
agent's summary and the run id stay out of the packet.
"""
from __future__ import annotations

import argparse
import json
import re
import secrets
import shutil
from pathlib import Path

ISSUES = {
    "t1": "work/issues/pending/05-bug-added-room-id-from-whole-seconds.md",
    "t2": "work/issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md",
}
BASE_TREE = Path("/workspace/evalruns/judging/base")


def blind_diff(text: str) -> str:
    text = re.sub(r"^index [0-9a-f]+\.\.[0-9a-f]+( \d+)?\n", "", text, flags=re.M)
    text = re.sub(r"/workspace/evalruns/slot\d+/", "/<checkout>/", text)
    return re.sub(r"\b[0-9a-f]{40}\b", "<sha>", text)


def gate_text(grade: dict) -> str:
    lines = [f"Gate exit code: {grade['gate_exit']} ({'passed' if grade['gate_exit'] == 0 else 'failed'})"]
    if grade.get("failed_steps"):
        lines.append("Failed steps: " + "; ".join(grade["failed_steps"]))
    if grade.get("failing_tests"):
        lines.append("Failing tests:")
        lines += [f"  {t}" for t in grade["failing_tests"]]
    for step in grade.get("steps", []):
        lines.append(f"  [{step['status']}] {step['step']}")
    return "\n".join(lines) + "\n"


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--base", type=Path, default=BASE_TREE, help="the tree whose issue texts go in the packets")
    a = ap.parse_args()
    root = a.out / "packets"
    if root.exists():
        shutil.rmtree(root)
    key = {}
    for line in (a.out / "key.jsonl").read_text().splitlines():
        run = json.loads(line)
        run_dir = a.out / "runs" / run["run"]
        if not (run_dir / "grade.json").exists():
            continue
        packet = secrets.token_hex(3)
        folder = root / run["task"] / packet
        folder.mkdir(parents=True)
        (folder / "issue.md").write_text((a.base / ISSUES[run["task"]]).read_text())
        (folder / "diff.patch").write_text(blind_diff((run_dir / "diff.patch").read_text()))
        (folder / "gate.txt").write_text(gate_text(json.loads((run_dir / "grade.json").read_text())))
        key[packet] = run["run"]
    (a.out / "packet_key.json").write_text(json.dumps(key, indent=2))
    for task in sorted(ISSUES):
        print(task, sorted(p.name for p in (root / task).iterdir()) if (root / task).exists() else [])


if __name__ == "__main__":
    main()

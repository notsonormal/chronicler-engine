# The inventory of the agent-text audit

This is the first step of the audit: every agent-facing file, its size, how often past sessions opened it, and the class of each claim in it. It describes the tree at commit `0aebe1a9`, before the audit changed anything. Many of the files and claims it lists have since been cut, moved into a check, or rewritten.

## The files

- `inventory.md`: one row per file, with its size in bytes, the number of past sessions that opened it, the date of the last open, and the number of claims in each class. It covers 202 files and 1,435,752 bytes.
- `claims/*.jsonl`: one row per claim, 1,523 in all. Each row gives the file, the lines, the claim, its class and the evidence for that class. Each of the six passes covered one group of files, and its `.summary.md` lists what it found:
  - `g1a`, `g1b`: the root files and the agent docs.
  - `g2`: the Diátaxis reference and explanation docs, and `docs/external_applications/`.
  - `g3a`: the specs other than the browser specs.
  - `g3b`: the browser specs.
  - `g4`: the first-party skills and the sub-agent roles.
- `classify_brief.md`: the brief the six passes got. It defines the six classes: restates code, already enforced, enforceable, judgment, process fact, and stale.
- `usage.json`: the open counts, mined from 2,026 past sessions.

## How it was made

`../harness/mine_sessions.py` wrote `usage.json`. `../harness/build_inventory.py` joined it with `claims/*.jsonl` into `inventory.md`. Both scripts read and write `tmp/agent-text-audit/`, so copy these files there before you run them again.

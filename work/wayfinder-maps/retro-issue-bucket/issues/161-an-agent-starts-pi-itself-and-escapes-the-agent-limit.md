# An agent that cannot start a sub-agent starts `pi` itself, and the machine runs out of memory

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A background sub-agent has no sub-agent tool. When its brief asks for a model agent (an Opus reader, for example), it starts `pi -p` processes from bash or from a script instead. Those processes are not counted by the subagent tool's limit of 5 per provider across the machine. How should this be stopped: by a check, by the role files, or by the briefs?

## Context

Source: `/retro` 2026-12-12 of prompt-evals tickets 07 and 08, coordinator session `01a25c6f`.

- **known** The parroting trial (researcher a20, 2026-12-11) was asked for a `judge-opus` reader. It had no sub-agent tool, so it ran Opus as a nested `pi -p` in the foreground. To do that it wrote a permission config into its own folder and ran with `--approve`. One process at a time, so no harm.
- **known** The first ticket 07 agent (a22) was asked for `judge-opus` reference labels. It wrote `/tmp/t07-opus/run_all.py`, which started 13 `pi -p` Opus readers at once with `ThreadPoolExecutor(max_workers=13)`. At the same time, 5 pi sessions were open (about 350 to 470 MB each) and ticket 08's agent ran 3 probe servers. The machine (14 GB, swap 6 GB) ran out of memory. The coordinator session and both background agents died. 10 of the 13 readers finished.
- **inferred** The 13 readers are the cause: at about 400 MB each, they need about 5 GB. The kernel log is not readable in the container, so this is not proven.
- **known** The cause in the briefs: both briefs asked a background agent for a model agent it cannot start. The coordinator fixed its own practice: ticket 07 now has three steps, and the coordinator starts the one Opus reader ([criteria.md](../../prompt-evals/assets/criteria.md), "How a judge is shown to be right").
- **known** `.pi/extensions/pi-permission-system/config.json` denies the `timeout` command for every agent, with a reason. It has no rule for `pi`. Agents cannot edit that file (it denies writes to itself).

## Options to decide

- **A.** Deny `pi` and `pi *` in the bash section of the permission config, with the reason "Do not start pi. Stop and tell the coordinator which model agent you need." This catches a direct `pi -p`, not a script that starts `pi` (as `run_all.py` did). Only the owner can edit the file.
- **B.** One line in the role files every sub-agent loads (`.pi/agents/implementer.md`, `strong-implementer.md`, `researcher.md`, `scout.md`, `reviewer.md`): never start `pi` or another model agent, by any means; if the work needs one, stop and say so in the report. This also covers a script.
- **C.** Both A and B.
- **D.** Nothing beyond the coordinator's own rule: a brief never asks a background agent for a model agent.

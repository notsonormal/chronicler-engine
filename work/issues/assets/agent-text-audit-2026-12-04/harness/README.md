# The trial harness of the agent-text audit

These are the scripts that ran both trials of the audit: the ablation of the agent text ([results](../RESULTS.md)) and the rerun on the structure index ([results](../structure-index/RESULTS.md)). They are kept for a later trial, for example one on larger tasks. They ran from `tmp/agent-text-audit/` of the `agent-text-audit` worktree, and they still name that folder and `/workspace/evalruns/`. Change those paths before a new run.

## The order of a run

1. `make_conditions.py` builds one clean commit per condition, as a bare repo. `--set=text` builds A, B and C. `--set=index` builds H and N. B and C take their root file from `AGENTS.B.md` and `AGENTS.C.md`.
2. `queue.py` runs the replicates in a seeded, mixed order. It calls `run_one.py` once per replicate. `run_one.py` clones the condition, runs one headless pi session on the task, and saves the session and the diff.
3. `audit_runs.py` checks each session: the docs it opened, the skills it loaded, reads outside the clone, git history commands, raw cargo calls, and the cost.
4. `grade.py` applies each diff to a clean tree, runs the gate and the hidden probes through `run_probes.sh`, and gives the automated score.
5. `make_packets.py` makes the blinded packets for the judges. The judges get `judge_brief.md` and `judge_task_text.md` or `judge_task_index.md`. `judge_audit.py` then checks that each judge read only its packets.
6. `scorecard.py` (text trial) or `index_scorecard.py` (index trial) unblinds the runs and applies the rule of the pre-registration.

`mine_sessions.py` and `build_inventory.py` count how often past sessions opened each agent-facing file. `index_usage.py`, `index_sources.py` and `search_kinds.py` measure how agents found source files.

## The probes

`run_probes.sh` expects `probes/probe_t1.rs` and `probes/probe_t2.rs`, with test names that start with `probe_t1_` and `probe_t2_`. The same tests are in `../probe_05_added_room_ids.rs` and `../probe_06_overflow_guard.rs`, with the prefix renamed to `test_`. Copy them and rename the prefix back. The original files are not kept here, because the duplicate-code gate would find them as copies. `reference_fix.patch` is the fix that showed the probes can pass.

## Two failures to avoid

- The agent folder of the runs needs `auth.json` as a symlink to `~/.pi/agent/auth.json`, not a copy. pi rotates the login token, and every run with a stale copy fails in about a second with an empty diff.
- pi's bash tool keeps only the last 50 KB of one output. A judge that prints all its diffs in one command can lose a packet without notice. Tell each judge to read each diff in its own call.

# `pkill -f` kills the shell that runs it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The bash tool runs a whole command line as one `bash -c "<command>"` process. `pkill -f <pattern>` matches the full command line of every process, so it also matches that shell and sends it SIGTERM. The command ends with exit 143 and no output, and any later part of the command line does not run. It has happened in two sessions.

Should anything change, and where?

## Context

- Source: `/retro` 2026-10-29, lead session `01a1743c-7303-77ca-953f-4e72116e9d9f` (the action-answers Final gate and its fix pass, branch `wf/change-driven-dashboard-refresh`). The lead ran `pkill -f 'playwright_chromiumdev_profile-ndmiLy' ; …` to stop a hung headless Chrome; the shell died with exit 143.
- An earlier session (2026-10-25, same lead session, observation on tooling constraints) hit the same failure and noted "kill by captured PID instead". The note did not prevent the repeat.
- The safe forms, used elsewhere in the same session: `pgrep -f '[c]hronicler_engine…' | xargs -r kill` (the bracket regex does not match its own literal text) or `kill $(cat <pid file>)`.
- **Options seen in the retro.** A: a permission rule for `pkill -f` in `.pi/extensions/pi-permission-system/config.json` set to "ask" (only the user can apply it; it interrupts the user for a low-risk command). B: one line in `ENVIRONMENT.md` (read mainly when a build is slow). C: no change; one failed call, and the agent recovers. The lead's view in the retro was C or B. Compare Won't do 63 (`rg -r`), where the owner kept the option of a deny rule.

## More evidence (2026-12-05)

Session `01a233a2-6e45-7196-abb8-ac780288f110` (the layout-shift audit) hit it again: `pkill -f "[c]hronicler_engine.*--port 3061"` ended with exit 143. Later, `pgrep -f` with `debug/chronicler_engine` elsewhere in the same command line matched its own shell. The bracket form does not help when the rest of the command line holds the pattern text too. The agent wrote a `tmp/` script that uses `pgrep -x chronicler_engi` (the process name is cut to 15 characters). This is the third session.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- Ticket 12 build: `pkill -f "deps/browser-d27"` and then a `pgrep -f … | kill` loop both exited 143, killing the agent's own shell twice while orphan browsers ran.

## More evidence (2026-12-14, `turn-flow` coordinator session `df86d919`, tickets 05+07 `b79d50ad`)

- **known** `b79d50ad` ran a background TLC check (`task-974`, `00:10:56Z`) ending with `; pkill -f "tlc2\.TLC" || true` and ended its turn waiting for completion. After all five diagram configs finished (`00:12:19Z`), `pkill -f "tlc2\.TLC"` matched its own `bash -c` wrapper shell and killed it.
- **known** The Antigravity harness queued `"Tool execution was canceled"` with `MESSAGE_PRIORITY_LOW`, which did not wake the idle subagent — stranding `b79d50ad` overnight for 17h 15m until the coordinator manually woke it (`df86d919`, `17:28:01Z`). This raises the cost of `pkill -f` from a one-turn retry to an indefinite stall on background tasks.

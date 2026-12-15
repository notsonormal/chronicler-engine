# Run the UI review again on the branch

Type: task
Status: claimed
Blocked by: 01, 02, 03, 04, 05, 06, 08, 09, 10

Every build ticket that graduates later from tickets 01, 02 and 03 joins this Blocked by line.

## Question

Does a fresh review of the branch `ui-review-fixes/integration` find any in-scope finding of the 2026-12-14 review again, or a new P1 or P2 finding?

## Context

This is the outside check of the [Destination](../map.md). It is AFK work.

- **Who (known).** A fresh agent, with no memory of the fixes. It runs `/chronicler-ui-investigator` on the branch `ui-review-fixes/integration`. It uses the [review report](../assets/review-2026-12-14/report.md) as its checklist: one line per in-scope finding, with its shot name.
- **Probe rules.** Follow the map Notes: its own worktree, port and DB. Never use the live dashboard. The Ollama Connections fail by design in this container.
- **What it covers.** Every in-scope finding, including the small ones. It also plays a turn flow like the first review: Send, Stop, Retry, Swipe, Retrigger, Rewrite, `/options`, `/impersonate`, Autoplay, a failure and a recovery. It checks 1280 px, and the two narrow widths for regressions only.
- **Output.** The agent saves its report as an asset under `assets/`, and links it here. It opens a ticket on this map for each in-scope finding that comes back and for each new P1 or P2 finding. It lists the P3 findings in the report only.
- **After a clean pass.** It asks the owner once to merge `ui-review-fixes/integration` into `main`. It does not merge without the owner's approval.

Done when the report is saved and every finding that comes back, or is new at P1 or P2, has a ticket. Then either the owner has been asked to merge a clean branch, or the tickets are open.

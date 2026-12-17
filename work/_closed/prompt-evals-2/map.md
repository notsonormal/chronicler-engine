# Map: Prompt evals 2

Labels: wayfinder:map
Status: closed

## Destination

The loose ends that [Prompt evals](../../_closed/prompt-evals/map.md) left are measured or settled: second-person drift in a whole Game, the rise in Impersonate false references, the Options presets in a whole Game, and the Quantifier prompt builder with fresh Quantifier cases. The two open questions below are answered or ticketed. The history of the eval loop and of every prompt trial is on the closed map.

## Notes

- **Origin (owner, 2026-12-15).** The owner closed [Prompt evals](../../_closed/prompt-evals/map.md) because its Destination was met, and opened this map for the loose ends. The old map's Notes hold the method rules, and they still apply here. Read them before you start a ticket, and do not copy them: the reader and the reading chunks, the review of a judge prompt before it is measured, the failure modes of a replay, the Connection and the reasoning effort, how to call OpenCode Go from a script, and the rule that every trial runs through `scripts/eval/`.
- **Today's reader is `judge-sonnet` (owner, 2026-12-14).** `anthropic/claude-sonnet-5-5`, thinking `high`, in chunks of about 10 to 15 stories per sub-agent call, run by the coordinator. The owner chose not to calibrate it again. A comparison across two readings must have the same reader read both sides.
- **Evidence.** `~/.local/share/chronicler-evidence/prompt-evals-2/`, copied on 2026-12-15 from the folder of the closed map, so that the 30-day expiry of that folder does not take it (295 MB, 3,166 files):
  - `ticket-11/`: the whole-Game packs (`runs/`), their scores (`scores/`), the reference comparisons (`compare/`), the blind `judge-hydrogen` reading (`blind-hydrogen/`, `blind-key.json`) and the two replay trials on `new-second` (`diag-second/`, `diag-protagonist/`).
  - `ticket-08/autoplay-p2/`: the pre-rewrite reference packs (`ref-third`, `ref-second`, `ref-if`) that ticket 11 compared against.
  - `ticket-10/blind-opus/` and `ticket-10/blind-opus-key.json`: the blind Opus reading of the Impersonate and Narration answers of ticket 10.
  - `ticket-14/`: the Options captures (`capture/`), the five-version trial (`stage2/`) and the blind Opus reading (`blind-opus/`).
  - `ticket-15/remeasure/`: the corrected Quantifier measurement and the fixed builder `make_versions_fixed.py`.
  - Scripts in it still name the old folder (`prompt-evals/`) in their paths. The originals stay in the old folder until it expires on 2027-01-14 (inferred: 30 days after the close of 2026-12-15). New data goes to the `prompt-evals-2/` folder only.
- **Case sets are in the repo** (`scripts/eval/cases/`): `narration-{third,second,if,new-second}-low`, `impersonate-{third,second,if}-low`, `options-{third,second,if}-low`, `quantifier-issue73`, `quantifier-jev-second`, `quantifier-added-room-returns` and `quantifier-fresh-main` (ticket 04: recorded from today's engine, so it is the one to use for the Quantifier).
- **Builds.** A ticket that adds to `scripts/eval/` works in a linked worktree under `/workspace/worktrees/chronicler-engine/<name>/` and merges to `main` with the owner's approval.
- **Related maps and issues.** [Jev in the Quantifier](../../wayfinder-maps/jev-quantifier/map.md) is on hold (owner, 2026-12-15); the Quantifier case sets of this map's last ticket are the ones it would need. Open issue: [93](../../issues/pending/93-bug-narration-writes-xml-speaker-tags.md) (XML speaker tags). Closed: [88](../../issues/closed/88-feature-per-game-response-length-option.md) (response length, merged 2026-12-16) and [89](../../issues/closed/89-feature-options-button-and-guided-options.md) (guided `/options` and Options menu entry, merged 2026-12-16).
- **Skills.** `/simple-after-plan` for a ticket that changes `scripts/eval/`.
- **Tickets.** Every ticket of this map is resolved. The owner closed the map on 2026-12-17: tickets 02 and 03 found nothing to fix, and the two open questions moved to Out of scope.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [01](issues/01-novel-second-person-drift-in-a-whole-game.md): Novel second person really slips in 36-43 % of Narrations of a whole Game; about three in four checker flags are real. One added sentence gave 0 slips in one Game (n = 1, in-sample), so [05](issues/05-build-the-perspective-rule-in-the-narrator-presets.md) tests a placeholder sentence out of sample. [Report](assets/second-person-drift.md).
- [02](issues/02-impersonate-false-reference-after-the-rewrite.md): no rise in Impersonate false references in replays (9/180 old preset, 3/180 new); the ticket 11 rise is not explained, and its two readers disagree. No change. [Report](assets/impersonate-false-references.md).
- [03](issues/03-options-presets-in-a-whole-game.md): the Options presets hold up in a whole Game in both Narrator Modes (2 faults in 60 Options answers, blind reading). No cheap judge passes for their semantic faults, so those stay on a blind reading. [Report](assets/options-whole-game.md).
- [04](issues/04-quantifier-prompt-builder-and-fresh-cases.md): a preset version in `scripts/eval/versions.py` checks every built prompt; Quantifier cases are built in `scripts/eval/`; `quantifier-fresh-main` (93 cases) gives 99.3 % stays and 90.9 % off-map moves for the shipped preset. [Report](assets/fresh-quantifier-cases.md).
- [Build the Perspective rule in the Narrator presets](issues/05-build-the-perspective-rule-in-the-narrator-presets.md): one `{{narrative_perspective}}` sentence at the end of `output_format` in `system/default.json` and `system/if_default.json` (plus Migration 51) cut out-of-sample `narration-new-second-low` by 13.3 points, kept `narration-third-low` at 0.0 % real slips (0/60 read by `judge-hydrogen`), and cut a whole Novel second-Perspective Game to 3.0 % real slips (3/99 read, vs 36.4–43.0 % in ticket 01). [Report](assets/perspective-rule-presets.md).
- [Warn when a case set predates its request code](issues/06-warn-when-a-case-set-predates-its-request-code.md): `scripts/eval/request_staleness.py` maps each case kind to narrow request-building paths. `loop.py run` warns before the first model call and records `request_code_changed_since_set` in `trial.json` without blocking.
- [07](issues/07-autoplay-picks-an-offered-option.md): an Autoplay run sends the first offered Option as an Action, and impersonates only when no Options are offered; the full gate passes.

## Out of scope

- **The other calls (owner, 2026-12-17).** The event Narration, Regenerate and the Story memory writer have had no prompt trial, and their criteria are not written. No fault in them is known, so they wait for a reason to measure them.
- **A regular run of the eval loop (owner, 2026-12-17).** Whether the loop runs before a prompt change merges or on a schedule is not decided. Prompt changes are rare, and each one is measured when it is made.
- **Jev in the Quantifier.** On hold on its [own map](../../wayfinder-maps/jev-quantifier/map.md) (owner, 2026-12-15). This map records the fresh Quantifier cases that it would use, and no more.
- **Other models for the story calls, and data from real players.** Out of scope on the closed map (owner, charting of 2026-12-10), and carried here unchanged.

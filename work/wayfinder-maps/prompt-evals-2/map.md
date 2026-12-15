# Map: Prompt evals 2

Labels: wayfinder:map
Status: open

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
- **Case sets are in the repo** (`scripts/eval/cases/`): `narration-{third,second,if}-low`, `impersonate-{third,second,if}-low`, `options-{third,second,if}-low`, `quantifier-issue73`, `quantifier-jev-second` and `quantifier-added-room-returns`.
- **Builds.** A ticket that adds to `scripts/eval/` works in a linked worktree under `/workspace/worktrees/chronicler-engine/<name>/` and merges to `main` with the owner's approval.
- **Related maps and issues.** [Jev in the Quantifier](../jev-quantifier/map.md) is on hold (owner, 2026-12-15); the Quantifier case sets of this map's last ticket are the ones it would need. Open issues: [88](../../issues/pending/88-feature-per-game-response-length-option.md) (response length), [89](../../issues/pending/89-feature-options-button-and-guided-options.md) (the Options button) and [93](../../issues/pending/93-bug-narration-writes-xml-speaker-tags.md) (XML speaker tags).
- **Skills.** `/simple-after-plan` for a ticket that changes `scripts/eval/`.
- **Tickets.** [Find why novel second person still drifts in a whole Game](issues/01-novel-second-person-drift-in-a-whole-game.md), [Measure the Impersonate false references](issues/02-impersonate-false-reference-after-the-rewrite.md) and [Move the Quantifier prompt builder into the repo and record fresh Quantifier cases](issues/04-quantifier-prompt-builder-and-fresh-cases.md) can start now. [Check the Options presets in a whole Game and calibrate a judge for them](issues/03-options-presets-in-a-whole-game.md) waits for issue 89.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

## Not yet specified

- **The other calls.** The event Narration, Regenerate and the Story memory writer have had no prompt trial of their own. Their criteria are not written. The criteria of the Narration and Impersonate are in [criteria.md](../../_closed/prompt-evals/assets/criteria.md); whether a call needs its own list or a short one is not clear yet.
- **A regular run of the eval loop.** Whether the loop runs before a prompt change merges, or on a schedule. It depends on what a run costs and how long it takes once the Quantifier and Options cases are fresh.

## Out of scope

- **Jev in the Quantifier.** On hold on its [own map](../jev-quantifier/map.md) (owner, 2026-12-15). This map records the fresh Quantifier cases that it would use, and no more.
- **Other models for the story calls, and data from real players.** Out of scope on the closed map (owner, charting of 2026-12-10), and carried here unchanged.

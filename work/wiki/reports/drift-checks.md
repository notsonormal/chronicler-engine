# Drift checks

The runs of [`/drift-check`](../../../.agents/skills/drift-check/SKILL.md), newest first. A drift check reviews a window of `main` as one whole. It looks for structural drift, later work that undid earlier work, and tests whose deletion left a behaviour unchecked. The next run starts its window at the `Head:` line of the newest entry.

The run folders are in `tmp/reports/` of the main checkout on the machine that ran the check. They are not in git, so each entry keeps what the owner needs.

## 2026-12-17: 14 days, the first run

- Base: `2c629fe0581668285c14a1b09843f306326caee8` (2026-12-03)
- Head: `2aecb7b107713602946bbbde4aa598a1e24741f3` (2026-12-17)
- **Window**: 14 days, 741 commits, 342 of them first-parent on `main`.
- **Run folder**: `tmp/reports/14day-code-change-report/` on `minipc`.
- **How it ran**: this run came before the skill. On 2026-12-16 the owner asked for the reviewers of `chronicler-after-plan-workflow-plus-review` over 14 days of `main`, to judge whether that workflow still adds value. 18 sub-agents ran for about 2 hours and cost about $35. The owner named the result `drift-check` on 2026-12-17, and the skill keeps the reviewers that found unique faults.
- **Findings**: 1 P1 and 13 P2 groups, after the lead checked them in the code. No broken player-visible behaviour. The full gate passed at the head.
- **Most important**:
  1. `src/application/generation/gate.rs` grew from 943 to 1,600 lines, because single-file guardrails make it the only legal place for each new story feature.
  2. Four behaviours lost their only test. Three are in the engine: reading the model's raw answers, removing model markers, and deleting a Game's child rows with the Game. The fourth is the "Saved" line clearing on the next save (Scenario 40.6). The first three went in `d259b339` (2026-12-05), the last in `c3d0e7a9` (2026-12-16).
  3. The base schema was squashed as version 38 and then edited by later migration branches, so it matches no version.
- **Records filed** (`58c0c39a`): [issue 97](../../issues/in-progress/97-refactor-split-gate-rs-behind-one-game-writer.md) (split `gate.rs`) and [issue 98](../../issues/pending/98-test-restore-tests-whose-deletion-left-behaviour-untested.md) (restore the lost tests). [Retro ticket 220](../../wayfinder-maps/retro-issue-bucket/issues/220-grilling-subagent-fallback-model-when-provider-is-full.md) came from the reviewer queue of this run: seven reviewers waited over an hour.
- **Decided on 2026-12-17**: the owner accepted the run's workflow verdict. He deleted `chronicler-after-plan-workflow` and `chronicler-after-plan-workflow-plus-review`. `/simple-after-plan` reviews each branch, and drift checks review the windows.

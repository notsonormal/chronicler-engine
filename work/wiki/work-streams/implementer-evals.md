# Work stream: implementer evals

Goal: give the owner measurements that he can read, so that he can choose the models for the `implementer` and `strong-implementer` roles, and can measure again when a new model arrives.

## Where the work lives

- Open map: [Compare models for the implementer roles](../../wayfinder-maps/implementer-evals/map.md) (charted 2026-12-24).
- Earlier trial to build on: [the agent-text audit](../../issues/assets/agent-text-audit-2026-12-04/RESULTS.md) of 2026-12-04, with [its scripts](../../issues/assets/agent-text-audit-2026-12-04/harness/README.md). Its raw runs are in `/workspace/evalruns/`.
- Evidence: `~/.local/share/chronicler-evidence/implementer-evals/`. `december-review-replay/` holds the comparison of 2026-12-16 and 2026-12-17, with 73 known review problems of six past tickets.

## Key context

- **2026-12-16, real sessions could not separate the models.** No two models had built the same ticket. Almost every reviewed ticket got one fix round, whatever the model.
- **2026-12-17, the same tickets could.** On five past tickets, a new Opus 5.5 review found 11 of 12 large problems, Sonnet 5.5 found 7, and DeepSeek found 2 or 3. A second Opus review missed about a third of what the first one found, so one run per model is not enough.
- **2026-12-24, the owner set the aim.** The eval gives measurements and never names a winner. It starts on Rust tickets, because the Go tickets are port work. Each run has one review and one fix round.
- **2026-12-24, two reviewers and three checkers.** One review finds about half of the subtle serious faults. Sonnet 5.6 high and Gemini Neon high together find about three of four at best ([ticket 06](../../wayfinder-maps/implementer-evals/issues/06-task-choose-and-test-the-reviewer.md)).

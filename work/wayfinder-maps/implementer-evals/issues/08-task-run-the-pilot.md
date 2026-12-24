# Run the pilot: two tickets on all eight settings

Type: task
Status: open
Blocked by: 06, 07

## Question

Does the eval work from start to end, and what does one run cost in money, quota and time?

## Context

- 16 runs: two tickets, eight settings, one run each. **The pilot cannot compare models.** It tests the eval and gives real costs.
- The coordinator's estimate to the owner was about $16 at list price for the Claude runs, without reviews and fix rounds. It rests on December figures for the older 5.5 models.
- On 2026-12-24 the Gemini quota in Antigravity had 37 % of the week left. Check it first with `agy usage --json`.

## Done when

1. All 16 runs have an outcome, or a stated reason why not.
2. A person or an agent that did not build the runner reads at least four runs in full, two that worked and two that did not where possible, and compares them with the report. Each difference is fixed or written down.
3. The log scan shows that no run reached the finished answer.
4. The answer gives, for each setting: cost, quota used where it can be read, and time. It gives an estimate for ten tickets at one, two and three runs each.
5. The answer says for each ticket whether it could separate models at all. A ticket on which all eight settings do the same is too easy or too hard.

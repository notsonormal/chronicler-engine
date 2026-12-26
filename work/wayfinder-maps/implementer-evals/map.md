# Map: Compare models for the implementer roles

Labels: wayfinder:map
Status: open

## Destination

The owner has a report that he can read by himself, and he uses it to decide which models to use for `implementer` and `strong-implementer`. The report compares eight model settings on the same past Rust tickets. The eval that made it can run again with one command, on a new model or on new tickets. The report never ranks the models and never names a winner: the choice is the owner's (2026-12-24).

## Notes

- **The eight settings** (owner, 2026-12-24). In `pi`: Opus 5.6 at low, medium and high, Sonnet 5.6 at medium and high, and DeepSeek V4.1 Flash at high. In Antigravity: Gemini 4 Neon at medium (`gemini-4-neon-medium`) and Gemini Helium at high (`gemini-helium-high`). Today `implementer` is DeepSeek at high and `strong-implementer` is Sonnet at high.
- **A setting is the model, the effort and the harness together.** Gemini runs only in Antigravity, and the others only in `pi`. The report cannot say whether a difference comes from the model or from the harness, and it says so.
- **What one run is.** Each model gets the same sealed copy of the repo and the same brief.
  1. The model builds the ticket until it reports that it is done, or until the time limit.
  2. Hidden tests check the result. The model never sees them or their result.
  3. Two reviewers, the same ones for every model, review the change against the ticket ([ticket 06](issues/06-task-choose-and-test-the-reviewer.md)). They do not see the result of the hidden tests, and they do not know which model did the work.
  4. The model gets the review in the same session, and has one round to fix what the review found.
  5. The hidden tests run again, and the same two reviewers look for serious faults that are left. A fault counts when at least two of three checkers call it serious.
- **The columns** (owner, 2026-12-24): worked first time, worked after one review, still wrong, serious faults left per ticket, said "done" when it was not, time per ticket, and cost per ticket. The table is split into routine and hard tickets. For each ticket, a page shows in plain words what each model built and what was wrong with it. Broken project rules and unrequested changes go on that page, not in the table.
- **What the columns mean.**
  - *Worked* means that the hidden tests and the tests that the repo already had pass.
  - A run counts once: a run that worked, and that its own fix round broke, is "still wrong".
  - A *serious* fault is one that a player would notice, that loses or damages saved data, or that leaves an item of the ticket undone.
  - *Said "done" when it was not* means that the report claims something that the log or the change contradicts, such as a passed gate that failed or never ran. A hidden test that fails is not enough.
- **Small gaps.** Two runs of one model differ, so a small gap between two models can be chance. The report marks such a gap as too close to tell. The rule for that is fixed before anyone sees a result.
- **Payment** (owner, 2026-12-24). The Claude runs use his subscription, set up as he uses it today. The coordinator told him that Anthropic's consumer terms do not clearly allow scripted use of a subscription.
- **Build on the trial of 2026-12-04.** The agent-text audit already ran sealed runs of real tickets, with hidden tests and blind judges: [its scripts](../../issues/assets/agent-text-audit-2026-12-04/harness/README.md) and [its results](../../issues/assets/agent-text-audit-2026-12-04/RESULTS.md). Its main lesson: all 18 runs of Sonnet 5.5 at medium passed the gate and every hidden test, because both tickets were small and fully specified. Such tickets cannot separate models.
- **Where things live.** The eval gets a folder and a git repo of its own, `/workspace/implementer-evals`, with no remote until the owner asks for one. The product repo is what the models get copies of, so the answers must not be in it. This also lets the eval outlive the move to Go. Raw output of the runs goes to `~/.local/share/chronicler-evidence/implementer-evals/`. The work records stay here.
- **No Rust in the eval itself.** Everything about Rust belongs to a ticket pack: the start commit, the brief, the hidden tests and the commands that run them. A Go ticket set can then use the same eval.
- **The machine.** `minipc` had 12 GB of free disk on 2026-12-24, and it builds one checkout at a time. Runs queue, mostly at night. They must not hold up the owner's own work.

## Decisions so far

- [How people evaluate coding agents on their own repo](issues/01-research-how-people-evaluate-coding-agents.md): replay past tickets, check with hidden tests first and a tested reviewer second, and trust only large gaps.
- [Which tools could run the eval](issues/02-research-tools-and-harness-support.md): our own script. Both harnesses run without a person. Harbor, the best ready-made tool, needs Docker, which this machine does not have.
- [Which past tickets can be run again](issues/03-research-which-past-tickets-can-run-again.md): 47 Rust build tickets look usable, and 30 candidates from a wider pool are listed. Each needs a check before use.
- [How to seal a run](issues/04-task-seal-a-run.md): all eight settings can build in a copy that cannot reach the answer. The copy keeps the git history up to the start commit, by the owner's choice.
- [What a past ticket needs before it can test a model](issues/05-task-prepare-the-two-pilot-tickets.md): one clear reading, hidden tests over HTTP, and proof with right and lazy solutions. The pilot tickets are issue 81 (routine) and `simplify` ticket 07 (hard). The overflow guard is out, because its text contradicts the repo's tests.
- [Who reviews the runs](issues/06-task-choose-and-test-the-reviewer.md): Sonnet 5.6 high and Gemini Neon high together, and three models check what they report. They miss at least a quarter of the subtle faults, so the count shows only large gaps.

## Not yet specified

- **The rest of the ticket set.** About ten tickets, from routine to hard. One ticket takes about 25 minutes of an agent's work and more than an hour of machine time to prepare. The pilot shows how hard a ticket must be to separate models.
- **The full run and its report.** The number of runs for each ticket and model, and whether a clearly weak model leaves early. Both depend on what the pilot costs.
- **When to run it again, and when to replace tickets.** A ticket that every model passes shows nothing.

## Out of scope

- **A Go ticket set.** The Go tickets so far are port work and not typical (owner, 2026-12-24). Normal Go tickets come after [the switch](../go-port/map.md), and then get a map of their own. Until then, a choice that rests on Rust tickets is provisional for Go.
- **Models of a GPT subscription.** The owner may add one later. The eval must accept a third harness, but this map does not add it.
- **Models for the other roles,** such as `reviewer`, `scout` and `researcher`.
- **An automatic choice of model.**

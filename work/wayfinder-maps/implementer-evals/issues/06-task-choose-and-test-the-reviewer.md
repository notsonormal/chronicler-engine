# Choose the reviewer model and test it

Type: task
Status: open
Blocked by: —

## Question

Which model, or pair of models, reviews every run, and how far can the owner trust its count of serious faults?

## Context

- **The reviewer has two jobs.** It writes the review that a model gets for its fix round, and it counts the serious faults that are left at the end. The two jobs can have different answers.
- **Every strong model here is also a contestant.** Reviewers tend to be kinder to their own family. So test whether a reviewer treats the work of its own vendor better.
- **What we know from December.** Six past tickets have 73 known problems that were fixed later. On the five tickets that Opus reviewed first, one Opus 5.5 review found 11 of 12 large problems, and one Sonnet 5.5 review found 7. A second Opus review missed about a third of what the first one found. That list came mostly from Opus reviews, so it favours Opus.
- **The material:** `~/.local/share/chronicler-evidence/implementer-evals/december-review-replay/`. The known problems are in `gt/`, `replay_setup.py` rebuilds the copies of the repo, and `replay_briefs.json` holds the briefs. The two reports are in Pi session `01a28099-86ee-7302-8d6f-efedf015769a`.
- **The scripts of 2026-12-04** hide who did the work (`make_packets.py`) and check what a judge has read (`judge_audit.py`).

## Plan

1. Fix the wording of "serious" from the map's Notes with a few real examples from the known problems.
2. Try at least one Claude and one Gemini reviewer, and the pair together. Run each twice.
3. Have a model of another vendor check each reported fault against the code. A fault without a file, a line and a way to see it does not count.
4. Plant the same few serious faults in work by Claude and in work by Gemini, and compare what each reviewer finds.

## Done when

1. A table gives, for each candidate: the share of the known serious faults that it found, its false reports, the difference between its two runs, and the cost of one review.
2. The answer names the reviewer for each of the two jobs, and says in plain words how many faults it probably misses.
3. If no candidate counts serious faults well enough to compare models, the answer says so and proposes what the column shows instead.

## Not in scope

- The models of the daily `reviewer` and `strong-reviewer` roles.

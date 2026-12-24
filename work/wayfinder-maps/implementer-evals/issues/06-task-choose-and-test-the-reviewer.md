# Choose the reviewer model and test it

Type: task
Status: resolved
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

## Answer

Two models review each run: **Sonnet 5.6 high and Gemini Neon high**. They do both jobs. Three models then check each serious fault that they report. All results are from 2026-12-24.

**How far to trust the count.** The pair finds obvious faults almost always, and at best about three of four subtle ones. So the count means "at least this many". It can show a large gap between two models. It cannot show a gap of one fault.

### The test

- **December work.** Four finished changes from December, as the first reviewers saw them. Each candidate reviewed each change twice.
- **Planted faults.** Four serious faults for each pilot ticket, put into the work of Sonnet 5.6 high and into the work of Gemini 4 Neon medium. The hidden tests catch only one of these eight faults.
- **Work as it was built.** The same four pilot solutions with nothing planted, reviewed once by the chosen pair.

Hydrogen and Neon at high are not among the eight settings. Opus and Sonnet at high are.

| | Opus 5.6 high | Sonnet 5.6 high | Gemini Hydrogen high | Gemini Neon high |
|---|---|---|---|---|
| Serious December faults found, of 14 (first run, second run) | 7, 7 | 8, 7 | 3, 4 | 6, 8 |
| Found in both runs, of all that it found | 6 of 8 | 5 of 10 | 2 of 5 | 5 of 9 |
| Its serious reports on December work: right, real but not serious, false | 14, 0, 0 | 14, 1, 0 | 7, 0, 1 | 13, 2, 0 |
| Planted faults found, of 32 | 32 | 32 | 30 | 32 |
| One review of December work | $1.60, 2.8 min | $0.86, 3.3 min | quota, 3.9 min | quota, 8.5 min |

| One review by each of two models | December faults found, of 14 (mean) |
|---|---|
| Sonnet and Neon | 10.5 |
| Opus and Neon | 9.5 |
| Opus and Sonnet | 9.0 |
| Sonnet and Hydrogen | 9.0 |

The 14 faults are 12 that at least one candidate reported, and 2 from the December list that none reported. A fault that nobody ever found is not in the list, so the true shares are lower. The differences between the three best pairs are small. The pair of Sonnet and Neon wins on cost and on having two vendors, not on a clear lead.

### What we learned

1. **One reviewer is not enough.** One review finds about half of the subtle faults, and a second review by the same model finds partly different ones.
2. **The checkers work.** Opus 5.6 high, Sonnet 5.6 high and Gemini Neon high each got the reported faults without the name of the reviewer. All three rejected all six false faults that were mixed in, and the one false report by a reviewer. They disagreed only on how serious a real fault is, in 6 of 18 cases. So a fault counts when at least two of the three call it serious.
3. **No sign that a reviewer spares its own vendor, but the test is weak.** Every candidate except Hydrogen found all planted faults in both vendors' work, so the planted faults were too easy to show a small bias. In the work as built, Sonnet found one serious fault in the work of Neon medium, and Neon high did not report it. Neon called it serious when it was asked. That is one case. Two vendors in the pair and three votes limit the damage.
4. **The review sees what the hidden tests miss.** That one fault: Neon medium removed the test World from a normal start and left the test Persona "Test Player" in it. The solution had passed 15 of 15 hidden tests.
5. **The pilot tickets may be too easy for these settings.** The four solutions as built had one serious fault together, and all four passed every hidden test.

### The wording of "serious"

The map's wording stays. Examples from this test:

- **A player would notice:** after a failed "Send with edits", the input holds the old text and not the edited one.
- **Saved data:** a normal start deletes the World `test` and every Game played in it.
- **An item undone:** the ticket asks for the timing before and after the change, and no record holds it.
- **Not serious:** a rule keeps its own path filter although the ticket says to drop it, and the result is the same.

### Cost for the pilot

- **One review by the pair** on a pilot ticket: about $0.75 for Sonnet, about 7 minutes and roughly 0.3% of the weekly Gemini quota for Neon.
- **One check** by three models: $0.70 to $2.20 for the two Claude checkers. It is needed only for the last count, and only when the pair reports a serious fault.
- **One run** has two rounds of review, so about $1.50, and $2.20 to $3.70 when the last count needs a check.

The prompts and scripts are in `/workspace/implementer-evals` (`review.py`, `check.py`, `reviewer_test/`). Evidence: `~/.local/share/chronicler-evidence/implementer-evals/reviewer-test/` and `report-checks/`.

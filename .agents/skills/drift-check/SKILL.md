---
name: drift-check
description: Review the last weeks of merged branches as one whole — structural drift, later work that undid earlier work, and tests whose deletion left a behaviour unchecked. Report only.
disable-model-invocation: true
---

# Drift check

Each branch gets its own review before it merges (`/simple-after-plan`). No review sees many small branches as one whole, so three faults slip through:

- **drift**: structure that got worse step by step, each step fine on its own.
- **undo**: a later branch that undid, broke or made stale what an earlier branch built.
- **loss**: a deleted test that was the only check of a behaviour.

A drift check reviews a window of `main`, from the head of the last drift check to now, and reports these three. It is **report-first**: it changes no code and files no record until the owner chooses what to fix. The runs so far, with their cost, are in [`work/wiki/reports/drift-checks.md`](../../../work/wiki/reports/drift-checks.md).

## 1. Pick the window

- **Head**: `origin/main` after `git fetch`.
- **Base**: the `Head:` line of the newest entry in `work/wiki/reports/drift-checks.md`. With no entry, `git rev-list -1 --before='14 days ago' origin/main`.

Tell the owner the base, the head, the days and the commit count (`git rev-list --count <BASE>..<HEAD>`), and go on. Done when both are full commit hashes.

## 2. Make the checkouts and the inputs

`<HEAD_DATE>` is the commit date of the head, as `YYYY-MM-DD`. From the main checkout:

```bash
git worktree add --detach ../worktrees/chronicler-engine/drift-now <HEAD>
git worktree add --detach ../worktrees/chronicler-engine/drift-then <BASE>
mkdir -p tmp/reports/drift-check-<HEAD_DATE>/inputs tmp/reports/drift-check-<HEAD_DATE>/reports
```

`<RUN>` is the absolute path of `tmp/reports/drift-check-<HEAD_DATE>/`. Then, in `drift-now`:

```bash
python .agents/skills/drift-check/prepare_window.py <BASE> <HEAD> --out <RUN>/inputs
mkdir -p tmp && python build.py duplicates --ref <BASE> > tmp/build-drift-duplicates.out 2>&1
cp "$(sed -n 's/^Full build log: //p' tmp/build-drift-duplicates.out | head -1)" <RUN>/inputs/duplicates.out
```

Read `inputs/facts.md` in full. Done when `inputs/` holds `duplicates.out` and each file that the script's docstring lists.

## 3. Ask about a mutation run

`cargo-mutants` finds a changed function whose tests still pass when its code changes. It cannot see JavaScript, templates or deleted browser tests. Count the mutants with `python build.py mutants start --base <BASE> --list` in `drift-now`. A mutant takes about 25–30 s to build and test (`work/wiki/reports/mutation-testing.md`), so give the owner the hours. Ask whether to start it, because another machine may already run one. Start it on a yes, with `python build.py mutants start --base <BASE>`.

Done when the owner has the count and the hours. Go on to step 4 while the answer is open.

## 4. Brief and start the reviewers

Read [`BRIEFS.md`](BRIEFS.md). Write its common brief to `<RUN>/BRIEF-COMMON.md`, with every placeholder filled.

Plan the reviewers from `facts.md`, `resolved-tickets.txt` and `deleted-tickets.txt`:

| Reviewer | Role | How many |
|---|---|---|
| Architecture: delta | `strong-reviewer` | 1 |
| Architecture: whole system | `strong-reviewer` | 1 |
| Thermo-nuclear | `reviewer` | 1, on the `p-*.patch` area that holds the most rows of the "most commits" table of `facts.md` |
| Spec | `reviewer` | 1 per group of about 40 tickets. Group the maps by subject, and put each closed one-off issue with its subject |
| Standards | `reviewer` | 1 per `p-*.patch` file. Split a patch over about 500 KB by folder. Give patches under about 50 KB to one reviewer together |
| Docs made false | `reviewer` | 1 |
| Change list | `scout` | 1 |
| Test police: Rust | `implementer` | 1 |
| Test police: browser, guardrails, tooling | `implementer` | 1 |

Send each brief as a background sub-agent. Each provider runs at most 5 sub-agents at once across all sessions on this machine. The rest wait in a queue, in the order they were sent. So send the slowest first: the two architecture reviewers, then thermo-nuclear, then Spec, then Standards and docs. The `scout` and `implementer` roles use another provider, so they start at once.

Done when every brief is sent. Keep a list of the report path that each reviewer writes.

## 5. Check the reports

As each report arrives, check it in `drift-now` before you pass it on:

- Every P1 and P2: read the code at the place it names, and confirm the claim. Lower its priority or drop it when the claim is false or the risk is dead code. Record each change of priority and its reason.
- Five claims of `changes.md`, picked across the window, against `git log` and `git show`. A record's closing date is not always the date that the change was built.
- Every **loss** finding: confirm that the test is gone at the head (`deleted-tests.txt` gives the commit), and that no test at the head checks the behaviour. Read the reason that the deleting commit's record gives.
- Every finding that cites an open record: confirm that the record is open and says what the finding claims.

A reviewer can fail, or lose part of its scope when its session is compacted. Send a small follow-up reviewer for the part it missed, or write the gap into "What this check did not cover".

Done when every report on the list is checked, or its gap is written down.

## 6. Write the summary

Write `<RUN>/README.md` for the owner, in the words of `CONTEXT.md`:

1. **Short answer**: five to eight sentences. Did the structure drift, and where? What was undone? Which behaviours lost their only test?
2. **Window**: base, head, dates, commit count, and the table of reviewers with their report files.
3. **Findings**: merged across the reports and grouped by priority, then by kind (drift, undo, loss, defect, stale record). One entry per problem: when several reviewers found it, name them all. Each entry names its open record or "no record".
4. **Trend**: per layer and per hot file, better, worse or the same, from the architecture delta and `facts.md`.
5. **Refactors**, ranked by value for their cost, each with its open record or "needs a record".
6. **Records to file**: the findings that no open record covers, each as one line that would become the record's title.
7. **What this check did not cover**: skipped areas, failed or compacted reviewers, and the mutation run if there was none.

Done when every P1 and P2 of every report is in the README, or in a line that says why it was dropped.

## 7. Report and record

Remove the two checkouts with `git worktree remove` on `drift-now` and `drift-then`. A mutation run uses its own worktree, so it does not need them.

Give the owner the short answer, the P1 findings, and the records to file. Ask which records to file and which fixes to start. File the records that the owner picks.

Then add the run to the top of `work/wiki/reports/drift-checks.md`, in the form of the entries there, with the records filed. Its `Head:` line starts the next window. Commit the page on `main`, staged by its path, and push `main` (fetch and merge `origin/main` first if it moved).

Done when the entry is on `origin/main`.

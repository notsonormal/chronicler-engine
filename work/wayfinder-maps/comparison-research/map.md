# Map: What Chronicler takes from the Willison and VibeStack comparisons

Labels: wayfinder:map
Status: open

## Destination

Each idea that Chronicler Engine took from the two `mrn-wiki` comparison pages is built, or the owner drops it with a reason; and each deferred idea is checked against what brings it back. The adopted ideas are this map's tickets 11 to 36. The deferred ideas are the Watch items under Out of scope. The map closes only when no adopted idea is open, so closing it loses nothing (owner, 2026-11-28).

The first half of the map, now done, decided every one of the 191 candidate ideas from `comparisons/chronicler-engine-vs-willison-workflow.md` and `comparisons/chronicler-engine-vs-vibestack.md` and the sources behind them: adopt, reject or defer, with the evidence for each.

## Notes

- **Origin (owner, 2026-11-28).** The owner named the two wiki pages and asked for research tickets on them, two for each page, not run at charting. The research behind the pages already exists in the vault: for Willison, how he builds his games and projects, from eight of his repos (`raw/research-sessions/2026-11-27-willison-dev-workflow/report.md`); for VibeStack, a read of the repo at `22d3744` (`raw/research-sessions/2026-11-28-vibestack/`). This map starts from those pages and does not redo them.
- **Redrawn (owner, 2026-11-28).** The first charting read a stale clone of the vault, found no pages, and researched the subjects again. Tickets 01 and 02 came from that mistake. They are under **Out of scope**.
- **No filter before the owner picks (owner, 2026-11-28).** Tickets 03 to 06 covered only the ideas each page put in its "take" list, and the coordinator and researchers filtered again. The owner asked for the full list, so [List every candidate idea, with no filter](issues/08-list-every-candidate-idea.md) lists every idea from every source with who dropped it and why, and the decision ticket starts from the owner's picks.
- **Overlap is information, not a decision (owner, 2026-11-28).** Each idea is decided here on its own merit: adopt, reject or defer. Other work that covers the same ground is listed as "also in", and it never decides the idea. Otherwise two efforts can each point at the other, and closing either one loses the idea. An adopted idea is a ticket on this map, which links the overlapping work. It is not a one-off issue: those bloat the pending list (owner, 2026-11-28). This map holds it until it is built or dropped. A deferred idea keeps its row, its reason, and what would bring it back.
- **A pattern needs a count (owner, 2026-11-28).** One or two owner quotes show that a problem happened, not that it recurs. Weigh an idea only on counted evidence.
- **Read the vault at its current commit.** `/workspace/mrn-wiki` was fast-forwarded to `4c2376b` on 2026-11-28. Run `git -C /workspace/mrn-wiki fetch` and compare with `origin/main` before you read, and record the vault commit that you read. The vault is read-only for this map.
- **The pages read an older Chronicler.** Both pages read Chronicler at `4baba0a` (2026-11-11). This checkout is newer. So each ticket first checks every claim the idea rests on against `git rev-parse HEAD`, and records the gap as still there, changed, or closed. An idea whose gap has closed is reported as closed. It is not researched further.
- **Earlier decisions in this repo.** Several ideas touch decisions that a map has already made. Read the ticket before you recommend against it: [Decide the role of the statechart skill](../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) rejected a test generator and trace validation with TLC in the build, and [Research: tying a TLA+ model to code](../../_closed/statechart-models/issues/02-research-tying-a-tla-model-to-code.md) ranked generated tests last. A research ticket can show that a decision should be reopened. Only the owner reopens it.
- **Research, not decision.** A ticket gives the evidence for each idea and a recommendation, labelled as a recommendation. The owner decides. The decision tickets graduate from **Not yet specified** when the research is in.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at the recorded HEAD, a vault path at the recorded vault commit, or a URL with a date. A cost is guessed unless something measured it.
- **Where the packs go.** `work/wayfinder-maps/comparison-research/assets/research-<ticket-slug>.md`, one for each ticket.
- **Skills.** `/research`. For the review ideas, read `.agents/skills/simple-after-plan/SKILL.md`, `.agents/skills/drift-check/SKILL.md` and `.agents/skills/code-review/SKILL.md`. For the model ideas, read `.agents/skills/verify-gate/SKILL.md`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Decide each idea](issues/07-decide-each-idea.md) — all 191 ideas decided in six batches; 26 adopted as pending issues 28 to 53, each deferral names what brings it back, and overlap with other work is listed as "also in", never as the decision.
- [List every candidate idea, with no filter](issues/08-list-every-candidate-idea.md) — 191 ideas (102 Willison, 89 VibeStack) in 11 themes; 17 reached a research ticket, 111 stopped at the wiki page, 49 at the coordinator and 14 at a researcher. The owner picks from it which ideas go forward. A draft of [30 groups](assets/candidate-groups.md) holds every id exactly once, so the owner can pick groups instead of 191 rows.
- [Find which idea groups match problems from the last 60 days of sessions](issues/10-overlap-with-session-problems.md) — 622 owner sessions and 784 delegate sessions read; every group meets at least two session problems, and six recurring problems match no group (grilling load, losing the state of a map, records that go stale with the harness, the shared checkout, docs growth, model workarounds with no exit test). Both overlaps are joined per group in [one table](assets/candidate-groups-overlap.md).
- [Find where each idea group overlaps work this repo already has](issues/09-overlap-with-existing-work.md) — 120 matches across the 30 groups: 12 groups have the same idea in existing work, 7 cover part of it, 5 meet a decision against (for example Won't do 09 on a minimal `AGENTS.md`), 5 only a related problem, and group 2 (how the owner reads a change) has no match.
- [Research: the review ideas from the Willison comparison](issues/03-willison-review-ideas.md) — all three gaps are still open at `1fa05a1`; recommends a cross-family judge for P1 findings only, from a frozen findings file; screenshots of render-visible changes in the ticket's `assets/`, not `tmp/`; and a spec-and-doc-diff-first line in both after-plan workflows. A reviewer run costs a median of $1.22.
- [Research: the process and safety ideas from the Willison comparison](issues/04-willison-process-ideas.md) — all five gaps are open at `aa715e6`; recommends deferring the failing-test proof to retro ticket 23 (deferred by the owner), rejecting a baseline build at each session start (the `--no-browser` gate takes about 130 s, not the ~50 s in `AGENTS.md`, and it shares the build slot), rewording the commit-approval rule and restoring the denies for destructive git commands, a `prepare-commit-msg` hook that names the model, and one report-only clean-install step.
- [Research: the model and property checks from the VibeStack comparison](issues/06-vibestack-model-checks.md) — at `aa715e6`, a TLC run of "a Job always ends" takes 5 s and 246 MiB but finds three faults in the model, so liveness is deferred; recommends adopting the TLC coverage report (2 s); the driver protocol stays rejected (statechart ticket 04); `proptest` is used in one file and is worth adding for `HistoryCut`.
- [Research: catch spec drift under a model rule, from the VibeStack comparison](issues/05-vibestack-spec-drift.md) — the gap is open at `1fa05a1`: 17 rules of `VerifyGate.tla` quote 28 spec fragments, and one quote has already drifted from scenario 46.5 with no warning; recommends a warning-only text search in `scripts/verify_coverage.py`; the decision belonged to retro ticket 105 (closed 2026-12-13 in [retro-issue-bucket](../retro-issue-bucket/map.md#decisions-so-far): drop verbatim quotes instead of checking them).
- [A judge from another model family confirms each P1 review finding](issues/18-cross-family-judge-of-review-findings.md) — closed with nothing built on 2026-12-17: the skill it targeted was deleted, and the owner chose not to move the idea.
- [Browser tests wait on the real event](issues/14-browser-tests-wait-on-events.md) — closed with no code change: all five sleeps are absence checks, which no event can replace without a test hook in production code.
- [Each new or changed test is seen to fail once](issues/23-each-changed-test-fails-once.md) — closed as not adopted on 2026-12-18: a run on every test costs too much for a rare fault that reviews found. Retro tickets 124 and 147 keep the test that cannot fail.
- [The review briefs ask the reviewer to look for defects](issues/21-review-briefs-ask-for-defects.md) — done on 2026-12-18: the Standards section of the review checklist asks for each defect (retro ticket 113, option A).
- [Restore the denies of the destructive git commands](issues/35-restore-the-destructive-git-denies.md) — closed with nothing built on 2026-12-18: The old list of `5142f1d` also denied commands that agents use every day: `git checkout`, `git restore`, `git rm`, `git pull`, `git switch`, `git rebase`.
- [Say which commands need the owner's approval](issues/36-commit-approval-as-a-command-list.md) — closed with nothing built on 2026-12-18: Already done: `AGENTS.md` (Rules) now says which commits and merges need approval and which do not.
- [Never weaken a test or a check to make it pass](issues/24-never-weaken-a-test.md) — closed with nothing built on 2026-12-18: One case in three months (retro ticket 124, 2026-11-22), with no repeat.
- [Extend a journey test first](issues/25-extend-a-journey-test-first.md) — closed with nothing built on 2026-12-18: Mostly in place: `tests/STRATEGY.md` already says that another input of the same rule extends the existing test or gets no end-to-end test.
- [Malformed input is refused](issues/26-malformed-input-is-refused.md) — closed with nothing built on 2026-12-18: About 8 input bugs since 2026-10-19, each fixed when found, none found by generated input.
- [Property tests for HistoryCut](issues/17-history-cut-property-tests.md) — closed with nothing built on 2026-12-18: No bug was found in `HistoryCut::writer_calls` or `HistoryCut::blocks`.
- [Commit trailers name the model and the session](issues/33-commit-trailers-name-model-and-session.md) — closed with nothing built on 2026-12-18: No retro failed to find the session behind a commit; `session_search` finds it.
- [Run both models on one real item before a role moves](issues/19-compare-models-before-a-role-moves.md) — closed with nothing built on 2026-12-18: The owner already compares models when a move matters (the reviewer replay of 2026-12-16 and 17, and the scout briefs rerun on Haiku and Hy4 on 2026-12-17).
- [The owner reads the spec and doc diff first](issues/20-owner-reads-spec-and-doc-diff-first.md) — closed with nothing built on 2026-12-18: Its target skills were deleted on 2026-12-17.
- [Executed evidence kept with the ticket](issues/22-executed-evidence-kept-with-the-ticket.md) — closed with nothing built on 2026-12-18: A conduct rule with no counted problem behind it.
- [A deterministic Game run](issues/12-deterministic-game-run.md) — closed with nothing built on 2026-12-18: Its one known source of randomness, the Trigger order, is fixed (closed bug 14).
- [Tests replay recorded LLM answers](issues/15-tests-replay-recorded-llm-answers.md) — closed with nothing built on 2026-12-18: No counted bug where a real model answer broke a reader that hand-written answers passed.
- [Warn when a spec sentence that a TLA+ rule quotes changes](issues/28-warn-when-a-quoted-spec-sentence-changes.md) — closed with nothing built on 2026-12-18: superseded: under retro decision 105 the owner dropped the verbatim spec quotes from the gate model, so no quote is left to drift.
- [Data from storage enters only through a validating parser](issues/27-validated-reads-from-storage.md) — closed with nothing built on 2026-12-18: a duplicate of invariant-audit ticket 02, which owns runtime World validation and the unknown-keys finding.
- [One table of what a pass of each build step proves](issues/29-what-a-green-build-step-proves.md) — closed with nothing built on 2026-12-18: `AGENTS.md` (Development loop) already lists what each step runs.
- [A report-only gate step that starts the packaged binary](issues/34-clean-install-smoke-step.md) — closed with nothing built on 2026-12-18: `build.py` builds no packaged artefact, so there is nothing to start. Reopen it when a build ships.
- [The agent generates images and judges them itself](issues/13-agent-generates-and-judges-images.md) — closed with nothing built on 2026-12-18: the character-art-from-code map, still open, decides whether this stays its practice.
- [Run many Autoplay games to find story faults](issues/11-autoplay-story-fault-trials.md) — closed with nothing built on 2026-12-18: `scripts/trial.py` runs and resumes Autoplay trials and is in active use; the ticket set no task beyond that.
- [Save each failing generated case and replay it first](issues/16-saved-failing-cases-and-seeds.md) — closed with nothing built on 2026-12-18: `.gitignore` ignores `*.proptest-regressions` on purpose. Every proptest failure found in sessions came while the test was written, and the run printed the case; no case was lost after a fix.
- [Run the gate model with the TLC coverage report](issues/30-tlc-coverage-report.md) — closed with nothing built on 2026-12-18: no evidence of a model step that never runs. The mutants already show that the rules depend on the model's steps.
- [Bound the writer-call loop in the gate model](issues/31-bound-the-writer-call-loop-in-the-gate-model.md) — closed with nothing built on 2026-12-18: the loop matters only to a liveness rule such as "a Job always ends", and the model has none. No bug of a Job that never ends was found.

## Not yet specified

- **The wiki pages after the decisions.** Whether the vault pages get a note of what Chronicler adopted is a vault edit, outside this repo. The owner decides whether a later effort does it.

## Out of scope

- [Research: what VibeStack does, against Chronicler Engine](issues/01-vibestack.md) — resolved before the redraw. It is an independent second reading of VibeStack at `2c8af93` (2026-11-28), newer than the vault's `22d3744`. Tickets 05 and 06 may cite it for a VibeStack fact. Out of scope because it researches VibeStack itself, which the vault had already done.
- [Research: Simon Willison's workflow, against Chronicler Engine's build practice](issues/02-willison-workflow.md) — resolved before the redraw. It reads his essays, not how he builds his games and projects, which is what the owner wanted and what the vault page already holds. Kept as history only.
- **Editing the `mrn-wiki` vault.** Read-only for this map.
- **Adopting VibeStack itself.** Both the vault page and ticket 01 say its proofs, codegen and toolchain are TypeScript-only. The page's "Leave" list (codegen from the model, a Quint port, the stack, its autonomy stance) is out of scope.
- Watch: Balance numbers (group 17): the game has none yet. Back when a system with numbers lands, such as combat or resources.
- Watch: W-42, human play is the judge: the owner does not play by hand (fable audit D16). Back when the owner plays.
- Watch: W-24, W-25, phone and desktop sizes and a debug API for scripted playthroughs: back when the dashboard must work on a phone.
- Watch: V-10, random browser exploration: back when the browser tier is fast enough to carry it (92 to 210 s today).
- Watch: V-14, a nightly run: back when a test is too slow for the gate.
- Watch: W-2, W-6, a second family reviews every change: back when the owner asks for a second family again. Ticket 18, which was to measure it, closed with nothing built.
- Watch: W-20, W-21, W-66, video demos, contact sheets, streamed evidence: back when a screenshot cannot show a change.
- Watch: V-19, the text tie for the 611 `SCENARIO` tags: back when ticket 28 has run for a while without false warnings.
- Watch: V-20, a ledger of reviewed rules: back when ticket 28 exists, since its fingerprints are the base.
- Watch: V-36, note each rule a check forced: back when TLC forces new rules into the gate model.
- Watch: V-21, a Job always ends: back when ticket 31 lands.
- Watch: V-34 and the witness half of V-23: back when coverage shows steps never reached.
- Watch: V-30, a lossy-network model: back when a bug from a repeated request appears. Not checked whether the model already repeats requests.
- Watch: W-46, trim the skills by hand: back when a count shows the skill list costs context or misleads.
- Watch: V-55, fix root causes: back when a review count shows symptom fixes.
- Watch: V-49, restate the goal: back when a count shows agents drift from the goal.
- Watch: V-65, give up after five rounds: back when a count shows agents loop on one gate failure.
- Watch: V-71, a structured build report: back when a count shows agents misread the build log.
- Watch: V-72, V-73, check only what a change reaches and remember a pass: back when the build-slot waits are counted.
- Watch: V-79, V-80, V-81, V-82: back when a count shows the problem. Correction after the decision: `python build.py duplicates` already finds copied code with jscpd, so V-79 is partly in place.
- Watch: V-74, operations as typed subcommands: back when a count shows trouble from the loose scripts.
- Watch: V-87, a hard deny on editing check files: back when the rule of ticket 24 is broken.
- Watch: W-69, a sandbox with test-only keys: back when the container setup is known.
- Watch: W-73, spend per session and a hard budget cap: back when a count shows spending the owner did not expect.
- Watch: W-28, one living design spec: back when a count shows settled decisions coming back.
- Watch: W-94, W-95, a walkthrough of each change: back when a count shows the owner asking what a change did.
- Watch: W-100, named risk levels: back when a kind of work gets the wrong weight of review.
- Watch: W-8, how much of a change the owner reads (batch 2 left it open): back when a fault reaches the code that the owner's reading would have caught. No count today; the known weakened test passed two agent reviews and is in ticket 24.

# Review coverage of the code that reached `main`, 2026-11-01 → 2026-12-12

**Short answer.** Every large feature branch I could trace went through an after-build review run, and I found no commit that landed with no review window near it. Of 155 code commits, 91 (40,639 changed `src/` lines, 86%) are *proven* covered: a run's bundle, session or commit message names the exact work. 59 more (5,567 lines, 11%) are *inferred*: an after-build run worked in the same worktree in the same window and reviewed uncommitted changes, but nothing in the record names that diff. 5 (1,024 lines, 2%) are **unknown**. The two largest unknowns are `bc057a3c` (687 lines, 2026-12-01, Cut the test strategy to plain rules, drop the CASE), `37402702` (333 lines, 2026-12-03, Let the overflow guard count the prompt in tokens (u).

Statuses are per commit, not per session. `reviewed` does not mean the review was good; it means the run existed and its scope contained the change. `inferred` is not proof. `unknown` is not proof of no review either — it means the record is silent, and I did not guess.

## Totals

| commits | src lines | reviewed | inferred | unknown |
| --- | --- | --- | --- | --- |
| 155 | 47230 | 91 (40639) | 59 (5567) | 5 (1024) |

By month:

| month | commits | src lines | reviewed | inferred | unknown |
| --- | --- | --- | --- | --- |
| 2026-11 | 60 | 22827 | 42 (21024) | 18 (1803) | 0 (0) |
| 2026-12 | 95 | 24403 | 49 (19615) | 41 (3764) | 5 (1024) |

By run skill, for the proven set:

- 71 commits: `simple-after-plan`
- 20 commits: `chronicler-after-plan-workflow-plus-review`

## How a commit was proven covered

Three kinds of evidence, strongest first:

1. **The bundle names the range.** `prepare_review_bundle.py` writes `tmp/review/<ref>-<scope>/README.md` with the ref, HEAD and scope. Where the session shows that README, the run covers every commit in `ref..HEAD`. Examples: R46 (`4baba0a4..26f606cb`), R47 (`02b4a0af..e1f672e5`), R65 (`7970d872..b809ecc3`).
2. **The session names the work.** The lead or a reviewer states the branch, the worktree and the change, and the commit lands that change minutes or hours later. Examples: R39 (ticket 14 story memory → `a9801e4a`), R44 (ticket 19 mutation command → `03af198d`), and the five games-branch runs R59–R63 whose commits were rewritten onto `main` (`bd9fab10` → `1154d530`, `542087bd` → `6ced0835`, `832191ad` → `57af9fe1`, `2efefa03` → `07f5141e`).
3. **File overlap.** The reviewed diff and the commit share most of their files, and the commit follows the run by minutes. Weaker; used only together with 1 or 2, and marked `inferred` when it stands alone.

## Runs that `runs.tsv` does not list

`work/issues/assets/72-review-yield/runs.tsv` stops at R67 (2026-12-09). I found five more after-build runs in the parent session `01a25c6f-6b2c-72cd-84fa-0b9898619535`, all of them `simple-after-plan` in linked worktrees:

| run | when | worktree | covers |
| --- | --- | --- | --- |
| R68 | 12-11 02:12–02:40 | `quantifier-lines` | `10b094a3` (quantifier prompt lines) |
| R69 | 12-12 00:43–01:30 | `eval-loop` | `0822a2a3` (eval loop) |
| R70 | 12-12 10:49–11:02 | `eval-judges` | `c8af93a9` (eval checkers) |
| R71 | 12-12 15:28–15:48 | `llm-messages-game` | issue 80; not on `main` yet |
| R72 | 12-12 15:54–16:25 | `judges-agree` | prompt-evals ticket 13; not on `main` yet |

`7e3de527` (2026-12-11, the seeded DeepSeek effort-low default, 4 lines) has no run in that window. It is small but it is a settings default, so it changes behaviour.

## The gaps, largest first

| status | src lines | date | commit | work | run | why it is not `reviewed` |
| --- | --- | --- | --- | --- | --- | --- |
| inferred | 713 | 2026-11-01 | `4c0811b4` | refactor(prompt): one response length, the fit as TokenBudget methods, | - | session 9879ceb6-5d92 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| unknown | 687 | 2026-12-01 | `bc057a3c` | Cut the test strategy to plain rules, drop the CASE tags and the legac | - | no after-build run names the commit, and no session ties it to one |
| inferred | 618 | 2026-12-08 | `92d84706` | refactor(games): branch review fixes; a create always takes the Game s | - | session 01a25755-22d5 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 462 | 2026-12-01 | `6ad4547d` | Write the missing tests of prompt fitting, the prompt cleaner and the  | - | session 9a778ebf-914b ran an after-build pass the same day and mentions 9 of the files this commit touches; no bundle or run record names the commit |
| inferred | 362 | 2026-12-09 | `c9b558f2` | refactor(games): a Game holds its Game settings as one value (issue 71 | - | session 01a24bc7-a859 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 355 | 2026-11-01 | `d6daa238` | refactor(settings): one Connection slot table and AppSettings::remove_ | - | session 9879ceb6-5d92 ran an after-build pass the same day and mentions 8 of the files this commit touches; no bundle or run record names the commit |
| unknown | 333 | 2026-12-03 | `37402702` | Let the overflow guard count the prompt in tokens (unclebob ticket 24) | - | no after-build run names the commit, and no session ties it to one |
| inferred | 288 | 2026-12-02 | `5afcc572` | Write the missing tests of the Agents, the Narrator, the LLM transport | - | session c6a42396-6d01 ran an after-build pass the same day and mentions 10 of the files this commit touches; no bundle or run record names the commit |
| inferred | 285 | 2026-12-09 | `5981f3e4` | feat(games): an Author's Note for each Game | - | session 01a24bc7-a859 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 277 | 2026-12-06 | `65500ed8` | feat: show the World description and images in the story text (#63, #6 | - | session 01a24c02-5fe8 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 269 | 2026-12-02 | `f24ffda8` | Write the missing tests of presets, setting defaults and seeding (uncl | - | session c6a42396-6d01 ran an after-build pass the same day and mentions 9 of the files this commit touches; no bundle or run record names the commit |
| inferred | 263 | 2026-11-01 | `1e7e489c` | test: remove duplicate tests, share prompt_block and get_with_headers, | - | session 9879ceb6-5d92 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 246 | 2026-12-05 | `56415d33` | Prune the agent-facing text and enforce its mechanical rules in the ga | - | session 01a23e18-6c76 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 215 | 2026-12-02 | `6473bf59` | Write the missing tests of Swipe state, Character and World storage (u | - | session 93ff9379-6b4f ran an after-build pass the same day and mentions 8 of the files this commit touches; no bundle or run record names the commit |
| inferred | 189 | 2026-12-08 | `aa623b09` | refactor(games): remove the Game menu; the header names the active Gam | - | session 01a24b6a-0d6b ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 120 | 2026-11-01 | `b4684aea` | fix: code review findings of the review-fixes plan (names, one render, | - | session 47be5e48-1e0c ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 120 | 2026-12-02 | `b56ccce2` | Write the missing tests of the HTTP forms, picker lists and headers (u | - | session c6a42396-6d01 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 114 | 2026-12-02 | `599a8b3e` | Apply the review findings of the missing-test branch | - | session 1c149c49-f8ad ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 80 | 2026-12-09 | `c034a831` | fix: code review findings of the follow-ups (story-log pin after a loa | - | session 01a24b6a-0d6b ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |
| inferred | 76 | 2026-11-29 | `d30aa224` | Call the reserved history cut one name: the cut (issue 28, code review | R47 | same 11-29 review-fix window as R47-R51; the record does not name this commit |
| inferred | 71 | 2026-11-29 | `a3ec44c8` | Label only the Persona with the Player stand-in in the story memory wr | R47 | same 11-29 review-fix window as R47-R51; the record does not name this commit |
| inferred | 62 | 2026-11-29 | `0009825e` | Move the empty-slice test to the history cut tests and rename the pars | R47 | same 11-29 review-fix window as R47-R51; the record does not name this commit |
| inferred | 52 | 2026-12-09 | `9115fa45` | feat(dashboard): show the Cycles label and explain each Narrator Mode  | - | session 01a24b6a-0d6b ran an after-build pass the same day and mentions 10 of the files this commit touches; no bundle or run record names the commit |
| inferred | 47 | 2026-12-07 | `f349a1cc` | fix(presets): name the perspective and tense once in the Impersonate p | R66 | same 12-07 window as R66; the record does not name this commit |
| inferred | 44 | 2026-11-10 | `0742d1f0` | Resolve statechart-models ticket 15: rewrite game_flow.md around the T | - | session 01a1c291-ebd6 ran an after-build pass the same day and mentions 12 of the files this commit touches; no bundle or run record names the commit |

The full 155-row map is `tmp/quality-check-2026-12-12/review-coverage.tsv` (one row per code commit, with the evidence sentence and the session id).

## What I could not settle

- **Uncommitted runs prove less than committed ones.** Most runs reviewed a worktree's uncommitted diff against a ref. When the commit lands later, the mapping from diff to commit is my inference from file lists and timing, not a recorded link. That is why 41 commits sit in `inferred`.
- **`runs.tsv` is a curation, not a log.** It has 67 rows for a period with more after-build passes than that (the probe session `01a233a2` alone spans 12-01 with several). Missing rows are the reason the unknown set exists, more than missing reviews.
- **Rewritten commits.** The games branch was rebased onto `main`; the commits reviewed (`bd9fab10`, `542087bd`, ...) are not the commits that landed (`1154d530`, ...). I mapped them by diff content, and a wrong mapping there would move up to 5 commits.
- **I did not read any diff.** Coverage here is about whether a review happened, not whether the reviewer saw the risky part.

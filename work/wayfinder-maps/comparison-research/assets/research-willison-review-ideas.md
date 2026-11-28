# Research: the review ideas from the Willison comparison

Ticket: [Research: the review ideas from the Willison comparison](../issues/03-willison-review-ideas.md).
Map: [What Chronicler takes from the Willison and VibeStack comparisons](../map.md).
Runs on 2026-11-28. Labels: **known**, **inferred**, **guessed**.

## What was read

- Vault `/workspace/mrn-wiki` at `4c2376b1c6b52f8a91c3d17946a26ee6e6d35fe0`. `git -C /workspace/mrn-wiki fetch` returned no new ref, and `origin/main` equals it. So the vault did not move (known). Read: `comparisons/chronicler-engine-vs-willison-workflow.md`, `entities/showboat.md` (known).
- This checkout at `1fa05a1c5ef0c8f03658d89465c50857ea655530` (2026-11-28 11:05 UTC). Each tracked path cited below passes `git diff --quiet HEAD -- <path>`, so the working tree matches HEAD for it (known). The one modified tracked file in `.pi/agents/` is `researcher.md`, which this pack does not cite. Two cited files are not in git at all: `work/wayfinder-maps/weekly-retro-2026-11-04/assets/local-only/data/delegates.jsonl` and the measurements under `tmp/review/`, because `.gitignore:215` ignores `assets/local-only/` and `.gitignore:213` ignores `tmp` (known).
- The page read Chronicler at `4baba0a` (2026-11-11). The gap to HEAD is about two weeks of commits (known, from the page header and `git rev-parse`).

## Claim checks against HEAD

| Page claim | At HEAD | Result |
| --- | --- | --- |
| The four routine reviewers are all Anthropic (Opus 5.5 ×3, Sonnet 5.5) | Step 11 of the plus-review skill names `/thermo-nuclear-code-quality-review`, `/code-review` and `/antipattern-checker` under `reviewer` (`.pi/agents/reviewer.md:2` = `anthropic/claude-opus-5-5`), and `/test-police` under `implementer` (`.pi/agents/implementer.md:2` = `anthropic/claude-sonnet-5-5`). Evidence: `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md:23` | Still there (known) |
| Step 12 has the authoring agent verify its own findings | Step 12: "Verify each finding yourself". Evidence: same file, line 24 | Still there (known) |
| Four `judge-*` roles exist and sit unused outside one-off audits | `.pi/agents/judge-deepseek.md`, `judge-glm.md`, `judge-opus.md`, `judge-qwen.md` exist, one model family each (`opencode-go/deepseek-v4.1-flash`, `opencode-go/glm-5.3-flash`, `anthropic/claude-opus-5-5`, `opencode-go/qwen3.7-plus`). No skill or doc names a judge role (`rg "judge" .agents/skills/ docs/` returns only the English word). Delegate census for 2026-10-28..11-04: reviewer 31, researcher 20, implementer 19, strong-implementer 11, scout 5, judge 0 (`work/wayfinder-maps/weekly-retro-2026-11-04/assets/local-only/data/delegates.jsonl`) | Still there (known) |
| The screenshots go to git-ignored `tmp/` | `.agents/skills/chronicler-ui-investigator/SKILL.md:63` writes `tmp/chronicler-ui.png`; `.gitignore:213` ignores `tmp` | Still there (known) |
| "Ask for proof of work, not a summary" is in `AGENTS.md` | `AGENTS.md:422` | Changed: same sentence, line moved from 418 (known) |
| Ticket `assets/` holds screenshots ad hoc (11 PNGs) | 469 PNGs under `work/`: 382 in `weekly-retro-2026-11-04/assets`, 58 in `character-art-from-code/assets`, 11 in `dashboard-design/assets`, the rest spread over 4 maps (`rg --files work -g '*.png'`) | Changed: the count is stale and the places are many (known) |
| Two judge roles cannot be called because three files share `name: judge-glm` (a finding in `work/wayfinder-maps/fable-audit/`) | Each of the four files names itself. `git log -S "name: judge-deepseek"` shows fix `068b682f` (2026-11-10) | Closed (known) |
| A judge role was once wired into a routine skill | `.agents/skills/reflect/SKILL.md` seated `judge-glm` and `judge-mimo` as reviewers; `44eac750` (2026-10-23) deleted the skill | Closed the other way: the wiring was removed (known) |

## Item 1 — A cross-family judge confirms or refutes the P1/P2 findings

**Claim check.** The step numbers are 11 and 12, and both still say what the page says (known, above). The gap is open.

**The bundle a judge would read.** `scripts/prepare_review_bundle.py` writes a run folder under `tmp/review/` with `README.md`, `stat.txt`, and one patch for each area (`src`, `tests`, `assets`, `docs`, `tooling`) (known: module docstring line 1, the area table at lines 22-26). Measured sizes on this machine: 0.7 MB to 3.2 MB of text for the usual run, 22 MB for one outlier (`du -sk tmp/review/*/`). A judge reading only that folder has the diff and nothing else, which is what the ticket asks for (known).

**The missing artefact.** Today the reviewers answer inline and the parent writes the four findings files under `tmp/` (step 11, last sentence). There is no frozen, machine-readable list of P1/P2 findings with the reasoning stripped. A judge briefed on the four findings files would read the reviewers' reasoning, which is the thing the ticket says it must not see (known: the step text; `ls tmp/*.md` shows ad-hoc files, no findings list). So the change is two parts, not one.

**The exact change.**
1. In `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md`, extend step 11's last sentence: the parent also writes `tmp/review/<ref>/findings.md`, one block per finding, each block holding only the priority, the `file:line`, the claim in one sentence, and the standard or behaviour it cites. No reviewer reasoning, no fix suggestion.
2. Insert a new step after 11: for each P1 finding (and each P2 that the parent could not settle itself), delegate `judge-deepseek` or `judge-glm` with the bundle path, `findings.md`, and a brief that forbids new findings and asks for confirm or refute per block with the path that shows it. Write the verdicts back into `findings.md`.
3. Renumber the old step 12 to 13, and add to it: report the judge's refutations next to the findings they touch.
4. Do not use `judge-opus` for this step. It is the reviewers' own family, so it confirms its own seat (inferred from `.pi/agents/reviewer.md:2` and `judge-opus.md:2`).
5. Optionally the same step goes into `.agents/skills/code-review/SKILL.md`, which spawns two `reviewer` sub-agents (line 60). That skill is the review itself, so a judge inside it would judge findings that the after-plan parent later verifies again. Leave it out and say why (recommendation).

**Cost.** One extra delegate for each review pass. Measured from the same week's census: a `reviewer` run costs a median of $1.22 and at most $6.90, and takes a median of 4.0 minutes wall time, n = 67 (known for 2026-10-28..11-04; pricing since then is **guessed**). A judge run reads less than a reviewer run, so it should sit below the median (guessed). The P1-only filter is the cost control: a review with no P1 pays nothing (recommendation, cost guessed).

**Evidence for.** Two runs in `work/` show a blind reader of another family finding real errors in the producer's claims:
- `work/wayfinder-maps/weekly-retro-2026-11-04/assets/findings/outside-check.md`: `judge-qwen` checked 13 load-bearing claims. 12 hold, 1 partly holds; C12 said "a probe-DB row id" where the value is a Connection id string. The producer then corrected the wording. That is 1 wrong claim in 13, found by the outside reader (known).
- `work/wayfinder-maps/nuance-audit/assets/pilot/agreement-check.md`: one `judge-opus` run classified 30 blocks blind. Same class for 26 of 30, same side of the "counts as nuance" line for 27 of 30. The producer changed his own class in all 4 differences (known). This is the strongest measured case: the second reader was right about the producer's own labels.
- `work/wayfinder-maps/retro-issue-bucket/assets/reflect-2026-10-07/synthesis.md`: the old `reflect` skill seated `judge-glm` beside `reviewer` and `judge-mimo`, one family per seat (known). It was deleted with its skill (known, above).

**Evidence against.** No run in `work/` has a `judge-*` role confirming or refuting *review findings from a review bundle*. Both cases above judge a research pack's claims, not a code review's P1/P2 list (known by absence: `rg "judge-(glm|deepseek|opus|qwen)" work/` returns 76 lines, none of them a review of a code diff). So the transfer from "claims in a pack" to "findings on a diff" is **inferred**, and the 13%-of-30 error rate of the second reader is a rate on classification, not on review findings. The other cost is the report: a judge that returns new findings doubles the parent's de-duplication work, so the brief must forbid it (recommendation).

**Earlier repo decisions it touches.** None rejects it. The `reviewer` role is the only read-only reviewer, and `code-review` uses it twice on purpose (`.agents/skills/code-review/SKILL.md:60`). `AGENTS.md:409` says "a skill that runs several subagents … keeps its own split", which the new step respects, since the judge runs one at a time on one findings file (known).

**Recommendation (not a decision).** Adopt, in the narrow form above: judges confirm P1 findings only, with a frozen `findings.md` the parent writes and the verdict written back. Reject any version that gives the judge the reviewers' reasoning or lets it raise new findings. If the owner wants the cheapest first move, adopt step 1 alone (the findings list), because it is useful to the parent's own step 13 whether or not a judge ever runs.

## Item 2 — Executed evidence for a user-visible change

**Claim check.** The gap is open. The skill writes to `tmp/`, the gate deletes `tmp/` content older than 30 days (`.agents/skills/chronicler-ui-investigator/SKILL.md:63`, `.gitignore:213`, and `build.py` `clean_tmp_dirs` as cited in `weekly-retro-2026-11-04/assets/README.md` row R1). The page's "11 PNGs" is stale; the practice itself has spread to 469 files across 6 maps (known).

**What the repo already has, and where the rule goes.** `docs/agents/issue-tracker.md:43` already names the tracked folder: assets that a map or a ticket links live in `work/wayfinder-maps/<map>/assets/`, and `:44` names `assets/local-only/` for machine-only data, which git ignores (known). So the rule needs no new folder, only a sentence. The carriers are:
- `.agents/skills/chronicler-ui-investigator/SKILL.md` § 3 Capture (line 53), which says where the shot goes today (`tmp/chronicler-ui.png`);
- `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md`, as a clause on the report step;
- `AGENTS.md:422` ("Ask for proof of work, not a summary"), which the page proposes as the hook. The hook is the weaker half: it binds the rule to a delegate brief, not to a ticket (inferred from the section it sits in, "Subagents and delegation extra rules").

**The exact change.**
1. In the ui skill § 3 Capture: write the shot to the calling ticket's `assets/` folder, or to `assets/local-only/` when the file is large or machine-only, and print the path in the reply.
2. In the ui skill, next to the shot, keep the fragment fetch that already runs (`/screen?parts=…` with the status of each, line 60). That text is the re-runnable half of the evidence and costs no bytes.
3. In the plus-review workflow, one clause on the report step: when the change alters what the user sees, the ticket gets a short "Evidence" block with the command, the status or output, and the shot path and caption. Mark a change that has no shot, and why.
4. Leave `AGENTS.md:422` as it is. Adding "and keep the shot" there would put a ticket rule in a delegation section (recommendation).

**What Showboat does that a screenshot does not** (vault `entities/showboat.md` at `4c2376b`, known):
- `showboat exec` records the command it ran *and the output it got*, so the agent cannot transcribe a hoped-for result. A screenshot only shows what a browser drew once.
- The result is text: it diffs, it is searchable, and `showboat verify` can re-run it. Its own limits are known and stated: `verify` skips image blocks, and an agent can edit the Markdown directly (issue #12, open 2026-11-28).
- For this dashboard, the showboat-shaped evidence is the fragment status list, not the shot. A shot proves the render; it does not prove the request that produced it, and it cannot be re-run to show it is still true (inferred).

**Cost.** About 0.1-0.5 MB per shot (guessed) against 620 MB already in one asset folder, most of it `local-only` and ignored (known). One extra skill read per pass, no build time. The real cost is git weight in `work/`, which is where the 469 PNGs already are (recommendation, cost guessed).

**Evidence for.** The practice already happens and is useful: `work/wayfinder-maps/dashboard-design/assets/game-tab-critique/assessment-a.md:8-13` lists six shots by name and reads them line by line, and `report.md:38` cites a shot by `tmp/` path that no longer exists. Two halves of the same habit: one kept, one lost to the gate (known).
**Evidence against.** A rule that fires on every user-visible change is a rule most changes skip silently, because "user-visible" needs a judgement (inferred). The gate already has no step that can tell whether the shot happened, so the rule is prose only (known: no `screenshot` mention in `build.py` or in the guardrail files, `rg "screenshot" AGENTS.md CODING_STANDARDS.md docs/agents/`).

**Earlier repo decisions it touches.** `weekly-retro-2026-11-04/assets/README.md` row R1 records that trial evidence under `tmp/` is deleted by the gate as a defect worth a separate ticket (known). A rule that keeps evidence in `tmp/` would contradict that finding. R1 is under an open grilling ticket, `work/wayfinder-maps/weekly-retro-2026-11-04/issues/04-grilling-tooling-trial-harness-target-dirs.md` (`Status: open`, blocked by 01 and 02), so a rule here would pre-empt a decision that another map owns (known). Note that ticket's title and body are about the trial harness, not about review evidence (known).

**Recommendation (not a decision).** Adopt, limited to UI and other render-visible changes inside a wayfinder ticket, with the text record first and the shot second. Defer any broader "every user-visible change carries a shot" rule, and defer the `AGENTS.md` hook.

## Item 3 — A stated human review order: the spec and doc diff first

**Claim check.** The gap is open, and it is the cheapest of the three. At HEAD the change reaches the owner in step 12 of the plus-review workflow ("Report the results … to the user"), and step 1 presents plan mismatches; no step states a reading order (`rg "docs diff|spec diff|diff first" .agents/skills AGENTS.md CODING_STANDARDS.md` finds nothing; known). `code-review` reads the spec to brief a sub-agent (steps at `.agents/skills/code-review/SKILL.md:27-30`) but says nothing about the human's order (known).

**The exact change.** One line in the plus-review workflow, step 12, and one in the plain workflow, which has no report step at all — it ends at step 11, the full build (known: 11 steps). Give the owner `git diff <fixed-point> -- docs/` first, then the code diff, and say in one sentence why: the spec is the agent-edited statement of intent, so a wrong premise is cheapest to catch there (the page's reasoning, inferred for this repo, not measured).

**Cost.** One line in each of two files, no model spend, no build time (known).

**Evidence for.** The plus-review workflow already puts the docs update late (step 8) and the code changes early, so the docs diff is the smallest and the most premise-bearing part of the change (inferred from the step order). The map's own Evidence rules do the same thing: a known claim cites a path at a recorded commit, so a reader checks the premise before the detail (inferred).
**Evidence against.** Nothing measured says the owner reads in the order he is given, or that a stated order changes a review's outcome. The 399 owner follow-up turns in the retro week (78 of them 25 characters or fewer) suggest the owner's reading is already short and iterative (`weekly-retro-2026-11-04/assets/README.md`, known).

**Earlier repo decisions it touches.** None (known: no decision file names a review order).

**Recommendation (not a decision).** Adopt. It is one sentence in each of two skills, it has no downside, and it is the only one of the three ideas that costs nothing.

## Questions for the owner

1. For item 1, is a P1-only judge the right filter, or should the judge take every finding the parent could not settle alone?
2. For item 1, does the frozen `findings.md` belong in `tmp/review/<ref>/`, which the gate cleans, or in the ticket's `assets/` beside the change it judged?
3. For item 2, does "user-visible" include engine-visible behaviour (a status line, a log), or only what the dashboard renders?
4. For item 2, is a text record enough for a change whose requirement *is* the render, or does that always need the shot?
5. For item 3, does the plain after-plan workflow get a closing hand-off step of its own, or does the order line live only in the review workflow?

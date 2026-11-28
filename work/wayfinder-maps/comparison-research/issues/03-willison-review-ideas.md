# Research: the review ideas from the Willison comparison

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Three ideas on the vault page `comparisons/chronicler-engine-vs-willison-workflow.md` ("What transfers") are about review. For each one: does the gap still exist at this checkout's HEAD, what exactly would change, what would it cost, and what evidence says it would catch problems that the current review misses?

1. **A cross-family judge confirms the findings (page item 1).** In `chronicler-after-plan-workflow-plus-review`, between the review step and the step where the authoring agent checks the findings, a `judge-*` role from another model family confirms or refutes each P1 or P2 finding from the frozen review bundle, without the other reviewers' reasoning.
2. **Executed evidence for a user-visible change (page item 4).** A rule that a change the user can see comes with a screenshot or other executed proof, kept with the ticket. Today `chronicler-ui-investigator` writes to git-ignored `tmp/`. The page links Willison's tool Showboat (`entities/showboat.md` in the vault).
3. **A human review order: the spec and doc diff first (page item 7).** One line in the after-plan workflows.

## Context

- **Start from the vault.** The page, `entities/showboat.md`, `concepts/fresh-context-review.md` (if present), and the report `raw/research-sessions/2026-11-27-willison-dev-workflow/report.md`, which holds the evidence from his repos for each practice. Record the vault commit.
- **Check every claim against HEAD.** The page read `4baba0a`. Its claims to re-check include: the four routine reviewers are all Anthropic models; step 12 has the authoring agent check its own findings; the four `judge-*` roles are unused outside one-off audits; the screenshots go to `tmp/`; "Ask for proof of work, not a summary" is in `AGENTS.md`. The roles are in `.pi/agents/`.
- **Item 1.** Name the exact step numbers at HEAD and the bundle that a judge would read. Look for any earlier run in `work/` where a `judge-*` role confirmed or refuted review findings, and what it found. Willison's practice: one review prompt in two model families, and a fresh session to confirm (report). Cost: model spend and wall time for each review, guessed unless measured.
- **Item 2.** Count the screenshots and other evidence already in ticket `assets/` folders. Find which skills would carry the rule. Say what showboat does that a screenshot does not.
- **Item 3.** Find where the after-plan workflows hand the change to the owner today, and whether any order is stated.
- **Do not decide.** Give a recommendation for each item, labelled as one. The owner decides in a later ticket.

## Output

`assets/research-willison-review-ideas.md`: for each item, the claim check against HEAD (still there, changed or closed), the exact change (files and steps), the cost, the evidence for and against, any earlier repo decision it touches, and a recommendation. Then a short list of questions for the owner.

## Answer

Checked against Chronicler `1fa05a1c` (2026-11-28) and the vault at `4c2376b`. `git fetch` in the vault moved nothing, and `origin/main` equals the commit read. The page read `4baba0a`, so each claim is re-checked at HEAD.

- **Idea 1, a cross-family judge (skill lines 23-24).** Gap open. Steps 11 and 12 are still there. The four routine reviewers are still all Anthropic. Four `judge-*` roles exist and no skill names one: 0 judge delegates in the week's 86. No run in `work/` has a judge confirming review findings. The two nearest runs judged a pack's claims, and they caught 1 wrong claim in 13 and 4 wrong labels in 30. Recommendation: adopt for P1 findings only, on a frozen `findings.md` the parent writes.
- **Idea 2, executed evidence (ui skill line 63).** Gap open. Shots still go to git-ignored `tmp/`. The page's "11 PNGs" is stale: 469 are under `work/`. Recommendation: adopt for render-visible changes, a text record first and the shot second, in the ticket's `assets/`; defer the `AGENTS.md` hook, which is a delegation rule.
- **Idea 3, the spec and doc diff first.** Gap open. No skill states a reading order, and the plain after-plan workflow ends at the build with no hand-off step. Recommendation: adopt, one line in each of the two after-plan workflows.

Cost, measured from the week of 2026-10-28: a `reviewer` delegate ran a median of $1.22 and 4.0 minutes (n = 67). A judge reads less, so it should cost less. The P1-only filter is the control.

Earlier decisions: none blocks any of the three. R1 of the retro week (trial evidence in `tmp/` is deleted by the gate) sits under an open grilling ticket in another map, so a rule here would pre-empt it.

[the pack](../assets/research-willison-review-ideas.md)

## Comments

- 2026-11-28 (coordinator review): The count of 469 PNG files under `work/` includes git-ignored `local-only/` folders. `git ls-files work` lists 80 tracked PNG files at `aa715e6`. So shots kept in a ticket's `assets/` are less common than idea 2 of the pack says. The other checks held: steps 11 and 12 of the after-plan review skill, no skill names a `judge-*` role, the UI skill writes its shot to `tmp/`, and `AGENTS.md` still says "Ask for proof of work, not a summary".

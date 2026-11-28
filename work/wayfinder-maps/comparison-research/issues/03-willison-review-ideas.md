# Research: the review ideas from the Willison comparison

Type: research (AFK)
Status: claimed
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

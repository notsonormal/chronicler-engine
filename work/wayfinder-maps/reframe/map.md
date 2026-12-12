# Map: reframe

Labels: wayfinder:map
Status: open

## Destination

One or two concepts have gone through the **concept pass** (state, audit, decide, check), with the edits made, and a fresh-agent test shows what changed for an agent. Every other word in scope is ranked and decided, and its work is written as hand-off issues.

## Notes

- **Origin:** the session of 2026-12-03. Record: [charting notes](assets/charting-notes.md). Evidence at charting: [the reframe report](assets/reframe-report.md). Where the report and these Notes differ, the Notes hold.
- **The owner's position** (2026-12-03): the useful terms belong in the architecture and reference docs, at the right place, so that they frame the view of an agent. A list of keywords in `AGENTS.md` is not the way. The code must match the terms that it is said to follow. The sentence of `AGENTS.md` under "Your Responsibility" states a responsibility, and it stays.
- **Scope** (owner, charting Q2). Three groups of words:
  1. The software concepts: the words for how the code is built, such as single writer, fencing token, and ports with the storage limit.
  2. The code words with several meanings: "part", "guard", "hold", "gate", "persistence boundary", "seam" and "scene".
  3. The words for what the engine does: dialogue state tracking, action resolution, storylet, experience manager and user simulator. This group includes the one-line descriptions of the engine that disagree.
- **The limit of the scope** (owner, charting Q2): the map decides words and positions, not features. A product change that a word reveals is a hand-off issue.
- **The concept pass.** Four steps for one concept:
  1. **State it** in the reference doc where its mechanism is defined: the name, its limit and its opposite, in one or two sentences.
  2. **Audit** the code against that sentence.
  3. **Decide** each difference: change the code, or narrow the sentence. Only the owner decides.
  4. **Check:** a guardrail when one can see the rule. Otherwise the rule is review-only, and the doc says so.
- **Execution** (owner, charting Q1): the first pass makes its edits inside this map. All other edits are hand-off issues.
- **The outside check** (owner, charting Q4): a fresh-agent test, for the concepts of the first pass only. A new agent session gets a task that touches the concept, in plain words, before the change and after it. A concept is also checked from the inside: its sentence is true of the code, and its check exists.
- **Other maps** (owner, charting Q3):
  - This map takes over the destination of the map [the concepts the code follows](../../_closed/code-concepts/map.md), which is closed. Its research assets (`../code-concepts/assets/`) are evidence here. Tickets read them and do not change them.
  - This map does not wait for the map [conceptual integrity across writers with no memory](../conceptual-integrity/map.md). The first pass is a worked case for that map's framework note.
- **Evidence that is old:** `../code-concepts/assets/research-10-docs-vs-code.md` is from October 2026. A ticket that uses one of its rows checks the row against the code first. On 2026-12-03, [research-02](assets/research-02-differences-today.md) checked every row at HEAD `0aebe1a9`. Start from that file.
- **Working rule, not yet ruled:** the local word names the mechanism in code and docs. The well-known name stands beside it once, where the mechanism is defined, with its limit. The first pass tests this rule.
- **Labels:** each ticket marks a claim as known (read in a file or on a page), inferred or guessed.
- **Working terms** (they can change; Chronicler domain words follow `CONTEXT.md`):
  - **concept pass:** the four steps above, for one concept.
  - **sentence:** the text that states a concept in a doc.
  - **difference:** a place where the code does not follow the sentence.
  - **local word:** a word that this repo uses for one of its own mechanisms, such as "id check".
  - **field word:** the name that a field outside this repo gives the same idea, such as "fencing token".
- **Skills:** `/grilling`, `/domain-modeling`, `/codebase-design`, `/document-review`, `/prototype`.

## Decisions so far

<!-- one line per closed ticket: its decision, or the sharper question it ended with -->

- [Research: check the October list of doc and code differences against today's code](issues/02-research-recheck-docs-against-code.md): 34 of the 48 rows still hold, 10 changed, 3 are fixed and 1 has its cited text gone (HEAD `0aebe1a9`).

## Not yet specified

- **The rank and the decision of every other word in scope.** Which of the 97 concepts of the research earn a sentence, in which doc, and what happens to each difference. This is the second half of the destination. It waits for the verdict on the first pass.
- **Is the concept pass worth its cost?** The owner decides after [Research: the after run, and what the pass cost](issues/08-research-after-run-and-cost.md).
- **Places where the code follows two opposing concepts.** The research found 22 across the code areas, for example five ways to fake the model and two writers of the Game record. Is each one a stated exception, a target with a shrinking list of old sites, or a fix?
- **A check for a name.** Structure and behaviour can fail the build today, and a name cannot. Can a guardrail check a word, and should it?
- **How a sentence stays true** when the code changes.
- **The words of the skills.** The `codebase-design` skill says module, interface and seam, and it bans "boundary". The docs say part and port, and they use "boundary". The `domain-modeling` skill describes `docs/adr/`, and this repo has none by design.
- **The words of the trials.** "Trial", "reference trial", "check trial" and "memory test" are defined only in work records and in one script.
- **Does an agent open the reference doc that a source file names on its first line?** The fresh-agent test may show it.

## Out of scope

- Product changes that a word reveals: an action resolution step, a choice between Triggers that match, an accuracy score for the Quantifier, a part that moves the plot, structured outputs, and statistics for the trials. Each becomes a hand-off issue (owner, charting Q2).
- A catalogue of concepts, and a list of concept names in `AGENTS.md` (owner, 2026-12-03).
- A change to the "Your Responsibility" sentence of `AGENTS.md` (owner, 2026-12-03).
- The framework note. It belongs to the map [conceptual integrity across writers with no memory](../conceptual-integrity/map.md).

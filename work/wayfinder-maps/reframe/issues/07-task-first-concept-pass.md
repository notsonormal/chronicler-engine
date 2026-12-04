# Task: the first concept pass

Type: task
Status: open
Blocked by: 01, 06

## Question

What does one concept pass find, change and cost?

Run the four steps of the concept pass (map Notes) on each concept that [Grilling: which concepts go through the first pass](01-grilling-first-pass-concepts.md) named. This ticket makes its edits (map Notes: execution).

1. **State.** Draft the sentence for the reference doc: the name, its limit and its opposite. The working rule of the map Notes applies: the local word stays, and the well-known name stands beside it once.
2. **Audit.** List each difference between the sentence and the code, with `path:line`. Start from the row of `../../code-concepts/assets/research-10-docs-vs-code.md`, and check it against the code of today.
3. **Decide.** Put each difference to the owner: change the code, or narrow the sentence. Only the owner decides.
4. **Check.** Add a guardrail when one can see the rule. Otherwise mark the rule review-only in the doc.

Keep a record for the verdict: the count of differences, the files changed, the decisions that the owner had to make, and what was hard. The before runs of [Prototype: the fresh-agent test and its before run](06-prototype-fresh-agent-test.md) must exist before the first edit.

## Done when

The sentence is in its reference doc and is true of the code. The check exists, or the doc says review-only. The full gate passes. The record of the pass is an asset (`assets/first-pass-record.md`).

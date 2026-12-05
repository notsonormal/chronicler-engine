# Research: check the October list of doc and code differences against today's code

Type: research
Status: resolved

## Question

Which rows of `../../code-concepts/assets/research-10-docs-vs-code.md` still hold?

Section 2 of that file lists 23 places where a doc states a concept and the code follows it in part or not at all. Section 3 lists 25 concepts that the code follows and no doc names. The file is from October 2026, and the code and the docs changed after it. For example, "save unit" became "transaction".

For each row of sections 2 and 3: read the cited doc lines and the cited code lines as they are today. Record one of: still holds, fixed, changed (say how), or the cited text is gone. Give the current `path:line` for each row that still holds. Do not rule on a row, and do not rank the rows.

## Done when

An asset (`assets/research-02-differences-today.md`) holds one line for each of the 48 rows, with its label (known, inferred or guessed), under a summary of at most ten lines.

## Answer

Resolved 2026-12-03 at HEAD `0aebe1a9`. Asset: [research-02-differences-today.md](../assets/research-02-differences-today.md).

Of the 48 rows, 34 still hold (section 2: 14, section 3: 20), 10 changed (2.5, 2.6, 2.19, 2.20, 2.21, 3.6, 3.9, 3.13, 3.21, 3.22), 3 are fixed (2.8, 2.12, 2.22) and 1 has its cited text gone (2.17). Most citations only moved, after the doc trim in `e358b514`. Two cited docs were deleted: `explanation/two-state-channels.md` and `reference/coding_standards/testing.md`. Their content moved to other docs.

Rows with a status that can be argued (the researcher's own doubts): 2.11 (still holds or changed), 2.6 (changed or fixed), 3.22 (a row with four ideas), 2.12 (fixed or text gone), 3.9 (not every route was traced). A ticket that uses one of these rows reads the asset line first.

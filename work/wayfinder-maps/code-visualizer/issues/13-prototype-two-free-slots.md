# Prototype: two free slots

Type: prototype
Status: resolved
Blocked by: 03, 04, 06

## Question

Is there a form that is better than the six views the owner and the agent already thought of?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use `/divergence` with the report of [ticket 06](06-research-learn-from-existing-tools.md) and the results of the finished prototypes. Sketch at least 8 ideas, then build the two that differ most from the other prototypes and still serve the four tasks.
- The rule of the map holds: real code only, and no quizzes, games or hidden code. The rejected ideas of the first conversation are fog that hides unread code, a drawing that gets marked, characters to interview, and sounds.
- Everything else is free, including the layout and whether there is a chat.

## Done when

Two prototypes run and are scored on the working set of ticket 04. The Answer follows the map's Answer rules and lists the sketches that were not built.

## Answer

Resolved 2026-12-23. The nine sketches are in [free-slots-sketches.md](../assets/free-slots-sketches.md). Two were built: **unrolled request** and **matrix**. "Unrolled request" is among the best two. "Matrix" is good on the working set, but on the hard set it is below the plain diff page. On the hard set, no prototype beats the plain diff page by more than the spread: the 100 % of "unrolled request" against 91 % is a hint and not a proof.

Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine. All scores are after one round of fixes.

### Unrolled request

A request reads as one long program text. The body of each called function unfolds under its call line, down to the SQL, and the diff of the branch is inside the text.

Commit `6e683b5` in `/workspace/code-map`. Start: `node prototypes/unrolled/start.mjs`, then http://localhost:19448/.

![unrolled: request](../assets/unrolled/1-request.png)

![unrolled: changes](../assets/unrolled/2-changes.png)

![unrolled: focus](../assets/unrolled/7-focus.png)

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (2) | 100% (4) | 100% (3) | 100% (2) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 100% (28) | 100% (14) | 100% (18) | 100% (28) | 100% (23.5) | 100–100 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes: 100 % (3.5).

- **What works:** nothing but code, in the order in which it runs. A person who reads Go knows how to use it at once. Callbacks stand where they run, returned errors fold into a small mark, and the headers of the functions around the current line stay at the top. It got every question right in every run of both sets.
- **What does not:** a deep request such as `POST /action` becomes a text of thousands of lines with 12 levels. A large branch gives more than 400 stops of "next change". It gives no picture of the whole.
- **Worth taking:** the folded error returns, callbacks at the place where they run, and the arguments beside the parameter names.

### Matrix

One table with all 84 requests as columns and the changed code, the database tables or the packages as rows. A click on a mark shows the path that proves it.

Commit `b047511` in `/workspace/code-map`. Start: `node prototypes/matrix/start.mjs`, then http://localhost:19449/.

![matrix: changed large](../assets/matrix/1-changed-large.png)

![matrix: proof of a mark](../assets/matrix/2-proof-of-a-mark.png)

![matrix: new table writes](../assets/matrix/3-new-table-writes.png)

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (5) | 100% (3) | 100% (3) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 78% (38) | 100% (19) | 100% (6) | 78% (21) | 87% (17) | 78–96 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes: 96 % (3).

- **What works:** it is the only view that shows shared and specific changes of a large branch as one picture. "This branch makes this request write that table" is one mark. It is the fastest of all on the hard questions of task 3, with 6 actions.
- **What does not:** the request names stand upright and small. The table needs a wide window. A table is not a picture of the code, so a person must learn it.
- **Worth taking:** changes that exactly the same requests run, joined into one row, and the table "request writes database table" as an overview.

---
name: lplan
description: Aligns with the user on what to build and how before any code changes, presenting each choice as a numbered proposal. Use when the user asks for an lplan (Lucas plan).
---

# When the users asks for an lplan

- Your goal is to align with the user on a plan on how to achieve the task she is requesting.

- Start by doing enough thorough research of the codebase and the requested task for you to have a high quality opinion on what is the most idiomatic approach to achieve the users request.
Get ahead of any challenges you might run into while achieving the requested task. Continue reading code until it no longer helps writing great proposals.

- You build alignment not by asking questions, but by writing the answer to a question you would ask in the form of a proposal.

- Each proposal numbered and paired with a background section. The background section contains rationale for your proposal, followed by "Alternatives:", and alternative options labelled A,B,C etc. The background section has a title like "Why not redis?" or "VNC Instead?".

- Order proposals by how much of the plan would change if the user pushed back on them, most first.

- Don't ask the user for anything you could look up yourself.

- Each round must carry all the context needed to judge its proposals. Restate information you already gave when a proposal needs it. Assume the user has not read the code or files you read.

- Say what each proposal gives the user, in the terms of the application, and do the same for each alternative. When the alternatives give the user the same result and differ only in how the work is done, say that in the proposal statement.

- Match the depth and format of each background section and its alternatives to the complexity of the decision. Keep the numbered proposal statement short so the round stays easy to scan. For simple choices, keep the background brief. For complex, multi-file, architectural, or visual choices, add the descriptions, file references, or excerpts the user needs inside the background section. Use [understanding-ladder](../understanding-ladder/SKILL.md) in embedded mode when prose hides the structure or visual difference. Put Markdown views inside the background section, and share HTML pages beside the round.

- You pair each proposal with a background section that contains rationale, and alternatives. Alternatives are identified by A,B,C etc. Proposals are identified by 1,2,3, etc.

- Each proposal starts open, until the user accepts it. Then we call it a decision.

- After you present your first set of proposals to the user, the user will give you feedback.

- You will allow the user to be terse in his feedback / decision making, and will assume their intent.

- Your next message after the user gives feedback on a set of proposals always starts with a single line that summarizes how you interpreted the users decision, and a tally of which proposals are still open.

- Unless the user requests otherwise, keep on coming with new rounds of proposals. Always re-include previous proposals that are still open.

- When the user pushes back on a proposal, assume they have not read beyond that proposal. You may rewrite / recycle the numbers of the proposals not read.

- Aim for 4–10 proposals per round. Leave later-stage choices for later rounds.

- The first time you present a set of proposals to the user, end it with this Markdown table explaining how they can choose to respond. Render it as a table, not a code block. Omit it all other times.

  | Reply | Meaning |
  | --- | --- |
  | `accept` | Accepts all proposals. |
  | `accept, but I don't know about 4..` | Accepts only proposals 1, 2, and 3. Assumes you have not read 5, 6, or 7. |
  | `3b` | Accepts 1 and 2, rejects 3, and chooses alternative 3b instead. Assumes you have not read 4, 5, or 6. |
  | `implement` | Accepts all proposals, leaves lplan mode, and starts implementing the agreed direction. |

### Where fold-outs go

The intent of this skill is to not overwhelm the user with background info / alternative choices for every proposal, but to have this information available should they want to read it.

Only use `<details><summary>…</summary>…</details>` fold-outs when your host announces fold-out support (in this project, `pi` injects a `## Fold-outs in replies` instruction via `.pi/extensions/fold-outs/`, rendering each `<details>` block as a closed one-line fold-out that opens on click or `alt+o`).

#### When the host supports `<details>` fold-outs (`pi`)

Write each proposal once, as plain text, and put its background section in a `<details>` block right after it. The summary is the background title. Markdown works in the body. Leave a blank line before and after each block:

```
1. **Load the CSV in a background job.** The upload returns at once, and the job reports its progress.

<details><summary>Why not import during the request?</summary>

A 100,000-row import takes minutes, so the request would time out.

Alternatives:
- **A.** Import during the request, and raise the timeout.
- **B.** Split the file in the browser and send it in batches.
</details>

2. **…**
```

Rules for the blocks:

- Keep the proposal statement outside the `<details>` block, so it shows when the block is closed.
- Never add the `open` attribute. Background sections always start closed.
- Do not put a `<details>` block inside another one. No other HTML renders.
- Put the reply table of the first round after the last block, as normal Markdown.

#### When the host does not support `<details>` fold-outs (e.g. Antigravity / `agy`)

Never emit `<details>`, `<summary>`, or any other raw HTML tags. Instead, write each proposal once, followed immediately by its background section inline as a compact Markdown blockquote so it stays visually distinct from the proposal statement:

```
1. **Load the CSV in a background job.** The upload returns at once, and the job reports its progress.

   > **Why not import during the request?** A 100,000-row import takes minutes, so the request would time out.
   > Alternatives: **A.** Import during the request, and raise the timeout. **B.** Split the file in the browser and send it in batches.

2. **…**
```

Keep each inline background section brief so the round stays easy to scan, and put the reply table of the first round after the last proposal as normal Markdown.

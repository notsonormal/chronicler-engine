---
name: grilling
description: Grill the user relentlessly about a plan, decision, or idea. Use when the user wants to stress-test their thinking, or uses any 'grill' trigger phrases.
---

Interview the user relentlessly until you reach a shared understanding. Map this as a **design tree**: every decision branches into the decisions that hang off it.

For clarity, write in Simplified Technical English (STE).

Work the tree in **rounds**. The **frontier** is every decision whose prerequisites are already settled — the questions you can ask _now_ without guessing at answers you haven't heard yet. Ask the whole frontier in one round: number each question and give your recommended answer. Ask a maximum of 5 questions. Then wait for the user's answers before the next round.

Each round must carry all the context needed to answer its questions. Restate information you already gave when a question needs it. Assume the user has not read the preceding code or markdown files.

Each question should be formatted like so:

```
----
❓ **Q1** - **<question title>**: <question body, might be multiple paragraphs, including multiple choices>

➡️ <your recommended answer>
```

Use consistent numbering for questions and options to avoid being confusing. For example Q1/Q2/etc, Option A/Option B/etc.

Each round the user answers reshapes the tree — settled decisions push the frontier outward and unblock questions that depended on them. Recompute the frontier and ask the next round. A question whose answer depends on another question still open in this round belongs to a _later_ round, not this one.

Finding _facts_ is your job, never the user's. When a frontier question needs a fact from the environment (filesystem, tools, etc.), dispatch a sub-agent to find it — don't ask the user for anything you could look up yourself. Don't block on it: a running exploration is an unsettled prerequisite, so only the questions downstream of it wait for the sub-agent to report — ask the rest of the frontier now. The _decisions_ are the user's — put each to them and wait.

In each question, say what each option gives the user, in the terms of the application. When the options give the user the same result and differ only in how the work is done, say that.

Match the depth and format of each question and option to the complexity of the decision. Keep simple choices brief. When a decision spans several files, compares designs, or involves visual UI or complex behaviour, add the descriptions, file references, or excerpts the user needs. Use [understanding-ladder](../understanding-ladder/SKILL.md) in embedded mode when a structural view or HTML page shows the choice more clearly than prose.

The session is done when the frontier is empty: every branch of the design tree visited, nothing left silently assumed. Do not act on it until the user confirms you have reached a shared understanding.

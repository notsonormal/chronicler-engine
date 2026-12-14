---
name: understanding-ladder
description: "Pick the lowest-cost format that makes an explanation, summary, or design choice easy to grasp: plain text, a structural view (diffs, trees, tables, diagrams), or a single-file HTML page. Use for /understanding-ladder, visual or interactive explanations, or complex choices in grilling and lplan."
---

# Understanding ladder

Choose the lowest rung that makes a point or decision clear without hiding structure or trade-offs. Climb to Rung 2 or Rung 3 only when prose forces the reader to assemble structure, changes, or visual trade-offs in their head.

## Pick a rung

| Rung | Format | What makes the topic hard | Signals |
|---|---|---|---|
| 1 | Plain controlled text | Meaning, findings, short procedure, or simple choice | "what is X", "what did these tickets find", simple A vs B |
| 2 | Structural view or diagram | Structure, code or file diffs, control flow, state changes, or multi-axis options | "how does X work", "what changes", "who calls whom", compare designs |
| 3 | Interactive or visual HTML page | Parameters changing an outcome, or visual UI, layout, or state choices | "how does X change latency", "what should this screen look like", try the options |

Rules:

1. **Follow an explicit format request.** If the user asks for a diff or diagram, use Rung 2. If the user asks for an HTML mock or interactive page, use Rung 3.
2. **Pick the lowest rung that fully answers.** Stop at Rung 1 when clear prose already carries every detail.
3. **For mixed content, pick by the core difficulty.** If the hard part is what changes across files or how a screen lays out, pick Rung 2 or 3 even when definitions sit beside it.
4. **When unsure, pick the lower rung and offer the next in one line.** For example, say "If you want to compare the layouts side by side, I can make a Rung 3 HTML page."

## Standalone and embedded use

- **Standalone explanation.** Open with one short line naming the rung and why, unless the user asked directly for a diff or visual. Produce the rung. End with **What to check**, listing 1 to 3 concrete assumptions, numbers, or claims for the reader to verify.
- **Embedded in a decision (`grilling`, `lplan`, or ticket options).** Omit the rung header and any separate `What to check` footer. Place the view beside the question, option, or `<details>` background it supports, scoped strictly to the choices on the table. Label sample data and unverified assumptions inline.

## Produce the rung

Verify every claim against real files or sources before drawing a diagram, diff, or HTML page. Polished visuals make errors look convincing and lower the reader's guard, so keep every visual faithful to verified facts and label sample data or open assumptions explicitly.

### Rung 1: Plain controlled text

Write close to ASD-STE100 Simplified Technical English:

- One idea per sentence. Aim for 20 words or fewer in instructions and 25 words or fewer in descriptions.
- One term per meaning. Define a term once and keep the same word throughout, matching `CONTEXT.md` for product terms.
- Active voice and simple tenses. Name who does what.
- Put conditions before actions ("If X, do Y"), and use numbered imperative steps for procedures.
- Cut filler ("It's worth noting", "In summary").
- Keep every fact, number, condition, and hedge. Clarity trims fluff, never substance.
- Preserve code, commands, paths, quoted errors, and proper names verbatim.

### Rung 2: Structural view or diagram

Read [`references/level-2-diagram.md`](references/level-2-diagram.md) to pick a structural view (diffs, trees, pseudocode, Mermaid, or tables) and follow the terminal and Mermaid rules.

### Rung 3: Interactive or visual HTML page

Read [`references/level-3-html.md`](references/level-3-html.md) for parameter explorers, UI or layout comparison pages, and how to save and present the file.

## Demo mode

When the user asks to "show all rungs" or "walk this from rung 1 to 3", show the same content at each level:

1. Rung 0 is ordinary default prose as a baseline.
2. Rung 1 is plain controlled text.
3. Rung 2 is a structural view or diagram.
4. Rung 3 is a single-file HTML page, which may hold Rungs 0 to 2 as tabs.

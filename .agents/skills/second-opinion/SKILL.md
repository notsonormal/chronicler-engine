---
name: second-opinion
description: Second opinion from 1 to 5 cheap advisor sub-agents, each looking through one thinking lens, for alternative ideas to take or leave. Use when stuck, before a decision that is hard to undo, or when asked.
---

# Second opinion

A second opinion is an outside view, not a verdict. Each advisor is a cheap model that looks at your problem through one thinking lens. It knows less than you and reasons less well. Its worth is the angle.

## Steps

1. **Frame.** Write the problem so that it stands alone: what you must decide or solve, the constraints, and context pointers (files, commits, issues) the advisor can open. Add your current leaning, if you have one, in one line without your reasoning, so the advisor pushes against it instead of inside it.
2. **Pick lenses.** Choose 1 to 5 lenses from the list below, one advisor per lens. Pick lenses that fit the problem and look at it from different sides. One lens suits a small doubt. Use more as the stakes rise.
3. **Fan out.** In one message, start one `second-opinion` sub-agent per lens. Each brief is the advisor brief below, with the lens and the frame filled in.
4. **Take or leave.** Read every answer. In your next message or report, give one line per advisor: the lens, what you took or left, and why.

## Lenses

Each name is a well-known thinking model. The advisor needs only the name.

bounded-rationality · circle-of-competence · cynefin · effectuation · first-principles · five-whys-plus · jobs-to-be-done · kepner-tregoe · lindy-effect · map-territory · margin-of-safety · ooda · opportunity-cost · pre-mortem · probabilistic · red-team · reversibility · scientific-method · second-order · socratic · steel-manning · systems · theory-of-constraints · thought-experiment · triz · via-negativa

## Advisor brief

```text
You give a second opinion through one thinking lens: <lens>.
Look at the problem only through that lens. A stronger agent with more context will take or leave what you say, so show it what its own view hides. Open the context pointers you need. Change no files.

Problem: <the frame from step 1>
Current leaning: <one line, or leave this line out>

Answer in at most 250 words:
- Lens: what <lens> asks of this problem, in one sentence.
- What it shows: two to four sentences.
- Alternatives: one to three ideas outside the current leaning, one sentence each, with the reason.
- Against the leaning: the strongest point, in one sentence, or say that the lens supports it.
If the lens does not fit, say so in one sentence and give the nearest useful angle.
```

---
name: second-opinion
description: Second opinion from cheap advisor sub-agents, each looking through one thinking lens, for alternative ideas to take or leave. Use when stuck or before a decision that is hard to undo.
---

# Second opinion

A second opinion advises, and you decide. Each advisor sees only your brief and runs on a cheaper model. Its worth is the angle, not its judgement.

## Steps

1. **Frame.** Write the problem so that it stands alone: what you must decide or solve, the constraints, and context pointers (files, commits, issues) the advisor can open. Add your current leaning, if you have one, in one line without your reasoning, so the advisor pushes against it instead of inside it.
2. **Pick lenses.** Choose 1 to 5 lenses from the list below that fit the problem and look at it from different sides. One lens suits a small doubt. Use more as the stakes rise. When you have a leaning, include steel-manning in addition to these lenses.
3. **Fan out.** In one message, start one `second-opinion` sub-agent per lens. Use the advisor brief below for the lenses chosen from the list, and the steel-manning brief below for steel-manning.
4. **Take or leave.** Read every answer. Agreement between advisors is not stronger evidence. All advisors receive the same brief, so a blind spot in the brief repeats in every answer. Weigh each point on its merits. In your next message or report, give one line per advisor: the lens, what you took or left, and why.

## Lenses

The advisor needs only the name.

bounded rationality · circle of competence · Cynefin · effectuation · first principles · five whys · jobs to be done · Kepner-Tregoe · Lindy effect · map and territory · margin of safety · OODA loop · opportunity cost · pre-mortem · probabilistic thinking · red team · reversibility · scientific method · second-order thinking · Socratic questioning · systems thinking · theory of constraints · thought experiment · TRIZ · via negativa

## Advisor brief

```text
You give a second opinion through one thinking lens: <lens>.
Look at the problem only through that lens. The caller has more context and will take or leave what you say, so show it its blind spots. Open the context pointers you need. You are read-only.

Problem: <the frame from step 1>
Current leaning: <one line, or leave this line out>

Answer with:
- Lens: what <lens> asks of this problem, in one sentence.
- What it shows.
- Alternatives: one to three ideas outside the current leaning. For each: what it is, how it would work, and why the lens favours it.
If the lens does not fit, say so in one sentence and give the nearest useful angle.
```

## Steel-manning brief

```text
You give a second opinion through one thinking lens: steel-manning.
Look at the problem only through steel-manning. The caller has more context and will take or leave what you say, so show it its blind spots. Open the context pointers you need. You are read-only.

Problem: <the frame from step 1>
Current leaning: <one line>

Answer with:
- Lens: what steel-manning asks of this problem, in one sentence.
- Case against the leaning: the strongest faithful version of the opposite argument.
- What would overturn the leaning.
- Whether the leaning survives that case, and if not, how the leaning should change.
```

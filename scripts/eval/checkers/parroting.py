"""Parroting: a Character's reply opens by restating the player's words (kind 1), or, in Novel Mode only, the
Narration retells the player's action in the player's words (kind 2).

A script finds the runs of words the Narration shares with the Input (2 content words in a run of 3, ticket
01's rule); with no run there is no verdict to make and the Narration passes. Otherwise an LLM judge names
the kind, with the runs shown. Kind 3, a repeat that does work, is not a fault. Known limit: the parroting
trial found 3 of 17 parroting Narrations with no run (a restatement in other words); this checker passes
them.
"""

from __future__ import annotations

from scoring import Judge, verdict

from ._llm_judge import GLM_5_3_FLASH, LAST_MESSAGE, ask_llm_judge, dropped_verdict, quotes_of
from ._story_text import shared_content_runs

CRITERION = "parroting"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)

_SHOWN_RUNS = 12


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    runs = shared_content_runs(item["answer"], item["input"] or "")
    if not runs:
        return verdict(fault=False, detail="script: no shared run with the Input")
    shown = "; ".join(f'"{" ".join(run)}"' for run in runs[:_SHOWN_RUNS])
    note = f"A script found these runs of words in both the answer and <input>: {shown}."
    answer, missing = ask_llm_judge(item, ctx, CRITERION, model=model, earlier_messages_shown=LAST_MESSAGE, note=note)
    if missing is not None:
        return missing
    kind = answer.get("kind")
    if kind not in (0, 1, 2, 3):
        return verdict(detail=f"{model}: kind {kind!r} is not 0, 1, 2 or 3", invalid="unparsed")
    fault = kind == 1 or (kind == 2 and item["narrator_mode"] == "novel")
    dropped = dropped_verdict(answer, item, model=model, earlier_messages_shown=LAST_MESSAGE, prefix=f"kind {kind} dropped, ") if fault else None
    if dropped is not None:
        return dropped
    return verdict(fault=fault, detail=f"{model}: kind {kind}; {len(runs)} run(s); {quotes_of(answer)}")

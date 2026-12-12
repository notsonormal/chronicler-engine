"""Wrong tense: an LLM judge names the tense of the narration, and anything but the Game's tense is a fault.

The judge names "past", "present" or "mixed" instead of answering "is it wrong", because that question
was right on 102 of 102 labelled cases (ticket 02, Part 2; Jev got 78.4 % and must not be used). It sees
the answer alone: the tense of a Narration needs no earlier Message.
"""

from __future__ import annotations

from scoring import Judge, verdict

from ._llm_judge import ANSWER_ALONE, HY4_FLASH, ask_llm_judge

CRITERION = "wrong_tense"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(HY4_FLASH, passed_check=True)

_TENSES = {"past", "present", "mixed"}


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    answer, missing = ask_llm_judge(item, ctx, CRITERION, model=model, earlier_messages_shown=ANSWER_ALONE)
    if missing is not None:
        return missing
    tense = str(answer.get("tense") or "").strip().lower()
    if tense not in _TENSES:
        return verdict(detail=f"{model}: tense {tense!r} is not past, present or mixed", invalid="unparsed")
    return verdict(fault=tense != item["tense"], detail=f"{model}: narration is {tense}; Game asks {item['tense']}")

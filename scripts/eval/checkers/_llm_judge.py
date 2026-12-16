"""One LLM judge call: the rubric, the story context a criterion needs, and the reading of the answer.

A checker passes the rubric name and how much of the earlier story the judge sees. Only Logic or
continuity error and False reference see the whole earlier story (criteria.md, "How a judge is shown to be
right"); the others see the Input and the last Messages. The judge answers with one JSON object on its
last line. An empty answer or one without that object is a missing verdict; the trial context
raises ``CutOff`` for a cut-off one, and the scoring records it.

A rubric whose text holds ``{{other_judges}}`` gets there the line of every other criterion of the same
kind, built from ``rubrics/definitions.json``: each criterion's one line lives once, in that file.
"""

from __future__ import annotations

import json
import re
from pathlib import Path

from scoring import verdict

from ._story_text import quote_is_in


HY4_FLASH = "hy4-flash"
GLM_5_3_FLASH = "glm-5.3-flash"
# Reasoning on: hy4-flash with reasoning off answered every planted prose habit "false" (ticket 02, Part 2).
REASONING_EFFORT = "low"
# Room for reasoning: ticket 02 lost 20 of 94 judge calls at 6,000 tokens, and issue 59 lost 360 at 400.
MAX_TOKENS = 12000
EVIDENCE_CHARS = 300
ANSWER_ALONE = 0
LAST_MESSAGE = 1
# The last Narration and the Input it answers: enough to see whether an answer repeats what the Character just said.
LAST_EXCHANGE_MESSAGES = 2
# What the first-run reference reader saw: enough to tell whether the story set a fact or kept a question open.
SCENE_MESSAGES = 6
WHOLE_STORY = None
# An event Narration follows no Input; skips_ahead.md tells the judge what "(none)" means.
NO_INPUT = "(none)"

_JSON_OBJECT = re.compile(r"\{[^{}]*\}", re.S)
_LENIENT_VALUES = re.compile(r'"(fault|kind|tense)"\s*:\s*(true|false|\d+|"[a-z]+")')
_LENIENT_QUOTE = re.compile(r'"(quote|earlier_quote)"\s*:\s*"(.*?)"\s*(?=,\s*"[a-z_]+"\s*:|\}\s*$)', re.S)
QUOTE_KEYS = ("quote", "earlier_quote")
QUOTE_NOT_IN_TEXT = "quote_not_in_text"
DEFINITIONS_FILE = "definitions.json"
DEFINITIONS = Path(__file__).resolve().parents[1] / "rubrics" / DEFINITIONS_FILE
OTHER_JUDGES = "{{other_judges}}"


def criterion_definitions():
    return {entry["criterion"]: entry for entry in json.loads(DEFINITIONS.read_text(encoding="utf-8"))["criteria"]}


def other_judges_lines(criterion: str) -> list[str]:
    """The line of every other criterion of the same kind, in the order of the definitions file."""
    definitions = criterion_definitions()
    kinds = set(definitions[criterion]["kinds"])
    return [entry["line"] for name, entry in definitions.items() if name != criterion and kinds & set(entry["kinds"])]


def rubric_prompt(ctx, criterion: str) -> str:
    rubric = ctx.rubric(criterion)
    if OTHER_JUDGES not in rubric:
        return rubric
    return rubric.replace(OTHER_JUDGES, "\n".join(f"- {line}" for line in other_judges_lines(criterion)))


def voice_line(item: dict) -> str:
    narrator_mode = "Interactive Fiction" if item["narrator_mode"] == "interactive_fiction" else "Novel"
    return f"Game: {narrator_mode} Mode, {item['perspective']} person, {item['tense']} tense."


def message_line(message: dict, persona: str) -> str:
    speaker = "[Narration]" if message["kind"] == "narration" else f"[{persona} (Input)]"
    return f"{speaker} {message['text'].strip()}"


def shown_messages(item: dict, earlier_messages_shown: int | None) -> list[dict]:
    """No earlier Message for ``ANSWER_ALONE``, all of them for ``None``, else the last N."""
    if earlier_messages_shown == ANSWER_ALONE:
        return []
    if earlier_messages_shown is None:
        return item["previous"]
    return item["previous"][-earlier_messages_shown:]


def render_story_context(item: dict, earlier_messages_shown: int | None) -> str:
    persona = item["persona"]
    answer_kind = "a Narration" if item["kind"] == "narration" else f"an Impersonate Input, written as {persona}"
    parts = [voice_line(item), f"The Persona is {persona}: the player plays {persona}, and the Inputs speak for {persona}."]
    if earlier_messages_shown == ANSWER_ALONE:
        return "\n".join(parts + ["", f"<answer> ({answer_kind}; this is the text you judge)", item["answer"].strip(), "</answer>"])
    previous = shown_messages(item, earlier_messages_shown)
    which = "all of them" if earlier_messages_shown is None else f"the last {len(previous)}"
    parts += ["", f"<earlier_messages> ({which}, oldest first)"]
    parts.extend(message_line(message, persona) + "\n" for message in previous)
    parts.append("</earlier_messages>")
    if item["kind"] == "narration":
        parts += ["", "<input> (the Input the answer replies to)", item["input"] or NO_INPUT, "</input>"]
    parts += ["", f"<answer> ({answer_kind}; this is the text you judge)", item["answer"].strip(), "</answer>"]
    return "\n".join(parts)


def read_judge_answer(text: str) -> dict | None:
    """A quote with an unescaped double quote breaks the JSON, so the
    last object that does not parse is read value by value."""
    candidates = _JSON_OBJECT.findall(text or "")
    for candidate in reversed(candidates):
        try:
            answer = json.loads(candidate)
        except json.JSONDecodeError:
            continue
        if isinstance(answer, dict):
            return answer
    return _read_leniently(candidates[-1]) if candidates else None


def _read_leniently(candidate: str) -> dict | None:
    answer = {key: json.loads(value) for key, value in _LENIENT_VALUES.findall(candidate)}
    if not answer:
        return None
    answer.update({key: value for key, value in _LENIENT_QUOTE.findall(candidate.strip())})
    return answer


def quotes_of(answer: dict) -> str:
    quotes = [f"{key}: {answer[key]}" for key in QUOTE_KEYS if answer.get(key)]
    return " | ".join(quotes)[:EVIDENCE_CHARS]


def ask_judge(ctx, rubric_name: str, context: str, *, model: str, note: str = "") -> tuple[dict | None, dict | None]:
    """One judge call on a rendered ``context``: the reading, or the missing verdict that stands in for it."""
    content = rubric_prompt(ctx, rubric_name).strip() + "\n\n---\n\n" + context
    if note:
        content += "\n\n" + note
    reply = ctx.chat(model, [{"role": "user", "content": content}], MAX_TOKENS, REASONING_EFFORT)
    if not (reply.get("text") or "").strip():
        return None, verdict(detail=f"{model}: empty answer", invalid="no_answer")
    answer = read_judge_answer(reply["text"])
    if answer is None:
        return None, verdict(detail=f"{model}: no JSON object in the answer", invalid="unparsed")
    return answer, None


def ask_llm_judge(
    item: dict,
    ctx,
    rubric_name: str,
    *,
    model: str,
    earlier_messages_shown: int | None,
    note: str = "",
) -> tuple[dict | None, dict | None]:
    return ask_judge(ctx, rubric_name, render_story_context(item, earlier_messages_shown), model=model, note=note)


def unquoted_flag(answer: dict, item: dict, earlier_messages_shown: int | None) -> str | None:
    """Why a flag's quotes are not in the text, or ``None`` when they are."""
    if not quote_is_in(str(answer.get("quote") or ""), [item["answer"]]):
        return "its quote is not in the answer"
    earlier = str(answer.get("earlier_quote") or "")
    if earlier:
        shown = shown_messages(item, earlier_messages_shown)
        story = [message["text"] for message in shown] + [item.get("input") or "", item["answer"]]
        if not quote_is_in(earlier, story):
            return "its earlier quote is not in the story"
    return None


def dropped_verdict(
    answer: dict, item: dict, *, model: str, earlier_messages_shown: int | None, prefix: str = "flag dropped, "
) -> dict | None:
    """The verdict of a flag whose quote the text does not hold: a missing verdict, or ``None`` when it holds."""
    reason = unquoted_flag(answer, item, earlier_messages_shown)
    if reason is None:
        return None
    return verdict(detail=f"{model}: {prefix}{reason}: {quotes_of(answer)}", invalid=QUOTE_NOT_IN_TEXT)


def fault_verdict(answer: dict | None, missing: dict | None, *, model: str, unquoted_reason) -> dict:
    """The verdict of a fault judge's reading. ``unquoted_reason(answer)`` is why a flag's quote is not in the
    text, or ``None`` when it is; a flag whose quote the text does not hold is a missing verdict (``QUOTE_NOT_IN_TEXT``)."""
    if missing is not None:
        return missing
    fault = answer.get("fault")
    if not isinstance(fault, bool):
        return verdict(detail=f"{model}: 'fault' is not true or false", invalid="unparsed")
    reason = unquoted_reason(answer) if fault else None
    if reason is not None:
        return verdict(detail=f"{model}: flag dropped, {reason}: {quotes_of(answer)}", invalid=QUOTE_NOT_IN_TEXT)
    return verdict(fault=fault, detail=f"{model}: {quotes_of(answer)}")


def judge_fault_verdict(
    item: dict, ctx, rubric_name: str, *, model: str, earlier_messages_shown: int | None
) -> dict:
    """A flag whose quote the text does not hold is dropped as a missing verdict (``QUOTE_NOT_IN_TEXT``)."""
    answer, missing = ask_llm_judge(item, ctx, rubric_name, model=model, earlier_messages_shown=earlier_messages_shown)
    return fault_verdict(
        answer, missing, model=model, unquoted_reason=lambda read: unquoted_flag(read, item, earlier_messages_shown)
    )

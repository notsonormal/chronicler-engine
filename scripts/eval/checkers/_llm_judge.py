"""One LLM judge call: the rubric, the story context a criterion needs, and the reading of the answer.

A checker passes the rubric name and how much of the earlier story the judge sees. Only Logic or
continuity error and False reference see the whole earlier story (criteria.md, "How a judge is shown to be
right"); the others see the Input and the last Messages. The judge answers with one JSON object on its
last line. An empty answer or one without that object is a missing verdict; the trial context
raises ``CutOff`` for a cut-off one, and the scoring records it.
"""

from __future__ import annotations

import json
import re

from scoring import verdict


HY4_FLASH = "hy4-flash"
GLM_5_3_FLASH = "glm-5.3-flash"
# Reasoning on: hy4-flash with reasoning off answered every planted prose habit "false" (ticket 02, Part 2).
REASONING_EFFORT = "low"
# Room for reasoning: ticket 02 lost 20 of 94 judge calls at 6,000 tokens, and issue 59 lost 360 at 400.
MAX_TOKENS = 12000
EVIDENCE_CHARS = 300
ANSWER_ALONE = 0
LAST_MESSAGE = 1
RECENT_MESSAGES = 2
WHOLE_STORY = None

_JSON_OBJECT = re.compile(r"\{[^{}]*\}", re.S)


def _voice_line(item: dict) -> str:
    narrator_mode = "Interactive Fiction" if item["narrator_mode"] == "interactive_fiction" else "Novel"
    return f"Game: {narrator_mode} Mode, {item['perspective']} person, {item['tense']} tense."


def _message_line(message: dict, persona: str) -> str:
    speaker = "[Narration]" if message["kind"] == "narration" else f"[{persona} (Input)]"
    return f"{speaker} {message['text'].strip()}"


def render_story_context(item: dict, earlier_messages_shown: int | None) -> str:
    """``earlier_messages_shown`` names how much of the earlier story the judge sees."""
    persona = item["persona"]
    answer_kind = "a Narration" if item["kind"] == "narration" else f"an Impersonate Input, written as {persona}"
    parts = [_voice_line(item), f"The Persona (the player's Character) is {persona}."]
    if earlier_messages_shown == ANSWER_ALONE:
        return "\n".join(parts + ["", f"<answer> ({answer_kind}; this is the text you judge)", item["answer"].strip(), "</answer>"])
    previous = item["previous"] if earlier_messages_shown is None else item["previous"][-earlier_messages_shown:]
    which = "all of them" if earlier_messages_shown is None else f"the last {len(previous)}"
    parts += ["", f"<earlier_messages> ({which}, oldest first)"]
    parts.extend(_message_line(message, persona) + "\n" for message in previous)
    parts.append("</earlier_messages>")
    if item["kind"] == "narration":
        parts += ["", "<player_input> (the Input the answer replies to)", item["input"], "</player_input>"]
    parts += ["", f"<answer> ({answer_kind}; this is the text you judge)", item["answer"].strip(), "</answer>"]
    return "\n".join(parts)


def read_judge_answer(text: str) -> dict | None:
    for candidate in reversed(_JSON_OBJECT.findall(text or "")):
        try:
            answer = json.loads(candidate)
        except json.JSONDecodeError:
            continue
        if isinstance(answer, dict):
            return answer
    return None


def evidence_of(answer: dict) -> str:
    return str(answer.get("evidence") or "")[:EVIDENCE_CHARS]


def ask_llm_judge(
    item: dict,
    ctx,
    rubric_name: str,
    *,
    model: str,
    earlier_messages_shown: int | None,
    note: str = "",
) -> tuple[dict | None, dict | None]:
    content = ctx.rubric(rubric_name).strip() + "\n\n---\n\n" + render_story_context(item, earlier_messages_shown)
    if note:
        content += "\n\n" + note
    reply = ctx.chat(model, [{"role": "user", "content": content}], MAX_TOKENS, REASONING_EFFORT)
    if not (reply.get("text") or "").strip():
        return None, verdict(detail=f"{model}: empty answer", invalid="no_answer")
    answer = read_judge_answer(reply["text"])
    if answer is None:
        return None, verdict(detail=f"{model}: no JSON object in the answer", invalid="unparsed")
    return answer, None


def judge_fault_verdict(
    item: dict, ctx, rubric_name: str, *, model: str, earlier_messages_shown: int | None
) -> dict:
    answer, missing = ask_llm_judge(item, ctx, rubric_name, model=model, earlier_messages_shown=earlier_messages_shown)
    if missing is not None:
        return missing
    fault = answer.get("fault")
    if not isinstance(fault, bool):
        return verdict(detail=f"{model}: 'fault' is not true or false", invalid="unparsed")
    return verdict(fault=fault, detail=f"{model}: {evidence_of(answer)}")

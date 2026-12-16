"""The judge call every Options fault criterion shares.

An Option is a choice button, so the judge reads the whole set against the scene the Options writer saw:
the Mode, person and tense of the Game, the Persona, the scene text (``item["scene"]``, or the earlier Messages
when a case holds no scene) and the Options as the engine parses them, numbered. The verdict has the fields
of every fault judge, ``fault`` and ``quote``, and the quote must be words of the answer.
"""

from __future__ import annotations

from ._llm_judge import ask_judge, fault_verdict, message_line, voice_line
from ._options_parser import parse_options
from ._story_text import quote_is_in

DEFAULT_OPTION_COUNT = 3


def option_count_of(item: dict) -> int:
    return int(item.get("option_count") or DEFAULT_OPTION_COUNT)


def parsed_options(item: dict) -> list[str]:
    return parse_options(item["answer"])[1]


def render_scene(item: dict) -> str:
    persona = item["persona"]
    if item.get("scene"):
        return item["scene"].strip()
    return "\n".join(message_line(message, persona) + "\n" for message in item["previous"]).strip()


def render_options(item: dict) -> str:
    options = parsed_options(item)
    if not options:
        return item["answer"].strip()
    return "\n".join(f"#{number}. {option}" for number, option in enumerate(options, 1))


def render_options_context(item: dict) -> str:
    persona = item["persona"]
    count = option_count_of(item)
    return "\n".join(
        [
            voice_line(item),
            f"The Persona is {persona}: the player plays {persona}, and every Option is meant to be a next move of {persona}.",
            f"The Options writer was asked for exactly {count} Option{'' if count == 1 else 's'}.",
            "",
            "<scene> (what the Options writer saw: the Room, the Characters present and the recent story; the last Entry is the latest moment)",
            render_scene(item),
            "</scene>",
            "",
            "<options> (the text you judge)",
            render_options(item),
            "</options>",
        ]
    )


def unquoted_option_flag(answer: dict, item: dict) -> str | None:
    """Why a flag's quote is not in the Options, or ``None`` when it is."""
    quote = str(answer.get("quote") or "")
    if quote_is_in(quote, [item["answer"], *parsed_options(item)]):
        return None
    return "its quote is not in the Options"


def judge_options_verdict(item: dict, ctx, rubric_name: str, *, model: str) -> dict:
    answer, missing = ask_judge(ctx, rubric_name, render_options_context(item), model=model)
    return fault_verdict(
        answer, missing, model=model, unquoted_reason=lambda read: unquoted_option_flag(read, item)
    )

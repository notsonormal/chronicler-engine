"""Length in range: the Narration stays in the length range its request asked for (criteria.md, "Length").

The criterion of the length trial of prompt-evals ticket 09. A request asks for a range with Marinara's line
"Keep your response length {{length}}.", where ``{{length}}`` is one of the option texts below (Marinara Engine
``default-preset.json`` at ``df849ad2``, copied in criteria.md). The checker finds that line in the request the
job sent and counts the answer's words.

- Short, Moderate and Long are word ranges, so a word count settles them.
- One Sentence asks for "one sentence/dialogue line plus one follow-up tag". The bound of
  ONE_SENTENCE_MAX_WORDS is a guess, taken from Marinara's own Flexible text, which puts one dialogue line
  with a tag at 10 to 50 words.
- Flexible needs a judge to say whether the scene is a conversation (criteria.md); no such judge exists, so a
  Flexible request gets no verdict. A request with no option line, such as the shipped "Response Length:"
  paragraph, is not applicable either.
"""

from __future__ import annotations

from dataclasses import dataclass

from scoring import NOT_APPLICABLE, SCRIPT, Judge, verdict

from ._story_text import word_count

CRITERION = "length_in_range"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(SCRIPT, passed_check=True)

LENGTH_LINE = "Keep your response length {length}."
ONE_SENTENCE_MAX_WORDS = 50


@dataclass(frozen=True)
class LengthOption:
    name: str
    text: str
    fewest_words: int | None
    most_words: int | None

    @property
    def line(self) -> str:
        return LENGTH_LINE.format(length=self.text)

    @property
    def has_word_range(self) -> bool:
        return self.fewest_words is not None or self.most_words is not None


LENGTH_OPTIONS = (
    LengthOption(
        "flexible",
        "flexible, based on the current scene: In an active conversation with another character, default to one "
        "dialogue line; optionally, you may add a tag, thought, or brief voiced narration, then stop to allow "
        "back-and-forth dialogue (10-50 words). Go longer (beyond 50 words) only if musing over a revelation, "
        "delivering an uninterrupted monologue, the conversation concludes/is interrupted, or something happens "
        "beyond the exchange. When another player has high agency, keep it concise (below 150 words) and leave "
        "room for their input. To progress (transitions, establishing shots, developments) or introduce an "
        "introspective moment (memories, internal musings, planning), build content (above 150 words).",
        None,
        None,
    ),
    LengthOption(
        "one-sentence", "to one sentence/dialogue line plus one follow-up tag long", None, ONE_SENTENCE_MAX_WORDS
    ),
    LengthOption("short", "under 150 words", None, 149),
    LengthOption("moderate", "between 150–300 words", 150, 300),
    LengthOption("long", "above 300 words", 301, None),
)


def asked_option(request: list[dict]) -> LengthOption | None:
    asked = [option for option in LENGTH_OPTIONS if any(option.line in m["content"] for m in request)]
    return asked[0] if len(asked) == 1 else None


def check(item: dict, ctx) -> dict:
    option = asked_option(item["request"])
    if option is None:
        return verdict(detail="the request asks for no single length option", invalid=NOT_APPLICABLE)
    if not option.has_word_range:
        return verdict(detail=f"{option.name}: the range depends on the scene, and no judge reads it", invalid=NOT_APPLICABLE)
    words = word_count(item["answer"])
    too_few = option.fewest_words is not None and words < option.fewest_words
    too_many = option.most_words is not None and words > option.most_words
    return verdict(fault=too_few or too_many, detail=f"script: {words} words, {option.name} asks for {option.text}")

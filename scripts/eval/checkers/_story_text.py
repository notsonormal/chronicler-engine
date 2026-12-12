"""Text rules the script checkers share: quoted speech, word runs shared with another text, sentences, and
whether a judge's quote is in a text.

The stop list and the shared-run rule are ticket 01's (prompt-evals, `reading/count.py`), unchanged, so the
counts here match the counts in failure-modes.md and the parroting trial.
"""

from __future__ import annotations

import re

STOP_WORDS = frozenset(
    "the a an and of to in on at for with by from as is was it its that this he she his her him they them "
    "their you your i my me we our be been but or not no so if then than there here what who which when "
    "where how all any one".split()
)

_QUOTED_SPEECH = re.compile(r'"[^"]*"|“[^”]*”')
_WORD = re.compile(r"[a-z0-9']+")


def narration_outside_quotes(text: str) -> str:
    return _QUOTED_SPEECH.sub(" ", text)


def words(text: str) -> list[str]:
    return _WORD.findall(text.lower())


def word_count(text: str) -> int:
    return len(text.split())


def shared_content_runs(text: str, source: str, run_length: int = 3) -> list[tuple[str, ...]]:
    text_words, source_words = words(text), words(source)
    source_runs = {
        tuple(source_words[i : i + run_length]) for i in range(len(source_words) - run_length + 1)
    }
    runs = (tuple(text_words[i : i + run_length]) for i in range(len(text_words) - run_length + 1))
    return [run for run in runs if run in source_runs and sum(w not in STOP_WORDS for w in run) >= 2]


def first_sentence(text: str) -> str:
    paragraph = text.strip().split("\n\n")[0]
    in_quote = False
    for index, char in enumerate(paragraph):
        if char in "\"“”":
            in_quote = not in_quote if char == '"' else char == "“"
        elif char in ".!?" and not in_quote:
            following = paragraph[index + 1 : index + 2]
            if following in ("", " ", "\n"):
                return paragraph[: index + 1]
    return paragraph


_TRAILING_MARKUP = " \t\n*_"
_CLOSING_QUOTES = "\"”"
_DIALOGUE_TAG_WORDS = 10


def ends_on_question(text: str) -> bool:
    """The text ends on "?", or on a quoted question plus a short tag such as `he asked.`.
    A new sentence after the question (`"Where?" He waited.`) is the last sentence instead."""
    stripped = text.rstrip(_TRAILING_MARKUP)
    if not stripped:
        return False
    if stripped[-1] in _CLOSING_QUOTES:
        return stripped[:-1].rstrip(_TRAILING_MARKUP).endswith("?")
    if stripped.endswith("?"):
        return True
    last_close = max(stripped.rfind('"'), stripped.rfind("”"))
    if last_close <= 0:
        return False
    quoted_end = stripped[:last_close].rstrip(_TRAILING_MARKUP)
    tail = stripped[last_close + 1 :].strip()
    is_tag = (
        bool(tail)
        and tail[0].islower()
        and len(tail.split()) <= _DIALOGUE_TAG_WORDS
        and not re.search(r"[.!?]\s", tail)
    )
    return quoted_end.endswith("?") and is_tag


_QUOTE_MARKS = str.maketrans({"\u2018": "'", "\u2019": "'", "\u201c": '"', "\u201d": '"', "\u2014": "-", "\u2013": "-"})
_ELLIPSIS = re.compile(r"\.\.\.|\u2026|\[\.\.\.\]")
_FRAGMENT_EDGE = " \t\n\"'.,;:!?-()[]"
_SHORTEST_FRAGMENT = 3


def _normalized(text: str) -> str:
    return " ".join(text.translate(_QUOTE_MARKS).lower().split())


def quote_is_in(quote: str, texts: list[str]) -> bool:
    """Every part of the quote between ellipses is in one of the texts, up to case, curly quote marks, dashes and
    spaces. An empty quote is in no text."""
    haystacks = [_normalized(text) for text in texts if text]
    fragments = [_normalized(part).strip(_FRAGMENT_EDGE) for part in _ELLIPSIS.split(quote or "")]
    fragments = [fragment for fragment in fragments if len(fragment) >= _SHORTEST_FRAGMENT]
    return bool(fragments) and all(any(fragment in haystack for haystack in haystacks) for fragment in fragments)

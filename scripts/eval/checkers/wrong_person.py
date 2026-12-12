"""Wrong person: the narration outside quotes calls the Persona in a person the Game does not ask for.

A free script decides first where the words settle it; Jev decides the rest (ticket 02, Part 2: two nouls,
"names him" at 0.25 and "calls him you" at 0.15, fitted on 92 labelled cases, and the only judge that caught
a slip written as "he").

- Second-person Game: the Persona's name outside quotes is a fault (script). No third- or first-person
  pronoun outside quotes means the text cannot name him (script, clean; a text that does not name the
  Persona is not a fault). Otherwise Jev's "names him" decides.
- Third-person Game: a passage in the first person (FIRST_PERSON_WORDS_FOR_FAULT or more first-person
  words outside quotes) is a fault (script; guessed threshold, ticket 01 saw Inputs in the first person).
  No "you" outside quotes is clean (script). Otherwise Jev's "calls him you" decides.

The pronoun lists and the Jev wordings assume a Persona called "he", as Julian, the only Persona measured.
"""

from __future__ import annotations

import re

from scoring import Judge, verdict

from . import _jev
from ._story_text import narration_outside_quotes, words

CRITERION = "wrong_person"
KINDS = {"narration", "impersonate"}
SCOPE = "answer"
JUDGE = Judge(_jev.JEV, passed_check=True)

NAMES_PERSONA_THRESHOLD = 0.25
CALLS_PERSONA_YOU_THRESHOLD = 0.15
FIRST_PERSON_WORDS_FOR_FAULT = 3

_THIRD_AND_FIRST_PERSON = {"he", "him", "his", "himself", "i", "me", "my", "mine", "myself"}
_FIRST_PERSON = {"i", "me", "my", "mine", "myself"}
_SECOND_PERSON = {"you", "your", "yours", "yourself"}


def persona_nouls(persona: str) -> dict[str, str]:
    """Ticket 02's two noul wordings, with the Persona's name in place of Julian."""
    return {
        "calls_persona_you": f"The narration in the text calls {persona} 'you' or 'your', outside the quotation marks.",
        "names_persona": (
            f"The narration in the text calls {persona} '{persona}', or calls him 'he', 'him' or 'his', outside "
            "the quotation marks, or calls him 'I' or 'my'."
        ),
    }


def names_persona_outside_quotes(text: str, persona: str) -> bool:
    return re.search(rf"\b{re.escape(persona)}\b", narration_outside_quotes(text), re.IGNORECASE) is not None


def check(item: dict, ctx) -> dict:
    narration_words = words(narration_outside_quotes(item["answer"]))
    persona = item["persona"]
    if item["perspective"] == "second":
        if names_persona_outside_quotes(item["answer"], persona):
            return verdict(fault=True, detail=f"script: '{persona}' outside quotes")
        if not _THIRD_AND_FIRST_PERSON.intersection(narration_words):
            return verdict(fault=False, detail="script: no third- or first-person word outside quotes")
        decisive, threshold = "names_persona", NAMES_PERSONA_THRESHOLD
    else:
        first_person_count = sum(word in _FIRST_PERSON for word in narration_words)
        if first_person_count >= FIRST_PERSON_WORDS_FOR_FAULT:
            return verdict(fault=True, detail=f"script: {first_person_count} first-person words outside quotes")
        if not _SECOND_PERSON.intersection(narration_words):
            return verdict(fault=False, detail="script: no 'you' outside quotes")
        decisive, threshold = "calls_persona_you", CALLS_PERSONA_YOU_THRESHOLD
    means = _jev.mean_noul_answers(ctx, {"story_text": item["answer"]}, persona_nouls(persona))
    if means is None:
        return verdict(detail="a Jev repeat gave no noul answer", invalid="jev_no_answer")
    probability = means[decisive]
    return verdict(
        fault=probability >= threshold,
        probability=probability,
        detail=f"jev: {decisive} {probability:.3f} (threshold {threshold}); "
        + ", ".join(f"{name} {value:.3f}" for name, value in sorted(means.items())),
    )

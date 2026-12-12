"""The trial context: every model call of a trial goes through it, the replayed answers
and the checkers' calls alike.

A checker gets it as ``ctx`` (checker contract of prompt-evals ticket 08):

- ``ctx.chat(model, messages, max_tokens, reasoning_effort)`` returns ``{"text",
  "finish_reason", "cost", "reasoning_tokens"}``. An answer cut off at ``max_tokens``
  raises ``CutOff``, and the loop records the verdict as missing with ``invalid:
  "cut_off"``, so a checker never scores a cut-off judge answer.
- ``ctx.jev(state, question, choices=None, nouls=None)`` returns Jev's raw ``answers``.
  ``question`` is either a whole Jev ``questions`` object, sent as it is, or the
  instructions of one question named ``answer``: a Noul when ``choices`` is ``None``, a
  Choice when ``choices`` maps names to texts, and a score scale when ``choices`` is a
  list of levels. ``nouls`` adds Nouls, as a mapping of names to texts or as a list
  (named ``noul_1``, ``noul_2``, ...). With ``question`` ``None``, the Nouls are the only
  questions.
- ``ctx.rubric(name)`` returns the text of ``scripts/eval/rubrics/<name>.md``.

At most ``MAX_IN_FLIGHT`` calls are in flight at once, however many worker threads call.
The context adds up ``usage.opencode.list_cost``. No call starts once the spend has
reached the budget: ``BudgetSpent`` then stops the replay or the scoring pass, which
reports how far it got. Calls already in flight finish, so the spend can pass the budget
by those calls. An answer without a list cost raises ``CostMissing``, because the budget
stop cannot hold without the cost. A provider failure that repeats ``failure_limit`` times
in a row raises ``ProviderFailing``; a single failure raises ``ProviderError`` for its
own call only. Each of the three stops every later call of the context.
"""

from __future__ import annotations

import contextlib
import threading
from pathlib import Path

from errors import TrialStop
from provider import ProviderError, chat_payload, is_cut_off, list_cost_of, read_chat

RUBRICS = Path(__file__).resolve().parent / "rubrics"
FAILURE_LIMIT = 3
MAX_IN_FLIGHT = 4


class BudgetSpent(TrialStop):
    pass


class ProviderFailing(TrialStop):
    pass


class CostMissing(TrialStop):
    pass


class CutOff(Exception):
    def __init__(self):
        super().__init__("the answer was cut off at max_tokens")


def jev_questions(question, choices=None, nouls=None):
    if isinstance(question, dict):
        if choices is not None or nouls:
            raise ValueError("a whole Jev questions object takes no choices or nouls")
        return question
    questions = {}
    if question is None:
        if choices is not None or not nouls:
            raise ValueError("Jev needs a question or nouls")
    elif choices is None:
        questions["answer"] = {"type": "noul", "instructions": question}
    elif isinstance(choices, dict):
        questions["answer"] = {"type": "choice", "instructions": question, "criteria": dict(choices)}
    else:
        questions["answer"] = {"type": "score", "instructions": question, "criteria": list(choices)}
    if isinstance(nouls, dict):
        named = nouls.items()
    else:
        named = ((f"noul_{position}", text) for position, text in enumerate(nouls or [], 1))
    for name, text in named:
        questions[name] = {"type": "noul", "instructions": text}
    return questions


class TrialContext:
    def __init__(
        self,
        provider,
        budget,
        spent=0.0,
        failure_limit=FAILURE_LIMIT,
        rubrics=RUBRICS,
        judge_session=None,
    ):
        self._provider = provider
        self.budget = budget
        self.spent = spent
        self.failures = []
        self._streak = 0
        self._failure_limit = failure_limit
        self._rubrics = Path(rubrics)
        self._judge_session = judge_session
        self._lock = threading.Lock()
        self._in_flight = threading.BoundedSemaphore(MAX_IN_FLIGHT)
        self._meter = threading.local()
        self._stop = None

    @contextlib.contextmanager
    def metered(self):
        """Per thread, so a verdict carries the cost of its own checker calls while other threads call."""
        tally = {"cost": 0.0}
        self._meter.tally = tally
        try:
            yield tally
        finally:
            self._meter.tally = None

    def chat(self, model, messages, max_tokens, reasoning_effort):
        payload = chat_payload(model, messages, max_tokens, reasoning_effort)
        response = self._call(lambda sent: self._provider.chat(sent, session=self._judge_session), payload)
        result = read_chat(response)
        if is_cut_off(result):
            raise CutOff()
        return result

    def answer(self, payload):
        """A cut-off answer comes back in the row, so the replay counts it."""
        response = self._call(self._provider.chat, payload)
        return {**read_chat(response), "response": response}

    def jev(self, state, question, choices=None, nouls=None):
        payload = {"state": state, "questions": jev_questions(question, choices, nouls)}
        return self._call(self._provider.jev, payload).get("answers")

    def rubric(self, name):
        return (self._rubrics / f"{name}.md").read_text(encoding="utf-8")

    def _call(self, send, payload):
        with self._in_flight:
            with self._lock:
                if self._stop:
                    raise type(self._stop)(*self._stop.args)
                if self.spent >= self.budget:
                    raise BudgetSpent(f"the budget is spent: ${self.spent:.4f} of ${self.budget:.2f}")
            try:
                response = send(payload)
            except ProviderError as error:
                self._count_failure(error)
                raise
        with self._lock:
            self._streak = 0
        self._add_cost(list_cost_of(response))
        return response

    def _count_failure(self, error):
        with self._lock:
            self.failures.append(str(error))
            self._streak += 1
            if self._streak >= self._failure_limit:
                self._stop = ProviderFailing(f"{self._streak} provider failures in a row, the last: {error}")
                raise self._stop from error

    def _add_cost(self, cost):
        with self._lock:
            if cost is None:
                self._stop = CostMissing(
                    "OpenCode Go sent an answer without usage.opencode.list_cost, so the budget "
                    "stop cannot be enforced; the trial stops"
                )
                raise self._stop
            self.spent += cost
        tally = getattr(self._meter, "tally", None)
        if tally is not None:
            tally["cost"] += cost

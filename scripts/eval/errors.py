"""The base error of the eval modules: ``loop.py`` catches it once and prints its message.

Each module raises its own subclass, so a test can tell which check refused.
"""

from __future__ import annotations


class EvalError(Exception):
    pass


class TrialStop(EvalError):
    """A stop of the whole replay or scoring pass: no call starts after it, and the same
    command continues the trial later."""

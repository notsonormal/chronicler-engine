"""The worker threads of a replay and of a scoring pass.

The workers take the ready items from a queue and write one JSONL row per finished item as
it comes, so a stopped trial continues where it stopped. A ``TrialStop`` (the budget,
repeated provider failures, a call without a cost) stops every worker before its next
item. An exception that nothing else catches is a stop too, with its message: a worker
that died in silence would leave the trial short with no reason given. The workers do not
limit the calls in flight; the trial context does (``trial_context.py``).
"""

from __future__ import annotations

import threading
from dataclasses import dataclass, field

from errors import TrialStop
from files import append_jsonl


@dataclass
class WorkersOutcome:
    rows: list = field(default_factory=list)
    stop: str | None = None


class StaticQueue:
    """The pending items in order, each one ready as soon as the worker asks."""

    def __init__(self, items):
        self.pending = list(reversed(items))

    def next_ready(self, append_row):
        return self.pending.pop() if self.pending else None

    def record(self, item, row, append_row):
        pass


def run_workers(queue, work, key_of, path, workers):
    """``queue`` gives the ready items (``next_ready``) and learns the finished ones (``record``);
    a list of items goes in a ``StaticQueue``. ``work(item)`` returns the row to append to ``path``."""
    outcome = WorkersOutcome()
    condition = threading.Condition()
    active = 0
    done = False

    def append_row(row):
        append_jsonl(path, row)
        outcome.rows.append(row)

    def take_items():
        nonlocal active, done
        while True:
            with condition:
                while True:
                    if outcome.stop or done:
                        return
                    try:
                        item = queue.next_ready(append_row)
                    except Exception as error:  # noqa: BLE001 - recorded as the stop, never lost
                        outcome.stop = outcome.stop or f"{type(error).__name__} in the queue: {error}"
                        condition.notify_all()
                        return
                    if item is not None:
                        break
                    if active == 0:
                        done = True
                        condition.notify_all()
                        return
                    condition.wait()
                active += 1
            try:
                row = work(item)
            except TrialStop as error:
                with condition:
                    active -= 1
                    outcome.stop = outcome.stop or str(error)
                    condition.notify_all()
                return
            except Exception as error:  # noqa: BLE001 - recorded as the stop, never lost
                with condition:
                    active -= 1
                    outcome.stop = outcome.stop or f"{type(error).__name__} on {key_of(item)}: {error}"
                    condition.notify_all()
                return
            with condition:
                active -= 1
                append_row(row)
                try:
                    queue.record(item, row, append_row)
                except Exception as error:  # noqa: BLE001 - recorded as the stop, never lost
                    outcome.stop = outcome.stop or f"{type(error).__name__} in the queue: {error}"
                    condition.notify_all()
                    return
                condition.notify_all()

    threads = [threading.Thread(target=take_items) for _ in range(max(1, workers))]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    return outcome

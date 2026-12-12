"""The worker threads of a replay and of a scoring pass.

The workers take the pending items in order and write one JSONL row per finished item as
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


def run_workers(items, work, key_of, path, workers):
    """``work(item)`` returns the row to append to ``path``."""
    pending = list(reversed(items))
    outcome = WorkersOutcome()
    lock = threading.Lock()

    def next_item():
        with lock:
            if outcome.stop or not pending:
                return None
            return pending.pop()

    def stop(reason):
        with lock:
            outcome.stop = outcome.stop or reason

    def take_items():
        while (item := next_item()) is not None:
            try:
                row = work(item)
            except TrialStop as error:
                stop(str(error))
                return
            except Exception as error:  # noqa: BLE001 - recorded as the stop, never lost
                stop(f"{type(error).__name__} on {key_of(item)}: {error}")
                return
            with lock:
                append_jsonl(path, row)
                outcome.rows.append(row)

    threads = [threading.Thread(target=take_items) for _ in range(max(1, workers))]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    return outcome

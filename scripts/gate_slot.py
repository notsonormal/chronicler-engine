#!/usr/bin/env python3
"""The gate slot: run one full gate at a time across checkouts (CPU and memory cap).

    python3 scripts/gate_slot.py [--label TEXT] -- <command> [args]

Take the gate slot before `browser_slot.py`, never the reverse, so the two cannot deadlock.
Settings prefix: `CHRONICLER_GATE_SLOT` (see `slot.py`).
"""

import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from slot import Slot  # noqa: E402

SLOT = Slot("CHRONICLER_GATE_SLOT", "gate slot", "chronicler-engine-go-gate-slot", "full gate")

if __name__ == "__main__":
    sys.exit(SLOT.main("Run a command in the gate slot.", "gate_slot.py"))

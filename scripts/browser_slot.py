#!/usr/bin/env python3
"""The browser slot: run one browser test run at a time across checkouts.

    python3 scripts/browser_slot.py [--label TEXT] -- <command> [args]
    with browser_slot.hold("my label"): ...

Settings prefix: `CHRONICLER_BROWSER_SLOT` (see `slot.py`).
"""

import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from slot import Slot  # noqa: E402

SLOT = Slot("CHRONICLER_BROWSER_SLOT", "browser slot", "chronicler-engine-browser-slot", "browser run")
hold = SLOT.hold

if __name__ == "__main__":
    sys.exit(SLOT.main("Run a command in the browser slot.", "browser_slot.py"))

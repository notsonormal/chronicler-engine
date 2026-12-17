"""Mirror of the Rust Options answer parser for the deterministic Options checkers.

The regexes and first-shape-wins order match ``src/application/agents/options/utils/parser.rs``
so a checker judges the exact shapes the engine accepts while keeping the full un-truncated
item list and any leftover text outside the matched options.
"""

from __future__ import annotations

import re

DEFAULT_OPTION_COUNT = 3

SHAPES = (
    ("suggestion_tag", re.compile(r"<suggestion>(.*?)</suggestion>", re.IGNORECASE | re.DOTALL)),
    ("numbered", re.compile(r"^\s*\d+[.)]\s+(.+?)\s*$", re.MULTILINE)),
    ("suggestion_prefix", re.compile(r"suggestion\s+\d+\s*:\s*(.+?)\s*$", re.IGNORECASE | re.MULTILINE)),
)


def option_count_of(item: dict) -> int:
    return int(item.get("option_count") or DEFAULT_OPTION_COUNT)


def parse_options(response: str) -> tuple[str | None, list[str], str]:
    """Return ``(shape, items, leftover)`` for the first shape that yields an item."""
    for name, pattern in SHAPES:
        matches = list(pattern.finditer(response))
        items = [m.group(1).strip() for m in matches if m.group(1).strip()]
        if items:
            parts = []
            cursor = 0
            for match in matches:
                if match.group(1).strip():
                    parts.append(response[cursor : match.start()])
                    cursor = match.end()
            parts.append(response[cursor:])
            leftover = "".join(parts).strip()
            return name, items, leftover
    return None, [], response.strip()

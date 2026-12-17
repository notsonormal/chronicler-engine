"""Outside check of ticket 223: list, for every `SCENARIO:` tag, the test file
and line, the spec file and the heading title of the tagged scenario.

It reads the tag number as `N.M` (before the renumbering) or as a whole number
(after) and finds the heading by that number in the spec file, so it shares no
code with `renumber.py`. The two lists, taken before and after, must be identical.

Run from the repository root:
    python <this file> > before.txt   # before the renumbering
    python <this file> > after.txt    # after it
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[5]
HEADING = re.compile(r"^#{1,6}\s+Scenario\s+(\d+(?:\.\d+)?)\s*:\s*(.*)$")
TAG = re.compile(r"//\s*\[([^\]]+)\]\s*SCENARIO:\s*(\d+(?:\.\d+)?)\s*$")


def titles_of(spec: Path) -> dict[str, list[str]]:
    found: dict[str, list[str]] = {}
    for line in spec.read_text(encoding="utf-8").split("\n"):
        m = HEADING.match(line)
        if m:
            found.setdefault(m.group(1), []).append(m.group(2))
    return found


def main() -> None:
    cache: dict[str, dict[str, list[str]]] = {}
    rows = []
    for path in sorted((ROOT / "tests").rglob("*.rs")):
        for lineno, line in enumerate(path.read_text(encoding="utf-8").split("\n"), start=1):
            m = TAG.search(line)
            if not m:
                continue
            spec, number = m.group(1), m.group(2)
            if spec not in cache:
                cache[spec] = titles_of(ROOT / spec)
            titles = cache[spec].get(number, [])
            title = titles[0] if len(titles) == 1 else f"UNRESOLVED({len(titles)} headings)"
            rows.append(f"{path.relative_to(ROOT)}:{lineno}\t{spec}\t{title}")
    print("\n".join(rows))


if __name__ == "__main__":
    sys.exit(main())

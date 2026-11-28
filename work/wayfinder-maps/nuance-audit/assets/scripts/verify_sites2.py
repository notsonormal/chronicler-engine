"""Check every evidence line of sites-2/*.md against snapshot-2.

An evidence line is `- [E] path:line | token | note`. The token must be on that
line of the snapshot file, or within two lines of it. On a miss, the script prints
the lines of the file that do hold the token, so the line number can be corrected.
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SNAP = ROOT / "snapshot-2"
PATTERN = re.compile(r"^\s*- \[E\] (\S+):(\d+) \| (.+?) \| ")


def main() -> int:
    errors = 0
    total = 0
    targets = sorted((ROOT / "sites-2").glob("*.md"))
    if len(sys.argv) > 1:
        targets = [Path(arg) for arg in sys.argv[1:]]
    for doc in targets:
        for number, text in enumerate(doc.read_text().splitlines(), 1):
            if "[E]" not in text:
                continue
            match = PATTERN.match(text)
            if not match:
                print(f"{doc.name}:{number}: evidence line has the wrong shape")
                errors += 1
                continue
            total += 1
            path, line, token = match.group(1), int(match.group(2)), match.group(3)
            source = SNAP / path
            if not source.is_file():
                print(f"{doc.name}:{number}: no file {path}")
                errors += 1
                continue
            lines = source.read_text().splitlines()
            window = lines[max(0, line - 3): line + 2]
            if any(token in item for item in window):
                continue
            hits = [i for i, item in enumerate(lines, 1) if token in item][:8]
            print(f"{doc.name}:{number}: {path}:{line} lacks `{token}`; found at {hits}")
            errors += 1
    print(f"{total} evidence lines, {errors} errors")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())

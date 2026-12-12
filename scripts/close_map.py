"""Close wayfinder maps: set `Status: closed`, move each map to `work/_closed/`, and rewrite the links and cited paths to it.

A live map is `work/wayfinder-maps/<map>/`, and a closed map is
`work/_closed/<map>/` (`docs/agents/issue-tracker.md`). Several maps close in
one run, so a link from one of them to another resolves after the move.

The incoming links and the `work/wayfinder-maps/<map>…` paths are rewritten in
every `.md` under `work/` and `docs/`, in the root `*.md` files and in every
file under `.agents/skills/`. A path is rewritten in plain text too, not only
in backticks. The moved map gets its outgoing relative links rewritten, so
that they resolve from the new folder. Its other text stays as history, and
so do the other maps in `work/_closed/`.

Exit codes:
    0  every map closed
    1  a map is not a live map, or its folder in `work/_closed/` exists

Run from anywhere:
    python scripts/close_map.py <map> [<map> ...]
"""

from __future__ import annotations

import argparse
import os
import re
import sys
from pathlib import Path

from work_records import (
    CLOSED_MAPS,
    LIVE_MAPS,
    lines_outside_fences,
    rewritable_files,
    rewrite_links_in_text,
    rewrite_path_tokens,
)

ENGINE_ROOT = Path(__file__).resolve().parent.parent
STATUS_LINE = re.compile(r"^Status:[^\n]*")


class MapNotClosable(Exception):
    """The map is not live, has no `Status:` line, or its closed folder already exists."""


def _check_closable(root: Path, slug: str) -> None:
    live = root / LIVE_MAPS / slug
    if not (live / "map.md").is_file():
        raise MapNotClosable(f"map {slug}: {(LIVE_MAPS / slug / 'map.md').as_posix()} does not exist")
    if (root / CLOSED_MAPS / slug).exists():
        raise MapNotClosable(f"map {slug}: {(CLOSED_MAPS / slug).as_posix()} exists already")


def with_closed_status(text: str) -> str:
    """`text` with its first `Status:` line outside fenced code and HTML comments set to `Status: closed`."""
    for line in lines_outside_fences(text):
        status = STATUS_LINE.match(line.text)
        if status and any(start == 0 < end for start, end in line.visible):
            return text[: line.offset] + "Status: closed" + text[line.offset + status.end() :]
    raise MapNotClosable("map.md has no `Status:` line")


def close_maps(root: Path, slugs: list[str]) -> list[Path]:
    """Close every map of `slugs` in one move, and return the new folders."""
    closed_records: dict[Path, str] = {}
    for slug in slugs:
        _check_closable(root, slug)
        record = root / LIVE_MAPS / slug / "map.md"
        try:
            closed_records[record] = with_closed_status(record.read_text(encoding="utf-8"))
        except MapNotClosable as error:
            raise MapNotClosable(f"map {slug}: {error}") from error
    for record, text in closed_records.items():
        record.write_text(text, encoding="utf-8")
    moves = {root / LIVE_MAPS / slug: root / CLOSED_MAPS / slug for slug in slugs}
    for file in rewritable_files(root):
        try:
            text = file.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        moved = any(file.is_relative_to(old) for old in moves)
        rewritten = text if moved else rewrite_path_tokens(text, moves, root)
        if file.suffix == ".md":
            rewritten = rewrite_links_in_text(file, rewritten, moves)
        if rewritten != text:
            file.write_text(rewritten, encoding="utf-8")
    (root / CLOSED_MAPS).mkdir(parents=True, exist_ok=True)
    for old, new in moves.items():
        os.replace(old, new)
    return list(moves.values())


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("maps", nargs="+", metavar="map", help="the folder name of a map in work/wayfinder-maps/")
    parser.add_argument("--root", type=Path, default=ENGINE_ROOT, help="repo root (default: this checkout)")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    try:
        closed = close_maps(root, [slug.rstrip("/") for slug in args.maps])
    except MapNotClosable as error:
        print(error, file=sys.stderr)
        return 1
    for folder in closed:
        print(folder.relative_to(root).as_posix())
    return 0


if __name__ == "__main__":
    sys.exit(main())

#!/usr/bin/env python3
"""Delete Go build cache entries unused for 24 hours.

    python3 scripts/trim_go_cache.py

Go only trims entries after five days (not configurable), which lets repeated edits fill the disk.
Go updates an entry's mtime at most once an hour on use, so a 24-hour cutoff never touches an
active build.
"""
import shutil
import stat
import subprocess
import time
from pathlib import Path

MAX_IDLE = 24 * 60 * 60


def size_of(path: Path) -> int:
    if path.is_dir():
        return sum(size_of(child) for child in path.iterdir())
    return path.stat().st_size


def trim(cache: Path, cutoff: float) -> tuple:
    freed = kept = 0
    for number in range(256):
        folder = cache / f"{number:02x}"
        if not folder.is_dir():
            continue
        for entry in list(folder.iterdir()):
            if not entry.name.endswith(("-a", "-d")):
                continue
            try:
                info = entry.stat()
                size = size_of(entry)
                if info.st_mtime >= cutoff:
                    kept += size
                    continue
                if stat.S_ISDIR(info.st_mode):
                    shutil.rmtree(entry)
                else:
                    entry.unlink()
                freed += size
            except FileNotFoundError:
                pass  # Go or another trim deleted it first.
    return freed, kept


def main() -> None:
    cache = Path(subprocess.run(["go", "env", "GOCACHE"], capture_output=True, text=True, check=True).stdout.strip())
    freed, kept = trim(cache, time.time() - MAX_IDLE)
    print(f"Go build cache: freed {freed / 1e9:.1f} GB, kept {kept / 1e9:.1f} GB")


if __name__ == "__main__":
    main()

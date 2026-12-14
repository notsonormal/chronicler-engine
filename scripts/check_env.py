"""List the keys of a checkout's ``.env`` with the length of each value, and never the values.

Run ``python scripts/check_env.py`` inside a checkout to learn which keys the server will load
there, without reading the secrets. A linked worktree with no ``.env`` of its own gets the main
checkout's file from ``python build.py run`` (``_link_main_env`` in ``build.py``), so the script
then lists that file. It exits 1 when neither file exists.

The parser is a port of the one in the server's ``dotenv`` crate (0.15): quotes, escapes and
``$VAR`` substitution count toward the length as the server sees them. The crate stops at the first
line it cannot parse, and the server ignores that error, so no key below such a line loads. The
report names that line by number only. A variable already set in the server's environment wins
over the file; the script cannot see the server's environment, so it does not report this.
"""

from __future__ import annotations

import os
import subprocess
import sys
from dataclasses import dataclass, field
from pathlib import Path

import target_seed


class _LineError(Exception):
    pass


@dataclass
class Parsed:
    """The keys the server loads, in file order, and the 1-based number of the line that stopped it."""

    lengths: list[tuple[str, int]] = field(default_factory=list)
    bad_line: int | None = None


def parse(text: str, environ: dict[str, str] | None = None) -> Parsed:
    """A key set twice keeps the first value, because ``dotenv`` never overwrites a set variable."""
    # A copy: the crate sets each loaded key in the environment, and a later ``$KEY`` reads it there.
    environ = dict(os.environ if environ is None else environ)
    substitutions: dict[str, str] = {}
    result = Parsed()
    seen: set[str] = set()
    for number, line in enumerate(text.split("\n"), start=1):
        try:
            pair = _parse_line(line.rstrip("\r"), substitutions, environ)
        except _LineError:
            result.bad_line = number
            break
        if pair is None:
            continue
        key, value = pair
        substitutions[key] = value
        environ.setdefault(key, value)
        if key not in seen:
            seen.add(key)
            result.lengths.append((key, len(value)))
    return result


def _parse_line(line: str, substitutions: dict[str, str], environ: dict[str, str]):
    rest = line.rstrip().lstrip()
    if not rest or rest.startswith("#"):
        return None
    key, rest = _parse_key(rest)
    rest = rest.lstrip()
    if key == "export" and not rest.startswith("="):
        key, rest = _parse_key(rest)
        rest = rest.lstrip()
    if not rest.startswith("="):
        raise _LineError
    rest = rest[1:].lstrip()
    if not rest or rest.startswith("#"):
        return key, ""
    return key, _parse_value(rest, substitutions, environ)


def _parse_key(text: str) -> tuple[str, str]:
    if not text[:1] or not (text[0].isascii() and (text[0].isalpha() or text[0] == "_")):
        raise _LineError
    end = 0
    while end < len(text) and text[end].isascii() and (text[end].isalnum() or text[end] in "_."):
        end += 1
    return text[:end], text[end:]


def _parse_value(text: str, substitutions: dict[str, str], environ: dict[str, str]) -> str:
    """Mirrors ``parse_value`` in ``dotenv-0.15.0/src/parse.rs``, branch for branch."""
    strong = weak = escaped = expecting_end = False
    out: list[str] = []
    mode = None  # None, "block" for $NAME, or "braced" for ${NAME}
    name: list[str] = []

    def substitute():
        var = "".join(name)
        name.clear()
        out.append(environ[var] if var in environ else substitutions.get(var, ""))

    for c in text:
        if expecting_end:
            if c in " \t":
                continue
            if c == "#":
                break
            raise _LineError
        elif escaped:
            if c in "\\'\"$ ":
                out.append(c)
            elif c == "n":
                out.append("\n")
            else:
                raise _LineError
            escaped = False
        elif strong:
            if c == "'":
                strong = False
            else:
                out.append(c)
        elif mode is not None:
            if c.isalnum():
                name.append(c)
            elif mode == "block":
                if c == "{" and not name:
                    mode = "braced"
                else:
                    substitute()
                    if c == "$":
                        mode = "block"
                    else:
                        mode = None
                        out.append(c)
            elif c == "}":
                mode = None
                substitute()
            else:
                name.append(c)
        elif c == "$":
            mode = "block"
        elif weak:
            if c == '"':
                weak = False
            elif c == "\\":
                escaped = True
            else:
                out.append(c)
        elif c == "'":
            strong = True
        elif c == '"':
            weak = True
        elif c == "\\":
            escaped = True
        elif c in " \t":
            expecting_end = True
        else:
            out.append(c)
    if mode == "braced" or strong or weak:
        raise _LineError
    substitute()
    return "".join(out)


def _checkout_root(cwd: Path) -> Path:
    result = subprocess.run(
        ["git", "rev-parse", "--show-toplevel"], cwd=cwd, capture_output=True, text=True
    )
    return Path(result.stdout.strip()) if result.returncode == 0 else cwd


def report(root: Path, main_root: Path) -> tuple[int, list[str]]:
    """Return the exit code and the lines to print for the checkout at ``root``."""
    env_path = root / ".env"
    lines: list[str] = []
    if not env_path.is_file():
        lines.append(f"No .env in {root}.")
        main_env = main_root / ".env"
        if main_root.resolve() == root.resolve() or not main_env.is_file():
            return 1, lines
        lines.append(f"`python build.py run` links the main checkout's file here: {main_env}")
        env_path = main_env
    elif env_path.is_symlink():
        lines.append(f"{env_path} (link to {env_path.resolve()}):")
    else:
        lines.append(f"{env_path}:")
    parsed = parse(env_path.read_text(encoding="utf-8"))
    if not parsed.lengths and parsed.bad_line is None:
        lines.append("  no keys")
    for key, length in parsed.lengths:
        unit = "character" if length == 1 else "characters"
        note = " (empty)" if length == 0 else ""
        lines.append(f"  {key}, {length} {unit}{note}")
    if parsed.bad_line is not None:
        lines.append(
            f"  line {parsed.bad_line} does not parse: the server loads no key from it or below it"
        )
    return 0, lines


def main() -> int:
    root = _checkout_root(Path.cwd())
    code, lines = report(root, target_seed.worktree_roots(root)[0])
    print("\n".join(lines))
    return code


if __name__ == "__main__":
    sys.exit(main())

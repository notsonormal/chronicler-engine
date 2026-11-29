"""Enforce test structure rules: no inline test modules, every *_tests.rs registered and paired, no ignored test."""

import re
import sys
from pathlib import Path


def check_inline_test_blocks(src: Path) -> list[str]:
    errors: list[str] = []

    for rs_file in src.rglob("*.rs"):
        content = rs_file.read_text(encoding="utf-8")
        for _ in re.finditer(r"#\[cfg\(test\)\]\s*mod\s+\w+\s*\{", content):
            errors.append(f"Inline test block found: {rs_file}")

    return errors


def find_module_root(tests_file: Path) -> list[Path]:
    """Find candidate declaration files for a `*_tests.rs` file.

    A directory `foo/` is declared either by `foo/mod.rs` (inside `foo/`) or by
    `foo.rs` in the parent directory. For files at the crate root (`src/`),
    the declaration lives in `lib.rs` / `main.rs`. Return all candidates that
    exist so the caller can search each.
    """
    candidates: list[Path] = []
    parent = tests_file.parent

    mod_rs = parent / "mod.rs"
    if mod_rs.exists():
        candidates.append(mod_rs)

    parent_name = parent.name
    parent_rs = parent.parent / f"{parent_name}.rs"
    if parent_rs.exists():
        candidates.append(parent_rs)

    if parent.name == "src":
        for crate_root in (parent / "lib.rs", parent / "main.rs"):
            if crate_root.exists():
                candidates.append(crate_root)

    return candidates


def check_tests_registration(src: Path) -> list[str]:
    """Every `*_tests.rs` file must be declared as `mod <stem>;` in its module root.

    An undeclared tests file is never compiled, so its tests never run.
    """
    errors: list[str] = []

    for tests_file in src.rglob("*_tests.rs"):
        stem = tests_file.stem
        module_roots = find_module_root(tests_file)
        if not module_roots:
            errors.append(
                f"No module root found for {tests_file} "
                f"(expected sibling mod.rs or parent {stem.rsplit('_', 1)[0]}.rs)"
            )
            continue

        pattern = rf"\bmod\s+{re.escape(stem)}\b"
        registered = any(
            re.search(pattern, root.read_text(encoding="utf-8")) for root in module_roots
        )
        if not registered:
            roots_str = " or ".join(str(r) for r in module_roots)
            errors.append(
                f"{tests_file.name} not registered in {roots_str} "
                f"(missing `mod {stem};` declaration)"
            )

    return errors


PAIRING_EXEMPT_BASES = ("integration", "mod", "e2e", "system")


def check_test_file_naming(src: Path) -> list[str]:
    """A unit-test file in src/ ends in `_tests.rs`, never in the singular `_test.rs`."""
    errors: list[str] = []
    for rs_file in sorted(src.rglob("*_test.rs")):
        if rs_file.name.startswith("test_"):
            continue
        base = rs_file.name.removesuffix("_test.rs")
        errors.append(f"{rs_file}: test file uses singular 'test' suffix, expected {base}_tests.rs")
    return errors


def check_test_file_pairing(src: Path) -> list[str]:
    """Every `*_tests.rs` file in src/ sits beside its `<base>.rs` or its `<base>/mod.rs`."""
    errors: list[str] = []
    for tests_file in sorted(src.rglob("*_tests.rs")):
        base = tests_file.name.removesuffix("_tests.rs")
        if base in PAIRING_EXEMPT_BASES:
            continue
        parent = tests_file.parent
        if (parent / f"{base}.rs").exists() or (parent / base / "mod.rs").is_file():
            continue
        errors.append(
            f"{tests_file}: orphan test file - no matching {base}.rs or {base}/mod.rs found"
        )
    return errors


_RUST_TOKEN = re.compile(
    r"""
      (?P<line_comment>//[^\n]*)
    | (?P<block_comment>/\*)
    | (?P<raw_string>b?r(?P<hashes>\#*)")
    | (?P<string>b?")
    | (?P<char>b?'(?:\\.|[^\\'\n])')
    """,
    re.VERBOSE,
)


def blank_comments_and_literals(source: str) -> str:
    """The source with every comment and every string or char literal replaced by spaces.

    Newlines stay, so an offset keeps its line. A lifetime such as `'a` is code.
    """
    out: list[str] = []
    index = 0
    length = len(source)

    def blank(text: str) -> str:
        return "".join("\n" if ch == "\n" else " " for ch in text)

    while index < length:
        match = _RUST_TOKEN.search(source, index)
        if match is None:
            out.append(source[index:])
            break
        start = match.start()
        if start > 0 and match.lastgroup in ("raw_string", "string", "char"):
            before = source[start - 1]
            if before.isalnum() or before == "_":
                out.append(source[index : start + 1])
                index = start + 1
                continue
        out.append(source[index:start])
        kind = match.lastgroup
        if kind == "line_comment":
            end = match.end()
        elif kind == "block_comment":
            depth, end = 1, match.end()
            while depth and end < length:
                if source.startswith("/*", end):
                    depth, end = depth + 1, end + 2
                elif source.startswith("*/", end):
                    depth, end = depth - 1, end + 2
                else:
                    end += 1
        elif kind == "raw_string":
            closing = '"' + match.group("hashes")
            found = source.find(closing, match.end())
            end = length if found < 0 else found + len(closing)
        elif kind == "string":
            end = match.end()
            while end < length and source[end] != '"':
                end += 2 if source[end] == "\\" else 1
            end = min(end + 1, length)
        else:
            end = match.end()
        out.append(blank(source[start:end]))
        index = end
    return "".join(out)


_IGNORE_ATTRIBUTE = re.compile(r"#\s*\[\s*ignore\b")
_CFG_ATTR = re.compile(r"#\s*\[\s*cfg_attr\s*\(")
_FN_NAME = re.compile(r"\bfn\s+(\w+)")
_ITEM_HEADER_LIMIT = 40


def _cfg_attr_ignores(code: str, open_paren: int) -> bool:
    """`cfg_attr(<predicate>, .., ignore, ..)`: an attribute after the predicate is `ignore`."""
    depth, index, items, start = 1, open_paren + 1, [], open_paren + 1
    while index < len(code) and depth:
        char = code[index]
        if char in "([{":
            depth += 1
        elif char in ")]}":
            depth -= 1
        if (char == "," and depth == 1) or depth == 0:
            items.append(code[start:index])
            start = index + 1
        index += 1
    return any(re.match(r"\s*ignore\b", item) for item in items[1:])


def _attribute_end(code: str, hash_index: int) -> int:
    """The index after the `#[..]` or `#![..]` that starts at `hash_index`."""
    index = code.find("[", hash_index)
    depth = 0
    while index < len(code):
        if code[index] == "[":
            depth += 1
        elif code[index] == "]":
            depth -= 1
            if depth == 0:
                return index + 1
        index += 1
    return len(code)


def _item_after_attributes(code: str, attribute_start: int) -> str:
    """The name of the item an attribute at `attribute_start` is on: the fn name, or the item header (`mod tests`)."""
    index = attribute_start
    while True:
        while index < len(code) and code[index].isspace():
            index += 1
        if not code.startswith("#", index):
            break
        index = _attribute_end(code, index)
    header = re.split(r"[{;]", code[index:], maxsplit=1)[0]
    fn_name = _FN_NAME.search(header)
    if fn_name:
        return fn_name.group(1)
    header = " ".join(header.split())
    return header[:_ITEM_HEADER_LIMIT] if header else "?"


def find_ignored_tests(source: str) -> list[tuple[int, str]]:
    """The line and item name of each `#[ignore]`, also through `cfg_attr`.

    The name is the fn the attribute is on. On an item that is no fn, it is the item header.
    """
    code = blank_comments_and_literals(source)
    starts = [match.start() for match in _IGNORE_ATTRIBUTE.finditer(code)]
    starts += [
        match.start() for match in _CFG_ATTR.finditer(code) if _cfg_attr_ignores(code, match.end() - 1)
    ]
    return [
        (code.count("\n", 0, start) + 1, _item_after_attributes(code, start))
        for start in sorted(starts)
    ]


def check_no_ignored_tests(root: Path, exempt: tuple[str, ...] = ()) -> list[str]:
    """No `#[ignore]`d test, also through `cfg_attr`. Only the real-provider suite ignores tests.

    An ignored test outside `exempt` hides a failure from the gate.
    """
    errors: list[str] = []
    for rs_file in sorted(root.rglob("*.rs")):
        if any(part in exempt for part in rs_file.relative_to(root).parts[:1]):
            continue
        for line, name in find_ignored_tests(rs_file.read_text(encoding="utf-8")):
            errors.append(
                f"{rs_file}:{line}: `{name}` is `#[ignore]`d. Fix the test or delete it; only "
                "the real-provider suite in `tests/llm/` ignores tests."
            )
    return errors


def check() -> int:
    src = Path("src")
    if not src.exists():
        print("ERROR: src/ directory not found.")
        return 1

    errors: list[str] = []
    errors.extend(check_inline_test_blocks(src))
    errors.extend(check_tests_registration(src))
    errors.extend(check_test_file_naming(src))
    errors.extend(check_test_file_pairing(src))
    errors.extend(check_no_ignored_tests(src))

    tests_dir = Path("tests")
    if tests_dir.exists():
        errors.extend(check_tests_registration(tests_dir))
        errors.extend(check_no_ignored_tests(tests_dir, exempt=("llm",)))

    if errors:
        print("TEST STRUCTURE VIOLATIONS:")
        for e in errors:
            print(f"  {e}")
        print(
            "\nAll unit tests must live in separate files, every `*_tests.rs` file must be "
            "declared in its module root and sit beside its source file, and no test is "
            "`#[ignore]`d outside `tests/llm/`. See AGENTS.md for the standard."
        )
        return 1

    print("Test structure OK.")
    return 0


if __name__ == "__main__":
    sys.exit(check())

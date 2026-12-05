#!/usr/bin/env python3
"""Ticket 29: the script check of the spec-first test rule.

Usage: spec_first.py [--src DIR]   (DIR: the checkout whose src/ and tests/ hold the test bodies;
                                    default: the main checkout. Its tests must match commit 2c629fe0.)

Reads cover.json, matrix.json.gz and verdicts.tsv beside this script. Writes:

- spec_first.tsv: one row per non-spec candidate (a test with no SCENARIO tag that is not in
  cover_with_tags_extra). Columns: test, file, batch (the production file it mainly tests),
  verdict, unique_asserted (the literal values it asserts that no spec test asserts),
  unique_input (the literal values in the rest of its body that no spec test uses),
  nonspec_mutants (caught mutants that no spec test catches), exception, format, asset20_group.
- spec_first_flags.tsv: one row per flagged spec test, for the mechanical checks of ticket 29.
- spec_first_kill.txt: the kill test against the 86 delete and 148 read-keep verdicts of asset 20.

Proposed verdicts, in order:
  keep-exception  the test calls a named exception function of tests/STRATEGY.md (EXCEPTIONS), or
                  it is a unit test under src/application/agents/ that catches a mutant in a
                  parser of model answers (PARSERS).
  keep-format     the test checks a stored or data-file format (serde, SQL, data/), and asserts a
                  value no spec test asserts.
  read            it asserts a literal value that no spec test asserts and that its dominator does
                  not assert either; a person reads it before any verdict.
  delete          every value it asserts is asserted by a spec test, or by its dominator (a test
                  that catches all its mutants) when that dominator is not itself a delete.

A literal is a string, char or number, or an enum path such as `Direction::North`. Trivial values
(0, 1, 2, true, false, the empty string) count as asserted by every test. A string counts as
asserted by the spec tests when it is a substring of a spec-asserted string, or the other way
round (3 characters or more).

The spec-test flags:
  status-only     every assertion of the test names a status code, and no assertion reads a body,
                  a header, a model call or a read of the application.
  twin            another spec test (twin-other-spec: of another spec file, so often another route) of another scenario has the same assertion skeleton (its
                  assertions with the literals blanked) and the same body skeleton, with other
                  literal values.
"""
from __future__ import annotations

import argparse
import collections
import gzip
import json
import re
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
MAIN = HERE.parents[4]

# The named exceptions of tests/STRATEGY.md: production file -> the functions whose edge inputs
# no spec scenario reaches. "*" means every test of the file.
EXCEPTIONS: dict[str, set[str]] = {
    "src/domain/model/history_cut.rs": {"*"},
    "src/application/prompting/token_budget.rs": {"*"},
    "src/application/prompting/assembler.rs": {"reserve_cut", "history_space", "overflow", "input_limit"},
    "src/domain/model/utils/game_rules.rs": {"*"},
    "src/domain/model/trigger.rs": {"check_condition"},
    "src/application/prompting/builders/sections.rs": {"sanitize_for_prompt"},
    "src/adapters/driven/llm/transport/utils/response.rs": {"failure_body_head", "handle_response"},
    "src/application/agents/options/utils/parser.rs": {"*"},
    "src/application/agents/quantifier/utils/parser.rs": {"*"},
    "src/application/agents/memory/parser.rs": {"*"},
}

# The parsers of model answers (owner, 2026-12-04): their tests also run through the agent, so a
# unit test under src/application/agents/ that catches a mutant in a parser file tests the parser.
PARSERS = {
    "src/application/agents/options/utils/parser.rs",
    "src/application/agents/quantifier/utils/parser.rs",
    "src/application/agents/memory/parser.rs",
}

TRIVIAL = {"0", "1", "2", "true", "false", '""', "None"}

STR_RE = re.compile(r'r(#*)"(.*?)"\1|b?"((?:[^"\\]|\\.)*)"|\'((?:[^\'\\]|\\.))\'', re.S)
NUM_RE = re.compile(r"(?<![\w.])-?\d[\d_]*(?:\.\d+)?(?:u8|u16|u32|u64|usize|i32|i64|f32|f64)?\b")
PATH_RE = re.compile(r"\b([A-Z]\w*::[A-Z]\w*)\b")
ASSERT_RE = re.compile(r"\b(?:prop_)?(?:debug_)?assert\w*!?\s*[(\[]|\.(?:contains|starts_with|ends_with)\s*\(")
FORMAT_RE = re.compile(
    r"serde_json::(?:to_string|to_value|from_str|from_value|json)|json!\s*\(|"
    r"\bSELECT\b|\bINSERT\b|PRAGMA|toml::|\bdata/|include_str!|\.json\""
)


def strip_comments(text: str) -> str:
    out, i, n = [], 0, len(text)
    while i < n:
        if text.startswith("//", i):
            j = text.find("\n", i)
            i = n if j < 0 else j
            continue
        if text.startswith("/*", i):
            j = text.find("*/", i)
            i = n if j < 0 else j + 2
            continue
        m = STR_RE.match(text, i)
        if m and text[i] in "rb\"'" and (text[i] != "'" or m.group(4) is not None):
            if text[i] == "r" and i > 0 and (text[i - 1].isalnum() or text[i - 1] == "_"):
                out.append(text[i]); i += 1; continue
            if text[i] == "b" and i > 0 and (text[i - 1].isalnum() or text[i - 1] == "_"):
                out.append(text[i]); i += 1; continue
            out.append(m.group(0)); i = m.end(); continue
        out.append(text[i]); i += 1
    return "".join(out)


def balanced(text: str, start: int, open_ch: str, close_ch: str) -> int:
    """Index just past the bracket that closes the one at `start`, skipping string literals."""
    depth, i, n = 0, start, len(text)
    while i < n:
        c = text[i]
        if c in "\"r" or (c == "'" and STR_RE.match(text, i) and STR_RE.match(text, i).group(4) is not None):
            m = STR_RE.match(text, i)
            if m and (c != "r" or (i == 0 or not (text[i - 1].isalnum() or text[i - 1] == "_"))):
                i = m.end(); continue
        if c == open_ch:
            depth += 1
        elif c == close_ch:
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1
    return n


_FILES: dict[str, str] = {}


def source(root: Path, rel: str) -> str:
    if rel not in _FILES:
        p = root / rel
        _FILES[rel] = strip_comments(p.read_text()) if p.exists() else ""
    return _FILES[rel]


def body_of(root: Path, rec: dict) -> str:
    name = rec["test"].split("::")[-1]
    text = source(root, rec["file"])
    m = re.search(r"\bfn\s+" + re.escape(name) + r"\b", text)
    if not m:
        return ""
    brace = text.find("{", m.end())
    # proptest! bodies: `fn name(args in strategy) { ... }` still opens with the first brace after
    # the argument list, so skip the parenthesised argument list first.
    paren = text.find("(", m.end())
    if 0 <= paren < brace:
        brace = text.find("{", balanced(text, paren, "(", ")"))
    return text[brace: balanced(text, brace, "{", "}")]


def split_args(inner: str) -> list[str]:
    """The top-level comma-separated arguments of a call, skipping strings and brackets."""
    args, depth, cur, i = [], 0, [], 0
    while i < len(inner):
        c = inner[i]
        m = STR_RE.match(inner, i) if c in "\"r'" else None
        if m and (c != "'" or m.group(4) is not None) and (c != "r" or i == 0 or not (inner[i - 1].isalnum() or inner[i - 1] == "_")):
            cur.append(m.group(0)); i = m.end(); continue
        if c in "([{":
            depth += 1
        elif c in ")]}":
            depth -= 1
        elif c == "," and depth == 0:
            args.append("".join(cur)); cur = []; i += 1; continue
        if c == "|" and depth == 0:
            pass
        cur.append(c); i += 1
    if "".join(cur).strip():
        args.append("".join(cur))
    return args


# How many leading arguments of an assertion macro are compared values; the rest is the message.
VALUE_ARGS = {"assert": 1, "debug_assert": 1, "prop_assert": 1, "assert_eq": 2, "assert_ne": 2,
              "prop_assert_eq": 2, "prop_assert_ne": 2, "debug_assert_eq": 2, "assert_matches": 2}


def assert_spans(body: str) -> list[str]:
    """The compared values of each assertion, without its failure message."""
    spans = []
    for m in ASSERT_RE.finditer(body):
        open_at = m.end() - 1
        oc, cc = (body[open_at], ")" if body[open_at] == "(" else "]")
        end = balanced(body, open_at, oc, cc)
        head = re.match(r"\.?(\w+)", body[m.start():]).group(1)
        args = split_args(body[open_at + 1: end - 1])
        keep = VALUE_ARGS.get(head) if body[m.start(): open_at].rstrip().endswith("!") else None
        if keep is not None:
            args = args[:keep]
        spans.append(head + "(" + ",".join(args) + ")")
    return spans


def literals(text: str) -> set[str]:
    vals: set[str] = set()
    for m in STR_RE.finditer(text):
        if m.group(4) is not None:
            vals.add("'" + m.group(4) + "'")
        else:
            s = m.group(2) if m.group(2) is not None else m.group(3)
            vals.add('"' + s + '"')
    no_str = STR_RE.sub(" ", text)
    for m in NUM_RE.finditer(no_str):
        v = re.sub(r"(u8|u16|u32|u64|usize|i32|i64|f32|f64)$", "", m.group(0)).replace("_", "")
        vals.add(v)
    for m in PATH_RE.finditer(no_str):
        vals.add(m.group(1))
    for w in ("true", "false", "None"):
        if re.search(r"\b" + w + r"\b", no_str):
            vals.add(w)
    return vals


def skeleton(text: str) -> str:
    t = STR_RE.sub('"_"', text)
    t = NUM_RE.sub("N", t)
    return re.sub(r"\s+", "", t)


def covered(value: str, pool: set[str], pool_strings: list[str]) -> bool:
    if value in TRIVIAL or value in pool:
        return True
    if value.startswith('"') and len(value) >= 5:
        inner = value[1:-1]
        return any(inner in s or (len(s) >= 3 and s in inner) for s in pool_strings)
    return False


def production_file(rec: dict, mutant_files: collections.Counter, root: Path) -> str:
    f = rec["file"]
    if f.startswith("src/") and f.endswith("_tests.rs"):
        cand = f[: -len("_tests.rs")] + ".rs"
        if (root / cand).exists():
            return cand
        cand = f[: -len("_tests.rs")] + "/mod.rs"
        if (root / cand).exists():
            return cand
    if mutant_files:
        return mutant_files.most_common(1)[0][0]
    return f


def exception_of(prod: str, body: str, rec: dict, mutant_files: collections.Counter) -> str:
    if rec["file"].startswith("src/application/agents/"):
        hit_parsers = sorted(f for f in mutant_files if f in PARSERS)
        if hit_parsers:
            return " ".join(hit_parsers)
    funcs = EXCEPTIONS.get(prod)
    if not funcs:
        return ""
    if "*" in funcs or rec["proptest"]:
        return prod
    hit = sorted(f for f in funcs if re.search(r"\b" + f + r"\b", body) or f in rec["test"])
    return f"{prod}:{'/'.join(hit)}" if hit else ""


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--src", default=str(MAIN))
    root = Path(ap.parse_args().src)

    cover = json.loads((HERE / "cover.json").read_text())
    matrix = json.load(gzip.open(HERE / "matrix.json.gz"))
    groups = {}
    for line in (HERE / "verdicts.tsv").read_text().splitlines()[1:]:
        parts = line.split("\t")
        groups[parts[0]] = parts[3]

    recs = {r["test"]: r for r in cover["records"]}
    extra = set(cover["cover_with_tags_extra"])
    spec = {t for t, r in recs.items() if r["tags"]}

    caught_by: dict[str, set[str]] = collections.defaultdict(set)
    mutant_file: dict[str, str] = {}
    for m in matrix["mutants"]:
        if m["outcome"] != "CaughtMutant":
            continue
        mutant_file[m["name"]] = m["file"]
        for t in m["failing_tests"]:
            caught_by[t].add(m["name"])
    spec_caught = set().union(*(caught_by[t] for t in spec))

    bodies = {t: body_of(root, r) for t, r in recs.items()}
    missing = [t for t, b in bodies.items() if not b]
    asserted = {t: set().union(*(literals(s) for s in assert_spans(b))) if b else set() for t, b in bodies.items()}
    used = {t: literals(b) for t, b in bodies.items()}

    spec_pool = set().union(*(asserted[t] for t in spec))
    spec_strings = [v[1:-1] for v in spec_pool if v.startswith('"')]
    spec_used = set().union(*(used[t] for t in spec))
    spec_used_strings = [v[1:-1] for v in spec_used if v.startswith('"')]

    candidates = [t for t in recs if t not in spec and t not in extra]

    rows: dict[str, dict] = {}
    for t in candidates:
        r, b = recs[t], bodies[t]
        files = collections.Counter(mutant_file[m] for m in caught_by[t])
        prod = production_file(r, files, root)
        uniq_a = sorted(v for v in asserted[t] if not covered(v, spec_pool, spec_strings))
        uniq_u = sorted(v for v in used[t] - asserted[t] if not covered(v, spec_used, spec_used_strings))
        exc = exception_of(prod, b, r, files)
        fmt = bool(FORMAT_RE.search(b)) or groups.get(t) == "zero-serde"
        rows[t] = dict(
            test=t, file=r["file"], batch=prod, uniq_a=uniq_a, uniq_u=uniq_u,
            nonspec=len(caught_by[t] - spec_caught), exception=exc, format=fmt,
            group=groups.get(t, ""), dominator=r["dominator"],
        )

    # Verdicts, dominators first: a dominator covers a test's assertions only when it is kept.
    verdict: dict[str, str] = {}

    def decide(t: str, seen: frozenset = frozenset()) -> str:
        if t in verdict:
            return verdict[t]
        if t not in rows:
            return "keep"  # a spec test or one of the 129: kept by the rule
        row = rows[t]
        if row["exception"]:
            v = "keep-exception"
        elif row["format"] and row["uniq_a"]:
            v = "keep-format"
        elif not row["uniq_a"]:
            v = "delete"
        else:
            v = "read"
            dom = row["dominator"]
            if dom and dom not in seen and dom in bodies:
                left = [x for x in row["uniq_a"] if x not in asserted[dom]]
                if not left and not decide(dom, seen | {t}).startswith(("delete", "read")):
                    v = "delete"
                elif not left and decide(dom, seen | {t}) == "read":
                    v = "read"  # its dominator is read first; this one follows its outcome
        verdict[t] = v
        return v

    for t in candidates:
        decide(t)

    with open(HERE / "spec_first.tsv", "w") as out:
        out.write("test\tfile\tbatch\tverdict\tunique_asserted\tunique_input\tnonspec_mutants\texception\tformat\tasset20_group\n")
        for t in sorted(candidates, key=lambda t: (rows[t]["batch"], t)):
            row = rows[t]
            out.write("\t".join([
                t, row["file"], row["batch"], verdict[t], " ".join(" ".join(row["uniq_a"]).split())[:400],
                " ".join(" ".join(row["uniq_u"]).split())[:400], str(row["nonspec"]), row["exception"],
                "yes" if row["format"] else "", row["group"],
            ]) + "\n")

    # Kill test against the reading of asset 20.
    dels = [t for t, g in groups.items() if g == "delete"]
    keeps = [t for t, g in groups.items() if g == "read-distinct"]
    lines = ["Kill test: the script's verdict for the tests read in asset 20", ""]
    for label, ts in (("asset-20 delete (86)", dels), ("asset-20 read keep, pins its own input (148)", keeps)):
        c = collections.Counter(verdict.get(t, "not a candidate (in the 129)") for t in ts)
        lines.append(f"{label}: " + ", ".join(f"{k} {v}" for k, v in sorted(c.items())))
    # Other signals, to see whether any literal measure separates the two groups.
    pairs = json.loads((HERE / "pairs.json").read_text())

    def dominators(t: str) -> list[str]:
        c = caught_by[t]
        if not c:
            return [o for o in recs if o != t and recs[o]["file"] == recs[t]["file"]]
        return [o for o in recs if o != t and c <= caught_by[o]]

    def share(ts: list[str], test) -> str:
        n = sum(1 for t in ts if test(t))
        return f"{n}/{len(ts)} ({100 * n // len(ts)} %)"

    def no_unique_vs_dominators(t: str) -> bool:
        pool = set().union(set(), *(asserted[o] for o in dominators(t)))
        return all(covered(v, spec_pool, spec_strings) or v in pool for v in asserted[t])

    def no_unique_vs_pair(t: str) -> bool:
        p = pairs.get(t, {}).get("best_same_file_dominator")
        return bool(p) and not (asserted[t] - TRIVIAL - asserted[p])

    def no_unique_input_vs_pair(t: str) -> bool:
        p = pairs.get(t, {}).get("best_same_file_dominator")
        return bool(p) and not (used[t] - TRIVIAL - used[p])

    lines.append("")
    lines.append("Share of each group with no unique literal, by measure (delete group / keep group):")
    for label, test in (
        ("asserted, vs spec tests only", lambda t: not [v for v in asserted[t] if not covered(v, spec_pool, spec_strings)]),
        ("asserted, vs spec tests and every dominator", no_unique_vs_dominators),
        ("asserted, vs the nearest same-file dominator", no_unique_vs_pair),
        ("whole body, vs the nearest same-file dominator", no_unique_input_vs_pair),
    ):
        lines.append(f"  {label}: {share(dels, test)} / {share(keeps, test)}")
    lines.append("")
    lines.append("asset-20 deletes the script does not call delete:")
    for t in dels:
        if verdict.get(t) != "delete":
            lines.append(f"  {verdict.get(t)}\t{t}\t{' '.join(rows[t]['uniq_a'])[:200] if t in rows else ''}")
    lines.append("")
    lines.append("asset-20 read keeps the script calls delete:")
    for t in keeps:
        if verdict.get(t) == "delete":
            lines.append(f"  {t}")
    lines.append("")
    lines.append(f"test bodies not found: {len(missing)}")
    lines.extend(f"  {t}" for t in missing)
    (HERE / "spec_first_kill.txt").write_text("\n".join(lines) + "\n")

    # Spec-test flags.
    STATUS = re.compile(r"\.status\(\)|StatusCode")
    READS = re.compile(r"body|text|html|header|calls\(|contains|json|count|len\(|messages|swipe|get_|load|list_|find|assert_\w*(?:fragment|toast|banner|body|html|element|id|class)", re.I)
    flags = []
    by_skel: dict[tuple[str, str], list[str]] = collections.defaultdict(list)
    for t in spec:
        spans = assert_spans(bodies[t])
        if spans and all(STATUS.search(s) for s in spans) and not any(READS.search(STATUS.sub("", s)) for s in spans):
            flags.append((t, "status-only", " | ".join(spans)[:300]))
        by_skel[(skeleton("".join(spans)), skeleton(bodies[t]))].append(t)
    for (_, _), ts in by_skel.items():
        if len(ts) < 2:
            continue
        for t in ts:
            others = [o for o in ts if o != t and set(recs[o]["tags"]) != set(recs[t]["tags"]) and used[o] != used[t]]
            if others:
                same_file = any(recs[o]["tags"][0].split()[0] == recs[t]["tags"][0].split()[0] for o in others)
                flags.append((t, "twin" if same_file else "twin-other-spec", " ".join(o.split("::")[-1] for o in others)))
    with open(HERE / "spec_first_flags.tsv", "w") as out:
        out.write("test\ttags\tflag\tdetail\n")
        for t, f, detail in sorted(flags):
            out.write(f"{t}\t{' '.join(recs[t]['tags'])}\t{f}\t{' '.join(detail.split())}\n")

    vc = collections.Counter(verdict[t] for t in candidates)
    fc = collections.Counter(f for _, f, _ in flags)
    print(f"candidates {len(candidates)}: " + ", ".join(f"{k} {v}" for k, v in sorted(vc.items())))
    print("spec flags: " + ", ".join(f"{k} {v}" for k, v in sorted(fc.items())))
    print((HERE / "spec_first_kill.txt").read_text())


if __name__ == "__main__":
    main()

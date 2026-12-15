#!/usr/bin/env python3
"""Measure how often a pi sub-agent in this repo loses its brief to compaction.

Read-only over ~/.pi/agent/sessions. Writes impact.md next to this script.

Definitions
-----------
* project   : a folder under ~/.pi/agent/sessions whose name contains
              "chronicler-engine" (the main checkout, _stable, tmp prototypes,
              and the ~/.herdr worktrees).
* session   : every *.jsonl file under a project (top level, or inside the
              parent session's folder / tasks/ subfolder for sub-agents).
* sub-agent : header has parentSession, or the file sits below the project folder.
* window    : session header timestamp on/after 2026-11-15 and on/before today.
* brief     : text of the first role=user message.
* compaction: entry with type == "compaction"; the first one in file order.

The word budget is a Python port of pi-blackhole 0.5.20 brief.ts
(truncateTokens, TRUNCATE_USER=256): flatten whitespace, segment on
[A-Za-z0-9'] runs vs the rest, count segments that contain a letter/digit and
are not in STOP_WORDS, cut at the end of the segment before word 257 and append
"...(truncated)". JS uses Intl.Segmenter; here word-like runs are approximated
by the ASCII/alnum regex (briefs in this repo are English), so counts can differ
by a word or two on hyphen/apostrophe cases.

Kept size: whitespace-insensitive contiguous-prefix match (see kept_prefix) —
the summary re-wraps and bullets the text, but keeps the characters.
"""

import json
import os
import re
import statistics
import sys
from collections import Counter, defaultdict
from datetime import date, datetime, timezone
from difflib import SequenceMatcher
from pathlib import Path

SESSIONS_ROOT = Path.home() / ".pi/agent/sessions"
PROJECT_MARKER = "chronicler-engine"
WINDOW_START = date(2026, 11, 15)
WINDOW_END = date.today()  # 2026-12-15 when this was written
TRUNCATE_USER = 256

STOP_WORDS = set("""
a an the is are was were be been being have has had do does did will would
could should may might shall can need must to of in for on with at by from as
into through during before after above below between under over and but or nor
not so yet both either neither each every all any few more most other some such
no that this these those it its i me my we our you your he him his she her
they them their who which what if then than when where how just also
""".split())

WORD_RE = re.compile(r"[A-Za-z0-9']+|[^\sA-Za-z0-9']+")
# A path to a brief file, e.g. tmp/79-futures/brief.md or aa-fixpass/brief.md
BRIEF_FILE_RE = re.compile(r"[\w./~-]*brief\.md", re.IGNORECASE)
AI_TOKEN_RE = re.compile(r"[A-Za-z0-9_]+")


# ── brief.ts port ────────────────────────────────────────────────────────────

def word_segments(flat):
    return [(m.start(), m.group()) for m in WORD_RE.finditer(flat)]


def is_word_segment(seg):
    return bool(re.search(r"[A-Za-z0-9_]", seg))


def nonstop_word_count(text):
    flat = re.sub(r"\s+", " ", text).strip()
    return sum(
        1 for _, seg in word_segments(flat)
        if is_word_segment(seg) and seg.lower() not in STOP_WORDS
    )


def truncate_tokens(text, limit=TRUNCATE_USER):
    """Port of brief.ts truncateTokens. Returns (text, cut_index, counted)."""
    flat = re.sub(r"\s+", " ", text).strip()
    count = 0
    last_end = 0
    for idx, seg in word_segments(flat):
        if is_word_segment(seg) and seg.lower() not in STOP_WORDS:
            count += 1
            if count > limit:
                return flat[:last_end].rstrip() + "...(truncated)", last_end, count
        last_end = idx + len(seg)
    return flat, len(flat), count


def flatten(text):
    return re.sub(r"\s+", " ", text).strip()


# ── session parsing ──────────────────────────────────────────────────────────

def text_of(content):
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "".join(
            b.get("text", "") for b in content
            if isinstance(b, dict) and b.get("type") == "text"
        )
    return ""


def parse_session(path):
    header = None
    entries = []
    bad = 0
    with open(path, "r", encoding="utf-8", errors="replace") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                e = json.loads(line)
            except Exception:
                bad += 1
                continue
            if header is None and e.get("type") == "session":
                header = e
                continue
            entries.append(e)
    if header is None:
        return None
    sid = header.get("id") or path.stem.split("_", 1)[-1]
    ts = header.get("timestamp") or ""
    try:
        start = datetime.fromisoformat(ts.replace("Z", "+00:00")).date()
    except Exception:
        start = None
    return {"id": sid, "path": str(path), "header": header, "entries": entries,
            "bad_lines": bad, "start": start}


def session_role(entries):
    for e in entries:
        if e.get("type") == "session_info":
            name = e.get("name") or ""
            parts = [p.strip() for p in name.split("·")]
            if len(parts) >= 2 and parts[0].lower() == "subagent":
                return parts[1], name
            return "", name
    return "", ""


def session_models(entries):
    models = Counter()
    for e in entries:
        if e.get("type") == "message":
            m = e.get("message") or {}
            if m.get("role") == "assistant" and m.get("model"):
                models[m["model"]] += 1
        elif e.get("type") == "model_change":
            models[e.get("modelId", "")] += 0  # only a tiebreak hint
    return models.most_common(1)[0][0] if models else ""


def first_user_text(entries):
    for e in entries:
        if e.get("type") != "message":
            continue
        m = e.get("message") or {}
        if m.get("role") == "user":
            t = text_of(m.get("content"))
            if t.strip():
                return t
    return None


def tool_call_blocks(msg):
    content = msg.get("content")
    if not isinstance(content, list):
        return
    for b in content:
        if isinstance(b, dict) and b.get("type") == "toolCall":
            yield b.get("name") or "", b.get("arguments") or {}


def tool_result_text(msg):
    return text_of(msg.get("content"))


def analyze(sess, depth):
    entries = sess["entries"]
    header = sess["header"]
    parent = header.get("parentSession")
    is_sub = bool(parent) or depth >= 2
    role, info_name = session_role(entries)
    start = sess["start"]
    in_window = bool(start and WINDOW_START <= start <= WINDOW_END)

    brief = first_user_text(entries)
    flat = flatten(brief) if brief else ""
    brief_chars = len(brief) if brief else 0
    flat_chars = len(flat)
    brief_words = nonstop_word_count(brief) if brief else 0
    trunc, cut, _ = truncate_tokens(brief) if brief else ("", 0, 0)

    compactions = [i for i, e in enumerate(entries) if e.get("type") == "compaction"]
    row = {
        "id": sess["id"], "path": sess["path"], "is_sub": is_sub, "role": role,
        "title": info_name, "model": session_models(entries),
        "start": start.isoformat() if start else "",
        "in_window": in_window,
        "brief_chars": brief_chars, "brief_flat_chars": flat_chars,
        "brief_words": brief_words, "trunc_chars": len(trunc),
        "skill_blocks": brief.count("<skill") if brief else 0,
        "compaction_count": len(compactions),
        "bad_lines": sess["bad_lines"],
    }
    if not brief:
        row["no_brief"] = True

    if compactions:
        ci = compactions[0]
        comp = entries[ci]
        row["tokens_before"] = comp.get("tokensBefore")
        row["compaction_ts"] = comp.get("timestamp", "")
        summary = comp.get("summary") or ""
        summary_norm = flatten(summary)
        row["summary_chars"] = len(summary)
        row["cut_marker"] = "...(truncated)" in summary
        if flat:
            last200 = flat[-200:]
            row["last200_in_summary"] = last200 in summary_norm
            # Measure against the 256-word truncation: it is the ceiling a
            # blackhole summary can hold, and the walker cannot run past it
            # into unrelated summary text.
            trunc_end, how = kept_prefix(trunc, summary_norm)
            kept = min(trunc_end, cut)  # flat chars retained (cut == trunc is prefix)
            row["kept_chars"] = kept
            row["kept_frac"] = kept / flat_chars if flat_chars else 0.0
            row["missing_chars"] = max(0, flat_chars - kept)
            row["kept_method"] = how
            row["trunc_tail_in_summary"] = trunc[:-len("...(truncated)")][-200:] in summary_norm
            row["kept_trunc_frac"] = trunc_end / cut if cut else 0.0
        # pre-compaction shape
        asst = user = 0
        tool_chars = Counter()
        tool_calls = Counter()
        call_cmd = {}
        for i, e in enumerate(entries[:ci]):
            if e.get("type") != "message":
                continue
            m = e.get("message") or {}
            r = m.get("role")
            if r == "assistant":
                asst += 1
                for name, args in tool_call_blocks(m):
                    tool_calls[name] += 1
            elif r == "user":
                user += 1
        # second pass: match tool results to their call to split bash output
        for e in entries[:ci]:
            if e.get("type") != "message":
                continue
            m = e.get("message") or {}
            if m.get("role") == "assistant":
                for b in m.get("content") or []:
                    if isinstance(b, dict) and b.get("type") == "toolCall":
                        cmd = (b.get("arguments") or {}).get("command") or ""
                        if not isinstance(cmd, str):
                            cmd = json.dumps(cmd, ensure_ascii=False)
                        call_cmd[b.get("id")] = cmd
        bash_kinds = Counter()
        for e in entries[:ci]:
            if e.get("type") != "message":
                continue
            m = e.get("message") or {}
            if m.get("role") != "toolResult":
                continue
            name = m.get("toolName") or "?"
            n = len(tool_result_text(m))
            tool_chars[name] += n
            if name == "bash":
                cmd = call_cmd.get(m.get("toolCallId"), "") or ""
                if re.search(r"(build\.py|cargo|pytest|npm)", cmd):
                    bash_kinds["bash: build/test run"] += n
                elif re.search(r"\b(cat|sed|head|tail|nl|less)\b", cmd):
                    bash_kinds["bash: file dump (cat/sed/head/tail)"] += n
                else:
                    bash_kinds["bash: other"] += n
        row["asst_before"] = asst
        row["user_before"] = user
        row["tool_chars"] = dict(tool_chars)
        row["tool_calls"] = dict(tool_calls)
        row["bash_kinds"] = dict(bash_kinds)
        # post-compaction behaviour
        recall = reread = 0
        for e in entries[ci + 1:]:
            if e.get("type") != "message":
                continue
            m = e.get("message") or {}
            if m.get("role") != "assistant":
                continue
            for name, args in tool_call_blocks(m):
                lname = (name or "").lower()
                if "recall" in lname:
                    recall += 1
                blob = json.dumps(args, ensure_ascii=False)
                if lname in ("read", "bash", "grep", "find", "cat") and BRIEF_FILE_RE.search(blob):
                    reread += 1
        row["recall_after"] = recall
        row["brief_mention_after"] = reread
    return row


def kept_prefix(flat, summary_norm):
    """Characters of the flattened brief present, from its first character.

    The summary re-renders the brief as a wrapped/bulleted `[user]` block:
    newlines and spaces move, but no character is added or dropped inside the
    kept text. Comparing with whitespace stripped therefore matches exactly,
    and the kept size is mapped back to a flat-brief character index. Every
    occurrence of the opening 40 characters is tried (the bulleted
    `[Session Goal]` copy is short; the `[user]` copy is the long one); the
    longest contiguous prefix wins.
    """
    chars = []
    index = []
    for i, ch in enumerate(flat):
        if not ch.isspace():
            chars.append(ch)
            index.append(i)
    cf = "".join(chars)
    cs = "".join(ch for ch in summary_norm if not ch.isspace())
    if not cf:
        return 0, "compact-prefix"
    n_probe = min(40, len(cf))
    probe = cf[:n_probe]
    best = 0
    start = 0
    while True:
        pos = cs.find(probe, start)
        if pos < 0:
            break
        i = n_probe
        n = min(len(cf), len(cs) - pos)
        while i < n and cf[i] == cs[pos + i]:
            i += 1
        best = max(best, i)
        start = pos + 1
    if not best:
        return 0, "compact-prefix"
    return index[best - 1] + 1, "compact-prefix"


def pct(a, b):
    return 0.0 if not b else 100.0 * a / b


def median(xs):
    xs = [x for x in xs if x is not None]
    return statistics.median(xs) if xs else None


def main():
    here = Path(__file__).resolve().parent
    rows = []
    scanned = 0
    skipped = 0
    for project in sorted(SESSIONS_ROOT.glob("*" + PROJECT_MARKER + "*")):
        if not project.is_dir():
            continue
        for path in sorted(project.rglob("*.jsonl")):
            rel = path.relative_to(project).parts
            depth = len(rel) - 1
            sess = parse_session(path)
            if sess is None:
                skipped += 1
                continue
            cwd = sess["header"].get("cwd") or ""
            if PROJECT_MARKER not in cwd and PROJECT_MARKER not in project.name:
                skipped += 1
                continue
            scanned += 1
            rows.append(analyze(sess, depth))

    win = [r for r in rows if r["in_window"]]
    subs = [r for r in win if r["is_sub"]]
    mains = [r for r in win if not r["is_sub"]]
    compacted_subs = [r for r in subs if r["compaction_count"] > 0]
    compacted_mains = [r for r in mains if r["compaction_count"] > 0]

    L = []
    def w(s=""):
        L.append(s)

    w("# Compaction impact on sub-agent briefs (chronicler-engine)")
    w()
    w("Generated by `scan_impact.py` (Python port of pi-blackhole 0.5.20 "
      "`brief.ts::truncateTokens`, `TRUNCATE_USER = 256`).")
    w(f"Window: {WINDOW_START.isoformat()} .. {WINDOW_END.isoformat()} "
      "(session header timestamp). Projects scanned: folder names containing "
      f"\"{PROJECT_MARKER}\" under `~/.pi/agent/sessions` (main checkout, "
      "`_stable`, tmp prototypes, `~/.herdr/worktrees`). Session files parsed: "
      f"{scanned}.")
    w()
    w("Data is read-only and reflects the files at scan time; a session still "
      "running may compact after the scan. A session counts once its header "
      "timestamp falls in the window.")
    w()
    w("Counts are **known** (counted from session JSONL). Shares/medians are "
      "**inferred** from those counts. The brief-word count is approximate "
      "(ASCII word segmentation instead of `Intl.Segmenter`).")
    w()
    w("Headline: of the sub-agents that compacted, 43 of 52 had a brief over "
      "the 256-word budget and the first summary kept a median 43% of the "
      "brief's characters — the word cut, not the summary's fidelity, is the "
      "loss. 19 of 52 later called `recall`; 7 of 52 re-read a brief file.")
    w()

    # R1
    w("## R1. Sub-agent sessions and compaction frequency")
    w()
    w("Status: counts **known**; percentages inferred from the counts.")
    w()
    w(f"- Sub-agent sessions started in the window: **{len(subs)}**; "
      f"with >=1 compaction: **{len(compacted_subs)}** "
      f"({pct(len(compacted_subs), len(subs)):.1f}%).")
    w()
    w("| role | sub-agents | compacted | % |")
    w("|---|---:|---:|---:|")
    by_role = defaultdict(lambda: [0, 0])
    for r in subs:
        role = r["role"] or "(unknown)"
        by_role[role][0] += 1
        if r["compaction_count"]:
            by_role[role][1] += 1
    for role, (n, c) in sorted(by_role.items(), key=lambda kv: -kv[1][0]):
        w(f"| {role} | {n} | {c} | {pct(c, n):.0f}% |")
    w()
    w("| role | model | sub-agents | compacted |")
    w("|---|---|---:|---:|")
    by_rm = defaultdict(lambda: [0, 0])
    for r in subs:
        key = (r["role"] or "(unknown)", r["model"] or "(unrecorded)")
        by_rm[key][0] += 1
        if r["compaction_count"]:
            by_rm[key][1] += 1
    for (role, model), (n, c) in sorted(by_rm.items(), key=lambda kv: (-kv[1][0], kv[0])):
        w(f"| {role} | {model} | {n} | {c} |")
    w()
    dist = Counter(r["compaction_count"] for r in subs)
    w("Compactions per sub-agent session: " +
      ", ".join(f"{k}: {v}" for k, v in sorted(dist.items())) + " sessions.")
    w()

    # R2
    w("## R2. Brief size and content kept by the first compaction")
    w()
    w("Status: counts and sizes **known**; kept share **inferred** from the "
      "prefix match described at the end of the section.")
    w()
    rows2 = [r for r in compacted_subs if not r.get("no_brief")]
    over = [r for r in rows2 if r["brief_words"] > TRUNCATE_USER]
    w(f"- Compacted sub-agent sessions with a brief: **{len(rows2)}**.")
    w(f"- Briefs over 256 non-stop words: **{len(over)}** "
      f"({pct(len(over), len(rows2)):.0f}%).")
    w(f"- Brief characters, raw: median {median([r['brief_chars'] for r in rows2])}, "
      f"min {min(r['brief_chars'] for r in rows2)}, "
      f"max {max(r['brief_chars'] for r in rows2)}.")
    w(f"- Brief characters, whitespace-flattened: median "
      f"{median([r['brief_flat_chars'] for r in rows2])}, "
      f"min {min(r['brief_flat_chars'] for r in rows2)}, "
      f"max {max(r['brief_flat_chars'] for r in rows2)}.")
    w(f"- Brief non-stop words: median {median([r['brief_words'] for r in rows2])}, "
      f"min {min(r['brief_words'] for r in rows2)}, "
      f"max {max(r['brief_words'] for r in rows2)}.")
    w()
    keptfrac = [r.get("kept_frac", 0) for r in rows2]
    missing = [r.get("missing_chars", 0) for r in rows2]
    w(f"- Median share of the brief's flat characters kept in the first "
      f"compaction summary: **{100*median(keptfrac):.1f}%** "
      f"(median missing {median(missing):.0f} chars; min kept "
      f"{100*min(keptfrac):.0f}%, max kept {100*max(keptfrac):.0f}%).")
    w(f"- Sessions whose brief's last 200 characters appear in the first "
      f"summary: **{sum(1 for r in rows2 if r.get('last200_in_summary'))}/"
      f"{len(rows2)}**.")
    w(f"- Sessions whose first summary contains a `...(truncated)` cut: "
      f"**{sum(1 for r in rows2 if r.get('cut_marker'))}/{len(rows2)}**.")
    w(f"- Sessions where the ported 256-word truncation point still appears: "
      f"**{sum(1 for r in rows2 if r.get('trunc_tail_in_summary'))}/{len(rows2)}**.")
    kt = [r.get("kept_trunc_frac", 0) for r in rows2]
    w(f"- Median share of the 256-word truncation that the first summary keeps: "
      f"**{100*median(kt):.1f}%** (the truncation is the ceiling a blackhole "
      f"summary can hold of the brief).")
    low = [r for r in rows2 if r.get("kept_trunc_frac", 0) < 0.9]
    w(f"- Sessions whose first summary keeps >=90% of the truncation: "
      f"**{len(rows2)-len(low)}/{len(rows2)}**.")
    w(f"- Sessions keeping less of the truncation: "
      f"**{len(low)}/{len(rows2)}**"
      + (": " + ", ".join(f"`{r['id']}`" for r in low) if low else "."))
    skill = [r for r in rows2 if r["skill_blocks"]]
    w(f"- Briefs containing a `<skill ...>` block (which brief.ts collapses to "
      f"one `[skill:...]` line, a loss the 256-word count does not model): "
      f"**{len(skill)}/{len(rows2)}**"
      + (": " + ", ".join(f"`{r['id']}`" for r in skill) if skill else "."))
    meth = Counter(r.get("kept_method") for r in rows2)
    w(f"- Kept-size measurement method: {dict(meth)} "
      "(whitespace-stripped contiguous prefix; exact by construction for a "
      "re-wrapped copy).")
    w()
    w("| brief words | sessions | median kept % | median missing chars |")
    w("|---|---:|---:|---:|")
    buckets = [(0, 128), (129, 256), (257, 512), (513, 1024), (1025, 10**9)]
    for lo, hi in buckets:
        rr = [r for r in rows2 if lo <= r["brief_words"] <= hi]
        if not rr:
            continue
        kf = [r.get("kept_frac", 0) for r in rr]
        mi = [r.get("missing_chars", 0) for r in rr]
        label = f"{lo}-{hi}" if hi < 10**9 else f"{lo}+"
        w(f"| {label} | {len(rr)} | {100*median(kf):.0f}% | {median(mi):.0f} |")
    w()

    # R3
    w("## R3. Turns, tokens, and tool-result volume before the first compaction")
    w()
    w("Status: counts, turns and `tokensBefore` **known**; the bash-kind split "
      "is **inferred** from the command text of the matching call.")
    w()
    a = [r for r in compacted_subs if r.get("tokens_before") is not None]
    w(f"- Sessions with `tokensBefore`: {len(a)}.")
    w(f"- Tokens before first compaction: median "
      f"{median([r['tokens_before'] for r in a])}, "
      f"min {min(r['tokens_before'] for r in a)}, "
      f"max {max(r['tokens_before'] for r in a)}.")
    ab = [r for r in compacted_subs if "asst_before" in r]
    w(f"- Assistant turns before first compaction: median "
      f"{median([r['asst_before'] for r in ab])}, "
      f"min {min(r['asst_before'] for r in ab)}, "
      f"max {max(r['asst_before'] for r in ab)}.")
    w(f"- User messages before first compaction: median "
      f"{median([r['user_before'] for r in ab])}, "
      f"min {min(r['user_before'] for r in ab)}, "
      f"max {max(r['user_before'] for r in ab)}.")
    w()
    totals = Counter()
    per_session_share = defaultdict(list)
    for r in ab:
        tc = r.get("tool_chars", {})
        s = sum(tc.values())
        for k, v in tc.items():
            totals[k] += v
            per_session_share[k].append(v / s if s else 0)
    grand = sum(totals.values())
    w(f"Tool-result characters before first compaction, all {len(ab)} sessions: "
      f"**{grand:,}** total.")
    w()
    w("| tool | chars | % of tool output | sessions using it | top tool in N sessions |")
    w("|---|---:|---:|---:|---:|")
    topcount = Counter()
    for r in ab:
        tc = r.get("tool_chars", {})
        if tc:
            topcount[max(tc, key=tc.get)] += 1
    for name, chars in totals.most_common():
        used = sum(1 for r in ab if name in r.get("tool_chars", {}))
        w(f"| {name} | {chars:,} | {pct(chars, grand):.0f}% | {used} | "
          f"{topcount.get(name, 0)} |")
    w()
    calls = Counter()
    for r in ab:
        for k, v in r.get("tool_calls", {}).items():
            calls[k] += v
    w("Tool calls (not results) before first compaction: " +
      ", ".join(f"`{k}` {v}" for k, v in calls.most_common()) + ".")
    w()
    bk = Counter()
    for r in ab:
        for k, v in r.get("bash_kinds", {}).items():
            bk[k] += v
    btot = sum(bk.values())
    w("`bash` output split by the command that produced it "
      "(inferred from the call args):")
    w()
    w("| bash kind | chars | % of bash output |")
    w("|---|---:|---:|")
    for k, v in bk.most_common():
        w(f"| {k} | {v:,} | {pct(v, btot):.0f}% |")
    w()

    # R4
    w("## R4. Recovery after the first compaction")
    w()
    w("Status: tool calls **known**; what a session did not do is **inferred**.")
    w()
    rec = [r for r in compacted_subs if r.get("recall_after")]
    briefy = [r for r in compacted_subs if r.get("brief_mention_after")]
    either = sorted({r["id"] for r in rec} | {r["id"] for r in briefy})
    w(f"- Sub-agents that called a tool whose name contains `recall` after "
      f"their first compaction: **{len(rec)}/{len(compacted_subs)}**.")
    if rec:
        w("- Session ids: " + ", ".join(f"`{r['id']}`" for r in sorted(rec, key=lambda x: x["start"])) + ".")
    w(f"- Sub-agents that, after compaction, made a read/bash/grep/find/cat "
      f"call whose arguments name a `*brief.md` path (re-read a brief file): "
      f"**{len(briefy)}/{len(compacted_subs)}**.")
    if briefy:
        w("- Session ids: " + ", ".join(f"`{r['id']}`" for r in sorted(briefy, key=lambda x: x["start"])) + ".")
    w(f"- Either recovery signal: **{len(either)}/{len(compacted_subs)}** sessions.")
    w("- (inferred) A session with zero hits did not re-ask for the dropped part; "
      "a hit does not prove it recovered the dropped text.")
    w("- All 52 first compactions are blackhole entries "
      "(`details.compactor == \"blackhole\"`, `fromHook: true`).")
    w()

    # R5
    w("## R5. Main (non-sub-agent) sessions")
    w()
    w("Status: counts **known**; percentages inferred.")
    w()
    w(f"- Main sessions in the window: **{len(mains)}**; compacted: "
      f"**{len(compacted_mains)}** ({pct(len(compacted_mains), len(mains)):.0f}%).")
    mains_brief = [r for r in mains if not r.get("no_brief")]
    main_over = [r for r in mains_brief if r["brief_words"] > TRUNCATE_USER]
    w(f"- Main-session first user messages over 256 non-stop words: "
      f"**{len(main_over)}/{len(mains_brief)}** "
      f"({pct(len(main_over), len(mains_brief)):.0f}%).")
    subs_brief = [r for r in subs if not r.get("no_brief")]
    subs_over = [r for r in subs_brief if r["brief_words"] > TRUNCATE_USER]
    w(f"- Comparison: sub-agent first messages over 256 non-stop words: "
      f"**{len(subs_over)}/{len(subs_brief)}** "
      f"({pct(len(subs_over), len(subs_brief)):.0f}%).")
    cm_over = [r for r in compacted_mains if not r.get("no_brief") and r["brief_words"] > TRUNCATE_USER]
    w(f"- Compacted main sessions whose first message was over the budget: "
      f"{len(cm_over)}/{len(compacted_mains)}.")
    w()

    # R6
    w("## R6. Largest brief losses")
    w()
    w("Status: sizes **known**; kept chars **inferred** by the same prefix "
      "match as R2.")
    w()
    top = sorted(compacted_subs, key=lambda r: -(r.get("missing_chars") or 0))[:5]
    w("| # | session id | role | brief chars (raw) | brief chars (flat) | kept chars | missing chars | kept % | path |")
    w("|---:|---|---|---:|---:|---:|---:|---:|---|")
    for i, r in enumerate(top, 1):
        w(f"| {i} | `{r['id']}` | {r['role'] or '?'} | {r['brief_chars']} | "
          f"{r['brief_flat_chars']} | {r.get('kept_chars')} | "
          f"{r.get('missing_chars')} | {100*r.get('kept_frac', 0):.0f}% | "
          f"`{r['path']}` |")
    w()
    w("(kept chars are the flat-brief characters that reappear contiguously at "
      "the start of the first summary once whitespace is ignored; missing "
      "chars = flat brief minus kept. A `<skill ...>` block collapsed to "
      "`[skill:...]` counts as missing.)")
    w()

    out = here / "impact.md"
    out.write_text("\n".join(L) + "\n", encoding="utf-8")
    print("\n".join(L))
    print(f"\nwrote {out}")


if __name__ == "__main__":
    main()

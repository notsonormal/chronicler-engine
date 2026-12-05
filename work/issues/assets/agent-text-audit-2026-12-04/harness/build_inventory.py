"""Join usage.json (session opens) and claims/*.jsonl (claim classes) into inventory.md."""
import collections, glob, json, os, re, subprocess
ROOT = os.getcwd()
OUT = "tmp/agent-text-audit"
usage = json.load(open(f"{OUT}/usage.json"))
files = usage["files"]
claims = collections.defaultdict(collections.Counter)
for path in glob.glob(f"{OUT}/claims/*.jsonl"):
    for line in open(path):
        if line.strip():
            r = json.loads(line)
            claims[r["file"]][r["class"]] += 1
def model_invocable(skill_dir):
    p = os.path.join(skill_dir, "SKILL.md")
    if not os.path.exists(p):
        return None
    return "disable-model-invocation: true" not in open(p).read()[:2000]
CLASSES = ["RESTATES", "ENFORCED", "ENFORCEABLE", "JUDGMENT", "PROCESS-FACT", "STALE"]
rows = []
for f, u in sorted(files.items()):
    c = claims.get(f, collections.Counter())
    group = f.split("/")[0] if "/" in f else "(root)"
    m = re.match(r"(\.agents/skills|\.pi/skills)/([^/]+)/", f)
    kind = ""
    if m:
        inv = model_invocable(os.path.join(m.group(1), m.group(2)))
        kind = "model skill" if inv else "user-only skill"
    rows.append((f, u["bytes"], u["sessions"], u.get("last") or "never", kind, c))
tot = collections.Counter()
for r in rows:
    tot.update(r[5])
lines = ["# Inventory of agent-facing text", "",
         f"Base: HEAD 0aebe1a9. Session corpus: {usage['n_sessions']} pi sessions of this project.",
         "Opens = sessions that read the file (read tool, or a bash/codemode command naming it).",
         "Claim classes come from the six classification passes in `claims/` (one row per claim, with evidence).", "",
         f"Files: {len(rows)}. Bytes: {sum(r[1] for r in rows):,}. Never opened: {sum(1 for r in rows if r[2]==0)} files, {sum(r[1] for r in rows if r[2]==0):,} bytes.", "",
         "Claim totals: " + ", ".join(f"{k} {tot[k]}" for k in CLASSES), "",
         "| File | Bytes | Opens | Last open | Kind | " + " | ".join(k[:6] for k in CLASSES) + " |",
         "|---|---:|---:|---|---|" + "---:|" * len(CLASSES)]
for f, b, s, last, kind, c in sorted(rows, key=lambda r: (-r[2], r[0])):
    lines.append(f"| `{f}` | {b:,} | {s} | {last} | {kind} | " + " | ".join(str(c[k] or "") for k in CLASSES) + " |")
open(f"{OUT}/inventory.md", "w").write("\n".join(lines) + "\n")
print("\n".join(lines[:12]))

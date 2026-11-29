"""Measurement driver for issue 36. Usage: wt36-measure.py <layout> <kind> <runs> [--timings] [--target T] [--pattern P]
kind: build_all | narrow. Appends JSON lines to tmp/wt36-results.jsonl. Run from tmp/wt-36."""
import argparse, json, os, re, subprocess, sys, time
from pathlib import Path
WT = Path("/workspace/chronicler-engine/tmp/wt-36")
sys.path.insert(0, str(WT / "scripts"))
sys.path.insert(0, str(WT))
import build_slot, build  # build.py of the worktree
os.chdir(WT)
ap = argparse.ArgumentParser()
ap.add_argument("layout"); ap.add_argument("kind"); ap.add_argument("runs", type=int)
ap.add_argument("--timings", action="store_true")
ap.add_argument("--target", default="http")
ap.add_argument("--pattern", default="test_switch_swipe_leaves_the_game_idle_http")
a = ap.parse_args()
RES = Path("/workspace/chronicler-engine/tmp/wt36-results.jsonl")
TAIL = WT / "src/domain/model/tail.rs"
MARK = re.compile(r"\n?pub const MEASURE_RUN: u32 = \d+;\n?\Z")

def edit(n):
    t = MARK.sub("", TAIL.read_text())
    TAIL.write_text(t.rstrip("\n") + f"\npub const MEASURE_RUN: u32 = {n};\n")

def load(): return os.getloadavg()[0]
env = {**os.environ, **build._lld_linker_env()}
seq = int(time.time()) % 100000
for i in range(a.runs):
    seq += 1
    edit(seq)
    rec = dict(layout=a.layout, kind=a.kind, run=i + 1, timings=a.timings, load_before=load())
    if a.kind == "build_all":
        cmd = "cargo test --no-run --message-format json" + (" --timings" if a.timings else "")
        waited_start = time.time()
        with build_slot.hold("wt36 measure", print):
            rec["slot_wait"] = round(time.time() - waited_start, 1)
            t0 = time.time()
            p = subprocess.run(cmd, shell=True, env=env, capture_output=True, text=True)
            rec["wall"] = round(time.time() - t0, 2)
        rec["rc"] = p.returncode
        exes = {}
        for line in p.stdout.splitlines():
            try: m = json.loads(line)
            except Exception: continue
            if m.get("reason") == "compiler-artifact" and m.get("executable"):
                exes[m["target"]["name"] + ":" + m["target"]["kind"][0] + (":test" if m["profile"]["test"] else "")] = os.path.getsize(m["executable"])
        rec["exe_bytes"] = exes
        if a.timings:
            for l in p.stderr.splitlines():
                if "timing" in l.lower() and "html" in l.lower(): rec["timings_note"] = l.strip()
        if p.returncode: rec["stderr_tail"] = p.stderr[-1500:]
    else:
        tt = ["--test-target", a.target]
        p = subprocess.run([sys.executable, "build.py", "test-pattern", a.pattern, *tt], capture_output=True, text=True, env=os.environ)
        out = p.stdout + p.stderr
        m = re.search(r"([\d.]+)s\s+\[OK\]\s+Running test-pattern", out)
        w = re.search(r"Build slot acquired after (\d+)s", out)
        rec["wall"] = float(m.group(1)) if m else None
        rec["slot_wait"] = float(w.group(1)) if w else 0
        rec["rc"] = p.returncode
        rec["nextest"] = (re.search(r"nextest: .*", out) or [None])[0] if re.search(r"nextest: .*", out) else None
        if p.returncode: rec["stderr_tail"] = out[-1500:]
    rec["load_after"] = load()
    with RES.open("a") as f: f.write(json.dumps(rec) + "\n")
    print(json.dumps({k: v for k, v in rec.items() if k not in ("exe_bytes",)}))

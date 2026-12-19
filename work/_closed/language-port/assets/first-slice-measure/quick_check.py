#!/usr/bin/env python3
"""Quick outside check: measure edit-to-test time and peak container memory.

For one project and one load (1 copy or 3 copies running at once), this script
applies four one-line edits in turn (5 repetitions each by default). For every
edit it times the targeted command and then the all-tests command, restores the
edited file byte for byte, checks `git diff --exit-code`, and samples
/sys/fs/cgroup/memory.current every 0.2 s during the batch. A batch starts only
when `python scripts/machine_slot.py --status` reports both slots free.

Raw timings are written as JSON to --out. It never writes inside the repo.
"""

import argparse
import hashlib
import json
import os
import random
import subprocess
import sys
import threading
import time
from pathlib import Path

REPO_ROOT = "/workspace/chronicler-engine"  # only read: its machine_slot.py script
GO_BIN = "/home/node/.local/go/bin"
PNPM_BIN = "/home/node/.local/bin"

PB_EDITS = [
    {
        "kind": "domain-type",
        "path": "core/field_text.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./core"]],
    },
    {
        "kind": "http-handler",
        "path": "apis/settings.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./apis"]],
    },
    {
        "kind": "template-view",
        "path": "mails/templates/layout.go",
        "style": "insert_after",
        "anchor": "<head>\n",
        "line": '    <!-- {marker} -->\n',
        "targeted": [["go", "test", "./mails"]],
    },
    {
        "kind": "shared-type",
        "path": "tools/types/types.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./tools/types"]],
    },
]

KK_TRPC_TC = ["pnpm", "--filter", "@karakeep/trpc", "typecheck"]
KK_EDITS = [
    {
        "kind": "domain-type",
        "path": "packages/trpc/models/tags.ts",
        "style": "append",
        "line": 'export const quickCheckDomainMarker = "{marker}";',
        "targeted": [
            KK_TRPC_TC,
            ["pnpm", "--filter", "@karakeep/trpc", "exec", "vitest", "run",
             "routers/tags.test.ts"],
        ],
    },
    {
        "kind": "http-handler",
        "path": "packages/trpc/routers/tags.ts",
        "style": "append",
        "line": 'export const quickCheckHandlerMarker = "{marker}";',
        "targeted": [
            KK_TRPC_TC,
            ["pnpm", "--filter", "@karakeep/trpc", "exec", "vitest", "run",
             "routers/tags.test.ts"],
        ],
    },
    {
        "kind": "template-view",
        "path": "packages/trpc/email.ts",
        "style": "insert_after",
        "anchor": '      <div style="font-family: Arial, sans-serif; max-width: 700px; margin: 0 auto;">\n',
        "line": '        <!-- {marker} -->\n',
        "targeted": [
            KK_TRPC_TC,
            ["pnpm", "--filter", "@karakeep/trpc", "exec", "vitest", "run",
             "routers/problemReports.test.ts"],
        ],
    },
    {
        "kind": "shared-type",
        "path": "packages/shared/types/bookmarks.ts",
        "style": "append",
        "line": 'export const quickCheckSharedTypeMarker = "{marker}";',
        "targeted": [
            ["pnpm", "--filter", "@karakeep/shared", "typecheck"],
            ["pnpm", "--filter", "@karakeep/shared", "exec", "vitest", "run",
             "import-export/exporters.test.ts"],
        ],
    },
]

KK_ALL = [
    ["pnpm", "--filter", "@karakeep/trpc", "typecheck"],
    ["pnpm", "--filter", "@karakeep/db", "typecheck"],
    ["pnpm", "--filter", "@karakeep/shared", "typecheck"],
    ["pnpm", "--filter", "@karakeep/shared-server", "typecheck"],
    ["pnpm", "--filter", "@karakeep/plugins", "typecheck"],
    ["pnpm", "--filter", "@karakeep/trpc", "exec", "vitest", "run"],
    ["pnpm", "--filter", "@karakeep/shared", "exec", "vitest", "run"],
    ["pnpm", "--filter", "@karakeep/shared-server", "exec", "vitest", "run"],
]

CG_EDITS = [
    {
        "kind": "domain-type",
        "path": "internal/domain/world/world.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./internal/domain/world"]],
    },
    {
        "kind": "http-handler",
        "path": "internal/adapters/http/server/images.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./internal/adapters/http/server"]],
    },
    {
        "kind": "template-view",
        "path": "internal/adapters/http/render/templates/sidebar.html",
        "style": "insert_after",
        "anchor": '<div id="visual-sidebar" class="location-header-bar">\n',
        "line": '<!-- {marker} -->\n',
        "targeted": [["go", "test", "./internal/adapters/http/render"]],
    },
    {
        # ident has no test files, so `go test ./internal/domain/ident` alone builds nothing.
        # The targeted run is ident plus its biggest domain dependent that has tests.
        "kind": "shared-type",
        "path": "internal/domain/ident/ident.go",
        "style": "append",
        "line": 'var quickCheckSink string\nfunc init() {{ quickCheckSink = "{marker}" }}',
        "targeted": [["go", "test", "./internal/domain/ident", "./internal/domain/story"]],
    },
]

# NOTE: a plain exported `var X = "marker"` was dead-code-eliminated by the linker in this repo,
# the test binary was identical and `go test` answered "(cached)" (see
# invalid-cg-load1-var-marker-served-cached.json). A package var that an init() writes stays
# in the binary, so every unique marker forces a real test run.
PROJECTS = {
    "chronicler-go": {
        "copies": {
            1: "/tmp/research/chronicler-go-wt1",
            2: "/tmp/research/chronicler-go-wt2",
            3: "/tmp/research/chronicler-go-wt3",
        },
        "path_prefix": GO_BIN,
        "edits": CG_EDITS,
        "all": [["go", "vet", "./..."], ["go", "test", "./..."]],
    },
    "pocketbase": {
        "copies": {
            1: "/tmp/research/pocketbase",
            2: "/tmp/research/pocketbase-wt1",
            3: "/tmp/research/pocketbase-wt2",
        },
        "path_prefix": GO_BIN,
        "edits": PB_EDITS,
        "all": [["go", "test", "./..."]],
    },
    "karakeep": {
        "copies": {
            1: "/tmp/research/karakeep",
            2: "/tmp/research/karakeep-wt1",
            3: "/tmp/research/karakeep-wt2",
        },
        "path_prefix": PNPM_BIN,
        "edits": KK_EDITS,
        "all": KK_ALL,
    },
}


def read_mem():
    return int(Path("/sys/fs/cgroup/memory.current").read_text().strip())


def read_anon():
    for line in Path("/sys/fs/cgroup/memory.stat").read_text().splitlines():
        if line.startswith("anon "):
            return int(line.split()[1])
    return 0


def rustc_count():
    r = subprocess.run(["pgrep", "-c", "rustc"], capture_output=True, text=True)
    out = r.stdout.strip()
    return int(out) if out.isdigit() else 0


def slot_status():
    r = subprocess.run(
        [sys.executable, "scripts/machine_slot.py", "--status"],
        cwd=REPO_ROOT, capture_output=True, text=True,
    )
    return r.stdout.strip()


def applied_text(edit, original, marker):
    line = edit["line"].format(marker=marker)
    text = original.decode()
    if edit["style"] == "append":
        if not text.endswith("\n"):
            text += "\n"
        return (text + line + "\n").encode()
    if edit["style"] == "insert_after":
        anchor = edit["anchor"]
        if text.count(anchor) != 1:
            raise RuntimeError(f"anchor count {text.count(anchor)} in {edit['path']}")
        return text.replace(anchor, anchor + line, 1).encode()
    raise RuntimeError(edit["style"])


class CommandFailed(Exception):
    pass


def run_commands(commands, cwd, env, log_path):
    start = time.perf_counter()
    with open(log_path, "wb") as log:
        for cmd in commands:
            log.write(("$ " + " ".join(cmd) + "\n").encode())
            log.flush()
            r = subprocess.run(cmd, cwd=cwd, env=env, stdout=log, stderr=subprocess.STDOUT)
            if r.returncode != 0:
                tail = Path(log_path).read_text(errors="replace")[-2000:]
                raise CommandFailed(
                    f"command failed ({r.returncode}): {' '.join(cmd)} in {cwd}\n{tail}"
                )
    return time.perf_counter() - start


def worker(copy_no, copy_dir, cfg, edits, runs, batch_tag, out_dir, results, errors, retries):
    env = dict(os.environ)
    env["PATH"] = cfg["path_prefix"] + ":" + env.get("PATH", "")
    try:
        clean = subprocess.run(["git", "diff", "--exit-code"], cwd=copy_dir,
                               capture_output=True, text=True)
        if clean.returncode != 0:
            raise RuntimeError(f"copy {copy_no} is dirty before batch:\n{clean.stdout}")
        originals = {}
        for edit in edits:
            p = Path(copy_dir) / edit["path"]
            originals[edit["path"]] = p.read_bytes()
        for run in range(1, runs + 1):
            for edit in edits:
                if rustc_count() > 0:
                    raise RuntimeError("cargo/rustc build overlapped batch")
                p = Path(copy_dir) / edit["path"]
                original = originals[edit["path"]]
                if p.read_bytes() != original:
                    raise RuntimeError(f"{p} changed before edit")
                done = False
                for attempt in range(1, 4):
                    marker = (f"qc-{batch_tag}-c{copy_no}-r{run}-a{attempt}-"
                              f"{edit['kind']}-{random.randrange(1 << 40):x}")
                    new = applied_text(edit, original, marker)
                    if new == original:
                        raise RuntimeError(f"edit made no change in {p}")
                    try:
                        p.write_bytes(new)
                        log_base = (out_dir / "logs" /
                                    f"{batch_tag}-c{copy_no}-r{run}-a{attempt}-{edit['kind']}")
                        t_targeted = run_commands(
                            edit["targeted"], copy_dir, env,
                            str(log_base) + "-targeted.log")
                        if rustc_count() > 0:
                            raise RuntimeError("cargo/rustc build overlapped batch")
                        t_all = run_commands(
                            cfg["all"], copy_dir, env,
                            str(log_base) + "-all.log")
                        results.append({
                            "copy": copy_no, "kind": edit["kind"], "run": run,
                            "attempt": attempt, "marker": marker,
                            "targeted_seconds": t_targeted,
                            "all_seconds": t_all,
                        })
                        print(f"[{batch_tag}] copy={copy_no} run={run} {edit['kind']} "
                              f"targeted={t_targeted:.2f}s all={t_all:.2f}s", flush=True)
                        done = True
                    except CommandFailed as e:
                        retries.append({
                            "copy": copy_no, "run": run, "kind": edit["kind"],
                            "attempt": attempt, "error": str(e)[-500:],
                        })
                        print(f"[{batch_tag}] RETRY copy={copy_no} run={run} "
                              f"{edit['kind']} attempt={attempt}: {str(e)[:200]}", flush=True)
                    finally:
                        p.write_bytes(original)
                    if done:
                        break
                if not done:
                    raise RuntimeError(f"edit failed after 3 attempts: {edit['kind']} run={run}")
                if p.read_bytes() != original:
                    raise RuntimeError(f"{p} not restored byte for byte")
                diff = subprocess.run(
                    ["git", "diff", "--exit-code", "--", edit["path"]],
                    cwd=copy_dir, capture_output=True, text=True)
                if diff.returncode != 0:
                    raise RuntimeError(f"git diff not clean for {p}: {diff.stdout}")
        # nothing left dirty from our edits
        status = subprocess.run(
            ["git", "diff", "--exit-code"], cwd=copy_dir,
            capture_output=True, text=True)
        if status.returncode != 0:
            raise RuntimeError(f"copy {copy_no} has a dirty tracked tree")
    except Exception as e:
        errors.append(f"copy {copy_no}: {e}")
        print(f"[{batch_tag}] ERROR copy {copy_no}: {e}", flush=True)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--project", required=True, choices=sorted(PROJECTS))
    ap.add_argument("--copies", type=int, default=1, choices=[1, 3])
    ap.add_argument("--runs", type=int, default=5)
    ap.add_argument("--tag", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--kinds", default="", help="comma list for probing only")
    args = ap.parse_args()

    cfg = PROJECTS[args.project]
    edits = cfg["edits"]
    if args.kinds:
        wanted = set(args.kinds.split(","))
        edits = [e for e in edits if e["kind"] in wanted]
    out_path = Path(args.out)
    out_dir = out_path.parent
    (out_dir / "logs").mkdir(parents=True, exist_ok=True)

    slots_before = slot_status()
    if "Build slot: free." not in slots_before or "Browser slot: free." not in slots_before:
        sys.exit(f"Slots not free before batch:\n{slots_before}")
    load_before = list(os.getloadavg())
    rustc_before = rustc_count()
    idle_mem = read_mem()
    idle_anon = read_anon()

    stop = threading.Event()
    peak = [idle_mem]
    peak_anon = [idle_anon]
    load_max = [load_before[0]]
    rustc_max = [rustc_before]

    def sampler():
        while not stop.is_set():
            try:
                m = read_mem()
                if m > peak[0]:
                    peak[0] = m
                a = read_anon()
                if a > peak_anon[0]:
                    peak_anon[0] = a
                l = os.getloadavg()[0]
                if l > load_max[0]:
                    load_max[0] = l
                c = rustc_count()
                if c > rustc_max[0]:
                    rustc_max[0] = c
            except Exception:
                pass
            stop.wait(0.2)

    results = []
    errors = []
    retries = []
    copy_nos = list(range(1, args.copies + 1))
    st = threading.Thread(target=sampler, daemon=True)
    st.start()
    started = time.time()
    threads = []
    for c in copy_nos:
        t = threading.Thread(
            target=worker,
            args=(c, cfg["copies"][c], cfg, edits, args.runs, args.tag,
                  out_dir, results, errors, retries),
        )
        t.start()
        threads.append(t)
    for t in threads:
        t.join()
    stop.set()
    st.join(timeout=2)
    ended = time.time()

    load_after = list(os.getloadavg())
    rustc_after = rustc_count()
    slots_after = slot_status()

    data = {
        "project": args.project,
        "copies": args.copies,
        "kinds": [e["kind"] for e in edits],
        "runs": args.runs,
        "tag": args.tag,
        "started_unix": started,
        "ended_unix": ended,
        "wall_seconds": ended - started,
        "idle_mem_bytes": idle_mem,
        "peak_mem_bytes": peak[0],
        "peak_minus_idle_bytes": peak[0] - idle_mem,
        "idle_anon_bytes": idle_anon,
        "peak_anon_bytes": peak_anon[0],
        "anon_growth_bytes": peak_anon[0] - idle_anon,
        "load_before": load_before,
        "load_after": load_after,
        "load_max_during": load_max[0],
        "rustc_before": rustc_before,
        "rustc_after": rustc_after,
        "rustc_max_during": rustc_max[0],
        "cargo_overlapped": rustc_max[0] > 0,
        "slots_before": slots_before,
        "slots_after": slots_after,
        "results": sorted(results, key=lambda r: (r["copy"], r["run"], r["kind"])),
        "retries": retries,
        "errors": errors,
    }
    if rustc_max[0] > 0:
        errors.append("cargo build overlapped batch")
    out_path.write_text(json.dumps(data, indent=2) + "\n")
    print(f"[{args.tag}] wrote {out_path}; errors={len(errors)}", flush=True)
    if errors:
        sys.exit(1)


if __name__ == "__main__":
    main()

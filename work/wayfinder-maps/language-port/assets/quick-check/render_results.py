#!/usr/bin/env python3
"""Summarize quick-check JSON batches into markdown tables.

Reads the JSON files written by quick_check.py (default /tmp/qc/*.json for the
batch tags named on the command line) and prints, per batch, per edit kind and
command, the median and maximum wall time, plus the batch memory/noise fields.
"""

import json
import statistics
import sys
from collections import defaultdict


def p90(values):
    values = sorted(values)
    i = max(0, min(len(values) - 1, int(round(0.9 * (len(values) - 1)))))
    return values[i]


def main():
    paths = sys.argv[1:]
    for path in paths:
        d = json.load(open(path))
        print(f"\n## {path}: project={d['project']} copies={d['copies']} "
              f"runs={d['runs']} wall={d['wall_seconds']:.1f}s")
        print(f"memory idle={d['idle_mem_bytes']} peak={d['peak_mem_bytes']} "
              f"delta={d['peak_minus_idle_bytes']} "
              f"anon_growth={d.get('anon_growth_bytes')}")
        print(f"load before={d['load_before'][0]:.2f} after={d['load_after'][0]:.2f} "
              f"rustc max={d['rustc_max_during']} errors={d['errors']}")
        g = defaultdict(list)
        for r in d["results"]:
            g[(r["kind"], "targeted")].append(r["targeted_seconds"])
            g[(r["kind"], "all")].append(r["all_seconds"])
        print("| kind | command | n | median s | max s | p90 s |")
        print("|---|---|---:|---:|---:|---:|")
        for (kind, cmd), vals in sorted(g.items()):
            print(f"| {kind} | {cmd} | {len(vals)} | "
                  f"{statistics.median(vals):.2f} | {max(vals):.2f} | {p90(vals):.2f} |")
        all_t = [r["targeted_seconds"] for r in d["results"]]
        all_a = [r["all_seconds"] for r in d["results"]]
        if all_t:
            print(f"overall targeted: median={statistics.median(all_t):.2f} "
                  f"max={max(all_t):.2f} p90={p90(all_t):.2f}")
            print(f"overall all: median={statistics.median(all_a):.2f} "
                  f"max={max(all_a):.2f} p90={p90(all_a):.2f}")


if __name__ == "__main__":
    main()

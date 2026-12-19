import json,statistics,math
def p90(v):
    v=sorted(v); return v[math.ceil(0.9*len(v))-1]
out=[]
for f in ('cg-load1.json','cg-load3.json'):
    d=json.load(open(f)); R=d['results']; n=d['copies']
    out.append(f"\n## {n} copy/copies (n per kind = {len(R)//4})")
    out.append("| kind | n | targeted median | targeted max | all median | all max |\n|---|--:|--:|--:|--:|--:|")
    for k in d['kinds']:
        t=[r['targeted_seconds'] for r in R if r['kind']==k]; a=[r['all_seconds'] for r in R if r['kind']==k]
        out.append(f"| {k} | {len(t)} | {statistics.median(t):.2f} | {max(t):.2f} | {statistics.median(a):.2f} | {max(a):.2f} |")
    t=[r['targeted_seconds'] for r in R]; a=[r['all_seconds'] for r in R]
    out.append(f"| **overall** | {len(t)} | {statistics.median(t):.2f} (p90 {p90(t):.2f}) | {max(t):.2f} | {statistics.median(a):.2f} (p90 {p90(a):.2f}) | {max(a):.2f} |")
    G=2**30
    out.append(f"\nMemory: idle anon {d['idle_anon_bytes']/G:.3f} GiB, peak anon {d['peak_anon_bytes']/G:.3f} GiB, anon growth {d['anon_growth_bytes']/G:.3f} GiB; memory.current idle {d['idle_mem_bytes']/G:.3f}, peak {d['peak_mem_bytes']/G:.3f}, delta {d['peak_minus_idle_bytes']/G:.3f} GiB. Load before {d['load_before'][0]:.2f}, max during {d['load_max_during']:.2f}; rustc max {d['rustc_max_during']}; wall {d['wall_seconds']:.0f} s; errors {len(d['errors'])}, retries {len(d['retries'])}")
open('stats.md','w').write("\n".join(out)); print("\n".join(out))

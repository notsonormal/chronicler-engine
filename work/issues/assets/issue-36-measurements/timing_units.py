import re,json,sys
for f in sys.argv[1:]:
    t=open(f).read()
    m=re.search(r"const UNIT_DATA = (\[.*?\]);\n",t,re.S)
    d=json.loads(m.group(1))
    print(f, "total units", len(d))
    for u in d:
        if u["target"].strip() in ("","(test)","(bin)","(bin \"chronicler_engine\")","(lib)") or "test" in u["target"] or u["name"]=="chronicler_engine":
            print("  ",u["name"],u["target"],"start",round(u["start"],2),"dur",round(u["duration"],2),"rmeta",u.get("rmeta_time"))

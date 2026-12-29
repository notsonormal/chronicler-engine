"""PROTOTYPE, throwaway. Writes assets/prototype-world-data.js from the shipped files of The PK Girl.
Room positions come from pos.json, a dump of the Room map's own layout with every Room visible."""
import json, pathlib
here = pathlib.Path(__file__).parent; root = here.parent.parent
d = root / "data/worlds/the_pk_girl"
load = lambda p: json.loads(p.read_text())
world = load(d / "world.json"); lore = load(d / "lorebook.json")
modes = {m["character_id"]: m for m in lore["character_modes"]}
chars = []
for f in sorted((root / "data/characters/the_pk_girl").glob("*.json")):
    c = load(f); m = modes.get(c["id"], {"mode": "always_on", "keys": []})
    chars.append({**{k: c.get(k) for k in ("id", "name", "description", "personality", "secrets")},
                  "image": "/data/images/the_pk_girl/%s.jpg" % c["id"], "mode": m["mode"], "keys": m.get("keys", [])})
order = list(modes); chars.sort(key=lambda c: order.index(c["id"]) if c["id"] in order else 99)
out = {"world": {k: v for k, v in world.items() if k != "scenarios"}, "scenarios": world["scenarios"],
       "regions": load(d / "map.json")["overworld"]["regions"], "objectives": load(d / "objectives.json"),
       "triggers": load(d / "triggers.json"), "lore": lore["entries"], "characters": chars,
       "pos": load(here / "pos.json"), "ways": load(here / "ways.json")}
(root / "assets/prototype-world-data.js").write_text("window.PW_DATA = " + json.dumps(out) + ";\n")

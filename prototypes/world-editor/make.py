"""PROTOTYPE, throwaway. Writes assets/prototype-world-data.js from the shipped files of two Worlds:
The PK Girl, which has a story, and Redmist Estate, which has none.
The PK Girl's Room positions come from pos.json, a dump of the Room map's own layout with every Room visible."""
import json, os, pathlib
here = pathlib.Path(__file__).parent; root = here.parent.parent
# The story files come from another checkout when WORLDS_FROM names one, so that an old branch shows today's story.
src = pathlib.Path(os.environ.get("WORLDS_FROM", root))
def load(p, other=None): return json.loads(p.read_text()) if p.exists() else other
SIDES = {"north": (0, -1), "south": (0, 1), "east": (1, 0), "west": (-1, 0)}

def walk(rooms):
    """Positions by walking the exits, for a map with no dump."""
    pos = {rooms[0]["id"]: (0, 0)}; todo = [rooms[0]["id"]]; by = {r["id"]: r for r in rooms}
    while todo:
        at = todo.pop(0)
        for side, to in by[at]["exits"].items():
            if to not in pos: pos[to] = (pos[at][0] + SIDES[side][0], pos[at][1] + SIDES[side][1]); todo.append(to)
    return {k: {"g": 0, "x": x, "y": y} for k, (x, y) in pos.items()}

def world(key):
    d = src / "data/worlds" / key; w = load(d / "world.json"); lore = load(d / "lorebook.json", {"entries": [], "character_modes": []})
    modes = {m["character_id"]: m for m in lore["character_modes"]}; regions = load(d / "map.json")["overworld"]["regions"]; chars = []
    for f in sorted((src / "data/characters" / key).glob("*.json")):
        c = load(f); m = modes.get(c["id"], {"mode": "always_on", "keys": []})
        image = c.get("headshot_image") or "data/images/%s/%s.jpg" % (key, c["id"])
        chars.append({**{k: c.get(k) for k in ("id", "name", "description", "personality", "secrets")},
                      "image": "/" + image, "mode": m["mode"], "keys": m.get("keys", [])})
    order = list(modes); chars.sort(key=lambda c: order.index(c["id"]) if c["id"] in order else 99)
    pk = key == "the_pk_girl"
    return {"world": {k: v for k, v in w.items() if k != "scenarios"}, "scenarios": w["scenarios"], "regions": regions,
            "objectives": load(d / "objectives.json", []), "triggers": load(d / "triggers.json", []), "lore": lore["entries"], "characters": chars,
            "personas": [{"id": f.stem, **{k: load(f).get(k) or "" for k in ("name", "description", "personality")}} for f in sorted((src / "data/personas" / key).glob("*.json"))],
            "pos": load(here / "pos.json") if pk else walk([r for g in regions for r in g["rooms"]]), "ways": load(here / "ways.json") if pk else []}

out = {k: world(k) for k in ("the_pk_girl", "redmist_estate")}
(root / "assets/prototype-world-data.js").write_text("window.PW_DATA = " + json.dumps(out) + ";\n")
# Private test Worlds: data/worlds/_NAME.json, which git ignores. serve.sh puts them where the scratch server can send them.
extra = {p.stem[1:]: load(p) for p in sorted((root / "data/worlds").glob("_*.json"))}
(root / "tmp").mkdir(exist_ok=True)
(root / "tmp/private-worlds.js").write_text("Object.assign(window.PW_DATA, " + json.dumps(extra) + ");\n")

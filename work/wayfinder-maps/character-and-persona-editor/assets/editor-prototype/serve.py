#!/usr/bin/env python3
"""Throwaway prototype server: regenerates data.js from the repo's seed files, then serves the
REPO ROOT on 0.0.0.0:19450 so /assets/... and /data/... resolve like in the real app."""

import functools
import http.server
import json
import socketserver
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[4]
PORT = 19450
PROTO_URL = (
    f"http://localhost:{PORT}/work/wayfinder-maps/character-and-persona-editor/"
    "assets/editor-prototype/index.html?variant=A"
)


def read(path):
    return json.loads(path.read_text(encoding="utf-8"))


def rooms_of(map_json):
    rooms = []
    for region in map_json["overworld"]["regions"]:
        for room in region["rooms"]:
            rooms.append({"id": room["id"], "name": room["name"], "region": region["name"]})
    return rooms


def load_world(world_dir):
    world = read(world_dir / "world.json")
    key = world["id"]
    map_json = read(world_dir / world["map_file"])
    chars = [read(p) for p in sorted((ROOT / "data/characters" / world["characters_dir"]).glob("*.json"))]
    personas = []
    for p in sorted((ROOT / "data/personas" / key).glob("*.json")):
        card = read(p)
        card["key"] = p.stem
        personas.append(card)
    trig_path = world_dir / "triggers.json"
    triggers = read(trig_path) if trig_path.exists() else []
    return {
        "key": key,
        "name": world["name"],
        "description": world["description"],
        "global_rules": world.get("global_rules", []),
        "default_room_image": world.get("default_room_image", ""),
        "map_json": json.dumps(map_json, indent=2),
        "scenarios_json": json.dumps(world.get("scenarios", []), indent=2),
        "rooms": rooms_of(map_json),
        "characters": chars,
        "personas": personas,
        "triggers": triggers,
    }


def images():
    out = []
    base = ROOT / "data/images"
    for p in sorted(base.rglob("*.png")):
        rel = p.relative_to(ROOT).as_posix()
        out.append({"path": rel, "label": p.relative_to(base).as_posix(), "source": "seed"})
    return out


def invent(data):
    """Everything invented is tagged prototype: true (the UI shows a 'prototype data' badge)."""
    redmist = next(w for w in data["worlds"] if w["key"] == "redmist_estate")
    death = next(w for w in data["worlds"] if w["key"] == "death_flag")
    redmist["games"] = [
        "Redmist Estate \u2014 31 Oct 2026 (7)",
        "Redmist Estate \u2014 2 Nov 2026 (12)",
        "Redmist Estate \u2014 9 Dec 2026 (3)",
    ]
    death["games"] = ["Death Flag \u2014 14 Nov 2026 (21)", "Death Flag \u2014 1 Dec 2026 (4)"]
    for w in (redmist, death):
        w["games_prototype"] = True
    # Games that use a Persona (a Persona delete is refused while one does).
    next(p for p in redmist["personas"] if p["key"] == "julian")["games_using"] = redmist["games"]
    # Flagged relationship: Gabriella -> Bernard (Bernard is not a Character of this World).
    gabriella = next(c for c in redmist["characters"] if c["id"] == "gabriella")
    gabriella["relationships"].append(
        {
            "with": "bernard",
            "static": "Bernard was her late husband. She speaks of him fondly in public and little in private.",
            "prototype": True,
        }
    )
    # More Triggers, so the list can be reordered; the last one is flagged (missing Character).
    redmist["triggers"] += [
        {
            "key": "carla_checks_in",
            "character_id": "carla",
            "requirement": {"operator": "Gte", "threshold": 3},
            "narration": {
                "name": "Carla Checks In",
                "narration_prompt": "Carla finds the player and quietly reports what she has seen of the staff. She is blunt and brief.",
            },
            "repeat": True,
            "room_id": "gardens",
            "prototype": True,
        },
        {
            "key": "jezebel_ledger",
            "character_id": "jezebel",
            "requirement": {"operator": "Lt", "threshold": 2},
            "narration": {
                "name": "Jezebel and the Ledger",
                "narration_prompt": "Jezebel lays the estate ledgers on the table and begins, without being asked, to explain what the player now owns.",
            },
            "repeat": False,
            "room_id": "financial_office",
            "prototype": True,
        },
        {
            "key": "bernard_portrait",
            "character_id": "bernard",
            "requirement": {"operator": "Eq", "threshold": 0},
            "narration": {
                "name": "The Portrait of Bernard",
                "narration_prompt": "The player stops in front of a large portrait of Bernard Redmist. The staff go quiet around it.",
            },
            "repeat": False,
            "room_id": "library",
            "prototype": True,
        },
    ]
    data["free_personas"] = [
        {
            "key": "mara_vale",
            "name": "Mara Vale",
            "description": "Mara Vale is a travelling archivist in her thirties, ink on her cuffs and a satchel that never closes.",
            "personality": "Dry-humoured, patient, hard to impress.",
            "scenario": "Mara goes wherever an old house still keeps its papers.",
            "secrets": "She is paid by a collector who does not want the papers found.",
            "example_dialogue": '"I only want to see the ledgers. Tea, if you have it."',
            "inventory": ["Brass pocket magnifier", "Folded letter of introduction"],
            "profile_image": None,
            "headshot_image": None,
            "prototype": True,
        },
        {
            "key": "julian_free",
            "name": "Julian",
            "description": "A free version of Julian, written for any World.",
            "personality": "Curious and stubborn.",
            "scenario": "An heir, wherever he arrives.",
            "secrets": "",
            "example_dialogue": "",
            "inventory": [],
            "profile_image": None,
            "headshot_image": None,
            "prototype": True,
        },
    ]
    data["images"].append(
        {"path": "images/3f9a1c0e7b22d4a8", "label": "uploaded: harbour-sketch.webp", "source": "uploaded", "prototype": True}
    )


def build_data():
    data = {"worlds": [load_world(p.parent) for p in sorted((ROOT / "data/worlds").glob("*/world.json"))]}
    data["images"] = images()
    invent(data)
    out = HERE / "data.js"
    out.write_text(
        "// Generated by serve.py from data/. Do not edit. Invented entries carry prototype: true.\n"
        "window.PROTO_DATA = " + json.dumps(data, indent=1, ensure_ascii=False) + ";\n",
        encoding="utf-8",
    )
    print(f"wrote {out.relative_to(ROOT)} ({out.stat().st_size // 1024} KB)")


class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Cache-Control", "no-store")
        super().end_headers()


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


def main():
    build_data()
    handler = functools.partial(Handler, directory=str(ROOT))
    with Server(("0.0.0.0", PORT), handler) as httpd:
        print(PROTO_URL, flush=True)
        try:
            httpd.serve_forever()
        except KeyboardInterrupt:
            sys.exit(0)


if __name__ == "__main__":
    main()

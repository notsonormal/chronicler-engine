// PROTOTYPE, throwaway. Variant D: the whole story in reading order, beside the map of the same World.
// Choosing an Objective, or a scene of one, turns the map to that moment of the story.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc } = PW;
  const CW = 150, RH = 84, W = 122, H = 48, PAD = 26, HEAD = 40;
  let WIDE = 1240;

  // What the player can have on his map at a moment: open Rooms, and what each Objective showed so far.
  function known(key) {
    const S = PW.S, before = new Set(), add = (k) => { if (!before.has(k)) { before.add(k); PW.get("objective", k)?.needs.forEach(add); } };
    add(key);
    const open = (r) => !r.hidden && !PW.get("region", r.region)?.hidden, out = new Set(S.rooms.filter(open).map((r) => r.id));
    S.objectives.filter((o) => before.has(o.key)).forEach((o) => {
      S.rooms.forEach((r) => { if (r.id === o.place || (r.region === o.place && !r.hidden) || o.shows.includes(r.id) || r.id === o.done_room) out.add(r.id); });
    });
    return out;
  }

  function layout() {
    const groups = new Map();
    PW.S.rooms.forEach((r) => { if (!groups.has(r.pos.g)) groups.set(r.pos.g, []); groups.get(r.pos.g).push(r); });
    let x = 0, y = 0, tall = 0;
    const out = [];
    const list = [...groups.values()];
    PW.S.regions.filter((r) => !PW.S.rooms.some((x) => x.region === r.id)).forEach((r) => list.push(Object.assign([], { region: r })));
    for (const rooms of list) {
      const xs = rooms.map((r) => r.pos.x), ys = rooms.map((r) => r.pos.y), minX = Math.min(...xs, rooms.length ? Infinity : 0), minY = Math.min(...ys, rooms.length ? Infinity : 0);
      const cols = rooms.length ? Math.max(...xs) - minX + 1 : 1, rows = rooms.length ? Math.max(...ys) - minY + 1 : 1;
      const w = Math.max(cols * CW + PAD, 210), h = rows * RH + HEAD + PAD / 2;
      if (x && x + w > WIDE) { x = 0; y += tall + 22; tall = 0; }
      const at = new Map(rooms.map((r) => [r.id, { x: x + PAD / 2 + (r.pos.x - minX) * CW + CW / 2, y: y + HEAD + (r.pos.y - minY) * RH + RH / 2 }]));
      out.push({ rooms, x, y, w, h, at, regions: rooms.region ? [rooms.region.id] : [...new Set(rooms.map((r) => r.region))] });
      x += w + 22; tall = Math.max(tall, h);
    }
    const wide = Math.max(...out.map((g) => g.x + g.w), 1);
    return { groups: out, w: wide, h: y + tall + 90, zoom: Math.max(0.8, Math.min(1, WIDE / wide)).toFixed(2) };
  }

  const parts = () => {
      const S = PW.S, moment = PW.moment(), o = moment && PW.get("objective", moment);
      const L = layout(), seen = moment ? known(moment) : null;
      const scenes = moment ? PW.scenesOf(moment) : S.triggers;
      const at = new Map(L.groups.flatMap((g) => [...g.at]));
      const starts = new Map(S.scenarios.filter((s) => !moment || s.objectives.includes(moment)).map((s) => [s.starting_room_id, s]));
      const s = PW.sel, near = s ? new Set(PW.about(s.type, s.id).map(([t, i]) => t + ":" + i)) : new Set();
      const goal = (id, region) => o && (o.place === id || o.place === region);
      const pin = (t) => `<button type="button" class="pw-pin pw-${t.kind}${s?.id === t.key ? " sel" : ""}${near.has("trigger:" + t.key) ? " near" : ""}${s && s.type !== "objective" && !near.has("trigger:" + t.key) && s.id !== t.key ? " off" : ""}" data-act="select" data-type="trigger" data-id="${t.key}" title="${esc(t.name + " · " + PW.whenText(t))}">${moment ? esc(t.name) : ""}</button>`;
      const pins = (list) => { const l = PW.byStory(list); return l.length ? `<div class="pw-pins">${l.slice(0, moment ? 9 : 8).map(pin).join("")}</div>` : ""; };
      const lines = [], done = new Set();
      S.rooms.forEach((r) => Object.values(r.exits).forEach((to) => {
        const a = at.get(r.id), b = at.get(to), k = [r.id, to].sort().join();
        if (!a || !b || done.has(k)) return;
        done.add(k);
        const faint = seen && (!seen.has(r.id) || !seen.has(to));
        const oneWay = !Object.values(PW.get("room", to).exits).includes(r.id);
        lines.push(`<polyline points="${a.x},${a.y} ${(a.x + b.x) / 2},${(a.y + b.y) / 2} ${b.x},${b.y}" class="${faint ? "faint" : ""}"${oneWay ? ' marker-mid="url(#pw-one)"' : ""}/>`);
      }));
      const groups = L.groups.map((g) => {
        const isGoal = o && g.regions.includes(o.place);
        return `<section class="pw-area${isGoal ? " goal" : ""}" style="left:${g.x}px;top:${g.y}px;width:${g.w}px;height:${g.h}px"><header>${g.regions.map((r) => `<button type="button" class="pw-regionname${s?.id === r ? " sel" : ""}${near.has("region:" + r) ? " near" : ""}" data-act="select" data-type="region" data-id="${r}">${esc(PW.nameOf("region", r))}</button>${pins(scenes.filter((t) => t.region_id === r))}`).join("")}</header></section>`;
      }).join("");
      const rooms = S.rooms.map((r) => {
        const p = at.get(r.id), sel = s?.type === "room" && s.id === r.id, hidden = seen ? !seen.has(r.id) : r.hidden;
        const free = sel ? ["north", "east", "south", "west", "up", "down"].filter((side) => !r.exits[side]).map((side) => `<button type="button" class="pw-grow-${side}" data-act="add-room" data-region="${r.region}" data-from="${r.id}" data-side="${side}" title="Add a Room: ${side}" aria-label="Add a Room: ${side}">+${side === "up" || side === "down" ? " " + side : ""}</button>`).join("") : "";
        return `<div class="pw-rm${sel ? " sel" : ""}${hidden ? " hidden" : ""}${o?.place === r.id ? " goal" : ""}${near.has("room:" + r.id) ? " near" : ""}" style="left:${p.x - W / 2}px;top:${p.y - H / 2}px;width:${W}px;height:${H}px"><button type="button" class="pw-roomname" data-act="select" data-type="room" data-id="${r.id}">${esc(PW.roomLabel(r)) || "New Room"}</button>${starts.has(r.id) ? `<button type="button" class="pw-flag" data-act="select" data-type="scenario" data-id="${starts.get(r.id).id}" title="Start: ${esc(starts.get(r.id).name)}">Start</button>` : ""}${pins(scenes.filter((t) => t.room_id === r.id))}${free}</div>`;
      }).join("");
      const everywhere = scenes.filter((t) => !t.room_id && !t.region_id);
      // Where the story last left the player, for the arrow to the next place.
      const spot = (p) => { const r = PW.get("region", p), mates = S.rooms.filter((x) => x.region === p); return at.get(p) || (r && (at.get(r.travel_room) || at.get((mates.find((x) => !x.hidden) || mates[0])?.id))); };
      const left = (key, i = 0) => { const p = PW.get("objective", key); if (!p || i > 30) return null; const end = PW.get("trigger", p.done_by || ""); return (p !== o && (p.place || end?.room_id || end?.region_id || PW.byStory(PW.scenesOf(key)).findLast((t) => t.room_id || t.region_id)?.room_id)) || (p.needs.length ? left(p.needs[0], i + 1) : null); };
      const a = o?.place && spot(left(moment) || S.scenarios.find((s) => s.objectives.includes(moment) || !moment)?.starting_room_id || S.scenarios[0]?.starting_room_id), b = o?.place && spot(o.place);
      const route = a && b && (a.x !== b.x || a.y !== b.y) ? (() => { const dx = b.x - a.x, dy = b.y - a.y, n = Math.hypot(dx, dy), bend = Math.min(60, n / 5), cx = (a.x + b.x) / 2 - (dy / n) * bend, cy = (a.y + b.y) / 2 + (dx / n) * bend; const ex = b.x - cx, ey = b.y - cy, en = Math.hypot(ex, ey), cut = Math.min(ey && Math.abs(ex / ey) < W / H ? (H / 2) * (en / Math.abs(ey)) : (W / 2) * (en / Math.abs(ex)), en - 10); return `<svg class="pw-route" width="${L.w}" height="${L.h}"><defs><marker id="pw-tip" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto"><path d="M0 0L10 5L0 10z"/></marker></defs><path d="M${a.x} ${a.y}Q${cx} ${cy} ${b.x - (ex / en) * cut} ${b.y - (ey / en) * cut}" marker-end="url(#pw-tip)"/></svg>`; })() : "";
      const blank = !S.rooms.length ? `<div class="pw-first"><h3>Start with a place</h3><p>Where does the player stand when the story begins?</p><button type="button" class="btn-primary" data-act="add-room">Add the first Room</button></div>` : "";
      const key = "<span>Dashed: the player does not know it yet</span>";
      const now = moment ? `<div class="pw-now"><span>The player's map during</span><button type="button" class="pw-chip pw-objective" data-act="select" data-type="objective" data-id="${moment}">${esc(o.name || "No name yet")}</button><button type="button" class="pw-add" data-act="close">Show the whole World</button>${o.place ? `<span>Arrow to ${esc(PW.placeName(o.place))}</span>` : `<span class="pw-warnline">No arrow on the map</span>`}${everywhere.length ? `<span>Anywhere:</span>${pins(everywhere)}` : ""}${key}</div>` : `<div class="pw-now"><span><i class="pw-dot pw-event"></i> Event</span><span><i class="pw-dot pw-nudge"></i> Nudge</span>${key}<span class="pw-grow"></span><button type="button" class="pw-add" data-act="add" data-type="region">+ Region</button></div>`;
      const canvas = `<div class="pw-canvas"><div class="pw-world" style="width:${L.w}px;height:${L.h}px;zoom:${L.zoom}">${groups}<svg width="${L.w}" height="${L.h}"><defs><marker id="pw-one" viewBox="0 0 10 10" refX="5" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10z" fill="#9a9a9a"/></marker></defs>${lines.join("")}</svg>${rooms}${route}</div>${blank}</div>`;
      return { now, canvas };
  };

  PW.mapView = (wide) => { WIDE = wide; return parts(); };

  PW.variants.D = {
    reset() { Object.assign(PW.ui0, { tab: "story", find: "", only: false, open: {}, center: "" }); },
    render() {
      const side = Math.min(400, Math.max(300, innerWidth * 0.27));
      WIDE = innerWidth - 2 * side - 48;
      const u = PW.ui0, map = !PW.S.world.no_map && (u.center || (PW.S.rooms.length || !PW.S.objectives.length ? "map" : "lines")) === "map";
      const pick = PW.S.world.no_map ? "" : `<div class="pw-pick">${[["map", "Map"], ["lines", "Story lines"]].map(([k, t]) => `<button type="button" data-act="center" data-k="${k}" class="${(k === "map") === map ? "on" : ""}">${t}</button>`).join("")}</div>`;
      const p = map ? parts() : { now: `<div class="pw-now"><span>Top to bottom: an Objective opens when all the ones above it are over</span><span class="pw-sign"><i class="pw-event"></i>Event <i class="pw-nudge"></i>Nudge</span></div>`, canvas: PW.lines(WIDE) };
      return `${PW.list()}<div class="pw-mapcol">${p.now.replace(">", ">" + pick)}${p.canvas}</div>${PW.editor()}`;
    },
    change(el) { if (el.dataset.only == null) return false; PW.ui0.only = el.checked; return true; },
    after(root) {
      if (PW.ui.jump) {
        const canvas = root.querySelector(".pw-canvas"), to = canvas.querySelector(".pw-pin.sel, .pw-rm.goal, .pw-area.goal") || canvas.querySelector(".pw-pins");
        const node = canvas.querySelector(".pw-node.sel, .pw-node .pw-pin.sel");
        if (node) node.scrollIntoView({ block: "nearest", inline: "nearest" });
        else if (to?.closest(".pw-rm, .pw-area")) canvas.scrollTo({ top: to.closest(".pw-rm, .pw-area").getBoundingClientRect().top - canvas.getBoundingClientRect().top + canvas.scrollTop - 160 });
      }
      // A click on the map turns the story to the first place that it belongs to.
      if (PW.sel && !PW.ui.jump && PW.shown !== PW.ui.lastShown) {
        const list = root.querySelector(".pw-storylist"), box = list.getBoundingClientRect(), hits = [...list.querySelectorAll(".sel, .near")];
        const seen = (el) => { const r = el.getBoundingClientRect(); return r.bottom > box.top && r.top < box.bottom; };
        if (hits.length && !hits.some(seen)) hits[0].scrollIntoView({ block: "center" });
      }
      PW.ui.lastShown = PW.shown; PW.ui.jump = false;
    },
  };
})();

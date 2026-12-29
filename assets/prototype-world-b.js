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
      const s = PW.sel, near = s ? new Set(PW.links(s.type, s.id).map(([t, i]) => t + ":" + i)) : new Set();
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

  // Variant D: the whole story in reading order on the left, the map of the same World on the right.
  // A World without Objectives keeps the same screen: its story column holds only what can happen any time.
  let tab = "story";
  const plain = PW.plain;
  function story() {
    const S = PW.S, s = PW.sel, near = s ? new Set(PW.links(s.type, s.id).map(([t, i]) => t + ":" + i)) : new Set();
    const mark = (type, id) => (s?.type === type && s.id === id ? " sel" : near.has(type + ":" + id) ? " near" : "");
    const beat = (t) => `<button type="button" class="pw-line${mark("trigger", t.key)}" data-act="beat" data-id="${t.key}">${PW.icon("trigger", t.key)}<b>${esc(t.name || "No name yet")}</b><span>${esc(PW.whenText(t))}</span></button>`;
    const add = (key) => `<span class="pw-adds"><button type="button" class="pw-add" data-act="add-trigger" data-kind="event" data-objective="${key}">+ Event</button><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" data-objective="${key}">+ Nudge</button>${key ? `<button type="button" class="pw-add" data-act="add-after" data-after="${key}">+ Objective after this</button>` : ""}</span>`;
    const free = PW.S.triggers.filter((t) => !t.objective);
    const starts = `<section class="pw-part"><h4>The player can start at</h4>${S.scenarios.map((x) => `<button type="button" class="pw-line${mark("scenario", x.id)}" data-act="select" data-type="scenario" data-id="${x.id}">${PW.icon("scenario", x.id)}<b>${esc(x.name || "No name yet")}</b><span>${x.starting_room_id ? esc(PW.placeName(x.starting_room_id)) : "no Room yet"}${x.objectives.length && S.objectives[0]?.key !== x.objectives[0] ? " · later in the story" : ""}</span></button>`).join("")}<button type="button" class="pw-add" data-act="add" data-type="scenario">+ Scenario</button></section>`;
    const any = `<section class="pw-part"><h4>Can happen any time</h4>${free.map(beat).join("") || "<p class='pw-none'>Nothing yet</p>"}${add("")}</section>`;
    let chapter = null;
    const goals = S.objectives.map((o, i) => {
      const prev = S.objectives[i - 1], after = o.needs.length && !(o.needs.length === 1 && o.needs[0] === prev?.key) ? `<p class="pw-after">After ${o.needs.map((k) => esc(PW.nameOf("objective", k))).join(" and ")}</p>` : "";
      const head = o.chapter !== chapter && o.chapter ? `<h3 data-chapter="${esc(o.chapter)}">${esc(o.chapter)}</h3>` : "";
      chapter = o.chapter;
      const end = PW.endsBy(o) === "event" && !o.done_by ? "Ends with an Event that is not chosen yet" : PW.endsBy(o) === "event" ? "Ends with the Event “" + esc(PW.nameOf("trigger", o.done_by)) + "”" : "Ends when: " + (plain(o.done_when) || "nothing yet");
      return `${head}<section class="pw-goal${PW.moment() === o.key ? " on" : ""}${mark("objective", o.key)}"><button type="button" class="pw-goalhead" data-act="moment" data-k="${o.key}"><i>${i + 1}</i><b>${esc(o.name || "No name yet")}</b><p>${plain(o.direction) || "What is going on now?"}</p></button>${after}${o.place ? `<p class="pw-to">Arrow to ${esc(PW.placeName(o.place))}</p>` : ""}${PW.byStory(PW.scenesOf(o.key)).map(beat).join("")}<p class="pw-end" title="${plain(o.done_when)}">${end}</p>${PW.pulls(o).length ? "" : `<p class="pw-stuck">Nothing helps a stuck player</p>`}${add(o.key)}</section>`;
    }).join("");
    const none = `<section class="pw-part pw-nostory"><h4>No set story</h4><p>The player is free to go anywhere. The narrator, the Characters and the Events above make the story.</p><button type="button" class="pw-add" data-act="add-moment">+ Add a story, one Objective at a time</button></section>`;
    const chapters = [...new Set(S.objectives.map((o) => o.chapter).filter(Boolean))];
    const jump = chapters.length > 1 ? `<select class="pw-addlink pw-jump" data-jump aria-label="Go to a chapter"><option value="">Go to a chapter</option>${chapters.map((c) => `<option value="${esc(c)}">${esc(c)}</option>`).join("")}</select>` : "";
    PW.ui.jumpList = jump;
    return starts + any + (S.objectives.length ? goals + `<p class="pw-theend">The story ends here. The player can play on after it.</p>`+ `<button type="button" class="pw-add pw-lastadd" data-act="add-moment">+ Objective at the end</button>` : none);
  }
  const cards = (type, list, key) => {
    const s = PW.sel, near = s ? new Set(PW.links(s.type, s.id).map(([t, i]) => t + ":" + i)) : new Set();
    return `<section class="pw-part">${list.map((x) => { const id = x[key], n = PW.links(type, id).length; return `<button type="button" class="pw-scene${s?.id === id ? " sel" : ""}${near.has(type + ":" + id) ? " near" : ""}" data-act="select" data-type="${type}" data-id="${esc(id)}">${PW.icon(type, id)}<b>${esc(x.name || "No name yet")}</b><span>${x.mode === "always_on" ? "The narrator always knows this" : n ? `Comes in at ${n} point${n > 1 ? "s" : ""} of the story` : x.keys?.length ? "Comes in by its words" : "Nothing brings it in yet"}</span></button>`; }).join("")}<button type="button" class="pw-add" data-act="add" data-type="${type}">+ ${type === "lore" ? "Lore" : "Character"}</button></section>`;
  };
  PW.variants.D = {
    reset() { tab = "story"; },
    render() {
      const side = Math.min(400, Math.max(300, innerWidth * 0.27));
      WIDE = innerWidth - 2 * side - 48;
      const p = parts();
      const body = tab === "story" ? story() : tab === "characters" ? cards("character", PW.S.characters, "id") : cards("lore", PW.S.lore, "key");
      return `<nav class="pw-rail pw-story"><div class="pw-railtabs">${[["story", "Story"], ["characters", "Characters"], ["lore", "Lore"]].map(([k, n]) => `<button type="button" class="${k === tab ? "on" : ""}" data-act="storytab" data-k="${k}">${n}</button>`).join("")}</div>${tab === "story" ? PW.ui.jumpList : ""}<div class="pw-storylist">${body}</div></nav><div class="pw-mapcol">${p.now}${p.canvas}</div>${PW.editor()}`;
    },
    change(el) {
      if (el.dataset.jump == null) return false;
      const h = [...document.querySelectorAll("#pw [data-chapter]")].find((x) => x.dataset.chapter === el.value), list = h?.closest(".pw-storylist");
      if (h) list.scrollTop += h.getBoundingClientRect().top - list.getBoundingClientRect().top - 10;
      return true;
    },
    after(root) {
      if (PW.ui.jump) {
        const canvas = root.querySelector(".pw-canvas"), to = canvas.querySelector(".pw-pin.sel, .pw-rm.goal, .pw-area.goal") || canvas.querySelector(".pw-pins");
        if (to) canvas.scrollTo({ top: to.closest(".pw-rm, .pw-area").getBoundingClientRect().top - canvas.getBoundingClientRect().top + canvas.scrollTop - 160 });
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
  PW.actions.storytab = (d) => (tab = d.k);
  PW.actions.moment = (d) => { PW.select("objective", d.k); PW.ui.jump = true; };
  PW.actions["add-moment"] = () => PW.select("objective", PW.add.objective());
  PW.actions.beat = (d) => { PW.ui.jump = true; PW.select("trigger", d.id); };
  PW.actions["add-after"] = (d) => {
    const k = PW.add.objective(d.after), next = PW.S.objectives.filter((o) => o.needs.includes(k)).map((o) => `“${o.name || "No name yet"}”`);
    if (next.length) PW.ui.said = `${next.join(" and ")} now come${next.length > 1 ? "" : "s"} after the new Objective.`;
    PW.select("objective", k);
  };
})();

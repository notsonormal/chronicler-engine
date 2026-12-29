// PROTOTYPE, throwaway. Variant B: the World as a place. The map is the page. A strip of Objectives
// under it turns the map to one moment of the story, and pins show what can happen where.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc } = PW;
  const CW = 150, RH = 84, W = 122, H = 48, PAD = 26, HEAD = 40;
  let WIDE = 1240;
  let palette = "characters";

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
    return { groups: out, w: WIDE + 10, h: y + tall + 90 };
  }

  const parts = () => {
      const S = PW.S, moment = S.objectives.some((o) => o.key === PW.ui.moment) ? PW.ui.moment : "", o = moment && PW.get("objective", moment);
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
        lines.push(`<line x1="${a.x}" y1="${a.y}" x2="${b.x}" y2="${b.y}" class="${faint ? "faint" : ""}"/>`);
      }));
      const groups = L.groups.map((g) => {
        const isGoal = o && g.regions.includes(o.place);
        return `<section class="pw-area${isGoal ? " goal" : ""}" style="left:${g.x}px;top:${g.y}px;width:${g.w}px;height:${g.h}px"><header>${g.regions.map((r) => `<button type="button" class="pw-regionname${s?.id === r ? " sel" : ""}${near.has("region:" + r) ? " near" : ""}" data-act="select" data-type="region" data-id="${r}">${esc(PW.nameOf("region", r))}</button>${pins(scenes.filter((t) => t.region_id === r))}`).join("")}</header></section>`;
      }).join("");
      const rooms = S.rooms.map((r) => {
        const p = at.get(r.id), sel = s?.type === "room" && s.id === r.id, hidden = seen ? !seen.has(r.id) : r.hidden;
        const free = sel ? ["north", "east", "south", "west"].filter((side) => !r.exits[side]).map((side) => `<button type="button" class="pw-grow-${side}" data-act="add-room" data-region="${r.region}" data-from="${r.id}" data-side="${side}" aria-label="Add a Room to the ${side}">+</button>`).join("") : "";
        return `<div class="pw-rm${sel ? " sel" : ""}${hidden ? " hidden" : ""}${o?.place === r.id ? " goal" : ""}${near.has("room:" + r.id) ? " near" : ""}" style="left:${p.x - W / 2}px;top:${p.y - H / 2}px;width:${W}px;height:${H}px"><button type="button" class="pw-roomname" data-act="select" data-type="room" data-id="${r.id}">${esc(PW.roomLabel(r)) || "New Room"}</button>${starts.has(r.id) ? `<button type="button" class="pw-flag" data-act="select" data-type="scenario" data-id="${starts.get(r.id).id}" title="Start: ${esc(starts.get(r.id).name)}">Start</button>` : ""}${pins(scenes.filter((t) => t.room_id === r.id))}${free}</div>`;
      }).join("");
      const everywhere = scenes.filter((t) => !t.room_id && !t.region_id);
      const list = { characters: ["character", "id"], lore: ["lore", "key"], scenarios: ["scenario", "id"] }[palette];
      const rail = `<nav class="pw-rail"><div class="pw-railtabs">${[["characters", "Characters"], ["lore", "Lore"], ["scenarios", "Scenarios"]].map(([k, n]) => `<button type="button" class="${k === palette ? "on" : ""}" data-act="palette" data-k="${k}">${n}</button>`).join("")}</div><div class="pw-raillist">${S[palette].map((x) => { const id = x[list[1]]; return `<button type="button" class="pw-scene${s?.id === id ? " sel" : ""}${near.has(list[0] + ":" + id) ? " near" : ""}" data-act="select" data-type="${list[0]}" data-id="${esc(id)}">${PW.icon(list[0], id)}<b>${esc(x.name || "No name yet")}</b></button>`; }).join("")}<button type="button" class="pw-add" data-act="add" data-type="${list[0]}">+ ${{ characters: "Character", lore: "Lore", scenarios: "Scenario" }[palette]}</button></div></nav>`;
      const blank = !S.rooms.length ? `<div class="pw-first"><h3>Start with a place</h3><p>Where does the player stand when the story begins?</p><button type="button" class="btn-primary" data-act="add-room">Add the first Room</button></div>` : "";
      const strip = `<div class="pw-strip"><button type="button" class="pw-step all${moment ? "" : " on"}" data-act="moment" data-k="">Whole story</button>${S.objectives.map((x, i) => `<button type="button" class="pw-step${x.key === moment ? " on" : ""}${near.has("objective:" + x.key) ? " near" : ""}${PW.pulls(x).length ? "" : " gap"}" data-act="moment" data-k="${x.key}"><i>${i + 1}</i>${esc(x.name || "No name yet")}</button>`).join("")}<button type="button" class="pw-step pw-add" data-act="add-moment">+ Objective</button></div>`;
      const now = moment ? `<div class="pw-now"><button type="button" class="pw-chip pw-objective" data-act="select" data-type="objective" data-id="${moment}">${esc(o.name || "No name yet")}</button>${o.place ? `<span>Arrow to ${esc(PW.placeName(o.place))}</span>` : `<span class="pw-warnline">No arrow on the map</span>`}${everywhere.length ? `<span>Anywhere:</span>${pins(everywhere)}` : ""}<span class="pw-grow"></span><button type="button" class="pw-add" data-act="add-trigger" data-kind="event" data-objective="${moment}">+ Event</button><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" data-objective="${moment}">+ Nudge</button></div>` : `<div class="pw-now"><span><i class="pw-dot pw-event"></i> Event</span><span><i class="pw-dot pw-nudge"></i> Nudge</span><span>Dashed: hidden until the story gets there</span><span class="pw-grow"></span><button type="button" class="pw-add" data-act="add" data-type="region">+ Region</button></div>`;
      const canvas = `<div class="pw-canvas"><div class="pw-world" style="width:${L.w}px;height:${L.h}px">${groups}<svg width="${L.w}" height="${L.h}">${lines.join("")}</svg>${rooms}</div>${blank}</div>`;
      return { rail, now, canvas, strip };
  };

  PW.variants.B = {
    reset() { PW.ui.moment = ""; },
    render() {
      WIDE = 1240;
      const p = parts();
      return `${p.rail}<div class="pw-mapcol">${p.now}${p.canvas}${p.strip}</div>${PW.editor()}`;
    },
    after(root) {
      const goal = root.querySelector(".pw-rm.goal, .pw-area.goal"), canvas = root.querySelector(".pw-canvas");
      if (goal && PW.ui.jump) canvas.scrollTo({ left: goal.offsetLeft - 80, top: goal.offsetTop - 60 });
      if (PW.ui.jump) root.querySelector(".pw-step.on")?.scrollIntoView({ inline: "center", block: "nearest" });
      PW.ui.jump = false;
    },
  };
  PW.actions.palette = (d) => (palette = d.k);
  PW.actions.moment = (d) => { PW.ui.moment = d.k; PW.ui.jump = true; PW.select(...(d.k ? ["objective", d.k] : [null])); };
  PW.actions["add-moment"] = () => { const k = PW.add.objective(); PW.ui.moment = k; PW.select("objective", k); };

  // Variant D: the whole story in reading order on the left, the map of the same World on the right.
  // A World without Objectives keeps the same screen: its story column holds only what can happen any time.
  let tab = "story";
  const plain = (text) => esc(String(text || "").replace(/\{\{user\}\}/g, "the player").replace(/^./, (c) => c.toUpperCase()));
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
      const head = o.chapter !== chapter && o.chapter ? `<h3>${esc(o.chapter)}</h3>` : "";
      chapter = o.chapter;
      const end = PW.endsBy(o) === "event" ? "Ends with the Event “" + esc(PW.nameOf("trigger", o.done_by)) + "”" : "Ends when: " + (plain(o.done_when) || "nothing yet");
      return `${head}<section class="pw-goal${PW.ui.moment === o.key ? " on" : ""}${mark("objective", o.key)}"><button type="button" class="pw-goalhead" data-act="moment" data-k="${o.key}"><i>${i + 1}</i><b>${esc(o.name || "No name yet")}</b><p>${plain(o.direction) || "What is going on now?"}</p></button>${after}${o.place ? `<p class="pw-to">Arrow to ${esc(PW.placeName(o.place))}</p>` : ""}${PW.byStory(PW.scenesOf(o.key)).map(beat).join("")}<p class="pw-end" title="${plain(o.done_when)}">${end}</p>${PW.pulls(o).length ? "" : `<p class="pw-stuck">Nothing helps a stuck player</p>`}${add(o.key)}</section>`;
    }).join("");
    const none = `<section class="pw-part pw-nostory"><h4>No set story</h4><p>The player goes where he likes. The narrator, the Characters and the Events above make the story.</p><button type="button" class="pw-add" data-act="add-moment">+ Add a story, one Objective at a time</button></section>`;
    return starts + any + (S.objectives.length ? goals + `<button type="button" class="pw-add pw-lastadd" data-act="add-moment">+ Objective at the end</button>` : none);
  }
  const cards = (type, list, key) => {
    const s = PW.sel, near = s ? new Set(PW.links(s.type, s.id).map(([t, i]) => t + ":" + i)) : new Set();
    return `<section class="pw-part">${list.map((x) => { const id = x[key], n = PW.links(type, id).length; return `<button type="button" class="pw-scene${s?.id === id ? " sel" : ""}${near.has(type + ":" + id) ? " near" : ""}" data-act="select" data-type="${type}" data-id="${esc(id)}">${PW.icon(type, id)}<b>${esc(x.name || "No name yet")}</b><span>${x.mode === "always_on" ? "The narrator always knows this" : n ? `Comes in at ${n} point${n > 1 ? "s" : ""} of the story` : "Comes in only by its words"}</span></button>`; }).join("")}<button type="button" class="pw-add" data-act="add" data-type="${type}">+ ${type === "lore" ? "Lore" : "Character"}</button></section>`;
  };
  PW.variants.D = {
    reset() { PW.ui.moment = ""; tab = "story"; },
    render() {
      WIDE = Math.max(640, innerWidth - 860);
      const p = parts();
      const body = tab === "story" ? story() : tab === "characters" ? cards("character", PW.S.characters, "id") : cards("lore", PW.S.lore, "key");
      return `<nav class="pw-rail pw-story"><div class="pw-railtabs">${[["story", "Story"], ["characters", "Characters"], ["lore", "Lore"]].map(([k, n]) => `<button type="button" class="${k === tab ? "on" : ""}" data-act="storytab" data-k="${k}">${n}</button>`).join("")}</div><div class="pw-storylist">${body}</div></nav><div class="pw-mapcol">${p.now}${p.canvas}</div>${PW.editor()}`;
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
  PW.actions.beat = (d) => { PW.ui.moment = PW.get("trigger", d.id).objective || ""; PW.ui.jump = true; PW.select("trigger", d.id); };
  PW.actions["add-after"] = (d) => { const k = PW.add.objective(d.after); PW.ui.moment = k; PW.select("objective", k); };
})();

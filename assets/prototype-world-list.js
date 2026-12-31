// PROTOTYPE, throwaway. The left column: the same flat lists, grouped by the links that the World files already hold.
// Story order comes from `needs`, places from Rooms and Regions, Characters from Events and from the names in a text.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc, plain } = PW, ui = PW.ui0 = { tab: "story", find: "", only: false, open: {}, center: "" };
  const n = (count, word) => `${count} ${word}${count === 1 ? "" : "s"}`;
  const uniq = (l) => [...new Set(l.filter(Boolean))];

  // ---- what belongs together ----
  const regionOf = (p) => (PW.get("room", p) ? PW.get("room", p).region : PW.get("region", p) ? p : "");
  const names = (c) => uniq([c.name, ...(c.name || "").split(" ")]).filter((w) => w.length > 3 || w === c.name);
  const named = (c, text) => c.name && names(c).some((w) => new RegExp(`(^|[^\\p{L}])${w.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}($|[^\\p{L}])`, "u").test(text || ""));
  const whoIn = (t) => PW.S.characters.filter((c) => t.character_id === c.id || t.loads.characters.includes(c.id) || named(c, t.text)).map((c) => c.id);
  const whoNamed = (o) => PW.S.characters.filter((c) => named(c, o.direction + " " + (o.done_when || ""))).map((c) => c.id);
  const who = (o) => uniq([...whoNamed(o), ...PW.scenesOf(o.key).flatMap(whoIn)]);
  const homes = (o) => {
    const set = uniq([o.place, ...PW.scenesOf(o.key).map((t) => t.room_id || t.region_id)].map(regionOf));
    return set.length ? set : uniq(PW.S.scenarios.filter((s) => s.objectives.includes(o.key)).map((s) => regionOf(s.starting_room_id)));
  };
  PW.about = (type, id) => {
    const out = PW.links(type, id), add = (t, i) => out.some(([a, b]) => a === t && b === i) || out.push([t, i]);
    if (type === "character") { PW.S.lore.filter((l) => named(PW.get(type, id), l.name + " " + l.text)).forEach((l) => add("lore", l.key)); PW.S.scenarios.filter((s) => named(PW.get(type, id), s.text + " " + s.start_premise)).forEach((s) => add("scenario", s.id)); PW.S.objectives.filter((o) => who(o).includes(id)).forEach((o) => add("objective", o.key)); PW.S.triggers.filter((t) => whoIn(t).includes(id)).forEach((t) => add("trigger", t.key)); }
    if (type === "region") { PW.S.objectives.filter((o) => homes(o).includes(id)).forEach((o) => add("objective", o.key)); PW.S.triggers.filter((t) => regionOf(t.room_id || t.region_id) === id).forEach((t) => add("trigger", t.key)); PW.S.scenarios.filter((s) => regionOf(s.starting_room_id) === id).forEach((s) => add("scenario", s.id)); PW.S.rooms.filter((r) => r.region === id).forEach((r) => add("room", r.id)); }
    if (type === "lore") PW.S.characters.filter((c) => named(c, PW.get(type, id).name + " " + PW.get(type, id).text)).forEach((c) => add("character", c.id));
    if (type === "objective") who(PW.get(type, id)).forEach((c) => add("character", c));
    if (type === "trigger") whoIn(PW.get(type, id)).forEach((c) => add("character", c));
    return out;
  };

  // ---- the order of the story ----
  // A thread is a set of Objectives that `needs` ties together. In it, a fork holds what opens at the same time,
  // and an Objective that waits for several branches comes after the fork.
  PW.threads = () => {
    const all = PW.S.objectives, by = new Map(all.map((o) => [o.key, o])), order = [], seen = new Set();
    const visit = (o) => { if (seen.has(o.key)) return; seen.add(o.key); o.needs.forEach((k) => by.has(k) && visit(by.get(k))); order.push(o); };
    all.forEach(visit);
    const place = new Map(order.map((o, i) => [o.key, i])), needs = (o) => o.needs.filter((k) => by.has(k) && place.get(k) < place.get(o.key));
    const head = new Map(), find = (k) => (head.get(k) === k ? k : find(head.get(k)));
    order.forEach((o) => { head.set(o.key, o.key); needs(o).forEach((k) => head.set(find(k), o.key)); });
    const up = new Map(), depth = new Map(), long = new Map(), kids = new Map(), kid = (k) => kids.get(k) || kids.set(k, []).get(k);
    order.forEach((o) => {
      const from = needs(o);
      let at = from[0] || "";
      from.slice(1).forEach((b) => { while (at !== b) { if ((depth.get(at) || 0) >= (depth.get(b) || 0)) at = up.get(at) ?? ""; else b = up.get(b) ?? ""; if (!at && !b) break; } });
      up.set(o.key, at); depth.set(o.key, (depth.get(at) || 0) + 1); long.set(o.key, 1 + Math.max(0, ...from.map((k) => long.get(k))));
      kid(at || find(o.key) + "?").push(o);
    });
    const used = new Set(order.flatMap(needs));
    const flow = (at, base) => {
      const list = kid(at), arms = list.filter((o) => needs(o).every((k) => k === base)), joins = list.filter((o) => !arms.includes(o));
      const on = (o) => [{ o }, ...flow(o.key, o.key)];
      return [...(arms.length === 1 ? on(arms[0]) : arms.length ? [{ fork: arms.map(on) }] : []), ...joins.flatMap((o) => [{ o, join: needs(o) }, ...flow(o.key, o.key)])];
    };
    return uniq(order.map((o) => find(o.key))).map((h) => {
      const keys = order.filter((o) => find(o.key) === h), last = keys.reduce((a, b) => (long.get(b.key) > long.get(a.key) ? b : a));
      return { keys, first: keys.find((o) => !needs(o).length), last, side: new Set(keys.filter((o) => !used.has(o.key) && long.get(o.key) < long.get(last.key)).map((o) => o.key)), seq: flow(h + "?", undefined) };
    });
  };

  // An Objective that follows another one: in between, or alongside what already comes next.
  PW.nextButtons = (o) => {
    const next = PW.S.objectives.filter((x) => x.needs.includes(o.key)), name = "“" + esc(next[0]?.name || "the next one") + "”";
    const add = (act, label) => `<button type="button" class="pw-add" data-act="${act}" data-after="${o.key}">+ ${label}</button>`;
    return next.length === 1 ? add("add-after", "Objective between this and " + name) + add("add-side", "Objective alongside " + name) : add(next.length ? "add-side" : "add-after", next.length ? "Another Objective after this" : "Objective after this");
  };

  // ---- rows ----
  let near = new Set();
  const mark = (type, id) => (PW.sel?.type === type && PW.sel.id === id ? " sel" : near.has(type + ":" + id) ? " near" : "");
  const beat = (t, note = "") => `<button type="button" class="pw-line${mark("trigger", t.key)}" data-act="beat" data-id="${t.key}">${PW.icon("trigger", t.key)}<b>${esc(t.name || "No name yet")}</b><span>${note || esc(PW.whenText(t))}</span></button>`;
  const line = (type, id, note = "") => (type === "trigger" ? beat(PW.get(type, id), note) : `<button type="button" class="pw-line${mark(type, id)}" data-act="${type === "objective" ? "moment" : "select"}" data-type="${type}" data-id="${esc(id)}" data-k="${esc(id)}">${PW.icon(type, id)}<b>${esc(PW.nameOf(type, id))}</b><span>${note}</span></button>`);
  const both = (attrs) => `<button type="button" class="pw-add" data-act="add-trigger" data-kind="event" ${attrs}>+ Event</button><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" ${attrs}>+ Nudge</button>`;
  const sum = (list) => { const e = list.filter((t) => t.kind === "event").length, h = list.length - e; return [e && n(e, "Event"), h && n(h, "Nudge")].filter(Boolean).join(", "); };
  const nested = (o, list, note) => line("objective", o.key, `${note ? `<em>${note}</em>` : ""}<q>${plain(o.direction)}</q>`) + (list.length ? `<div class="pw-nest">${PW.byStory(list).map((t) => beat(t)).join("")}</div>` : "");

  function goal(o, side) {
    const on = PW.moment() === o.key, scenes = PW.byStory(PW.scenesOf(o.key)), touched = scenes.some((t) => near.has("trigger:" + t.key));
    const end = PW.endsBy(o) === "event" && !o.done_by ? "Ends with an Event that is not chosen yet" : PW.endsBy(o) === "event" ? "Ends with the Event “" + esc(PW.nameOf("trigger", o.done_by)) + "”" : "Ends when: " + (plain(o.done_when) || "nothing yet");
    const facts = [o.place && "→ " + esc(PW.placeName(o.place)), sum(scenes), side && "nothing waits for it"].filter(Boolean).join(" · ");
    const more = on ? `<p class="pw-about">${plain(o.direction) || "What is going on now?"}</p>${scenes.map((t) => beat(t)).join("")}<p class="pw-end" title="${plain(o.done_when)}">${end}</p>${PW.pulls(o).length ? "" : `<p class="pw-stuck">Nothing helps a stuck player</p>`}<span class="pw-adds">${both(`data-objective="${o.key}"`)}${PW.nextButtons(o)}</span>` : "";
    return `<section class="pw-goal${on ? " on" : ""}${mark("objective", o.key) || (touched ? " near" : "")}"><button type="button" class="pw-goalhead" data-act="moment" data-k="${o.key}" aria-expanded="${on}"><b>${esc(o.name || "No name yet")}</b><span>${facts}</span></button>${more}</section>`;
  }
  const and = (keys) => { const l = keys.map((k) => "“" + esc(PW.nameOf("objective", k)) + "”"); return l.length > 1 ? l.slice(0, -1).join(", ") + " and " + l.at(-1) : l[0]; };
  const flow = (seq, th, top) => seq.map((s) => (s.fork ? `<div class="pw-fork"><p>${top && s === seq[0] ? "Open at the start, in any order" : "Then, in any order"}</p>${s.fork.map((arm) => `<div class="pw-arm${arm.length > 1 ? " long" : ""}">${flow(arm, th)}</div>`).join("")}</div>` : (s.join ? `<p class="pw-join">Once ${and(s.join)} are over</p>` : "") + goal(s.o, th.side.has(s.o.key)))).join("");

  function story() {
    const S = PW.S, free = S.triggers.filter((t) => !t.objective), threads = PW.threads(), long = threads.filter((t) => t.keys.length > 1), alone = threads.filter((t) => t.keys.length === 1);
    const starts = `<section class="pw-part"><h4>The player can start at</h4>${S.scenarios.map((x) => line("scenario", x.id, [x.starting_room_id ? esc(PW.placeName(x.starting_room_id)) : S.world.no_map ? "" : "no Room yet", x.objectives.length ? esc(x.objectives.map((k) => PW.nameOf("objective", k)).slice(0, 2).join(", ")) + (x.objectives.length > 2 ? " and more" : "") : ""].filter(Boolean).join(" · "))).join("")}<button type="button" class="pw-add" data-act="add" data-type="scenario">+ Scenario</button></section>`;
    const any = `<section class="pw-part"><h4>Can happen any time</h4>${PW.byStory(free).map((t) => beat(t)).join("") || "<p class='pw-none'>Nothing yet</p>"}<span class="pw-adds">${both("")}</span></section>`;
    if (!S.objectives.length) return starts + any + `<section class="pw-part pw-nostory"><h4>No set story</h4><p>The player is free to go anywhere. The narrator, the Characters and the Events above make the story.</p><button type="button" class="pw-add" data-act="add-alone">+ Add a story, one Objective at a time</button></section>`;
    const title = (t) => (threads.length > 1 ? `<h3>${esc(t.first.name || "No name yet")} <i>to</i> ${esc(t.last.name || "No name yet")}</h3>` : "<h4>The story, in order</h4>");
    return starts + any + (long.length > 1 ? `<p class="pw-none">${n(long.length, "story line")} run side by side${alone.length ? `, and ${n(alone.length, "Objective")} on ${alone.length > 1 ? "their" : "its"} own` : ""}.</p>` : "") + long.map((t) => title(t) + flow(t.seq, t, true)).join("") + (alone.length ? `${long.length ? "<h3>On its own</h3>" : "<h4>Objectives</h4>"}${alone.map((t) => goal(t.keys[0])).join("")}` : "") + `<button type="button" class="pw-add pw-lastadd" data-act="add-alone">+ Objective open from the start</button>`;
  }

  // ---- places and Characters ----
  const holds = (keys) => PW.sel && keys.includes(PW.sel.type + ":" + PW.sel.id);
  function group(few, { type, id, title, note, keys = [], body }) {
    const k = ui.tab + ":" + (id || title), open = ui.shut === k + "|" + PW.sel?.id ? false : holds([type + ":" + id, ...keys]) || (ui.open[k] ?? few);
    return `<section class="pw-group${type ? mark(type, id) : ""}"><header><button type="button" class="pw-fold" data-act="fold" data-k="${esc(k)}" data-open="${open ? 1 : ""}" aria-expanded="${open}" aria-label="${open ? "Close" : "Open"} ${esc(title)}">${open ? "▾" : "▸"}</button><button type="button" class="pw-grouphead" ${type ? `data-act="select" data-type="${type}" data-id="${esc(id)}"` : `data-act="fold" data-k="${esc(k)}" data-open="${open ? 1 : ""}"`}>${type === "character" ? face(id) : ""}<b>${esc(title)}</b><span>${note}</span></button></header>${open ? `<div class="pw-inside">${body}</div>` : ""}</section>`;
  }
  const face = (id) => { const c = PW.get("character", id); return c?.image ? `<img src="${c.image}" alt="">` : `<i class="pw-face" aria-hidden="true">${esc((c?.name || "?").replace(/^(Mr\.|Ser) /, "")[0])}</i>`; };
  PW.face = face;
  const counts = (goals, scenes) => [goals.length && n(goals.length, "Objective"), sum(scenes)].filter(Boolean).join(", ") || "nothing yet";
  const tag = (goals, scenes) => [...goals.map((o) => "objective:" + o.key), ...scenes.map((t) => "trigger:" + t.key)];
  const ordered = () => PW.threads().flatMap((t) => t.keys);

  function places() {
    const S = PW.S, few = S.regions.length < 5, goals = ordered(), at = new Map(goals.map((o) => [o.key, homes(o)]));
    const out = S.regions.map((r) => {
      const here = goals.filter((o) => at.get(o.key).includes(r.id)), mine = (t) => regionOf(t.room_id || t.region_id) === r.id, scenes = S.triggers.filter(mine), rooms = S.rooms.filter((x) => x.region === r.id), loose = scenes.filter((t) => !t.objective);
      const start = S.scenarios.filter((s) => regionOf(s.starting_room_id) === r.id);
      return group(few, { type: "region", id: r.id, title: r.name || "New Region", note: `${n(rooms.length, "Room")} · ${counts(here, scenes)}`, keys: [...tag(here, scenes), ...rooms.map((x) => "room:" + x.id), ...start.map((s) => "scenario:" + s.id)],
        body: `${start.map((s) => line("scenario", s.id, "a Game can start here")).join("")}${here.map((o) => nested(o, scenes.filter((t) => t.objective === o.key), regionOf(o.place) === r.id ? "the arrow leads here" : "")).join("")}${loose.length ? `<h4>Any time</h4>${loose.map((t) => beat(t)).join("")}` : ""}<h4>Rooms</h4><div class="pw-chips">${rooms.map((x) => PW.chip("room", x.id)).join("")}<button type="button" class="pw-add" data-act="add-room" data-region="${r.id}">+ Room</button></div>` });
    });
    const none = goals.filter((o) => !at.get(o.key).length), loose = S.triggers.filter((t) => !t.objective && !t.room_id && !t.region_id);
    if (none.length || loose.length) out.push(group(few, { title: "No place", note: counts(none, loose), keys: tag(none, loose), body: `<p class="pw-none">Their Objective has no arrow, and their Events can happen anywhere.</p>${none.map((o) => nested(o, PW.scenesOf(o.key), "")).join("")}${loose.map((t) => beat(t)).join("")}` }));
    return out.join("") + `<button type="button" class="pw-add" data-act="add" data-type="region">+ Region</button>`;
  }
  function people() {
    const S = PW.S, few = S.characters.length < 5, goals = ordered(), cast = new Map(S.triggers.map((t) => [t.key, whoIn(t)]));
    const out = S.characters.map((c) => {
      const scenes = S.triggers.filter((t) => cast.get(t.key).includes(c.id)), here = goals.filter((o) => whoNamed(o).includes(c.id) || scenes.some((t) => t.objective === o.key)), loose = scenes.filter((t) => !t.objective), start = S.scenarios.filter((s) => s.characters.includes(c.id));
      const facts = S.lore.filter((l) => named(c, l.name + " " + l.text));
      const lost = !start.length && !here.length && !scenes.length;
      return group(few, { type: "character", id: c.id, title: c.name || "No name yet", note: lost ? (c.mode === "always_on" ? "always known, in no Event" : c.keys?.length ? "comes in only by name" : "nothing brings this Character in") : counts(here, scenes), keys: [...tag(here, scenes), ...start.map((s) => "scenario:" + s.id)],
        body: `${start.map((s) => line("scenario", s.id, "there at the start")).join("")}${here.map((o) => nested(o, scenes.filter((t) => t.objective === o.key), "")).join("")}${loose.length ? `<h4>Any time</h4>${loose.map((t) => beat(t)).join("")}` : ""}${facts.length ? `<h4>Named in Lore</h4>${facts.map((l) => line("lore", l.key)).join("")}` : ""}${lost ? `<p class="pw-none">Nothing in the story has this Character yet.</p>` : ""}<div class="pw-chips"><button type="button" class="pw-add" data-act="add-about" data-id="${esc(c.id)}">+ Objective about ${esc(c.name || "this Character")}</button></div>` });
    });
    const none = goals.filter((o) => !who(o).length);
    if (none.length) out.push(group(few, { title: "Nobody", note: counts(none, []), keys: tag(none, []), body: `<p class="pw-none">No Character is named in these.</p>${none.map((o) => line("objective", o.key)).join("")}` }));
    return out.join("") + `<button type="button" class="pw-add" data-act="add" data-type="character">+ Character</button>`;
  }
  const lore = () => `<section class="pw-part">${PW.S.lore.map((x) => { const from = PW.links("lore", x.key); return line("lore", x.key, x.mode === "always_on" ? "the narrator always knows this" : from.length ? "comes in with " + esc(from.slice(0, 2).map(([t, i]) => PW.nameOf(t, i)).join(", ")) + (from.length > 2 ? ` and ${from.length - 2} more` : "") : x.keys?.length ? "comes in by its words" : "nothing brings it in yet"); }).join("")}<button type="button" class="pw-add" data-act="add" data-type="lore">+ Lore</button></section>`;

  // ---- find, and only what connects ----
  const KINDS = [["scenario", "Scenarios"], ["objective", "Objectives"], ["trigger", "Events and Nudges"], ["region", "Regions"], ["room", "Rooms"], ["character", "Characters"], ["lore", "Lore"]];
  const listOf = { scenario: "scenarios", objective: "objectives", trigger: "triggers", region: "regions", room: "rooms", character: "characters", lore: "lore" };
  const where = (type, id) => { const x = PW.get(type, id); return type === "trigger" ? esc(x.objective ? "in “" + PW.nameOf("objective", x.objective) + "”" : PW.whenText(x)) : type === "room" ? esc(PW.nameOf("region", x.region)) : ""; };
  const parts = (pairs, rows) => rows.map(([title, test]) => { const l = pairs.filter(([t, i]) => test(t, i)); return l.length ? `<section class="pw-part"><h4>${title}</h4>${l.map(([t, i]) => line(t, i, where(t, i))).join("")}</section>` : ""; }).join("");
  function found() {
    const q = ui.find.trim().toLowerCase(), hits = KINDS.flatMap(([t]) => PW.S[listOf[t]].filter((x) => [x.name, x.text, x.direction, x.done_when, x.description, x.personality].some((s) => (s || "").toLowerCase().includes(q))).map((x) => [t, x.id || x.key, (x.name || "").toLowerCase().includes(q)])).sort((a, b) => b[2] - a[2]);
    if (q.length > 2) PW.S.characters.filter((c) => (c.name || "").toLowerCase().includes(q)).flatMap((c) => PW.about("character", c.id)).forEach(([t, i]) => hits.some(([a, b]) => a === t && b === i) || hits.push([t, i]));
    return hits.length ? parts(hits, KINDS.map(([t, title]) => [title, (x) => x === t])) : `<p class="pw-none">Nothing has “${esc(ui.find)}” in its name or text.</p>`;
  }
  function connected() {
    const { type, id } = PW.sel, pairs = PW.about(type, id), o = type === "objective" && PW.get(type, id);
    if (!pairs.length) return `<p class="pw-none">Nothing connects to “${esc(PW.nameOf(type, id))}” yet.</p>`;
    const rows = o ? [["It waits for", (t, i) => t === "objective" && o.needs.includes(i)], ["Waits for it", (t, i) => t === "objective" && !o.needs.includes(i)], ...KINDS.filter(([t]) => t !== "objective").map(([t, title]) => [title, (x) => x === t])] : KINDS.map(([t, title]) => [title, (x) => x === t]);
    return `<p class="pw-none">What connects to “${esc(PW.nameOf(type, id))}”. Click one to go on from there.</p>` + parts(pairs, rows);
  }
  PW.list = () => {
    near = new Set(PW.sel ? PW.about(PW.sel.type, PW.sel.id).map(([t, i]) => t + ":" + i) : []);
    const tabs = [["story", "Story"], ...(PW.S.world.no_map ? [] : [["places", "Places"]]), ["characters", "Characters"], ["lore", "Lore"]];
    if (!tabs.some(([k]) => k === ui.tab)) ui.tab = "story";
    const only = ui.only && PW.sel, body = ui.find.trim() ? found() : only ? connected() : { story, places, characters: people, lore }[ui.tab]();
    const hits = PW.sel && !ui.find.trim() ? `<label class="pw-check pw-only"><input type="checkbox" data-only${ui.only ? " checked" : ""}> Only what connects to “${esc(PW.nameOf(PW.sel.type, PW.sel.id))}” (${near.size})</label>` : "";
    return `<nav class="pw-rail pw-story${only ? " only" : ""}"><div class="pw-railtabs">${tabs.map(([k, t]) => `<button type="button" class="${k === ui.tab && !only && !ui.find.trim() ? "on" : ""}" data-act="storytab" data-k="${k}">${t}</button>`).join("")}</div><div class="pw-tools"><input type="search" id="f-find" data-find placeholder="Find anything in this World" aria-label="Find anything in this World" value="${esc(ui.find)}">${hits}</div><div class="pw-storylist">${body}</div></nav>`;
  };

  // ---- the story lines as a picture ----
  let NW = 156, NH = 62; const GX = 16, GY = 36;
  PW.lines = (wide) => {
    const spots = new Map(), size = (seq) => seq.reduce((a, s) => { const f = s.fork?.map(size); return f ? { w: Math.max(a.w, f.reduce((x, y) => x + y.w, 0)), h: a.h + Math.max(...f.map((y) => y.h)) } : { w: Math.max(a.w, 1), h: a.h + 1 }; }, { w: 1, h: 0 });
    const put = (seq, x, y, w) => { for (const s of seq) { if (s.fork) { const f = s.fork.map(size); let at = x + (w - f.reduce((a, b) => a + b.w, 0)) / 2; s.fork.forEach((arm, i) => { put(arm, at, y, f[i].w); at += f[i].w; }); y += Math.max(...f.map((b) => b.h)); } else { spots.set(s.o.key, { x: x + w / 2, y }); y++; } } };
    let x = 0, tall = 0;
    const threads = PW.threads(), alone = threads.filter((t) => t.keys.length === 1);
    threads.filter((t) => t.keys.length > 1).forEach((t) => { const s = size(t.seq); put(t.seq, x, 0, s.w); x += s.w + 0.25; tall = Math.max(tall, s.h); });
    alone.forEach((t, i) => { const rows = Math.max(tall, 4); spots.set(t.keys[0].key, { x: x + 0.5 + Math.floor(i / rows), y: i % rows }); });
    if (alone.length) { x += Math.ceil(alone.length / Math.max(tall, 4)); tall = Math.max(tall, Math.min(alone.length, 4)); }
    // On the wide page, a story with few lines side by side has room for its text.
    NW = PW.variant === "E" ? Math.max(156, Math.min(460, Math.floor(wide / Math.max(x, 1)) - GX - 12)) : 156; NH = NW > 230 ? 88 : 62;
    const cx = (s) => s.x * (NW + GX), top = (s) => s.y * (NH + GY) + 20, W = Math.max(x, 1) * (NW + GX), H = tall * (NH + GY) + 110;
    const wires = PW.S.objectives.flatMap((o) => o.needs.filter((k) => spots.has(k)).map((k) => { const a = spots.get(k), b = spots.get(o.key), y1 = top(a) + NH, y2 = top(b) - 3; return `<path class="${[k, o.key].includes(PW.sel?.id) ? "near" : ""}" d="M${cx(a)} ${y1}C${cx(a)} ${y1 + 26} ${cx(b)} ${y2 - 26} ${cx(b)} ${y2}" marker-end="url(#pw-next)"/>`; })).join("");
    const nodes = PW.S.objectives.map((o) => { const s = spots.get(o.key), cast = who(o); return `<div class="pw-node${NW > 230 ? " wide" : ""}${mark("objective", o.key)}" style="left:${cx(s) - NW / 2}px;top:${top(s)}px;width:${NW}px;height:${NH}px"><button type="button" class="pw-nodename" data-act="moment" data-k="${o.key}" title="${plain(o.direction)}"><b>${esc(o.name || "No name yet")}</b><span>${esc(o.place ? PW.placeName(o.place) : "")}</span>${NW > 230 ? `<p>${plain(o.direction)}</p>` : ""}</button><div class="pw-pins">${PW.byStory(PW.scenesOf(o.key)).slice(0, 6).map((t) => `<button type="button" class="pw-pin pw-${t.kind}${mark("trigger", t.key)}" data-act="select" data-type="trigger" data-id="${t.key}" title="${esc(t.name + " · " + PW.whenText(t))}"></button>`).join("")}</div><div class="pw-cast">${cast.slice(0, 3).map((c) => `<button type="button" data-act="select" data-type="character" data-id="${esc(c)}" title="${esc(PW.nameOf("character", c))}" aria-label="${esc(PW.nameOf("character", c))}">${face(c)}</button>`).join("")}${cast.length > 3 ? `<i class="pw-face">+${cast.length - 3}</i>` : ""}</div>${PW.sel?.id === o.key ? `<button type="button" class="pw-nextnode" data-act="${PW.S.objectives.some((x) => x.needs.includes(o.key)) ? "add-side" : "add-after"}" data-after="${o.key}" title="Add an Objective after this one" aria-label="Add an Objective after this one">+</button>` : ""}</div>`; }).join("");
    const none = PW.S.objectives.length ? "" : `<div class="pw-first"><h3>No set story</h3><p>Objectives and the order between them show up here.</p><button type="button" class="btn-primary" data-act="add-alone">Add the first Objective</button></div>`;
    return `<div class="pw-canvas"><div class="pw-world pw-lines" style="width:${W}px;height:${H}px;zoom:${Math.max(0.72, Math.min(1, wide / W)).toFixed(2)}"><svg width="${W}" height="${H}"><defs><marker id="pw-next" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10z"/></marker></defs>${wires}</svg>${nodes}</div>${none}</div>`;
  };

  Object.assign(PW.actions, {
    storytab: (d) => { ui.tab = d.k; ui.find = ""; ui.only = false; },
    fold: (d) => { ui.open[d.k] = !d.open; ui.shut = d.open ? d.k + "|" + PW.sel?.id : ""; },
    moment: (d) => { PW.select("objective", d.k); PW.ui.jump = true; },
    beat: (d) => { PW.ui.jump = true; PW.select("trigger", d.id); },
    center: (d) => (ui.center = d.k),
    "add-alone": () => PW.select("objective", PW.add.objective(null)),
    "add-about": (d) => { const k = PW.add.objective(null); PW.get("objective", k).direction = PW.nameOf("character", d.id) + " "; PW.select("objective", k); PW.ui.said = "It is open from the start. Use “Comes after” to let it wait."; },
    "add-side": (d) => PW.select("objective", PW.add.objective(d.after, true)),
    "add-after": (d) => {
      const k = PW.add.objective(d.after), next = PW.S.objectives.filter((o) => o.needs.includes(k)).map((o) => `“${o.name || "No name yet"}”`);
      if (next.length) PW.ui.said = `${next.join(" and ")} now come${next.length > 1 ? "" : "s"} after the new Objective.`;
      PW.select("objective", k);
    },
  });
})();

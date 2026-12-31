// PROTOTYPE, throwaway. Question: how does a person who never sees JSON set up a whole World, from
// its first Room to its last Objective, and see how the parts connect?
// Three variants of the Worlds screen: ?variant=E is the editor with one wide page (Write, Map, Story lines, Try), ?variant=D is
// the older editor in three columns, ?variant=C plays a written way through. E keeps its Worlds in this browser, the others in memory only.
(() => {
  const params = new URLSearchParams(location.search);
  if (!params.has("variant")) return;

  const clone = (v) => JSON.parse(JSON.stringify(v));
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
  const words = (key) => {
    const s = String(key || "").replace(/_/g, " ");
    return s.charAt(0).toUpperCase() + s.slice(1);
  };
  const NAMES = {
    ethan_and_rosa: "Ask Ethan for help", the_plaza: "The plaza", monikas_house: "Monika's house",
    laurie_suggests_monikas: "Laurie suggests Monika's house", pk_reveal_at_monikas: "Laurie explains PK",
    pk_aftermath_escape: "Laurie asks him to keep quiet", monikas_bedtime_nudge: "Monika sends everyone to bed",
    laurie_suggests_ethan: "Laurie suggests Ethan", laurie_phones_ethan: "Laurie phones Ethan", ethan_phones_laurie: "Ethan phones Laurie",
    check_on_laurie_at_ethans: "Check on Laurie at Ethan's",
  };

  function shipped(key) {
    const d = clone(window.PW_DATA[key]);
    const rooms = d.regions.flatMap((r) => r.rooms.map((x) => ({ ...x, region: r.id, pos: d.pos[x.id] })));
    const regions = d.regions.map(({ rooms: _, ...r }) => r);
    d.objectives.forEach((o) => {
      Object.assign(o, { name: o.name || NAMES[o.key] || words(o.key), needs: o.needs || [], material: o.material || [], shows: o.shows || [] });
    });
    d.triggers.forEach((t) => {
      t.kind = t.narration ? "event" : "nudge";
      t.name = t.narration?.name || t.label || NAMES[t.key] || words(t.key);
      t.text = t.narration?.narration_prompt || t.nudge;
      t.loads = { characters: t.loads?.characters || [], lore: t.loads?.lore || [] };
    });
    d.scenarios.forEach((s) => Object.assign(s, { objectives: s.objectives || [], characters: s.characters || [] }));
    rooms.forEach((x) => (x.image = x.image_path ? "/" + x.image_path : ""));
    const images = [...new Map([...d.characters, ...rooms].filter((x) => x.image).map((x) => [x.image, { id: x.image, name: x.name, url: x.image }])).values()];
    return { images, personas: d.personas || [], world: d.world, scenarios: d.scenarios, regions, rooms, objectives: d.objectives, triggers: d.triggers, lore: d.lore, characters: d.characters, ways: d.ways };
  }
  const empty = () => ({
    world: { id: "new_world", name: "", description: "", story_frame: "", writing_style: "", narrator_mode: "interactive_fiction", narrative_perspective: "second", narrative_tense: "present" },
    scenarios: [], regions: [], rooms: [], objectives: [], triggers: [], lore: [], characters: [], ways: [], images: [], personas: [],
  });

  const PW = (window.PW = {
    S: shipped("the_pk_girl"), from: "the_pk_girl", sel: null, variant: ["C", "D"].find((v) => v === params.get("variant").toUpperCase()) || "E", variants: {},
    esc, words, ui: { gaps: false }, actions: {}, clone,
  });

  // ---- look-ups ----
  const LISTS = { persona: ["personas", "id"], image: ["images", "id"], scenario: ["scenarios", "id"], region: ["regions", "id"], room: ["rooms", "id"], character: ["characters", "id"], lore: ["lore", "key"], objective: ["objectives", "key"], trigger: ["triggers", "key"] };
  PW.get = (type, id) => (type === "world" ? PW.S.world : PW.S[LISTS[type][0]].find((x) => x[LISTS[type][1]] === id));
  const roomLabel = (r) => (r ? r.name.replace(/^.*?: /, "") : "?");
  PW.roomLabel = roomLabel;
  PW.nameOf = (type, id) => {
    const x = PW.get(type, id);
    if (!x) return words(id);
    return type === "room" ? roomLabel(x) : x.name || (type === "world" ? "New World" : "No name yet");
  };
  PW.placeType = (id) => (PW.get("room", id) ? "room" : "region");
  PW.placeName = (id) => PW.nameOf(PW.placeType(id), id);
  PW.scenesOf = (key) => PW.S.triggers.filter((t) => t.objective === key);
  PW.endsBy = (o) => (o.done_by !== undefined ? "event" : o.done_room !== undefined ? "room" : "ai");
  PW.inPlace = (room, t) => (!t.room_id || t.room_id === room) && (!t.region_id || PW.get("room", room)?.region === t.region_id);
  PW.whenText = (t) => {
    const n = t.after || 0;
    const parts = t.objective ? [n ? `after ${n} turn${n > 1 ? "s" : ""}` : "on the first turn"] : n ? [`${n} turn${n > 1 ? "s" : ""} into the Game`] : [];
    if (t.character_id && t.requirement) parts.push((t.requirement.operator === "Eq" ? "before meeting " : "after meeting ") + PW.nameOf("character", t.character_id));
    if (t.room_id || t.region_id) parts.push("in " + PW.placeName(t.room_id || t.region_id));
    if (t.every) parts.push(`again every ${t.every}`);
    return parts.join(" · ") || "any time";
  };
  // The first words of a direction that are a condition the engine never reads.
  PW.hidden = (t) => {
    const m = /^((?:If|Only once|Unless|When)\b[^.:]*?)(?:, (?=[a-zA-Z]+ )|: |\.)/.exec(t.text || "");
    return m ? m[1] : "";
  };

  PW.plain = (text) => esc(String(text || "").replace(/\{\{user\}\}/g, "the player").replace(/(^|[.!?]["”]? )([a-z])/g, (_, a, c) => a + c.toUpperCase()));

  // ---- what connects to what ----
  PW.links = (type, id) => {
    const out = [];
    const add = (t, i) => i && !out.some(([a, b]) => a === t && b === i) && !(t === type && i === id) && out.push([t, i]);
    const place = (p) => p && add(PW.placeType(p), p);
    const S = PW.S;
    if (type === "objective") {
      const o = PW.get(type, id);
      o.needs.forEach((k) => add("objective", k));
      S.objectives.filter((x) => x.needs.includes(id)).forEach((x) => add("objective", x.key));
      o.material.forEach((k) => add("lore", k));
      place(o.place); place(o.done_room); o.shows.forEach((r) => add("room", r));
      PW.scenesOf(id).forEach((t) => add("trigger", t.key));
      S.scenarios.filter((s) => s.objectives.includes(id)).forEach((s) => add("scenario", s.id));
    } else if (type === "trigger") {
      const t = PW.get(type, id);
      add("objective", t.objective); place(t.room_id || t.region_id); add("character", t.character_id);
      t.loads.characters.forEach((c) => add("character", c)); t.loads.lore.forEach((l) => add("lore", l));
      S.objectives.filter((o) => o.done_by === id).forEach((o) => add("objective", o.key));
    } else if (type === "scenario") {
      const s = PW.get(type, id);
      place(s.starting_room_id); s.characters.forEach((c) => add("character", c)); s.objectives.forEach((o) => add("objective", o));
    } else if (type === "room" || type === "region") {
      if (type === "room") Object.values(PW.get(type, id).exits || {}).forEach((r) => add("room", r));
      S.objectives.filter((o) => o.place === id || o.done_room === id || o.shows.includes(id)).forEach((o) => add("objective", o.key));
      S.triggers.filter((t) => t.room_id === id || t.region_id === id).forEach((t) => add("trigger", t.key));
      S.scenarios.filter((s) => s.starting_room_id === id).forEach((s) => add("scenario", s.id));
    } else if (type === "character") {
      S.triggers.filter((t) => t.character_id === id || t.loads.characters.includes(id)).forEach((t) => add("trigger", t.key));
      S.scenarios.filter((s) => s.characters.includes(id)).forEach((s) => add("scenario", s.id));
    } else if (type === "lore") {
      S.objectives.filter((o) => o.material.includes(id)).forEach((o) => add("objective", o.key));
      S.triggers.filter((t) => t.loads.lore.includes(id)).forEach((t) => add("trigger", t.key));
    }
    return out;
  };

  // ---- the gaps ----
  // One entry per kind of gap, so that the list stays short: [heading, why, [[type, id, note]]].
  PW.gaps = () => {
    const S = PW.S, out = [];
    const add = (title, why, items, level = "tip") => items.length && out.push({ title, why, items, level });
    const need = (type, list, tests) => list.flatMap((x) => { const miss = tests.filter(([, has]) => !has(x)).map(([n]) => n); return miss.length ? [[type, x.id || x.key, "no " + miss.join(", no ")]] : []; });
    const name = ["name", (x) => x.name];
    add("A Game cannot start yet", "A Game starts from a starting scenario. It needs a starting Room and an opening text.",
      S.scenarios.length ? need("scenario", S.scenarios, [["Room", (x) => x.starting_room_id || S.world.no_map], ["opening text", (x) => x.text]]) : [["world", S.world.id, "There is no starting scenario yet"]], "todo");
    add("Not finished", "These still have an empty part.", [
      ...need("world", [S.world], [name]), ...need("scenario", S.scenarios, [name]), ...need("region", S.regions, [name]),
      ...need("room", S.rooms, [name, ["description", (x) => x.description]]),
      ...need("objective", S.objectives, [name, ["direction", (x) => x.direction], ["end condition", (x) => (PW.endsBy(x) === "event" ? x.done_by : x.done_when)]]),
      ...need("trigger", S.triggers, [name, ["text", (x) => x.text], ["place", (x) => !x.asks_place || x.room_id || x.region_id]]),
      ...need("character", S.characters, [name, ["description or personality", (x) => x.description || x.personality], ["key word, and nothing loads it", (x) => x.mode === "always_on" || x.keys?.length || PW.links("character", x.id).length]]),
      ...need("lore", S.lore, [name, ["text", (x) => x.text], ["key word, and nothing loads it", (x) => x.mode === "always_on" || x.keys?.length || PW.links("lore", x.key).length]]),
    ], "todo");
    add("These Objectives never start", "They need no other Objective, and no starting scenario names them.",
      S.objectives.filter((o) => !o.needs.length && S.scenarios.length && S.scenarios.every((s) => s.objectives.length && !s.objectives.includes(o.key))).map((o) => ["objective", o.key, "in no starting scenario"]), "todo");
    add("A stuck player gets no help", "It has no Place, no Nudge that repeats, and no late Event.",
      S.objectives.filter((o) => !PW.pulls(o).length).map((o) => ["objective", o.key, PW.scenesOf(o.key).some((t) => t.kind === "nudge") ? "one Nudge, once" : "nothing"]));
    add("An Event is in a Room that the story does not lead to", "The Place of its Objective is somewhere else, or is empty.",
      S.triggers.filter((t) => t.kind === "event" && t.objective && (t.room_id || t.region_id) && !leadsTo(t)).map((t) => ["trigger", t.key, "in " + PW.placeName(t.room_id || t.region_id)]));
    add("Nothing in the story uses this Region", "No Objective, Event or Scenario names it.",
      S.regions.filter((r) => ![...S.rooms.filter((x) => x.region === r.id).map((x) => x.id), r.id].some((p) => S.objectives.some((o) => o.place === p || o.done_room === p || o.shows.includes(p)) || S.triggers.some((t) => t.room_id === p || t.region_id === p) || S.scenarios.some((s) => s.starting_room_id === p))).map((r) => ["region", r.id, ""]));
    add("Two Objectives start together", "The map leads to both Places at once. This is right only if the player should choose.",
      S.objectives.filter((o) => o.place && S.objectives.some((p) => p !== o && p.place && p.needs.length && p.needs.join() === o.needs.join())).map((o) => ["objective", o.key, ""]));
    return out;
  };
  // The player can be where the Objective points, where the one before it left him, or next door.
  const leadsTo = (t) => {
    const regionOf = (p) => (PW.placeType(p) === "room" ? PW.get("room", p)?.region : p);
    const o = PW.get("objective", t.objective), region = regionOf(t.region_id || t.room_id), near = new Set();
    if (!o) return true;
    if (o.place) near.add(regionOf(o.place));
    for (let at = PW.get("objective", o.needs[0]), i = 0; at && i < 30; at = PW.get("objective", at.needs[0]), i++) {
      const before = [at.place, at.done_room, ...PW.scenesOf(at.key).map((x) => x.region_id || x.room_id)].filter(Boolean);
      if (before.length) { before.forEach((p) => near.add(regionOf(p))); break; }
    }
    if (!near.size) return true;
    PW.S.rooms.filter((r) => near.has(r.region)).flatMap((r) => Object.values(r.exits)).map((r) => PW.get("room", r)?.region).forEach((r) => near.add(r));
    return near.has(region);
  };
  PW.pulls = (o) => {
    const out = [];
    if (o.place) out.push("arrow to " + PW.placeName(o.place));
    PW.scenesOf(o.key).forEach((t) => {
      if (t.kind === "nudge" && t.every) out.push("repeating Nudge");
      if (t.kind === "event" && (t.after || 0) >= 2) out.push(`Event after ${t.after} turns`);
      if (t.kind === "event" && !(t.after || 0) && o.done_by === t.key) out.push("Event at once");
    });
    return out;
  };

  // ---- a turn-by-turn run of the engine's own rules over a written way ----
  PW.run = (way) => {
    const S = PW.S, st = {}, fired = new Set(), firstShown = {}, loaded = { lore: new Set(), characters: new Set() }, seen = new Set(), met = new Set();
    S.objectives.forEach((o) => (st[o.key] = { status: "waiting", n: 0 }));
    const load = (o, news) => o.material.forEach((l) => !loaded.lore.has(l) && (loaded.lore.add(l), news.lore.push(l)));
    const before = (key) => PW.get("objective", key)?.needs.forEach((k) => { if (st[k].status !== "done") { st[k].status = "done"; before(k); } });
    const news0 = { lore: [], characters: [] };
    const scenario = way.start.scenario && PW.get("scenario", way.start.scenario);
    const startKeys = scenario ? scenario.objectives : way.start.objective ? [way.start.objective] : [];
    startKeys.filter((k) => st[k]).forEach((k) => { before(k); st[k].status = "current"; load(PW.get("objective", k), news0); });
    (scenario?.fired_triggers || []).forEach((k) => fired.add(k));
    (scenario?.characters || way.start.characters || []).forEach((c) => met.add(c));
    if (scenario && !startKeys.length) S.objectives.filter((o) => !o.needs.length).forEach((o) => { st[o.key].status = "current"; load(o, news0); });
    let room = scenario?.starting_room_id || way.start.room;
    seen.add(room);
    let played = 0;
    const matches = (t) => {
      if (t.objective ? !(st[t.objective]?.status === "current" && st[t.objective].n >= (t.after || 0)) : played < (t.after || 0)) return false;
      if (t.character_id && t.requirement) {
        const n = met.has(t.character_id) ? 1 : 0, k = t.requirement.threshold;
        if (!{ Eq: n === k, Lt: n < k, Gte: n >= k, Lte: n <= k, Gt: n > k }[t.requirement.operator]) return false;
      }
      return PW.inPlace(room, t);
    };
    const current = () => S.objectives.filter((o) => st[o.key].status === "current").map((o) => ({ key: o.key, n: st[o.key].n }));
    const turns = [];
    let quiet = 0;
    const first = { room, current: current(), lore: [...news0.lore], characters: [...met] };
    for (const step of way.steps) {
      const news = { lore: [], characters: [] }, turn = { step, news, started: [], ended: [], events: [], nudges: [] };
      const briefing = current(), was = { room, seen: [...seen], lore: [...loaded.lore], characters: [...met] };
      for (const t of S.triggers.filter((t) => t.kind === "nudge")) {
        if (!matches(t)) continue;
        const n = t.objective ? st[t.objective].n : played;
        if (t.every ? firstShown[t.key] == null || (n - firstShown[t.key]) % t.every === 0 : !fired.has(t.key)) {
          turn.nudges.push(t.key);
          if (t.every) firstShown[t.key] ??= n; else fired.add(t.key);
          bring(t);
        }
      }
      function bring(t) {
        t.loads.lore.forEach((l) => !loaded.lore.has(l) && (loaded.lore.add(l), news.lore.push(l)));
        t.loads.characters.forEach((c) => { if (!met.has(c)) { news.characters.push(c); met.add(c); } });
      }
      played++;
      const changed = room !== step.room;
      room = step.room; seen.add(room);
      Object.values(st).forEach((s) => s.status === "current" && s.n++);
      const end = (keys) => {
        keys = keys.filter((k) => st[k] && st[k].status !== "done");
        keys.forEach((k) => { st[k].status = "done"; turn.ended.push(k); before(k); });
        if (!keys.length) return;
        S.objectives.forEach((o) => {
          if (st[o.key].status === "waiting" && o.needs.length && o.needs.every((k) => st[k]?.status === "done")) {
            st[o.key] = { status: "current", n: 0 }; turn.started.push(o.key); load(o, news);
          }
        });
      };
      const due = () => S.triggers.filter((t) => t.kind === "event" && !fired.has(t.key) && matches(t));
      const byRoom = S.objectives.filter((o) => st[o.key].status === "current" && o.done_room && (o.done_room === room || o.done_room === PW.get("room", room)?.region)).map((o) => o.key);
      const early = due(), late = step.done.filter((k) => early.some((t) => t.objective === k));
      end([...step.done.filter((k) => !late.includes(k)), ...byRoom]);
      const now = due();
      if (now.length) {
        const t = now[0];
        turn.events.push(t.key); fired.add(t.key); now.forEach(bring);
        end([...S.objectives.filter((o) => o.done_by === t.key && st[o.key].status === "current").map((o) => o.key), ...late]);
      }
      quiet = turn.events.length || turn.nudges.length || turn.started.length || changed ? 0 : quiet + 1;
      Object.assign(turn, { room, moved: changed, briefing, current: current(), quiet, loaded: { lore: [...loaded.lore], characters: [...met] }, was });
      turns.push(turn);
    }
    return { first, turns, now: { room, st, fired, met, played, firstShown } };
  };

  // ---- forms ----
  const chip = (type, id, extra = "") => `<button type="button" class="pw-chip pw-${type}" data-act="select" data-type="${type}" data-id="${esc(id)}">${icon(type, id)}${esc(PW.nameOf(type, id))}</button>${extra}`;
  const icon = (type, id) => {
    if (type === "character") return PW.face(id);
    if (type === "trigger") return `<i class="pw-dot pw-${PW.get(type, id)?.kind}"></i>`;
    return `<i class="pw-dot pw-dot-${type}"></i>`;
  };
  PW.chip = chip; PW.icon = icon;
  const field = (label, html, hint = "") => `<label class="pw-field"><span>${label}</span>${html}${hint ? `<small>${hint}</small>` : ""}</label>`;
  const eg = (ph) => (/^[A-Z]/.test(ph) && ph.length < 40 && !/^(None|Leave)/.test(ph) ? "For example: " + ph : ph);
  const input = (path, v, ph = "") => `<input type="text" id="f-${path}" data-path="${path}" value="${esc(v)}" placeholder="${esc(eg(ph))}">`;
  const LABEL = { done_by: "The Event that ends it", done_when: "What is true at the end", objective: "Objective", where: "Place", meeting: "Who the player has met", text: "What happens" };
  const named = (path) => (LABEL[path] ? ` aria-label="${LABEL[path]}"` : "");
  const area = (path, v, rows = 4, ph = "") => `<textarea id="f-${path}"${named(path)} data-path="${path}" rows="${rows}" placeholder="${esc(ph)}">${esc(v)}</textarea>`;
  const options = (list, v) => list.map(([id, name]) => `<option value="${esc(id)}"${id === (v ?? "") ? " selected" : ""}>${esc(name)}</option>`).join("");
  const select = (path, list, v) => `<select id="f-${path}"${named(path)} data-path="${path}">${options(list, v)}</select>`;
  // The Region that the author works in comes first.
  const placeOptions = (v, none, regions = true, own = "") => `<option value="">${none}</option>` + [...PW.S.regions].sort((a, b) => (b.id === own) - (a.id === own)).map((r) => `<optgroup label="${esc(r.name || "New Region")}">${regions ? options([[r.id, "Anywhere in " + (r.name || "this Region")]], v) : ""}${options(PW.S.rooms.filter((x) => x.region === r.id).map((x) => [x.id, roomLabel(x)]), v)}</optgroup>`).join("");
  PW.placeOptions = placeOptions;
  const place = (path, v, none, regions) => `<select id="f-${path}"${named(path)} data-path="${path}">${placeOptions(v, none, regions)}</select>`;
  const chips = (path, type, ids, addLabel) => {
    const [list, key] = LISTS[type];
    const rest = PW.S[list].filter((x) => !ids.includes(x[key]) && !(type === PW.sel?.type && x[key] === PW.sel.id));
    return `<div class="pw-chips">${ids.map((id) => chip(type, id, `<button type="button" class="pw-x" data-act="unlink" data-path="${path}" data-id="${esc(id)}" aria-label="Remove ${esc(PW.nameOf(type, id))}">×</button>`)).join("")}<select class="pw-addlink" data-link="${path}" aria-label="${addLabel}"><option value="">+ ${addLabel}</option>${options(rest.map((x) => [x[key], PW.nameOf(type, x[key])]), null)}</select></div>`;
  };
  const sceneRow = (t) => `<button type="button" class="pw-scene" data-act="select" data-type="trigger" data-id="${t.key}">${icon("trigger", t.key)}<b>${esc(t.name || "No name yet")}</b><span>${esc(PW.whenText(t))}</span><p>${PW.plain(t.text)}</p></button>`;
  const addButtons = (attrs) => `<div class="pw-row"><button type="button" class="pw-add" data-act="add-trigger" data-kind="event" ${attrs}>+ Event</button><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" ${attrs}>+ Nudge</button></div>`;

  const FORMS = {
    world: (w) => field("Name", input("name", w.name, "My World")) + field("What this World is", area("description", w.description, 4, "A city, a season, and the people in it."), "You see this when you start a Game, and the narrator reads it on every turn. The first words of the story are in a Scenario.") +
      field("Story frame", area("story_frame", w.story_frame, 5, "What kind of story is this? What does not fit?"), "The narrator reads this on every turn.") +
      field("Writing style", area("writing_style", w.writing_style, 2, "Leave empty for the normal style.")) +
      `<div class="pw-two">${field("Person", select("narrative_perspective", [["second", "You (second person)"], ["third", "He or she (third person)"], ["first", "I (first person)"]], w.narrative_perspective))}${field("Tense", select("narrative_tense", [["present", "Present"], ["past", "Past"]], w.narrative_tense))}</div><label class="pw-check"><input type="checkbox" data-path="no_map"${w.no_map ? " checked" : ""}> This World has no map. The story does not depend on where the player stands</label>`,
    scenario: (s) => field("Name", input("name", s.name, "The first evening")) + (PW.S.world.no_map ? "" : field("The player starts in", place("starting_room_id", s.starting_room_id, "Choose a Room", false))) +
      field("Opening text", area("text", s.text, 7, "The first thing that the player reads.")) +
      field("What is true at the start", area("start_premise", s.start_premise, 4, "Who does the player know? What has already happened?"), "Only the narrator reads this.") +
      `<div class="pw-field"><span>Who is there</span>${chips("characters", "character", s.characters, "Character")}</div><div class="pw-field"><span>The story starts at</span>${chips("objectives", "objective", s.objectives, "Objective")}</div>`,
    region: (r) => field("Name", input("name", r.name, "The harbour")) + `<label class="pw-check"><input type="checkbox" data-path="hidden"${r.hidden ? " checked" : ""}> Keep this Region off the map until the story reaches it</label>
      <div class="pw-field"><span>Rooms</span><div class="pw-chips">${PW.S.rooms.filter((x) => x.region === r.id).map((x) => chip("room", x.id)).join("")}<button type="button" class="pw-add" data-act="add-room" data-region="${r.id}">+ Room</button></div></div>
      ${field("Players arrive at", place("travel_room", r.travel_room, "The first Room", false))}
      <div class="pw-field"><span>What can happen here, in story order</span>${byStory(PW.S.triggers.filter((t) => t.region_id === r.id || PW.get("room", t.room_id)?.region === r.id)).map(sceneRow).join("") || "<p class='pw-none'>Nothing</p>"}${addButtons(`data-region="${r.id}"`)}</div>`,
    room: (r) => {
      const sides = [...new Set(["north", "east", "south", "west", "up", "down", ...Object.keys(r.exits)])];
      const lost = Object.entries(r.exits).filter(([side, to]) => to && !new RegExp(`\\b${side}`, "i").test(r.description || "") && !(r.description || "").toLowerCase().includes(roomLabel(PW.get("room", to)).toLowerCase()));
      return field("Name", input("name", r.name, "Kitchen")) + field("What it looks like", area("description", r.description, 6, "Say what is here and where each way leads."), "The narrator reads only this text, so name each way out here too.") +
        `<div class="pw-field"><span>Ways out</span><div class="pw-exits">${sides.map((s) => `<label><em>${s}</em><select data-exit="${s}" id="f-exit-${s}">${placeOptions(r.exits[s], "—", false, r.region).replace("</option>", `</option><option value="+">+ New Room</option>`)}</select></label>`).join("")}</div>${lost.length ? `<p class="pw-warn">The text does not mention the way ${lost.map(([s, to]) => `${s} to ${esc(roomLabel(PW.get("room", to)))}`).join(", or ")}. The narrator does not know about it.</p>` : ""}</div>
        <label class="pw-check"><input type="checkbox" data-path="hidden"${r.hidden ? " checked" : ""}> Keep this Room off the map until the player finds it</label>
        <div class="pw-field"><span>What can happen in this Room, in story order</span>${byStory(PW.S.triggers.filter((t) => t.room_id === r.id || t.region_id === r.region)).map(sceneRow).join("") || "<p class='pw-none'>Nothing</p>"}${addButtons(`data-room="${r.id}"`)}</div>`;
    },
    character: (c) => `${c.image ? `<img class="pw-portrait" src="${c.image}" alt="">` : ""}` + field("Name", input("name", c.name, "Anna")) + field("Looks", area("description", c.description, 3)) + field("Personality", area("personality", c.personality, 3)) + field("Secrets", area("secrets", c.secrets, 3), "The narrator keeps these from the player until the story shows them.") +
      field("The narrator knows this Character", select("mode", [["always_on", "All the time"], ["keyed", "Only once an Event, a Scenario or a word brings them in"]], c.mode)) + (c.mode === "keyed" ? field("Words that bring them in", input("keys", (c.keys || []).join(", "), "Names or descriptions, with commas")) : "") +
      `<div class="pw-field"><span>In the story</span><div class="pw-chips">${PW.about("character", c.id).filter(([t]) => t === "objective" || t === "lore").map(([t, i]) => chip(t, i)).join("")}</div>${PW.byStory(PW.about("character", c.id).filter(([t]) => t === "trigger").map(([, i]) => PW.get("trigger", i))).map(sceneRow).join("")}<div class="pw-chips">${PW.S.scenarios.filter((x) => x.characters.includes(c.id)).map((x) => chip("scenario", x.id)).join("")}</div>${PW.about("character", c.id).length ? "" : `<p class='pw-none'>None. ${c.mode === "always_on" ? "The narrator can use this Character at any time." : c.keys?.length ? "Only the words above bring this Character in." : "Nothing brings this Character in yet."}</p>`}</div>`,
    lore: (l) => field("Name", input("name", l.name, "The old mill")) + field("Text", area("text", l.text, 9, "Facts that the narrator needs.")) + field("The narrator knows this", select("mode", [["always_on", "All the time"], ["keyed", "Only once something below brings it in"]], l.mode)) +
      (l.mode === "keyed" ? field("Words that bring it in", input("keys", (l.keys || []).join(", "), "None")) + `<div class="pw-field"><span>What brings it in</span><div class="pw-chips">${PW.links("lore", l.key).map(([t, i]) => chip(t, i)).join("") || "<p class='pw-none'>Nothing yet</p>"}<button type="button" class="pw-add" data-act="add-trigger" data-kind="event" data-lore="${l.key}">+ New Event that brings it in</button><select class="pw-addlink" data-into="${l.key}" aria-label="Event that is already there"><option value="">+ Event that is already there</option>${options(PW.byStory(PW.S.triggers.filter((t) => !t.loads.lore.includes(l.key))).map((t) => [t.key, t.name || "No name yet"]), null)}</select></div><small>To tell it when the player enters a Room, add an Event in that Room. From then on, the narrator keeps it in mind.</small></div>` : ""),
    objective: (o) => {
      const ends = PW.endsBy(o), pulls = PW.pulls(o);
      const radio = (v, label, body, mark = "") => `<div class="pw-option${ends === v ? " on" : ""}"><label class="pw-check"><input type="radio" name="ends" data-ends="${v}"${ends === v ? " checked" : ""}> ${label} ${mark}</label>${ends === v ? body : ""}</div>`;
      return field("Name", input("name", o.name, "Find the key")) + field("What is going on now", area("direction", o.direction, 5, "Who wants what, and why now?"), "The narrator reads this on every turn while this Objective is current. The player never does: to tell him the goal, add an Event in which somebody says it.") +
        `<div class="pw-field"><span>Comes after</span>${chips("needs", "objective", o.needs, "Objective")}</div><div class="pw-field"><span>Comes next</span><div class="pw-chips">${PW.S.objectives.filter((x) => x.needs.includes(o.key)).map((x) => chip("objective", x.key)).join("")}${PW.nextButtons(o)}</div></div>
        <div class="pw-field"><span>It ends when</span>${radio("event", "an Event happens", select("done_by", [["", "Choose an Event"], ...PW.S.triggers.filter((t) => t.kind === "event" && (t.objective === o.key || t.key === o.done_by)).map((t) => [t.key, t.name])], o.done_by) + "<small>The scene itself is the end.</small>")}${radio("ai", "this is true in the story", area("done_when", o.done_when, 3, "The player has found the key.") + "<small>The AI reads the story after every turn and checks this.</small>")}</div>
        ${PW.S.world.no_map ? "" : `${field("The arrow on the player's map leads to", place("place", o.place, "Nowhere"))}<div class="pw-field"><span>The player's map also shows</span>${chips("shows", "room", o.shows, "Room")}</div>`}
        <div class="pw-field"><span>If the player is stuck</span>${pulls.length ? `<p class="pw-ok">${pulls.map(esc).join(" · ")}</p>` : `<p class="pw-warn">Nothing helps yet. A Nudge that repeats is the usual help: somebody gives a hint every few turns.${PW.S.world.no_map ? "" : " An arrow on the map also helps."}</p><div class="pw-row"><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" data-objective="${o.key}" data-after="3" data-every="3">+ Nudge that repeats</button></div>`}</div>
        <div class="pw-field"><span>What happens while it is current</span>${PW.scenesOf(o.key).map(sceneRow).join("") || "<p class='pw-none'>Nothing yet</p>"}${addButtons(`data-objective="${o.key}"`)}</div>
        <div class="pw-field"><span>Lore that the narrator learns now</span>${chips("material", "lore", o.material, "Lore")}</div>`;
    },
    trigger: (t) => {
      const ends = PW.S.objectives.find((o) => o.key === t.objective), endOf = PW.S.objectives.find((o) => o.done_by === t.key);
      return `<div class="pw-seg"><button type="button" data-act="kind" data-kind="event" class="${t.kind === "event" ? "on" : ""}">Event<small>The narrator tells this scene</small></button><button type="button" data-act="kind" data-kind="nudge" class="${t.kind === "nudge" ? "on" : ""}"${endOf ? " disabled" : ""}>Nudge<small>${endOf ? `Not possible: it ends “${esc(endOf.name || "this Objective")}”` : "A hint in the next reply"}</small></button></div>` +
        field("Name", input("name", t.name, "The lights go out")) +
        `<div class="pw-sentence"><h4>When</h4><p>the current Objective is ${select("objective", [["", "any"], ...PW.S.objectives.map((o) => [o.key, o.name || "No name yet"])], t.objective)}</p><p>for at least <input type="number" min="0" aria-label="Turns" data-path="after" id="f-after" value="${t.after || 0}"${t.objective ? "" : " disabled"}> turns</p>${PW.S.world.no_map ? "" : `<p>and the player is ${place("where", t.room_id || t.region_id, "anywhere")}</p>`}
        <p>and ${select("meeting", [["", "it does not matter who the player has met"], ...PW.S.characters.flatMap((c) => [["Eq0:" + c.id, `the player has not met ${c.name || "?"} yet`], ["Gte1:" + c.id, `the player has met ${c.name || "?"}`]])], t.character_id ? (t.requirement.operator === "Eq" ? "Eq0:" : "Gte1:") + t.character_id : "")}</p>
        <h4>Then</h4>${area("text", t.text, 9, t.kind === "event" ? "What happens, in order." : "What somebody says or does.")}
        <h4>How often</h4>${t.kind === "nudge" ? `<p><select aria-label="How often" data-path="repeats" id="f-repeats">${options([["", "once"], ["1", "again and again"]], t.every ? "1" : "")}</select>${t.every ? ` every <input type="number" min="1" aria-label="Turns between" data-path="every" id="f-every" value="${t.every}"> turns` : ""}</p>` : "<p>once</p>"}</div>
        ${t.kind === "event" && ends ? `<label class="pw-check"><input type="checkbox" data-path="endsIt"${ends.done_by === t.key ? " checked" : ""}> This Event ends “${esc(ends.name || "this Objective")}”</label>` : ""}
        <div class="pw-field"><span>It also brings in</span>${chips("loads.characters", "character", t.loads.characters, "Character")}${chips("loads.lore", "lore", t.loads.lore, "Lore")}</div>`;
    },
  };
  PW.h = { select, options, chips, OPP: () => OPP, setEnd };
  const TITLES = { world: "World", scenario: "Scenario", region: "Region", room: "Room", character: "Character", lore: "Lore", objective: "Objective", trigger: "" };
  const byStory = (list) => [...list].sort((a, b) => PW.S.objectives.findIndex((o) => o.key === a.objective) - PW.S.objectives.findIndex((o) => o.key === b.objective) || (a.after || 0) - (b.after || 0));
  PW.byStory = byStory;
  PW.editor = () => {
    if (PW.ui.gaps) return gapsPanel();
    // With nothing chosen, the panel shows the World itself, so the map never changes its width.
    const { type, id } = PW.sel || { type: "world", id: PW.S.world.id }, x = PW.get(type, id);
    const kind = type === "trigger" ? (x.kind === "event" ? "Event" : "Nudge") : TITLES[type];
    return `<aside class="pw-editor" data-key="${type}:${id}"><header><span class="pw-kind pw-${type === "trigger" ? x.kind : type}">${kind}</span>${PW.ui.fromList ? `<button type="button" class="pw-add" data-act="gaps">Back to the list</button>` : ""}${type === "world" ? "" : `<button type="button" class="pw-x" data-act="close" aria-label="Close">×</button>`}</header><div class="pw-form">${FORMS[type](x)}${type === "world" ? "" : `<button type="button" class="pw-delete" data-act="delete">Delete this ${kind}</button>`}</div></aside>`;
  };
  const gapsPanel = () => `<aside class="pw-editor" data-key="gaps"><header><b>Check this World</b><button type="button" class="pw-x" data-act="close" aria-label="Close">×</button></header><div class="pw-form">${PW.gaps().map((g) => `<section class="pw-gap pw-gap-${g.level}"><h4>${g.title} <em>${g.items.length}</em></h4><p>${g.why}</p>${g.items.map(([t, i, note]) => `<button type="button" class="pw-scene" data-act="from-list" data-type="${t}" data-id="${esc(i)}">${icon(t, i)}<b>${esc(PW.nameOf(t, i))}</b><span>${esc(note)}</span></button>`).join("")}</section>`).join("") || "<p class='pw-ok'>Nothing is missing.</p><p class='pw-none'>Checked: a Game can start, every part has a name and a text, everything has a way into the story, every Objective has an ending and helps a stuck player. This does not check how well the story plays.</p>"}</div></aside>`;

  // ---- changes ----
  let made = 0;
  const newKey = (stem) => `new_${stem}_${++made}`;
  PW.select = (type, id) => { PW.sel = type && type !== "world" && PW.get(type, id) ? { type, id } : null; PW.ui.gaps = PW.ui.fromList = false; };
  // The moment of the story that the map shows follows from what is chosen. There is no second state to leave.
  PW.moment = () => (PW.sel?.type === "objective" ? PW.sel.id : PW.sel?.type === "trigger" ? PW.get("trigger", PW.sel.id)?.objective || "" : "");
  const SIDE = { north: [0, -1], south: [0, 1], east: [1, 0], west: [-1, 0], up: [0, -1], down: [0, 1] };
  // The free cell nearest to where the way leads, so that a new Room never lands behind another one.
  const freeCell = (base, side, self) => {
    const [dx, dy] = SIDE[side] || [1, 0], tx = base.pos.x + dx, ty = base.pos.y + dy;
    const taken = new Set(PW.S.rooms.filter((r) => r.id !== self && r.pos.g === base.pos.g).map((r) => r.pos.x + "," + r.pos.y));
    let best = null;
    for (let x = tx - 6; x <= tx + 6; x++) for (let y = ty - 6; y <= ty + 6; y++) {
      const far = Math.hypot(x - tx, y - ty) + Math.hypot(x - base.pos.x, y - base.pos.y);
      if (!taken.has(x + "," + y) && (!best || far < best.far)) best = { far, x, y };
    }
    return { g: base.pos.g, x: best.x, y: best.y };
  };
  // A new Room with one way out moves beside the Room that it leads to.
  const settle = (r) => {
    const ways = Object.entries(r.exits);
    if (r.id.startsWith("new_") && ways.length === 1 && OPP[ways[0][0]]) { const to = PW.get("room", ways[0][1]); if (to && !(to.id.startsWith("new_") && Object.keys(to.exits).length === 1)) r.pos = freeCell(to, OPP[ways[0][0]], r.id); }
  };
  PW.add = {
    region() { const id = newKey("region"); PW.S.regions.push({ id, name: "", hidden: false }); return id; },
    room(region, from, side) {
      if (!region) region = PW.S.regions[0]?.id || PW.add.region();
      const id = newKey("room");
      const mates = PW.S.rooms.filter((r) => r.region === region), base = from && PW.get("room", from);
      const g = base?.pos.g ?? mates[0]?.pos.g ?? "n" + region;
      const taken = (x, y) => PW.S.rooms.some((r) => r.pos.g === g && r.pos.x === x && r.pos.y === y);
      let x = 0;
      while (!base && taken(x, 0)) x++;
      PW.S.rooms.push({ id, name: "", description: "", exits: {}, region, pos: base ? freeCell(base, side) : { g, x, y: 0 } });
      if (base) PW.connect(from, side, id);
      return id;
    },
    // After another Objective it steps in between, or it stands beside what already comes next. With no other one it waits for nothing.
    objective(last, beside) {
      const all = PW.S.objectives, key = newKey("objective"), at = last ? all.findIndex((o) => o.key === last) + 1 : all.length;
      // What came after the older Objective now comes after the new one.
      if (last && !beside) all.forEach((o) => (o.needs = o.needs.map((k) => (k === last ? key : k))));
      all.splice(at, 0, { key, name: "", direction: "", done_when: "", needs: last ? [last] : [], material: [], shows: [] });
      // An Objective that waits for nothing starts with the Game, so every Scenario that starts the story opens it.
      if (!last) PW.S.scenarios.forEach((s) => (!s.objectives.length || s.objectives.some((k) => !PW.get("objective", k)?.needs.length)) && s.objectives.push(key));
      return key;
    },
    trigger(kind, at = {}) {
      const key = newKey(kind);
      // Most Nudges help a player who is stuck, so a new one waits a little and then repeats.
      if (kind === "nudge") at = { every: 3, ...at, after: at.after || (at.objective ? 3 : 0) };
      PW.S.triggers.push({ key, kind, name: "", text: "", objective: at.objective || "", after: at.after || 0, ...(at.every ? { every: at.every } : {}), room_id: at.room, region_id: at.region, loads: { characters: [], lore: at.lore ? [at.lore] : [] } });
      return key;
    },
    character() { const id = newKey("character"); PW.S.characters.push({ id, name: "", description: "", personality: "", secrets: "", mode: "keyed", keys: [] }); return id; },
    lore() { const key = newKey("lore"); PW.S.lore.push({ key, name: "", text: "", mode: "keyed", keys: [] }); return key; },
    scenario() { const id = newKey("scenario"); PW.S.scenarios.push({ id, name: "", text: "", start_premise: "", starting_room_id: PW.S.rooms[0]?.id || "", characters: [], objectives: PW.S.objectives.slice(0, 1).map((o) => o.key) }); return id; },
  };
  const OPP = { north: "south", south: "north", east: "west", west: "east", up: "down", down: "up" };
  PW.connect = (a, side, b) => {
    const from = PW.get("room", a), old = from.exits[side];
    if (old) { const o = PW.get("room", old); if (o?.exits[OPP[side]] === a) delete o.exits[OPP[side]]; }
    if (!b) { delete from.exits[side]; settle(from); return; }
    from.exits[side] = b;
    const to = PW.get("room", b);
    if (OPP[side] && !to.exits[OPP[side]]) to.exits[OPP[side]] = a;
    settle(from);
  };
  // A Scenario that opens an Objective counts everything before it as over. So one that now waits for another start of the same Scenario leaves that Scenario.
  const earlier = (key, seen = new Set()) => { PW.get("objective", key)?.needs.forEach((k) => { if (!seen.has(k)) { seen.add(k); earlier(k, seen); } }); return seen; };
  const waits = (key) => PW.S.scenarios.forEach((s) => { const before = earlier(key); if (s.objectives.includes(key) && s.objectives.some((k) => k !== key && before.has(k))) s.objectives = s.objectives.filter((k) => k !== key); });
  const listAt = (path) => path.split(".").reduce((x, k) => x[k], PW.get(PW.sel.type, PW.sel.id));

  Object.assign(PW.actions, {
    select: (d) => PW.select(d.type, d.id),
    close: () => PW.select(null),
    gaps: () => { const open = !PW.ui.gaps; PW.select(null); PW.ui.gaps = open; },
    "from-list": (d) => { PW.select(d.type, d.id); PW.ui.fromList = PW.ui.jump = true; },
    undo: () => { if (!past.length) return; PW.S = JSON.parse((last = past.pop())); PW.variants[PW.variant].saved?.(); if (PW.sel && !PW.get(PW.sel.type, PW.sel.id)) PW.select(null); },
    unlink: (d) => { const l = listAt(d.path); l.splice(l.indexOf(d.id), 1); },
    kind: (d) => { const t = PW.get("trigger", PW.sel.id); t.kind = d.kind; if (d.kind === "event") delete t.every; },
    "add-trigger": (d) => PW.select("trigger", PW.add.trigger(d.kind, { objective: d.objective, room: d.room, region: d.region, lore: d.lore, after: +d.after || 0, ...(d.every ? { every: +d.every } : {}) })),
    "add-room": (d) => PW.select("room", PW.add.room(d.region, d.from, d.side)),
    "add-objective": (d) => PW.select("objective", PW.add.objective(d.after || PW.S.objectives.at(-1)?.key)),
    add: (d) => PW.select(d.type, PW.add[d.type]()),
    delete: () => {
      const { type, id } = PW.sel, [list, key] = LISTS[type], S = PW.S, mates = type === "region" ? S.rooms.filter((r) => r.region === id).length : 0;
      PW.ui.said = `Deleted “${PW.nameOf(type, id)}”${mates ? ` and its ${mates} Room${mates > 1 ? "s" : ""}` : ""}.`;
      S[list] = S[list].filter((x) => x[key] !== id);
      if (type === "region") S.rooms = S.rooms.filter((r) => r.region !== id);
      const gone = (p) => p && !PW.get("room", p) && !PW.get("region", p);
      S.rooms.forEach((r) => Object.entries(r.exits).forEach(([s, to]) => gone(to) && delete r.exits[s]));
      S.objectives.forEach((o) => {
        if (type === "objective" && o.needs.includes(id)) o.needs = o.needs.filter((k) => k !== id);
        if (gone(o.place)) o.place = ""; if (gone(o.done_room)) o.done_room = "";
        o.shows = o.shows.filter((r) => !gone(r)); o.material = o.material.filter((l) => PW.get("lore", l));
        if (o.done_by && !PW.get("trigger", o.done_by)) o.done_by = "";
      });
      S.triggers.forEach((t) => {
        if (gone(t.room_id)) t.room_id = undefined; if (gone(t.region_id)) t.region_id = undefined;
        if (type === "objective" && t.objective === id) t.objective = "";
        if (type === "character" && t.character_id === id) { delete t.character_id; delete t.requirement; }
        t.loads.characters = t.loads.characters.filter((c) => PW.get("character", c)); t.loads.lore = t.loads.lore.filter((l) => PW.get("lore", l));
      });
      S.scenarios.forEach((s) => { s.objectives = s.objectives.filter((k) => PW.get("objective", k)); s.characters = s.characters.filter((c) => PW.get("character", c)); if (gone(s.starting_room_id)) s.starting_room_id = ""; });
      S.ways.forEach((w) => { w.steps = w.steps.filter((x) => PW.get("room", x.room)); w.steps.forEach((x) => (x.done = x.done.filter((k) => PW.get("objective", k)))); });
      PW.select(null);
    },
    variant: (d) => go(d.to),
    world: (d) => load(d.from),
    leave: () => { params.delete("variant"); location.search = params; },
  });
  const load = (from, saved) => { PW.S = saved || (from ? shipped(from) : empty()); PW.S.images ??= []; PW.S.personas ??= []; PW.S.world.no_map ??= false; last = JSON.stringify(PW.S); past.length = 0; PW.from = from; PW.ui = { gaps: false }; PW.select(null); PW.variants[PW.variant].reset?.(); };
  PW.load = load; PW.empty = empty; PW.fresh = shipped;
  const go = (v) => { PW.variant = v; params.set("variant", v); history.replaceState(null, "", "?" + params); PW.ui.gaps = false; };

  // One step back for each change, whatever made it.
  const past = [];
  let last = JSON.stringify(PW.S);
  let field0 = "";
  // The letters typed into one field count as one change.
  const note = (field = "") => { const now = JSON.stringify(PW.S); if (now !== last) { if (!field || field !== field0) past.push(last); if (past.length > 60) past.shift(); last = now; PW.variants[PW.variant].saved?.(); } field0 = field; };

  function setField(el) {
    const of = el.dataset.of?.split("|"), x = of ? PW.get(...of) : PW.sel ? PW.get(PW.sel.type, PW.sel.id) : PW.S.world, p = el.dataset.path, v = el.type === "checkbox" ? el.checked : el.value;
    // A new Character or Lore entry comes in by its own name until the author writes other words.
    if (p === "name" && x.keys && (!x.keys.length || x.keys.join() === x.name)) x.keys = v.trim() ? [v.trim()] : [];
    if (p === "keys") x.keys = v.split(",").map((s) => s.trim()).filter(Boolean);
    else if (p === "where") { x.room_id = PW.get("room", v) ? v : undefined; x.region_id = PW.get("region", v) ? v : undefined; }
    else if (p === "meeting") { if (v) { x.character_id = v.split(":")[1]; x.requirement = v.startsWith("Eq") ? { operator: "Eq", threshold: 0 } : { operator: "Gte", threshold: 1 }; } else { delete x.character_id; delete x.requirement; } }
    else if (p === "meets") x.requirement = { operator: v, threshold: v === "Eq" ? 0 : 1 };
    else if (p === "region") { x.region = v; const mate = PW.S.rooms.find((r) => r.region === v && r !== x); x.pos = mate ? freeCell(mate, "east", x.id) : { g: "n" + v, x: 0, y: 0 }; }
    else if (p === "repeats") { if (v) x.every = 3; else delete x.every; }
    else if (p === "after" || p === "every") x[p] = Math.max(p === "every" ? 1 : 0, +v || 0);
    else if (p === "endsIt") { const o = PW.get("objective", x.objective); if (v) { setEnd(o, "event"); o.done_by = x.key; } else setEnd(o, "ai"); }
    else x[p] = v;
  }

  PW.actions.touch = () => note();

  // Changing how an Objective ends keeps what was written for the other way.
  function setEnd(o, to) {
    if (PW.endsBy(o) === to) return;
    o.spare = { event: o.done_by ?? o.spare?.event ?? "", ai: o.done_when ?? o.spare?.ai ?? "" };
    delete o.done_by; delete o.done_when; o[to === "event" ? "done_by" : "done_when"] = o.spare[to];
  }

  // ---- shell ----
  const root = document.createElement("div");
  root.id = "pw";
  const TITLE = { C: "Walkthrough", D: "Three columns", E: "One wide page" }, ORDER = "EDC";
  const step = (n) => ORDER[(ORDER.indexOf(PW.variant) + n + ORDER.length) % ORDER.length];
  function render() {
    const V = PW.variants[PW.variant], all = PW.gaps(), sum = (l) => all.filter((g) => g.level === l).reduce((n, g) => n + g.items.length, 0), todo = sum("todo"), tips = sum("tip");
    const html = (V.top ? V.top({ todo, tips, undo: past.length }) : `<header class="pw-top"><button type="button" class="pw-back" data-act="leave">Worlds</button><span class="pw-sep">›</span><button type="button" class="pw-title" data-act="select" data-type="world" data-id="${esc(PW.S.world.id)}">${esc(PW.S.world.name || "New World")}</button>${V.tools?.() || ""}<span class="pw-grow"></span><button type="button" class="pw-gaps" data-act="undo"${past.length ? "" : " disabled"}>Undo</button><button type="button" class="pw-gaps${todo ? " has" : ""}${PW.ui.gaps ? " on" : ""}" data-act="gaps">Check: ${[todo && `${todo} unfinished`, tips && `${tips} tip${tips > 1 ? "s" : ""}`].filter(Boolean).join(", ") || "nothing missing"}</button></header>`) + `
      <div class="pw-body pw-body-${PW.variant}">${V.render()}</div>
      <div role="status">${PW.ui.said ? `<div class="pw-said">${esc(PW.ui.said)} <button type="button" data-act="undo">Undo</button></div>` : ""}</div><div class="pw-switch pw-switch-${PW.variant}"><button type="button" data-act="variant" data-to="${step(-1)}" aria-label="Previous">←</button><b>${PW.variant} · ${TITLE[PW.variant]}</b><button type="button" data-act="variant" data-to="${step(1)}" aria-label="Next">→</button><i></i>${[...Object.keys(PW_DATA).filter((k) => PW_DATA[k].world).map((k) => [k, esc(PW_DATA[k].world.name.replace(/^The /, "").split(":")[0].replace(/^(.{16})\S* .*/, "$1…"))]), ["", "Empty World"]].map(([k, n]) => `<button type="button" data-act="world" data-from="${k}" class="${PW.from === k ? "on" : ""}">${n}</button>`).join("")}</div>`;
    window.Idiomorph.morph(root, html, { morphStyle: "innerHTML" });
    // Morphing keeps what the person typed or chose, so set the values that the state now says.
    root.querySelectorAll("select").forEach((s) => { const o = [...s.options].findIndex((o) => o.hasAttribute("selected")); if (s !== document.activeElement || s.classList.contains("pw-addlink")) s.selectedIndex = Math.max(o, 0); });
    root.querySelectorAll("input[type=checkbox],input[type=radio]").forEach((i) => (i.checked = i.hasAttribute("checked")));
    root.querySelectorAll("textarea,input[type=text],input[type=search],input[type=number]").forEach((i) => { if (i !== document.activeElement) i.value = i.tagName === "TEXTAREA" ? i.defaultValue : i.getAttribute("value"); });
    const ed = root.querySelector(".pe-sheet") || root.querySelector(".pw-editor");
    if (ed && ed.dataset.key !== PW.shown) (ed.querySelector(".pw-form") || ed).scrollTop = 0;
    const opened = ed && ed.dataset.key !== PW.shown;
    PW.shown = ed?.dataset.key;
    root.querySelectorAll(".sel:not(.pw-rm), .pw-rm.sel > .pw-roomname, .pw-goal.sel > .pw-goalhead, .pw-railtabs .on, .pw-seg .on").forEach((x) => x.setAttribute("aria-current", "true"));
    V.after?.(root, opened);
  }
  PW.render = render;

  root.addEventListener("click", (e) => {
    const b = e.target.closest("[data-act]");
    if (!b || !root.contains(b)) return;
    const was = PW.shown, from = PW.sel;
    PW.ui.said = "";
    PW.actions[b.dataset.act]?.(b.dataset, e);
    if (b.dataset.act !== "undo") note();
    render();
    if (!e.detail && PW.shown !== was) focusAfter(from);
    if (PW.sel?.id?.startsWith?.("new_") && b.dataset.act.startsWith("add")) root.querySelector("#f-name")?.focus();
  });
  root.addEventListener("input", (e) => { if (e.target.dataset.find != null) { PW.ui0.find = e.target.value; return render(); } if (!e.target.matches("textarea[data-path],input[type=text][data-path],input[type=number][data-path]") || (e.target.type === "number" && e.target.value === "")) return; setField(e.target); note(PW.shown + e.target.dataset.path); clearTimeout(typing); typing = setTimeout(render, 60); });
  let typing;
  // The keyboard goes into the panel that it opened, and back to where it came from.
  const focusAfter = (from) => (PW.sel || PW.ui.gaps ? root.querySelector("#f-name") || root.querySelector(".pw-editor button") : from && (root.querySelector(`.pw-body [data-type="${from.type}"][data-id="${from.id}"]`) || root.querySelector(from.type === "objective" ? `.pw-goalhead[data-k="${from.id}"]` : `.pw-line[data-act=beat][data-id="${from.id}"]`)))?.focus();
  root.addEventListener("change", (e) => {
    const el = e.target;
    if (el.dataset.link) PW.ui.said = "";
    if (el.dataset.link) { if (el.value) listAt(el.dataset.link).push(el.value); if (el.dataset.link === "needs") waits(PW.sel.id); }
    else if (el.dataset.into) { if (el.value) PW.get("trigger", el.value).loads.lore.push(el.dataset.into); }
    else if (el.dataset.exit && el.value === "+") { PW.connect(PW.sel.id, el.dataset.exit, ""); PW.select("room", PW.add.room(PW.get("room", PW.sel.id).region, PW.sel.id, el.dataset.exit)); }
    else if (el.dataset.exit) PW.connect(PW.sel.id, el.dataset.exit, el.value);
    else if (el.dataset.ends) setEnd(PW.get("objective", PW.sel.id), el.dataset.ends);
    else if (el.dataset.path) setField(el);
    else if (!PW.variants[PW.variant].change?.(el)) return;
    const shown = PW.shown;
    note();
    if (el.matches("select")) el.blur();
    render();
    if (PW.shown !== shown) root.querySelector("#f-name")?.focus();
  });
  document.addEventListener("keydown", (e) => {
    if (!root.classList.contains("on")) return;
    if (e.key === "Escape" && (PW.sel || PW.ui.gaps)) { const from = PW.sel; document.activeElement?.blur(); PW.select(null); render(); focusAfter(from); }
    if (e.target.closest?.("input,textarea,select,[contenteditable]")) return;
    if (e.key === "z" && (e.ctrlKey || e.metaKey)) { PW.actions.undo(); render(); }
    if (PW.variant !== "E" && (e.key === "ArrowLeft" || e.key === "ArrowRight")) { go(step(e.key === "ArrowRight" ? 1 : -1)); render(); }
  });

  document.addEventListener("DOMContentLoaded", () => {
    document.getElementById("worlds-tab").append(root);
    const tab = document.getElementById("tab-worlds");
    const sync = () => { const on = root.classList.toggle("on", tab.classList.contains("active")); [...root.parentElement.children].forEach((x) => x !== root && (x.inert = on)); };
    new MutationObserver(sync).observe(tab, { attributes: true });
    tab.click(); sync(); render();
  });
})();

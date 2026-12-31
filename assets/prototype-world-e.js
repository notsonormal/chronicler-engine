// PROTOTYPE, throwaway. Variant E: one wide page. The same space holds the text of one part (Write), the map,
// the story lines, or a rehearsal of the World's own rules (Try). One list on the left is the only way around.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc, plain } = PW, H = PW.h;
  const U = (PW.uiE = { view: "write", open: {}, way: null, room: null, done: [], contents: false, saved: false });
  const n = (c, word) => `${c} ${word}${c === 1 ? "" : "s"}`;
  const nm = (type, id) => esc(PW.nameOf(type, id));
  const q = (type, id) => `“${nm(type, id)}”`;
  const btn = (label, act, data = {}, cls = "pe-btn") => `<button type="button" class="${cls}" data-act="${act}"${Object.entries(data).filter(([, v]) => v != null && v !== "").map(([k, v]) => ` data-${k}="${esc(v)}"`).join("")}>${label}</button>`;
  const go = (type, id, label) => btn(label || nm(type, id), "open", { type, id }, "pe-link");
  const KIND = { world: "World", scenario: "Scenario", region: "Region", room: "Room", character: "Character", lore: "Lore", objective: "Objective", persona: "Persona", image: "Picture" };
  const kindOf = (type, x) => (type === "trigger" ? (x.kind === "event" ? "Event" : "Nudge") : KIND[type]);
  const WHAT = {
    world: "What the narrator should know about the whole World, on every turn.",
    scenario: "A Scenario is one way for a Game to begin: where, with whom, and the first words.",
    region: "A Region is a group of Rooms, such as a house or a street.",
    room: "A Room is one place where the player can stand. It can be a kitchen or a whole forest.",
    character: "Somebody that the narrator plays.",
    persona: "The person that the player plays.",
    lore: "Facts that the narrator learns only when they matter.",
    objective: "An Objective is one beat of the story. The story moves on when it is over.",
    Event: "An Event is a scene that the narrator tells when its moment comes. It happens once.",
    Nudge: "A Nudge is a hint that the narrator works into the next reply, to keep the story moving.",
  };

  // ---- controls ----
  const ref = (of) => (of ? ` data-of="${esc(of.join("|"))}"` : "");
  const fid = (path, of) => (path === "name" && !of ? "f-name" : `e-${(of || []).join("-")}-${path}`);
  const text = (path, v, { of, ph = "", label = "", title } = {}) => `<input type="text" class="${title ? "pe-title" : "pe-in"}" id="${fid(path, of)}" data-path="${path}"${ref(of)} value="${esc(v)}" placeholder="${esc(ph)}"${label ? ` aria-label="${esc(label)}"` : ""}>`;
  const area = (path, v, { of, rows = 3, ph = "", label = "", main } = {}) => `<textarea class="pe-in${main ? " pe-main" : ""}" id="${fid(path, of)}" data-path="${path}"${ref(of)} rows="${rows}" placeholder="${esc(ph)}"${label ? ` aria-label="${esc(label)}"` : ""}>${esc(v)}</textarea>${userNote(v)}`;
  const block = (label, body, hint = "") => `<div class="pe-block"><label${/ id="([^"]+)"/.test(body) ? ` for="${/ id="([^"]+)"/.exec(body)[1]}"` : ""}>${label}</label>${hint ? `<p class="pe-hint">${hint}</p>` : ""}${body}</div>`;
  const userNote = (v) => (/\{\{user\}\}/.test(v || "") ? `<p class="pe-hint">{{user}} becomes the name of the player's Persona.</p>` : "");
  const row = (label, body, hint = "") => `<div class="pe-row"><span>${label}</span><div>${body}${hint ? `<p class="pe-hint">${hint}</p>` : ""}</div></div>`;
  const pick = (path, list, v, label, of) => `<select id="${fid(path, of)}" data-path="${path}"${ref(of)} aria-label="${esc(label)}">${H.options(list, v)}</select>`;
  const place = (path, v, none, regions, label) => `<select id="${fid(path)}" data-path="${path}" aria-label="${esc(label)}">${PW.placeOptions(v, none, regions)}</select>`;
  const check = (path, on, label) => `<label class="pw-check"><input type="checkbox" data-path="${path}"${on ? " checked" : ""}> ${label}</label>`;
  const picture = (x) => row("Picture", `<div class="pe-pic">${x.image ? `<img src="${esc(x.image)}" alt="">` : ""}<select data-pick-image aria-label="Picture">${H.options([["", "No picture"], ...PW.S.images.map((i) => [i.url, i.name || "No name yet"])], x.image || "")}</select><label class="pe-btn pe-file">Upload…<input type="file" accept="image/*" data-upload="here"></label></div>`);
  const title = (type, x, ph) => `${text("name", x.name, { title: true, ph, label: "Name" })}<p class="pe-what">${WHAT[type === "trigger" ? kindOf(type, x) : type]}</p>`;
  const happens = (list, none) => (list.length ? `<div class="pe-happens">${list.map((t) => `<button type="button" class="pe-item" data-act="open" data-type="trigger" data-id="${t.key}">${PW.icon("trigger", t.key)}<b>${esc(t.name || "No name yet")}</b><span>${esc(PW.whenText(t))}</span></button>`).join("")}</div>` : `<p class="pe-hint">${none}</p>`);

  // ---- when an Event or a Nudge happens ----
  const conditions = (t) => [["objective", !!t.objective], ["turns", !!t.after], ["place", !!(t.room_id || t.region_id || t.asks_place)], ["met", !!t.character_id]];
  const whenRows = (t) => {
    const has = Object.fromEntries(conditions(t)), S = PW.S, x = (c, label) => btn("×", "drop-cond", { k: c }, "pw-x").replace(">×", ` aria-label="Remove this condition: ${label}">×`);
    const num = `<input type="number" min="1" id="e-after" data-path="after" value="${t.after || 0}" aria-label="Turns">`;
    const rows = [
      has.objective && `the story is at ${pick("objective", S.objectives.map((o) => [o.key, o.name || "No name yet"]), t.objective, "Objective")}${x("objective", "story")}`,
      has.turns && `at least ${num} turns have passed since ${t.objective ? "that Objective began" : "the Game began"}${x("turns", "turns")}`,
      has.place && `the player is in ${`<select id="e-where" data-path="where" aria-label="Place">${PW.placeOptions(t.room_id || t.region_id, "Choose a place").replace(t.room_id || t.region_id ? /<option value="">.*?<\/option>/ : "~", "")}</select>`}${x("place", "place")}`,
      has.met && `the player ${pick("meets", [["Gte", "has met"], ["Eq", "has not met"]], t.requirement?.operator === "Eq" ? "Eq" : "Gte", "Met or not")} ${pick("character_id", S.characters.map((c) => [c.id, c.name || "No name yet"]), t.character_id, "Character")}${x("met", "Character")}`,
    ].filter(Boolean);
    const free = [["place", "the place where the player is", !S.world.no_map && S.rooms.length], ["turns", "how many turns have passed", true], ["objective", "how far the story is", S.objectives.length], ["met", "who the player has met", S.characters.length]].filter(([k, , can]) => can && !has[k]);
    const early = !has.turns && !has.place && !has.met && has.objective ? `<p class="pe-hint">With only this, it comes on the first turn of ${q("objective", t.objective)}. Add a condition to make it wait.</p>` : "";
    return `<div class="pe-when">${rows.map((r, i) => `<p><em>${i ? "and" : "When"}</em> ${r}</p>`).join("") || `<p><em>When</em> nothing holds it back: it happens on the first turn</p>`}${early}
      ${free.length ? `<select class="pe-addsel" data-cond aria-label="Add a condition"><option value="">+ Add a condition</option>${H.options(free.map(([k, l]) => [k, l[0].toUpperCase() + l.slice(1)]), null)}</select>` : ""}</div>`;
  };

  // ---- one page for each kind of part ----
  const PAGE = {
    world: (w) => title("world", w, "Name of your World") + block("What this World is", area("description", w.description, { main: true, rows: 5, ph: "A city, a season, and the people in it." }), "Players see this when they choose a World.") +
      block("What kind of story it is", area("story_frame", w.story_frame, { rows: 4, ph: "A slow summer romance. Nobody dies, and nobody saves the world." })) +
      block("How the narrator writes", area("writing_style", w.writing_style, { rows: 2, ph: "Leave empty for the normal style." })) +
      `<div class="pe-rows">${row("The narrator says", `${pick("narrative_perspective", [["second", "“You open the door”"], ["third", "“He opens the door”"], ["first", "“I open the door”"]], w.narrative_perspective, "Person")} ${pick("narrative_tense", [["present", "in the present"], ["past", "in the past"]], w.narrative_tense, "Tense")}`)}
      ${row("Map", check("no_map", w.no_map, "This World has no map"), "Tick this if it does not matter where the player stands.")}</div>`,
    scenario: (s) => title("scenario", s, "Name, such as “The first evening”") + block("The first words", area("text", s.text, { main: true, rows: 8, ph: "The first thing that the player reads." })) +
      block("What is already true", area("start_premise", s.start_premise, { rows: 3, ph: "Who does the player know? What has already happened?" }), "Only the narrator reads this.") +
      `<div class="pe-rows">${PW.S.world.no_map ? "" : row("Starts in", place("starting_room_id", s.starting_room_id, "Choose a Room", false, "Starts in"))}${row("Who is there", H.chips("characters", "character", s.characters, "Character"))}${PW.S.objectives.length ? row("The story begins at", H.chips("objectives", "objective", s.objectives, "Objective")) : ""}</div>`,
    region: (r) => title("region", r, "Name, such as “The harbour”") + `<div class="pe-rows">${row("Rooms", `<div class="pw-chips">${PW.S.rooms.filter((x) => x.region === r.id).map((x) => PW.chip("room", x.id)).join("")}${btn("+ Room", "add-room", { region: r.id }, "pw-add")}</div>`)}${row("Players arrive at", place("travel_room", r.travel_room, "The first Room", false, "Players arrive at"))}${row("Map", check("hidden", r.hidden, "Hide this Region until the story reaches it"))}</div>`,
    room: (r) => title("room", r, "Name, such as “Kitchen”") + block("What it is like here", area("description", r.description, { main: true, rows: 6, ph: "What does the player see, hear and smell? Where can he go from here?" }), "This is all that the narrator knows about the Room.") + ways(r) +
      `<div class="pe-rows">${row("Map", check("hidden", r.hidden, "Hide this Room until the player finds it"))}${PW.S.regions.length > 1 ? row("Region", pick("region", PW.S.regions.map((g) => [g.id, g.name || "New Region"]), r.region, "Region")) : ""}${picture(r)}</div>`,
    character: (c) => title("character", c, "Name") + block("Looks", area("description", c.description, { rows: 4, ph: "What does the player see?" })) + block("Personality", area("personality", c.personality, { rows: 4, ph: "How does this Character talk and act? What do they want?" })) + block("Secrets", area("secrets", c.secrets, { rows: 3 }), "The narrator hides these from the player until the story shows them.") +
      `<div class="pe-rows">${picture(c)}${known(c, "this Character")}</div>`,
    persona: (p) => title("persona", p, "Name") + block("Who they are", area("description", p.description, { main: true, rows: 5 })) + block("Personality", area("personality", p.personality, { rows: 4 })) + `<p class="pe-hint">The player chooses a Persona for each new Game, and can also write a new one there.</p>`,
    lore: (l) => title("lore", l, "Name, such as “The old mill”") + block("What the narrator should know", area("text", l.text, { main: true, rows: 9, ph: "Facts, history, habits, rules." })) + `<div class="pe-rows">${known(l, "this")}${l.mode === "keyed" ? row("Or it comes in with", `<div class="pw-chips">${PW.links("lore", l.key).map(([t, i]) => PW.chip(t, i)).join("") || `<span class="pe-hint">Nothing yet.</span>`}</div>`, "Add it on the page of an Event or an Objective.") : ""}</div>`,
    objective: (o) => {
      const ends = PW.endsBy(o), pulls = PW.pulls(o), next = PW.S.objectives.filter((x) => x.needs.includes(o.key)), mine = PW.S.triggers.filter((t) => t.kind === "event" && (t.objective === o.key || t.key === o.done_by)), free = PW.S.triggers.filter((t) => !t.objective && t.key !== o.done_by), events = [...mine, ...free.filter((t) => t.kind === "event")];
      const radio = (v, label, body) => `<label class="pw-check"><input type="radio" name="ends" data-ends="${v}"${ends === v ? " checked" : ""}> ${label}</label>${ends === v ? `<div class="pe-under">${body}</div>` : ""}`;
      return title("objective", o, "Name, such as “Find the key”") + block("What is going on now", area("direction", o.direction, { main: true, rows: 6, ph: "Who wants what from the player, and why now?" }), "The narrator reads this on every turn of this Objective. The player never sees it.") +
        `<div class="pe-block"><h3>It is over when</h3>${radio("ai", "something has come true in the story", area("done_when", o.done_when, { rows: 3, ph: "The player has found the key.", label: "What has come true" }))}${radio("event", "an Event has happened", events.length ? pick("done_by", [["", "Choose an Event"], ...events.map((t) => [t.key, t.name || "No name yet"])], o.done_by, "The Event that ends it") : `<p class="pe-hint">Add an Event below first.</p>`)}</div>
        <div class="pe-block"><h3>What happens in the meantime</h3>${happens(PW.byStory(PW.scenesOf(o.key)), "Nothing yet. The narrator makes something up from the text above.")}<div class="pe-acts">${btn("+ Event", "add-trigger", { kind: "event", objective: o.key }, "pw-add")}${btn("+ Nudge", "add-trigger", { kind: "nudge", objective: o.key }, "pw-add")}${free.length ? `<select class="pw-addlink" data-attach aria-label="One that is already there"><option value="">+ One that is already there</option>${H.options(free.map((t) => [t.key, t.name || "No name yet"]), null)}</select>` : ""}</div>${pulls.length ? "" : `<p class="pe-warn">If the player gets stuck here, nothing helps him. A Nudge that repeats is the usual help.</p>`}</div>
        <div class="pe-rows">${row("Comes after", H.chips("needs", "objective", o.needs, "Objective"), o.needs.length > 1 ? "It opens when all of these are over." : "")}${row("Comes before", `<div class="pw-chips">${next.map((x) => PW.chip("objective", x.key)).join("")}${btn("+ New Objective after this", next.length ? "add-side" : "add-after", { after: o.key }, "pw-add")}</div>`, next.length ? "" : "Nothing comes after this. When it is over, your story is told, and the player can go on playing.")}
        ${PW.S.world.no_map ? "" : row("Arrow on the map to", place("place", o.place, "Nowhere", true, "Arrow on the map to")) + (PW.S.rooms.some((r) => r.hidden) || o.shows.length ? row("Shows on the map", H.chips("shows", "room", o.shows, "Hidden Room")) : "")}${row("Lore it brings in", H.chips("material", "lore", o.material, "Lore"))}</div>`;
    },
    trigger: (t) => {
      const o = PW.get("objective", t.objective || ""), endOf = PW.S.objectives.find((x) => x.done_by === t.key), seg = (k, l) => `<button type="button" data-act="kind" data-kind="${k}" class="${t.kind === k ? "on" : ""}"${k === "nudge" && endOf ? ` disabled title="It ends ${q("objective", endOf.key)}, and only an Event can do that"` : ""}>${l}</button>`;
      return `<div class="pe-seg">${seg("event", "Event")}${seg("nudge", "Nudge")}</div>` + title("trigger", t, t.kind === "event" ? "Name, such as “The lights go out”" : "Name, such as “June looks at the clock”") +
        whenRows(t) + block(t.kind === "event" ? "Then the narrator tells this scene" : "Then the narrator works this in", area("text", t.text, { main: true, rows: 9, ph: t.kind === "event" ? "What happens, in order. Who does what?" : "What does somebody say or do?" }), t.kind === "event" ? "Write what happens. The narrator finds the words." : "") +
        `<div class="pe-rows">${t.kind === "nudge" ? row("How often", `${pick("repeats", [["", "Once"], ["1", "Again and again"]], t.every ? "1" : "", "How often")}${t.every ? ` every <input type="number" min="1" id="e-every" data-path="every" value="${t.every}" aria-label="Turns between"> turns` : ""}`) : ""}
        ${t.kind === "event" && o ? row("After it", check("endsIt", o.done_by === t.key, `${q("objective", o.key)} is over`)) : ""}${row("Brings in", H.chips("loads.characters", "character", t.loads.characters, "Character") + (PW.S.lore.length ? H.chips("loads.lore", "lore", t.loads.lore, "Lore") : ""), "The narrator knows them from then on.")}</div>`;
    },
    image: (i) => title("image", i, "Name").replace(/<p class="pe-what">.*?<\/p>/, "") + `<img class="pe-big" src="${esc(i.url)}" alt="${esc(i.name)}">`,
  };
  const known = (x, it) => row(`The narrator knows ${it}`, `${pick("mode", [["always_on", "All the time"], ["keyed", "Only once it matters"]], x.mode, "When")}${x.mode === "keyed" ? ` when one of these words comes up ${text("keys", (x.keys || []).join(", "), { ph: "Words, with commas between them", label: "Words" })}` : ""}`);
  const ways = (r) => {
    const label = (id) => PW.roomLabel(PW.get("room", id)), sides = ["north", "east", "south", "west", "up", "down", ...Object.keys(r.exits).filter((s) => !(s in H.OPP()))];
    const lost = Object.entries(r.exits).filter(([side, to]) => to && !new RegExp(`\\b${side}`, "i").test(r.description || "") && !(r.description || "").toLowerCase().includes(label(to).toLowerCase()));
    return `<div class="pe-block"><h3>Ways out</h3><div class="pw-exits">${sides.map((s) => `<label><em>${s[0].toUpperCase() + s.slice(1)}</em><select data-exit="${s}" id="e-exit-${s}">${PW.placeOptions(r.exits[s], "—", false, r.region).replace("</option>", `</option><option value="+">+ New Room</option>`)}</select></label>`).join("")}</div>${lost.length && r.description ? `<p class="pe-warn">The text above does not mention the way ${lost.map(([s, to]) => `${s} to ${esc(label(to) || "the new Room")}`).join(", or ")}, so the narrator does not know about it.</p>` : ""}</div>`;
  };

  // ---- beside the page: what this part belongs to ----
  const GROUPS = [["scenario", "Scenarios"], ["objective", "Story"], ["trigger", "Events and Nudges"], ["region", "Region"], ["room", "Rooms"], ["character", "Characters"], ["lore", "Lore"]];
  const tryFrom = (type, id) => {
    const t = type === "trigger" && PW.get(type, id), key = type === "objective" ? id : t?.objective;
    return type === "scenario" || key || t ? btn("Try it from here", "try-from", { type: key ? "objective" : type === "scenario" ? "scenario" : "", id: key || (type === "scenario" ? id : ""), room: t ? t.room_id || PW.S.rooms.find((r) => r.region === t.region_id)?.id : "" }, "pe-btn pe-try") : "";
  };
  const margin = (type, id) => {
    const x = PW.get(type, id), out = [tryFrom(type, id)];
    if (type === "room") { const here = PW.byStory(PW.S.triggers.filter((t) => t.room_id === id || (t.region_id && t.region_id === x.region))); out.push(`<h4>What happens here</h4>${happens(here, "Nothing yet. An Event says where it happens, on its own page.")}`); }
    if (type === "image") { const by = [...PW.S.characters.map((c) => ["character", c]), ...PW.S.rooms.map((r) => ["room", r])].filter(([, y]) => y.image === x.url); out.push(`<h4>Used by</h4>${by.map(([t, y]) => item(t, y.id)).join("") || `<p class="pe-hint">Nothing yet.</p>`}`); return out.join(""); }
    const pairs = PW.about(type, id).filter(([t]) => !(type === "room" && t === "trigger") && !(type === "objective" && t === "trigger"));
    GROUPS.forEach(([t, label]) => { const l = pairs.filter(([a]) => a === t); if (l.length) out.push(`<h4>${label}</h4>${l.map(([a, i]) => item(a, i, a === "trigger" ? PW.whenText(PW.get(a, i)) : "")).join("")}`); });
    if (!pairs.length && !["world", "persona", "room"].includes(type)) out.push(`<p class="pe-hint">Nothing connects to this yet.</p>`);
    return out.join("");
  };
  const item = (type, id, note = "") => `<button type="button" class="pe-item" data-act="open" data-type="${type}" data-id="${esc(id)}">${PW.icon(type, id)}<b>${nm(type, id)}</b>${note ? `<span>${esc(note)}</span>` : ""}</button>`;

  // ---- the list on the left ----
  const order = () => PW.threads().flatMap((t) => t.keys);
  const home = (type) => ({ trigger: "story", objective: "story", region: "places", room: "places", scenario: "starts", character: "people", persona: "people", lore: "lore", image: "pictures" })[type];
  const li = (type, id, cls = "") => { const x = PW.get(type, id), on = PW.sel?.type === type && PW.sel.id === id; return `<button type="button" class="pe-li ${cls}${on ? " sel" : ""}${(x.name || "").trim() ? "" : " unnamed"}" data-act="open" data-type="${type}" data-id="${esc(id)}">${["character", "trigger"].includes(type) ? PW.icon(type, id) : ""}<span>${esc(type === "room" ? PW.roomLabel(x) || "New Room" : x.name || "No name yet")}</span></button>`; };
  const small = () => PW.S.rooms.length + PW.S.objectives.length + PW.S.lore.length + PW.S.triggers.length < 26;
  function sections() {
    const S = PW.S, moment = PW.moment(), loose = S.triggers.filter((t) => !t.objective), any = loose.length || !S.objectives.length;
    const scenes = (list) => `<div class="pe-sub">${PW.byStory(list).map((t) => li("trigger", t.key)).join("")}</div>`;
    const story = (S.objectives.length ? order().map((o) => li("objective", o.key) + (o.key === moment || small() ? scenes(PW.scenesOf(o.key)) : "")).join("") : "") + (any ? `${S.objectives.length ? `<p class="pe-cap">Not tied to an Objective</p>` : ""}${scenes(loose)}` : "") + (S.objectives.length ? "" : `<p class="pe-hint">A World does not need a set story. An Event alone can make something happen, and Objectives lead the player from one beat to the next.</p>`);
    const one = S.regions.length < 2;
    const rooms = (r) => S.rooms.filter((x) => x.region === r.id).map((x) => li("room", x.id)).join(""), at = PW.sel?.type === "room" ? PW.get("room", PW.sel.id)?.region : PW.sel?.type === "region" ? PW.sel.id : "";
    const places = one ? S.regions.map(rooms).join("") : S.regions.map((r) => li("region", r.id) + (r.id === at || small() ? `<div class="pe-sub">${rooms(r)}</div>` : "")).join("");
    return [
      ["starts", "How it begins", S.scenarios.length, S.scenarios.map((s) => li("scenario", s.id)).join(""), [["Scenario", "add", { type: "scenario" }]]],
      ["story", "Story", S.objectives.length + S.triggers.length, story, [["Event", "add-trigger", { kind: "event", objective: moment }], ["Nudge", "add-trigger", { kind: "nudge", objective: moment }], ["Objective", "add-objective", {}]]],
      ...(S.world.no_map ? [] : [["places", "Places", S.rooms.length, places, [["Room", "add-room", { region: at }], ["Region", "add", { type: "region" }]]]]),
      ["people", "People", S.characters.length + S.personas.length, S.characters.map((c) => li("character", c.id)).join("") + (S.personas.length ? `<p class="pe-cap">The player can be</p>${S.personas.map((p) => li("persona", p.id)).join("")}` : ""), [["Character", "add", { type: "character" }], ["Persona", "add", { type: "persona" }]]],
      ["lore", "Lore", S.lore.length, S.lore.map((l) => li("lore", l.key)).join(""), [["Lore", "add", { type: "lore" }]]],
      ["pictures", "Pictures", S.images.length, S.images.map((i) => li("image", i.id)).join(""), []],
    ];
  }
  const LISTS = { scenario: ["scenarios", "id"], objective: ["objectives", "key"], trigger: ["triggers", "key"], region: ["regions", "id"], room: ["rooms", "id"], character: ["characters", "id"], persona: ["personas", "id"], lore: ["lore", "key"] };
  // Points and accents do not matter: "rosa" finds "R.O.S.A.", and "cafe" finds "café".
  const bare = (s) => s.normalize("NFD").replace(/[\u0300-\u036f.'’]/g, "").toLowerCase();
  const spot = (s, find) => { let flat = ""; const at = []; [...(s || "")].forEach((c, i) => { for (const b of bare(c)) { flat += b; at.push(i); } }); const i = flat.indexOf(bare(find)); return i < 0 ? null : [at[i], at[i + bare(find).length - 1] + 1]; };
  function found(find) {
    const f = bare(find), hit = (x) => [x.name, x.text, x.direction, x.done_when, x.description, x.personality, x.secrets, x.start_premise, x.story_frame, x.writing_style].find((s) => f && spot(s, find));
    const world = hit(PW.S.world) ? `<button type="button" class="pe-li" data-act="about"><span>About this World</span></button>` : "";
    const out = Object.entries(LISTS).map(([type, [list, key]]) => [type, PW.S[list].filter(hit).sort((a, b) => !!spot(b.name, find) - !!spot(a.name, find)).map((x) => {
      const s = hit(x), [i, end] = spot(s, find);
      return li(type, x[key]).replace("</span></button>", s === x.name ? "</span></button>" : `<q>${i > 24 ? "…" : ""}${esc(s.slice(Math.max(0, i - 24), i))}<mark>${esc(s.slice(i, end))}</mark>${esc(s.slice(end, end + 40))}…</q></span></button>`);
    })]).filter(([, l]) => l.length);
    return out.length || world ? world + out.map(([type, l]) => `<section class="pe-sec"><p class="pe-cap">${type === "trigger" ? "Events and Nudges" : KIND[type] + (type === "lore" ? "" : "s")}</p>${l.join("")}</section>`).join("") : `<p class="pe-hint">Nothing in this World has “${esc(find)}” in its name or text.</p>`;
  }
  const outline = () => {
    const find = PW.ui0.find.trim(), mine = home(PW.sel?.type), few = small();
    return `<nav class="pe-list${U.contents ? " shown" : ""}" aria-label="Everything in this World"><input type="search" id="f-find" data-find placeholder="Find in this World" aria-label="Find in this World" value="${esc(PW.ui0.find)}"><div class="pe-scroll">${find ? found(find) : `${PW.S.first ? `<button type="button" class="pe-li${!PW.sel && !U.about && !PW.ui.gaps ? " sel" : ""}" data-act="first"><span>First steps</span></button>` : ""}<button type="button" class="pe-li${!PW.sel && !PW.ui.gaps && (U.about || !PW.S.first) ? " sel" : ""}" data-act="about"><span>About this World</span></button>` + sections().map(([k, label, count, body, adds]) => {
      const open = U.open[k] ?? (few || k === mine || (k === "story" && !mine));
      return `<section class="pe-sec"><button type="button" class="pe-head" data-act="toggle" data-k="${k}" data-open="${open ? 1 : ""}" aria-expanded="${open}"><svg viewBox="0 0 10 10" aria-hidden="true"><path d="M3 1.5L7 5L3 8.5"/></svg>${label}<i>${count || ""}</i></button>${open ? `${body}<div class="pe-acts">${adds.map(([l, act, d]) => btn("+ " + l, act, d, "pe-add")).join("")}${k === "pictures" ? `<label class="pe-add pe-file">+ Upload a picture<input type="file" accept="image/*" data-upload="list"></label>` : ""}</div>` : ""}</section>`;
    }).join("")}</div></nav>`;
  };

  // ---- the first steps of a new World ----
  function first() {
    const S = PW.S, room = S.rooms[0], who = S.characters[0], start = S.scenarios[0];
    if (!room || !who || !start) return PAGE.world(S.world);
    const R = ["room", room.id], C = ["character", who.id], Z = ["scenario", start.id];
    const todo = [[S.world.name, "a name"], [room.name && room.description, "a place"], [who.name && (who.personality || who.description), "a person"], [start.text, "the first words"]].filter(([ok]) => !ok).map(([, l]) => l);
    return `<h2 class="pe-h">Make a small World first</h2><p class="pe-lead">One place, one person and a first sentence are enough to play. Everything here can change later.</p>
      ${block("What is it called?", text("name", S.world.name, { of: ["world", ""], ph: "For example: The last summer" }))}
      ${block("What kind of World is it?", area("description", S.world.description, { of: ["world", ""], rows: 3, ph: "For example: a quiet seaside town in the week before everybody leaves for good." }))}
      <div class="pe-block"><h3>Where does it begin?</h3>${text("name", room.name, { of: R, ph: "For example: The café", label: "Name of the place" })}${area("description", room.description, { of: R, rows: 4, ph: "What does the player see, hear and smell here?", label: "What the place is like" })}</div>
      <div class="pe-block"><h3>Who does the player meet there?</h3>${text("name", who.name, { of: C, ph: "For example: June", label: "Name of the person" })}${area("personality", who.personality, { of: C, rows: 4, ph: "Who is she? How does she talk, and what does she want?", label: "Who this person is" })}</div>
      ${block("What are the first words that the player reads?", area("text", start.text, { of: Z, rows: 5, ph: "For example: The bell over the door rings as you walk in." }))}
      <div class="pe-ready"><p>${todo.length ? `To play it, you still need ${todo.length > 1 ? todo.slice(0, -1).join(", ") + " and " : ""}${todo.at(-1)}.` : "<b>This World is ready to play.</b> Next, you can make something happen in it."}</p>${todo.length ? "" : `<div class="pe-acts">${btn("Try it", "try-from", { type: "scenario", id: start.id }, "pe-btn pe-primary")}${btn("Make something happen", "add-trigger", { kind: "event", room: room.id })}${btn("Add another place", "add-room", { from: room.id, region: room.region, side: "north" })}${btn("Add another person", "add", { type: "character" })}</div>`}</div>`;
  }

  // ---- Write ----
  function write() {
    let key, main, side = "";
    if (PW.ui.gaps) { key = "gaps"; main = `<h2 class="pe-h">Check this World</h2>${PW.gaps().map((g) => `<div class="pe-block"><h3>${g.title}</h3><p class="pe-hint">${g.why}</p>${g.items.map(([t, i, note]) => `<button type="button" class="pe-item" data-act="from-check" data-type="${t}" data-id="${esc(i)}">${PW.icon(t, i)}<b>${nm(t, i)}</b><span>${esc(note)}</span></button>`).join("")}</div>`).join("") || `<p class="pe-lead">Nothing is missing. This does not check how well the story plays. Try it to find out.</p>`}`; }
    else if (!PW.sel && PW.S.first && !U.about) { key = "first"; main = first(); }
    else {
      const { type, id } = PW.sel || { type: "world", id: PW.S.world.id }, x = PW.get(type, id);
      key = type + ":" + id;
      main = (PW.ui.fromList ? btn("Back to the check", "gaps", {}, "pe-link") : "") + PAGE[type](x) + (type === "world" ? "" : btn(`Delete this ${kindOf(type, x)}`, "delete", {}, "pw-delete"));
      side = margin(type, id);
    }
    return `${outline()}<main class="pe-sheet" data-key="${key}"><div class="pe-page">${main}</div>${side ? `<aside class="pe-margin" aria-label="Connected to this">${side}</aside>` : ""}</main>`;
  }

  // ---- Map and Story lines ----
  const DRAW = () => Math.min(400, Math.max(320, innerWidth * 0.27));
  function drawer(help) {
    if (!PW.sel) return `<aside class="pw-editor pe-drawer" data-key="none"><div class="pw-form">${help}</div></aside>`;
    const { type, id } = PW.sel, x = PW.get(type, id), body = x.description || x.direction || x.text || "";
    const inner = type === "room" || type === "region" ? PAGE[type](x) : `${text("name", x.name, { title: true, ph: "Name", label: "Name" })}${type === "trigger" ? `<p class="pe-hint">${esc(PW.whenText(x))}</p>` : ""}<p class="pe-clamp">${plain(body) || "Nothing written yet."}</p>${type === "objective" ? `<div class="pe-rows">${row("Comes after", H.chips("needs", "objective", x.needs, "Objective"))}${row("Comes before", `<div class="pw-chips">${PW.S.objectives.filter((y) => y.needs.includes(id)).map((y) => PW.chip("objective", y.key)).join("")}${PW.nextButtons(x)}</div>`)}</div>${happens(PW.byStory(PW.scenesOf(id)), "No Event or Nudge yet.")}` : ""}`;
    return `<aside class="pw-editor pe-drawer" data-key="${type}:${id}"><header><span class="pw-kind">${kindOf(type, x)}</span>${btn("Open its page", "open", { type, id }, "pe-btn")}<button type="button" class="pw-x" data-act="close" aria-label="Close">×</button></header><div class="pw-form">${inner}</div></aside>`;
  }
  const map = () => {
    const p = PW.mapView(innerWidth - DRAW() - 48);
    return `<div class="pw-mapcol">${PW.moment() ? p.now : `<div class="pw-now"><span class="pw-sign"><i></i>Event <i class="pw-nudge"></i>Nudge</span><span>Dashed: hidden from the player at first</span></div>`}${p.canvas}</div>${drawer(`<h2 class="pe-h">The map</h2><p>Click a Room to change it. The plus signs around it add a Room on that side.</p><p>Click an Event to see the map as the player sees it at that moment.</p><div class="pe-acts">${btn("+ Room", "add-room", {}, "pw-add")}${btn("+ Region", "add", { type: "region" }, "pw-add")}</div>`)}`;
  };
  const lines = () => `<div class="pw-mapcol"><div class="pw-now"><span>An Objective opens when everything with an arrow into it is over</span><span class="pw-sign"><i></i>Event <i class="pw-nudge"></i>Nudge</span></div>${PW.lines(innerWidth - DRAW() - 48)}</div>${drawer(`<h2 class="pe-h">The story lines</h2><p>${PW.S.objectives.length ? "Click an Objective to see what comes before and after it. The plus sign under it adds the next one." : "This World has no set story. The player is free, and Events alone can make things happen. Add an Objective if you want a story that leads somewhere."}</p><div class="pe-acts">${btn("+ Objective that waits for nothing", "add-alone", {}, "pw-add")}</div>`)}`;

  // ---- Try: the World's own rules, one turn at a time, without the AI ----
  const start = () => (U.way ||= { start: { scenario: PW.S.scenarios[0]?.id }, steps: [] });
  function reasons(t, now) {
    const st = now.st[t.objective], out = [];
    if (t.objective) out.push([st?.status === "current", `the story is at ${q("objective", t.objective)}`, ""]);
    if (t.after) { const c = t.objective ? st?.n || 0 : now.played; out.push([c + (t.kind === "event" ? 1 : 0) >= t.after, `${n(t.after, "turn")} into ${t.objective ? "it" : "the Game"}${c < t.after ? ", with the next one" : ""}`, `now ${c}`]); }
    if (t.room_id || t.region_id) out.push([PW.inPlace(now.room, t), `the player is in ${esc(PW.placeName(t.room_id || t.region_id))}`, now.room ? `now in ${esc(PW.placeName(now.room))}` : ""]);
    if (t.character_id && t.requirement) { const met = now.met.has(t.character_id), not = t.requirement.operator === "Eq"; out.push([met !== not, `the player has ${not ? "not " : ""}met ${nm("character", t.character_id)}`, met ? "has met" : "not yet"]); }
    // A Nudge that has already come waits for its next turn.
    const first = now.firstShown[t.key], c = t.objective ? st?.n || 0 : now.played, rest = t.every && first != null ? (t.every - ((c - first) % t.every)) % t.every : 0;
    if (rest) out.push([false, `it came before, and repeats every ${n(t.every, "turn")}`, `again in ${rest + 1} turns`]);
    return out;
  }
  function tryIt() {
    const S = PW.S, way = start(), sc = way.start.scenario && PW.get("scenario", way.start.scenario);
    if (!S.scenarios.length) return `<main class="pe-sheet"><div class="pe-page"><h2 class="pe-h">A Game needs a beginning</h2><p class="pe-lead">Add a Scenario: where the player starts, who is there, and the first words.</p>${btn("Add a Scenario", "add-start", {}, "pe-btn pe-primary")}</div></main>`;
    const run = PW.run(way), now = run.now, here = PW.get("room", now.room), next = U.room && PW.get("room", U.room) ? U.room : now.room;
    const starts = `<select data-start id="e-start" aria-label="Start">${H.options(S.scenarios.map((s) => ["s:" + s.id, s.name || "New Scenario"]), sc ? "s:" + sc.id : null)}${S.objectives.length ? `<optgroup label="In the middle of the story">${H.options(order().map((o) => ["o:" + o.key, o.name || "No name yet"]), way.start.objective ? "o:" + way.start.objective : null)}</optgroup>` : ""}</select>`;
    const card = (k) => { const t = PW.get("trigger", k); return `<button type="button" class="pe-card pw-${t.kind}" data-act="open" data-type="trigger" data-id="${k}"><b>${PW.icon("trigger", k)}${esc(t.name || "No name yet")}</b><span>${t.kind === "event" ? "The narrator tells this scene" : "The narrator works this in"}</span><p>${plain(t.text) || "Nothing written yet."}</p></button>`; };
    const told = (o) => `<p class="pe-beat">The story reaches ${go("objective", o)}</p>`;
    const turns = run.turns.map((t, i) => `<article class="pe-turn"><p class="pe-you">${esc(t.step.text) || `<i>${t.moved ? "The player goes to " + esc(PW.placeName(t.room)) : "The player waits"}.</i>`}</p>${t.moved ? `<p class="pe-hint">The player is now in ${go("room", t.room, esc(PW.placeName(t.room)))}</p>` : ""}${[...t.nudges, ...t.events].map(card).join("")}${t.ended.map((k) => `<p class="pe-beat">${go("objective", k)} is over</p>`).join("")}${t.started.map(told).join("")}
      ${!t.nudges.length && !t.events.length && !t.started.length && !t.ended.length ? `<p class="pe-hint">Nothing of yours happens. The narrator answers from the Room and the Characters.</p>` : ""}${t.quiet === 3 ? `<p class="pe-warn">Three turns in a row without anything from the World. A real player may feel stuck here.</p>` : ""}</article>`).join("");
    const exits = here ? Object.entries(here.exits).filter(([, to]) => PW.get("room", to)) : [], stay = here ? [[now.room, "Stay in " + PW.placeName(now.room)], ...exits.map(([s, to]) => [to, `Go ${s} to ${PW.placeName(to) || "the new Room"}`])] : [];
    const far = here ? `<select data-goto aria-label="Go to another place"><option value="">Somewhere else…</option>${PW.placeOptions(stay.some(([r]) => r === next) ? "" : next, "", false).replace(/<option value="">.*?<\/option>/, "")}</select>` : "";
    const open = S.objectives.filter((o) => now.st[o.key]?.status === "current"), judged = open.filter((o) => PW.endsBy(o) === "ai" && o.done_when);
    const form = `<form class="pe-next" data-turn><textarea id="e-say" rows="2" placeholder="What does the player do?" aria-label="What does the player do?"></textarea>${stay.length ? `<div class="pe-acts" role="group" aria-label="Where">${stay.map(([r, l]) => `<button type="button" class="pe-pill${r === next ? " on" : ""}" aria-pressed="${r === next}" data-act="try-room" data-id="${r}">${esc(l)}</button>`).join("")}${far}</div>` : ""}${judged.map((o) => `<label class="pw-check"><input type="checkbox" data-done="${o.key}"${U.done.includes(o.key) ? " checked" : ""}> <span>After this turn, this is true: ${plain(o.done_when)}</span></label>`).join("")}<div class="pe-acts">${btn("Next turn", "try-turn", {}, "pe-btn pe-primary")}${run.turns.length ? btn("Take back the last turn", "try-back") + btn("Start again", "try-again") : ""}</div></form>`;
    const waiting = S.triggers.filter((t) => (!t.objective || now.st[t.objective]?.status === "current") && !(now.fired.has(t.key) && !t.every)), gone = S.triggers.filter((t) => now.fired.has(t.key) && !t.every), later = S.triggers.filter((t) => t.objective && now.st[t.objective]?.status === "waiting").length;
    const why = waiting.map((t) => { const l = reasons(t, now); return `<div class="pe-why"><button type="button" class="pe-link" data-act="open" data-type="trigger" data-id="${t.key}">${PW.icon("trigger", t.key)}${esc(t.name || "No name yet")}</button>${l.map(([ok, s, at]) => `<p class="${ok ? "ok" : "no"}"><svg viewBox="0 0 12 12" aria-label="${ok ? "Yes" : "Not yet"}"><path d="${ok ? "M2 6.5L5 9.5L10 3" : "M3 3L9 9M9 3L3 9"}"/></svg><span>${s}${!ok && at ? ` <i>(${at})</i>` : ""}</span></p>`).join("") }${l.every(([ok]) => ok) ? `<p class="ready"><span>Ready: it comes with the next turn.</span></p>` : ""}</div>`; }).join("");
    const reads = now.met.size || S.characters.some((c) => c.mode === "always_on") ? S.characters.filter((c) => c.mode === "always_on" || now.met.has(c.id)) : [];
    return `<main class="pe-sheet pe-trying" data-key="try"><div class="pe-page"><div class="pe-startrow"><span>Start at</span>${starts}</div><p class="pe-hint">This is a rehearsal: it shows when your Events and Nudges happen. The AI does not write replies here.</p>${sc ? `<p class="pe-opening">${plain(sc.text) || "This Scenario has no first words yet."}</p>` : ""}${run.first.current.map((o) => told(o.key)).join("")}${turns}${S.objectives.length && !open.length && run.turns.length ? `<p class="pe-ok"><b>Your story is told.</b> No Objective is left. The player can go on playing, and the narrator goes on from here.</p>` : ""}${form}</div>
      <aside class="pe-margin" aria-label="Where the story stands"><h4>Now</h4>${here ? item("room", now.room, "the player is here") : ""}${open.map((o) => item("objective", o.key, now.st[o.key].n ? `for ${n(now.st[o.key].n, "turn")}` : "it has just begun")).join("")}${reads.length ? `<h4>The narrator knows</h4><div class="pw-chips">${reads.map((c) => PW.chip("character", c.id)).join("")}</div>` : ""}
      <h4>What can happen next, and what it waits for</h4>${why || `<p class="pe-hint">Nothing. ${S.triggers.length ? "" : "This World has no Events or Nudges yet."}</p>`}${later ? `<p class="pe-hint">${later} more wait for a later part of the story.</p>` : ""}${gone.length ? `<h4>Already happened</h4>${gone.map((t) => item("trigger", t.key)).join("")}` : ""}</aside></main>`;
  }

  // ---- the Worlds, kept in this browser ----
  const STORE = "pw-worlds", all = () => { try { return JSON.parse(localStorage.getItem(STORE)) || {}; } catch { return {}; } };
  const keep = (w) => { try { localStorage.setItem(STORE, JSON.stringify(w)); return true; } catch { return false; } };
  function worlds() {
    const mine = all(), ship = Object.keys(window.PW_DATA).filter((k) => PW_DATA[k].world);
    const line = (k, S, own) => { const c = (l) => S[l]?.length || 0, rooms = c("rooms") || (S.regions || []).reduce((a, r) => a + (r.rooms?.length || 0), 0); return `<article class="pe-world"><div><button type="button" class="pe-link" data-act="open-world" data-k="${k}"><b>${esc(S.world.name || "A World without a name")}</b></button><p>${esc((S.world.description || "").slice(0, 170))}${(S.world.description || "").length > 170 ? "…" : ""}</p><p class="pe-hint">${[n(rooms, "Room"), n(c("characters"), "Character"), c("objectives") && n(c("objectives"), "Objective"), c("triggers") && c("triggers") + (c("triggers") === 1 ? " Event or Nudge" : " Events and Nudges")].filter(Boolean).join(" · ")}</p></div>${own ? btn(ship.includes(k) ? "Put back the original" : "Delete", "drop-world", { k }) : ""}</article>`; };
    return `<main class="pe-sheet pe-worlds" data-key="worlds"><div class="pe-page"><h2 class="pe-h">Worlds</h2>${btn("Make a new World", "new-world", {}, "pe-btn pe-primary")}${[...Object.keys(mine).filter((k) => !ship.includes(k)).reverse(), ...ship].map((k) => line(k, mine[k] || PW_DATA[k], !!mine[k])).join("")}</div></main>`;
  }

  PW.variants.E = {
    reset() { Object.assign(U, { world: null, saved: "", open: {}, way: null, room: null, done: [], about: false, contents: false }); PW.ui0.find = ""; },
    saved() { const w = all(); w[U.world || (U.world = PW.from || "w" + Date.now())] = PW.S; U.saved = keep(w) ? "Saved in this browser" : "Not saved: this browser is full"; },
    top({ todo, tips, undo }) {
      if (U.view === "worlds") return "";
      const views = [["write", "Write"], ...(PW.S.world.no_map ? [] : [["map", "Map"]]), ["lines", "Story lines"], ["try", "Try it"]];
      return `<header class="pw-top pe-top"><button type="button" class="pw-back" data-act="worlds">Worlds</button><button type="button" class="pw-title" data-act="about">${esc(PW.S.world.name || "New World")}</button><div class="pe-views">${views.map(([k, l]) => `<button type="button" data-act="view" data-k="${k}" class="${U.view === k ? "on" : ""}"${U.view === k ? ' aria-current="page"' : ""}>${l}</button>`).join("")}</div>${U.view === "write" ? `<button type="button" class="pw-gaps pe-contents" data-act="contents" aria-expanded="${U.contents}">Contents</button>` : ""}<span class="pw-grow"></span><span class="pe-saved" role="status">${U.saved || ""}</span><button type="button" class="pw-gaps" data-act="undo"${undo ? "" : " disabled"}>Undo</button><button type="button" class="pw-gaps${PW.ui.gaps ? " on" : ""}" data-act="check">${todo ? `${todo} to finish` : tips ? n(tips, "tip") : "Nothing missing"}</button></header>`;
    },
    render() {
      if (U.view === "map" && PW.S.world.no_map) U.view = "write";
      return { write, map, lines, try: tryIt, worlds }[U.view]();
    },
    change(el) {
      const x = PW.sel && PW.get(PW.sel.type, PW.sel.id), d = el.dataset;
      if (d.cond != null) {
        if (el.value === "objective") x.objective = order().at(-1).key;
        if (el.value === "turns") x.after = 3;
        if (el.value === "place") x.asks_place = true;
        if (el.value === "met") { x.character_id = PW.S.characters[0].id; x.requirement = { operator: "Gte", threshold: 1 }; }
      } else if (d.attach != null) { if (el.value) PW.get("trigger", el.value).objective = x.key; }
      else if (d.pickImage != null) x.image = el.value;
      else if (d.goto != null) U.room = el.value;
      else if (d.done) U.done = el.checked ? [...U.done, d.done] : U.done.filter((k) => k !== d.done);
      else if (d.start != null) begin(el.value[0] === "s" ? "scenario" : "objective", el.value.slice(2));
      else if (d.upload) { upload(el, d.upload); return false; } else return false;
      return true;
    },
    after(root, opened) {
      if (opened && U.view === "write") root.querySelector(".pe-list .pe-li.sel")?.scrollIntoView({ block: "nearest" });
      if (U.follow) { U.follow = false; root.querySelector(".pe-next")?.scrollIntoView({ block: "end" }); }
      if (PW.ui.jump) { PW.ui.jump = false; root.querySelector(".pw-node.sel, .pw-rm.goal, .pw-area.goal")?.scrollIntoView({ block: "nearest", inline: "nearest" }); }
    },
  };

  // A start in the middle of the story: the player has met whoever the earlier beats and the Scenario brought in.
  function begin(type, id, room) {
    U.room = null; U.done = [];
    if (type === "scenario" || !id) { U.way = { start: { scenario: id || PW.S.scenarios[0]?.id }, steps: [] }; return; }
    const before = new Set(), up = (k) => PW.get("objective", k)?.needs.forEach((x) => { if (!before.has(x)) { before.add(x); up(x); } });
    up(id);
    const old = PW.S.triggers.filter((t) => before.has(t.objective)), o = PW.get("objective", id), spots = [...before].reverse().map((k) => PW.get("objective", k)).flatMap((x) => [x?.place, ...PW.scenesOf(x?.key).map((t) => t.room_id || t.region_id)]).filter(Boolean);
    const asRoom = (p) => (PW.get("room", p) ? p : PW.get("region", p)?.travel_room || PW.S.rooms.find((r) => r.region === p)?.id);
    U.way = { start: { objective: id, room: room || asRoom(o.place) || asRoom(spots[0]) || PW.S.scenarios[0]?.starting_room_id, characters: [...new Set([...PW.S.scenarios.slice(0, 1).flatMap((s) => s.characters), ...old.flatMap((t) => t.loads.characters)])] }, steps: [] };
  }
  function upload(el, to) {
    const f = el.files[0], img = new Image(), sel = PW.sel;
    if (!f) return;
    img.onload = () => {
      const k = Math.min(1, 640 / Math.max(img.width, img.height)), c = Object.assign(document.createElement("canvas"), { width: img.width * k, height: img.height * k });
      c.getContext("2d").drawImage(img, 0, 0, c.width, c.height);
      const url = c.toDataURL("image/jpeg", 0.8), id = "new_image_" + Date.now();
      PW.S.images.push({ id, name: f.name.replace(/\.\w+$/, ""), url });
      if (to === "here") PW.get(sel.type, sel.id).image = url; else PW.select("image", id);
      el.value = ""; PW.actions.touch(); PW.render();
    };
    img.src = URL.createObjectURL(f);
  }

  const old = { ...PW.actions }, inE = (fn, other) => (d, e) => (PW.variant === "E" ? fn(d, e) : other?.(d, e));
  // In Write, a click on a part opens its page. On the map and the story lines it opens beside them.
  const toWrite = () => { if (U.view === "try" || U.view === "worlds") U.view = "write"; U.contents = false; };
  PW.add.persona = () => { const id = "new_persona_" + Date.now(); PW.S.personas.push({ id, name: "", description: "", personality: "" }); return id; };
  Object.assign(PW.actions, {
    open: (d) => { U.view = "write"; U.about = true; U.contents = false; PW.ui0.find = ""; PW.select(d.type, d.id); },
    about: () => { U.view = "write"; U.about = true; U.contents = false; PW.select(null); },
    first: () => { U.view = "write"; U.about = false; U.contents = false; PW.select(null); },
    toggle: (d) => (U.open[d.k] = !d.open),
    contents: () => (U.contents = !U.contents),
    view: (d) => { U.view = d.k; PW.ui.gaps = false; if (d.k === "try" && !U.way) begin(); if (PW.sel && !(d.k === "map" ? ["room", "region", "objective", "trigger"] : d.k === "lines" ? ["objective", "trigger"] : Object.keys(LISTS).concat("image")).includes(PW.sel.type)) PW.select(null); PW.ui.jump = true; },
    check: () => { U.view = "write"; old.gaps(); },
    "from-check": (d) => { PW.select(d.type, d.id); PW.ui.fromList = true; U.about = true; },
    worlds: () => { U.view = "worlds"; PW.select(null); },
    "open-world": (d) => { PW.load(PW_DATA[d.k] ? d.k : "", all()[d.k]); U.world = d.k; U.view = "write"; try { localStorage.setItem("pw-last", d.k); } catch {} },
    "drop-world": (d) => { const w = all(); if (!PW_DATA[d.k] && !confirm(`Delete “${w[d.k].world.name || "this World"}”? You cannot undo this.`)) return; delete w[d.k]; keep(w); },
    "new-world": () => {
      const S = PW.empty(); S.first = true;
      S.regions.push({ id: "first_area", name: "The first area", hidden: false });
      S.rooms.push({ id: "first_room", name: "", description: "", exits: {}, region: "first_area", pos: { g: "first", x: 0, y: 0 } });
      S.characters.push({ id: "first_character", name: "", description: "", personality: "", secrets: "", mode: "always_on", keys: [] });
      S.scenarios.push({ id: "first_scenario", name: "The beginning", text: "", start_premise: "", starting_room_id: "first_room", characters: ["first_character"], objectives: [] });
      PW.load("", S); U.world = "w" + Date.now(); U.view = "write"; try { localStorage.setItem("pw-last", U.world); } catch {}
    },
    "drop-cond": (d) => { const t = PW.get("trigger", PW.sel.id); if (d.k === "objective") { PW.S.objectives.forEach((o) => { if (o.done_by === t.key) o.done_by = ""; }); t.objective = ""; } if (d.k === "turns") t.after = 0; if (d.k === "place") { t.room_id = t.region_id = undefined; delete t.asks_place; } if (d.k === "met") { delete t.character_id; delete t.requirement; } },
    "try-from": (d) => { U.view = "try"; begin(d.type, d.id, d.room); },
    "try-room": (d) => (U.room = d.id),
    "try-turn": () => { const way = start(), say = document.getElementById("e-say"), room = U.room || PW.run(way).now.room; way.steps.push({ text: say.value.trim(), room, done: U.done }); say.value = ""; U.room = null; U.done = []; U.follow = true; },
    "try-back": () => { start().steps.pop(); U.room = null; U.done = []; },
    "try-again": () => { start().steps = []; U.room = null; U.done = []; },
    "add-start": () => { U.view = "write"; PW.select("scenario", PW.add.scenario()); },
    leave: inE(() => {}, old.leave),
    select: inE((d) => { toWrite(); U.about = true; PW.select(d.type, d.id); }, old.select),
  });
  ["add-trigger", "add-room", "add-objective", "add", "add-alone", "add-after", "add-side"].forEach((k) => { const was = PW.actions[k]; PW.actions[k] = (d) => { was(d); if (PW.variant === "E") { toWrite(); U.about = true; if (k === "add-trigger") U.view = "write"; } }; });
  if (PW.variant === "E") { let k = null; try { k = localStorage.getItem("pw-last") || "the_pk_girl"; } catch {} if (all()[k] || PW_DATA[k]) PW.actions["open-world"]({ k }); }
  let sized; addEventListener("resize", () => { clearTimeout(sized); sized = setTimeout(() => PW.variant === "E" && PW.render(), 120); });
  document.addEventListener("submit", (e) => { if (e.target.dataset?.turn != null) e.preventDefault(); });
  document.addEventListener("keydown", (e) => { if (e.target.id === "e-say" && e.key === "Enter" && !e.shiftKey) { e.preventDefault(); document.querySelector("#pw [data-act=try-turn]").click(); } });
})();

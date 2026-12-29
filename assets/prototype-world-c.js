// PROTOTYPE, throwaway. Variant C: the World as a played story. The person writes a way through, one
// turn at a time. The page shows what the World does on that turn, and new parts are added in place.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc } = PW;
  const ui = { way: "", turn: -1 };
  const wayNow = () => {
    if (!PW.S.ways.length) PW.S.ways.push({ id: "way1", name: "The expected way", about: "", start: { scenario: PW.S.scenarios[0]?.id }, steps: [] });
    return PW.S.ways.find((w) => w.id === ui.way) || PW.S.ways[0];
  };
  const scene = (key) => { const t = PW.get("trigger", key); return `<button type="button" class="pw-beat pw-${t.kind}${PW.sel?.id === key ? " sel" : ""}" data-act="select" data-type="trigger" data-id="${key}"><em>${t.kind === "event" ? "Event" : "Nudge"}</em><b>${esc(t.name || "No name yet")}</b><p>${esc((t.text || "").replace(/^\{\{user\}\}/, "The player").replace(/\{\{user\}\}/g, "the player").slice(0, 190))}${(t.text || "").length > 190 ? "…" : ""}</p></button>`; };

  function map(room, seen) {
    const at = PW.get("room", room);
    if (!at) return "";
    const rooms = PW.S.rooms.filter((r) => r.pos.g === at.pos.g && (seen.includes(r.id) || (!r.hidden && !PW.get("region", r.region)?.hidden)));
    const xs = rooms.map((r) => r.pos.x), ys = rooms.map((r) => r.pos.y), x0 = Math.min(...xs), y0 = Math.min(...ys), w = (Math.max(...xs) - x0 + 1) * 104, h = (Math.max(...ys) - y0 + 1) * 48;
    const p = (r) => [(r.pos.x - x0) * 104 + 52, (r.pos.y - y0) * 48 + 24];
    const lines = rooms.flatMap((r) => Object.values(r.exits).map((to) => rooms.find((x) => x.id === to)).filter(Boolean).map((b) => `<line x1="${p(r)[0]}" y1="${p(r)[1]}" x2="${p(b)[0]}" y2="${p(b)[1]}"/>`));
    return `<svg class="pw-mini" viewBox="0 0 ${w} ${h}" style="max-width:${w}px">${lines.join("")}${rooms.map((r) => `<g class="${r.id === room ? "here" : ""}" transform="translate(${p(r)[0] - 47},${p(r)[1] - 14})"><rect width="94" height="28" rx="5"/><text x="47" y="18">${esc(PW.roomLabel(r).slice(0, 15))}</text></g>`).join("")}</svg>`;
  }

  function briefing(way, run) {
    const t = run.turns[ui.turn];
    if (!t) return "";
    const room = PW.get("room", t.was.room), scenes = [...t.nudges];
    const block = (title, body) => (body ? `<section><h4>${title}</h4>${body}</section>` : "");
    return `<aside class="pw-editor pw-brief" data-key="turn${ui.turn}"><header><b>Turn ${ui.turn + 1}: what the narrator reads</b><button type="button" class="pw-x" data-act="turn" data-i="-1" aria-label="Close">×</button></header><div class="pw-form">${map(t.was.room, t.was.seen)}
      ${block("Room", PW.chip("room", t.was.room) + `<p>${esc(room?.description || "No description yet.")}</p>`)}
      ${block("What is going on", t.briefing.map((o) => PW.chip("objective", o.key) + `<p>${esc(PW.get("objective", o.key).direction)}</p>`).join(""))}
      ${block("Hint on this turn", scenes.map((k) => PW.chip("trigger", k)).join(""))}
      ${block("Characters", `<div class="pw-chips">${[...new Set([...PW.S.characters.filter((c) => c.mode === "always_on").map((c) => c.id), ...t.was.characters])].map((c) => PW.chip("character", c)).join("")}</div>`)}
      ${block("Lore", `<div class="pw-chips">${[...PW.S.lore.filter((l) => l.mode === "always_on").map((l) => l.key), ...t.was.lore].map((l) => PW.chip("lore", l)).join("")}</div>`)}</div></aside>`;
  }

  PW.variants.C = {
    reset() { ui.way = ""; ui.turn = -1; },
    render() {
      const S = PW.S, way = wayNow(), run = PW.run(way), all = S.ways.map((w) => [w, w === way ? run : PW.run(w)]);
      const met = new Set(all.flatMap(([, r]) => r.turns.flatMap((t) => [...t.events, ...t.nudges])));
      const never = PW.byStory(S.triggers.filter((t) => !met.has(t.key)));
      const trouble = ([w, r]) => w.steps.filter((x) => x.note).length + r.turns.filter((t) => t.quiet === 3).length;
      const nav = `<nav class="pw-rail pw-ways"><h4>Ways through</h4>${all.map((x) => { const n = trouble(x); return `<button type="button" class="pw-way${x[0] === way ? " on" : ""}" data-act="way" data-id="${x[0].id}"><b>${esc(x[0].name)}</b><span>${x[0].steps.length} turn${x[0].steps.length === 1 ? "" : "s"}${n ? ` · <em>${n} problem${n > 1 ? "s" : ""}</em>` : ""}</span></button>`; }).join("")}<button type="button" class="pw-add" data-act="new-way">+ Way through</button>
        <h4>In no way through <em>${never.length}</em></h4><div class="pw-raillist">${never.map((t) => `<button type="button" class="pw-scene" data-act="select" data-type="trigger" data-id="${t.key}">${PW.icon("trigger", t.key)}<b>${esc(t.name || "No name yet")}</b></button>`).join("") || "<p class='pw-none'>Every Event and Nudge is seen.</p>"}</div></nav>`;
      const sc = way.start.scenario && PW.get("scenario", way.start.scenario);
      const startOptions = `<option value="">Choose a start</option>${S.scenarios.map((s) => `<option value="s:${s.id}"${sc === s ? " selected" : ""}>${esc(s.name || "New Scenario")}</option>`).join("")}<optgroup label="In the middle of the story">${S.objectives.map((o) => `<option value="o:${o.key}"${way.start.objective === o.key ? " selected" : ""}>${esc(o.name || "No name yet")}</option>`).join("")}</optgroup>`;
      const before = `<article class="pw-turn pw-start"><div class="pw-num">Start</div><div class="pw-turnbody"><div class="pw-does"><select data-start aria-label="Start">${startOptions}</select>${sc ? `<button type="button" class="pw-add" data-act="select" data-type="scenario" data-id="${sc.id}">Edit this Scenario</button>` : `<button type="button" class="pw-add" data-act="start-scenario">+ Scenario</button>`}</div>${sc?.text ? `<p class="pw-opening">${esc(sc.text.split("\n")[0])}</p>` : ""}<div class="pw-chips">${run.first.current.map((o) => PW.chip("objective", o.key)).join("")}${run.first.characters.map((c) => PW.chip("character", c)).join("")}${run.first.room ? PW.chip("room", run.first.room) : ""}</div>${!run.first.current.length && sc ? `<p class="pw-warn">No Objective is current, so no Event can wait for one. <button type="button" class="pw-add" data-act="first-objective">+ First Objective</button></p>` : ""}</div></article>`;
      const turns = run.turns.map((t, i) => {
        const judged = [...new Set([...t.briefing.map((o) => o.key), ...t.step.done])].filter((k) => PW.get("objective", k));
        const at = t.current[0];
        return `<article class="pw-turn${i === ui.turn ? " on" : ""}${t.quiet >= 3 ? " quiet" : ""}"><button type="button" class="pw-num" data-act="turn" data-i="${i}" title="What the narrator reads on this turn">${i + 1}</button><div class="pw-turnbody">
          <div class="pw-does"><input type="text" data-step="${i}" data-f="text" id="s-${way.id}-${i}" value="${esc(t.step.text)}" placeholder="What does the player do?"><select data-step="${i}" data-f="room" aria-label="Where the player is now">${PW.placeOptions(t.step.room, "Where?", false)}</select><button type="button" class="pw-x" data-act="drop-turn" data-i="${i}" aria-label="Remove turn ${i + 1}">×</button></div>
          ${t.nudges.map(scene).join("")}${t.events.map(scene).join("")}
          <div class="pw-ends">${judged.map((k) => { const o = PW.get("objective", k), e = PW.endsBy(o), n = t.briefing.find((b) => b.key === k)?.n ?? 0, ended = t.ended.includes(k); return e === "ai" ? `<label class="pw-check${ended ? " done" : ""}"><input type="checkbox" data-step="${i}" data-f="done" data-k="${k}"${t.step.done.includes(k) ? " checked" : ""}> ${esc(o.name)} ${ended ? "ends here" : `<span>turn ${n + 1}</span>`}</label>` : `<span class="pw-check${ended ? " done" : ""}">${esc(o.name)} ${ended ? "ends here" : `<span>turn ${n + 1}</span>`}</span>`; }).join("")}</div>
          ${t.started.length || t.news.lore.length || t.news.characters.length ? `<div class="pw-chips pw-newnow"><span>New:</span>${t.started.map((k) => PW.chip("objective", k)).join("")}${t.news.characters.map((k) => PW.chip("character", k)).join("")}${t.news.lore.map((k) => PW.chip("lore", k)).join("")}</div>` : ""}
          ${t.step.note ? `<p class="pw-warn">${esc(t.step.note)}</p>` : ""}${t.quiet === 3 ? `<p class="pw-warn">Three turns without anything from the World. The player is stuck here.</p>` : ""}
          <div class="pw-inline"><button type="button" class="pw-add" data-act="add-trigger" data-kind="event" data-objective="${at?.key || ""}" data-after="${at?.n || 0}" data-room="${t.room}">+ Event here</button><button type="button" class="pw-add" data-act="add-trigger" data-kind="nudge" data-objective="${at?.key || ""}" data-after="${at?.n || 0}">+ Nudge here</button><button type="button" class="pw-add" data-act="add-objective">+ Objective</button></div></div></article>`;
      }).join("");
      const needs = [["World", S.world.name, `data-act="select" data-type="world" data-id="${S.world.id}"`], ["Room", S.rooms.length, `data-act="add-room"`], ["Character", S.characters.length, `data-act="add" data-type="character"`], ["Lore", S.lore.length, `data-act="add" data-type="lore"`]];
      const kit = `<div class="pw-kit">${needs.map(([n, v, a]) => `<button type="button" class="pw-add" ${a}>${n === "World" ? (v ? "The World" : "Name the World") : `+ ${n}${v ? ` <i>${v}</i>` : ""}`}</button>`).join("")}</div>`;
      return `${nav}<div class="pw-script"><div class="pw-page">${kit}<input type="text" class="pw-wayname" data-way="name" id="w-${way.id}" value="${esc(way.name)}" aria-label="Name of this way"><input type="text" class="pw-wayabout" data-way="about" id="wa-${way.id}" value="${esc(way.about)}" placeholder="Who plays like this?" aria-label="About this way">${before}${turns}<button type="button" class="pw-nextturn" data-act="${S.rooms.length ? "next-turn" : "add-room"}">${S.rooms.length ? "+ Next turn" : "+ The first Room"}</button></div></div>${PW.sel || PW.ui.gaps ? PW.editor() : briefing(way, run)}`;
    },
    change(el) {
      const way = wayNow(), d = el.dataset;
      if (d.step != null) {
        const s = way.steps[d.step];
        if (d.f === "done") s.done = el.checked ? [...s.done, d.k] : s.done.filter((k) => k !== d.k);
        else if (d.f !== "room" || el.value) s[d.f] = el.value;
        return true;
      }
      if (d.way) { way[d.way] = el.value; return true; }
      if (el.hasAttribute("data-start")) { const [k, v] = [el.value.slice(0, 1), el.value.slice(2)]; way.start = k === "s" ? { scenario: v } : { objective: v, room: way.steps[0]?.room || PW.S.rooms[0]?.id }; return true; }
      return false;
    },
  };
  Object.assign(PW.actions, {
    way: (d) => { ui.way = d.id; ui.turn = -1; PW.select(null); document.querySelector(".pw-script").scrollTop = 0; },
    turn: (d) => { ui.turn = +d.i; PW.select(null); },
    "drop-turn": (d) => wayNow().steps.splice(+d.i, 1),
    "next-turn": () => { const w = wayNow(), last = w.steps.at(-1)?.room || PW.run(w).first.room || PW.S.rooms[0].id; w.steps.push({ room: last, text: "", done: [] }); },
    "new-way": () => { const id = "way" + Date.now(); PW.S.ways.push({ id, name: "", about: "", start: { scenario: PW.S.scenarios[0]?.id }, steps: [] }); ui.way = id; ui.turn = -1; PW.select(null); },
    "start-scenario": () => { const id = PW.add.scenario(); wayNow().start = { scenario: id }; PW.select("scenario", id); },
    "first-objective": () => { const k = PW.add.objective(), s = PW.get("scenario", wayNow().start.scenario); if (s && !s.objectives.includes(k)) s.objectives.push(k); PW.select("objective", k); },
  });
})();

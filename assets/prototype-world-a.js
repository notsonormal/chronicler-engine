// PROTOTYPE, throwaway. Variant A: the whole World as one board. A column per Objective, a row per
// kind of thing. A click on anything draws its connections.
(() => {
  const PW = window.PW;
  if (!PW) return;
  const { esc } = PW;
  const card = (type, id, body = "", cls = "") => `<button type="button" class="pw-card pw-c-${type} ${cls}${state(type, id)}" data-node="${type}:${esc(id)}" data-act="select" data-type="${type}" data-id="${esc(id)}">${PW.icon(type, id)}<b>${esc(PW.nameOf(type, id))}</b>${body}</button>`;
  let lit = null;
  const state = (type, id) => {
    if (!lit) return "";
    const k = type + ":" + id;
    return k === lit.self ? " sel" : lit.near.has(k) ? " near" : " dim";
  };
  const plus = (label, attrs) => `<button type="button" class="pw-plus" ${attrs}>+ ${label}</button>`;
  const ROWS = ["Objective", "Place", "Events", "Nudges", "If stuck", "Lore", "Characters"];

  function columns() {
    const S = PW.S, cols = [];
    const loose = S.triggers.filter((t) => !t.objective);
    const scenes = (list, kind) => list.filter((t) => t.kind === kind).sort((a, b) => (a.after || 0) - (b.after || 0)).map((t) => card("trigger", t.key, `<span>${esc(PW.whenText(t))}</span>`, "pw-" + kind)).join("");
    cols.push({ head: "Always", cells: [card("world", S.world.id, "<span>Story frame and style</span>"), "", scenes(loose, "event"), scenes(loose, "nudge"), "",
      S.lore.filter((l) => l.mode === "always_on").map((l) => card("lore", l.key)).join("") + plus("Lore", `data-act="add" data-type="lore"`),
      S.characters.filter((c) => c.mode === "always_on").map((c) => card("character", c.id)).join("") + plus("Character", `data-act="add" data-type="character"`)] });
    const scenarioAt = (s) => card("scenario", s.id);
    cols.push({ head: "Start", cells: [S.scenarios.map(scenarioAt).join("") + plus("Scenario", `data-act="add" data-type="scenario"`),
      "", "", "", "", "",
      [...new Set(S.scenarios.flatMap((s) => s.characters))].map((c) => card("character", c)).join("")] });
    S.objectives.forEach((o) => {
      const mine = PW.scenesOf(o.key), pulls = PW.pulls(o);
      const places = [...new Set([o.place, o.done_room, ...o.shows, ...mine.map((t) => t.room_id || t.region_id)].filter(Boolean))];
      const people = [...new Set(mine.flatMap((t) => [...t.loads.characters, t.character_id]).filter(Boolean))];
      const add = (kind) => plus(kind === "event" ? "Event" : "Nudge", `data-act="add-trigger" data-kind="${kind}" data-objective="${o.key}"`);
      const ends = { event: "Ends by an Event", room: "Ends in a place", ai: "The AI decides the end" }[PW.endsBy(o)];
      const pair = S.objectives.find((p) => p !== o && p.needs.length && p.needs.join() === o.needs.join());
      cols.push({ head: o.chapter, key: o.key, cells: [
        card("objective", o.key, `<span class="pw-ends-${PW.endsBy(o)}">${ends}</span>${pair ? `<span>Together with ${esc(pair.name)}</span>` : ""}`),
        places.map((p) => card(PW.placeType(p), p, p === o.place ? "<span class='pw-arrowed'>Arrow leads here</span>" : "")).join(""),
        scenes(mine, "event") + add("event"), scenes(mine, "nudge") + add("nudge"),
        pulls.length ? `<p class="pw-pull">${pulls.map(esc).join("<br>")}</p>` : `<p class="pw-pull none">Nothing helps</p>`,
        o.material.concat(mine.flatMap((t) => t.loads.lore)).map((l) => card("lore", l)).join(""),
        people.map((c) => card("character", c)).join("")] });
    });
    const used = new Set(cols.flatMap((c) => [...c.cells.join("").matchAll(/data-node="([^"]+)"/g)].map((m) => m[1])));
    const spare = (type, list, key) => list.filter((x) => !used.has(type + ":" + x[key])).map((x) => card(type, x[key])).join("");
    const usedRegion = (r) => used.has("region:" + r.id) || S.rooms.some((x) => x.region === r.id && used.has("room:" + x.id));
    cols.push({ head: "Not in the story yet", spare: true, cells: ["", S.regions.filter((r) => !usedRegion(r)).map((r) => card("region", r.id)).join("") + plus("Region", `data-act="add" data-type="region"`), "", "", "", spare("lore", S.lore, "key"), spare("character", S.characters, "id")] });
    return cols;
  }

  PW.variants.A = {
    render() {
      const s = PW.sel;
      lit = s && PW.get(s.type, s.id) ? { self: `${s.type}:${s.id}`, near: new Set(PW.links(s.type, s.id).map(([t, i]) => `${t}:${i}`)) } : null;
      const cols = columns(), steps = PW.S;
      const guide = PW.blank ? `<ol class="pw-guide">${[["Name the World", steps.world.name, `data-act="select" data-type="world" data-id="new_world"`], ["Add a Room", steps.rooms.length, `data-act="add-room"`], ["Add a Character", steps.characters.length, `data-act="add" data-type="character"`], ["Add the first Objective", steps.objectives.length, `data-act="add-objective"`], ["Add an Event to it", steps.triggers.length, `data-act="add-trigger" data-kind="event" data-objective="${steps.objectives[0]?.key || ""}"`], ["Choose where it starts", steps.scenarios.length, `data-act="add" data-type="scenario"`]].map(([t, done, a]) => `<li class="${done ? "done" : ""}"><button type="button" ${a}>${t}</button></li>`).join("")}</ol>` : "";
      let last = "";
      const heads = cols.map((c, i) => { const h = c.head === last ? "" : c.head; last = c.head; return `<div class="pw-colhead${h ? " new" : ""}" style="grid-column:${i + 2};grid-row:1">${esc(h)}</div>`; }).join("");
      const labels = ROWS.map((r, i) => `<div class="pw-rowhead" style="grid-column:1;grid-row:${i + 2}">${r}</div>`).join("");
      const cells = cols.map((c, i) => c.cells.map((html, j) => `<div class="pw-cell r${j}${c.spare ? " spare" : ""}" style="grid-column:${i + 2};grid-row:${j + 2}">${html}</div>`).join("")).join("");
      return `<div class="pw-boardwrap">${guide}<div class="pw-board"><div class="pw-grid" style="grid-template-columns:96px repeat(${cols.length}, 176px)"><div class="pw-corner"></div>${heads}${labels}${cells}<button type="button" class="pw-nextcol" style="grid-column:${cols.length + 1};grid-row:2" data-act="add-objective">+ Objective</button></div><svg class="pw-lines" id="pw-lines"></svg></div></div>${PW.editor()}`;
    },
    after(root, opened) {
      const board = root.querySelector(".pw-board"), svg = root.querySelector("#pw-lines"), grid = root.querySelector(".pw-grid");
      svg.innerHTML = "";
      svg.setAttribute("width", grid.scrollWidth); svg.setAttribute("height", grid.scrollHeight);
      const selves = [...grid.querySelectorAll(".pw-card.sel")];
      if (!selves.length) return;
      const base = grid.getBoundingClientRect(), box = (el) => { const r = el.getBoundingClientRect(); return { l: r.left - base.left, r: r.right - base.left, t: r.top - base.top, b: r.bottom - base.top, x: (r.left + r.right) / 2 - base.left, y: (r.top + r.bottom) / 2 - base.top }; };
      const near = [...grid.querySelectorAll(".pw-card.near")].map(box);
      svg.innerHTML = near.map((n) => {
        const from = selves.map(box).sort((a, b) => Math.hypot(a.x - n.x, a.y - n.y) - Math.hypot(b.x - n.x, b.y - n.y))[0];
        const same = Math.abs(from.x - n.x) < 60;
        // Within one column, the line runs in the gutter on the left, so that it covers no card.
        if (same) return `<path d="M${from.l} ${from.y} C ${from.l - 16} ${from.y}, ${from.l - 16} ${n.y}, ${n.l} ${n.y}"/>`;
        const right = n.x > from.x, x1 = right ? from.r : from.l, x2 = right ? n.l : n.r, mid = (x1 + x2) / 2;
        return `<path d="M${x1} ${from.y} C ${mid} ${from.y}, ${mid} ${n.y}, ${x2} ${n.y}"/>`;
      }).join("");
      if (opened) {
        const b = box(selves[0]), room = board.clientWidth;
        if (b.r > board.scrollLeft + room - 20 || b.l < board.scrollLeft + 110) board.scrollLeft = b.l - room / 2 + 90;
        if (b.b > board.scrollTop + board.clientHeight - 20 || b.t < board.scrollTop + 40) board.scrollTop = b.t - board.clientHeight / 2;
      }
    },
  };
})();

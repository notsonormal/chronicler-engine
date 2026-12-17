// Variant C — Gallery.
// Worlds tab with sub-tabs "Worlds | Personas" (Personas = free Personas). A World's page shows
// Characters and World Personas as a portrait-card grid with a "..." menu, and Triggers as a numbered
// ordered list that reads like sentences. The editor dialog has two columns: portraits left, fields right.
(function () {
  const P = window.Proto;
  const { esc, icon, badge } = P;
  const V = (P.variants.C = {});
  let bound = false;

  const oneLine = (t) => esc(String(t || "").replace(/\{\{user\}\}/g, "the player").split("\n")[0]);

  // ---------- gallery cards ----------
  const card = (kind, c) => {
    const key = kind === "character" ? c.id : c.key;
    return `
    <li class="c-card" data-menu-host>
      <div class="c-img">
        ${P.thumb(c, "l")}
        <button class="c-more" data-act="menu" aria-haspopup="menu" aria-expanded="false" aria-label="Actions for ${esc(c.name)}" title="Actions">${icon("ellipsis")}</button>
        <div class="c-menu" role="menu" hidden>
          <button role="menuitem" data-open="${kind}:${esc(key)}">${icon("pencil")} Edit</button>
          <button role="menuitem" data-open="copy:${kind}:${esc(key)}">${icon("copy")} Copy\u2026</button>
          <button role="menuitem" class="c-danger" data-open="delete:${kind}:${esc(key)}">${icon("trash")} Delete</button>
        </div>
      </div>
      <div class="c-card-text">
        <strong>${esc(c.name)}</strong> ${c.prototype ? badge() : ""}
        <span class="c-line">${oneLine(c.description)}</span>
      </div>
    </li>`;
  };
  const newTile = (spec, label) => `<li class="c-new"><button data-open="${spec}">${icon("plus")}<span>${label}</span></button></li>`;
  const grid = (kind, cards, newSpec, newLabel) => `<ul class="c-grid">${cards.map((c) => card(kind, c)).join("")}${newTile(newSpec, newLabel)}</ul>`;

  const subtabs = (on) => `
    <div class="settings-subtabs" role="tablist" aria-label="Worlds sections">
      <button class="settings-subtab" role="tab" aria-selected="${on === "worlds"}" data-view="worlds">Worlds</button>
      <button class="settings-subtab" role="tab" aria-selected="${on === "free"}" data-view="free">Personas</button>
    </div>`;

  V.render = (root) => {
    const c = P.ctx;
    const w = c.view === "world" && P.world(c.world);
    let body;
    if (c.view === "free") body = subtabs("free") + freePanel();
    else if (w) body = subtabs("worlds") + worldPage(w);
    else body = subtabs("worlds") + worldList();
    root.innerHTML = `<div class="worlds-panel c-panel">${body}</div>`;
  };

  function worldList() {
    return `
    <button class="btn-primary btn-new-world" data-open="new:world">Create New World</button>
    <ul class="worlds-list">
      ${P.data.worlds
        .map(
          (w) => `
      <li class="world-item" id="world-${esc(w.key)}">
        <div class="world-item-head">
          <strong>${esc(w.name)}</strong> <em>(${P.count(w.games.length, "game")})</em> ${w.games_prototype ? badge() : ""}
          <button class="btn-cyan" data-view="world:${esc(w.key)}">Open</button>
          <button class="btn-cyan" data-open="world:${esc(w.key)}">Edit</button>
          <button class="btn-danger" data-open="delete:world:${esc(w.key)}">Delete</button>
        </div>
        ${esc(w.description.slice(0, 160))}\u2026
        <div class="c-strip">${w.characters.slice(0, 8).map((x) => P.thumb(x, "s")).join("")}<span class="muted">${P.count(w.characters.length, "Character")} \u00b7 ${P.count(w.personas.length, "World Persona")} \u00b7 ${P.count(w.triggers.length, "Trigger")}</span></div>
      </li>`,
        )
        .join("")}
    </ul>`;
  }

  function freePanel() {
    const free = P.data.free_personas;
    return `
    <div class="c-head">
      <div><h2>Free Personas</h2><p class="muted">A free Persona belongs to no World and can play in any World. Copy it into a World to make it a World Persona.</p></div>
    </div>
    ${grid("persona", free, "new:free-persona", "New Persona")}`;
  }

  function worldPage(w) {
    return `
    <button class="link-btn c-back" data-view="worlds">${icon("chevron-left")} Worlds</button>
    <header class="world-item c-summary">
      <div class="world-item-head">
        <strong class="c-title">${esc(w.name)}</strong> <em>(${P.count(w.games.length, "game")})</em> ${w.games_prototype ? badge() : ""}
        <button class="btn-cyan" data-open="world:${esc(w.key)}">Edit World</button>
      </div>
      ${esc(w.description.slice(0, 220))}\u2026
      <span class="muted">${P.count(w.rooms.length, "Room")}</span>
    </header>
    <section class="c-section"><h3>Characters <span class="muted">${w.characters.length}</span></h3>${grid("character", w.characters, "new:character", "New Character")}</section>
    <section class="c-section"><h3>World Personas <span class="muted">${w.personas.length}</span></h3>
      <p class="form-field-hint">A World Persona belongs to this World and ships with it.</p>
      ${grid("persona", w.personas, "new:persona", "New Persona")}</section>
    <section class="c-section"><div class="c-section-head"><h3>Triggers <span class="muted">${w.triggers.length}</span></h3>
      <button class="btn-cyan" data-open="new:trigger">${icon("plus")} New Trigger</button></div>
      <p class="form-field-hint">Read top to bottom: the first matching Trigger fires. Drag the handle, or use the arrows, to change the order.</p>
      <ol class="c-trigs" data-world="${esc(w.key)}">${w.triggers.map((t, i) => trig(w, t, i)).join("")}</ol></section>`;
  }

  function trig(w, t, i) {
    const flags = P.triggerFlags(w, t);
    return `
    <li class="c-trig ${flags.length ? "is-flagged" : ""}" draggable="true" data-key="${esc(t.key)}">
      <span class="c-grip" title="Drag to reorder" aria-hidden="true">${icon("grip")}</span>
      <span class="c-num">${i + 1}.</span>
      <div class="c-trig-main">
        <span class="c-sentence">${P.triggerSentence(w, t)}</span> ${t.prototype ? badge() : ""}
        ${flags.map((f) => `<span class="flag-chip">${icon("triangle-alert")} ${f}</span>`).join("")}
      </div>
      <span class="c-trig-actions">
        <button class="icon-btn" data-move="up" data-world="${esc(w.key)}" data-key="${esc(t.key)}" ${i === 0 ? "disabled" : ""} aria-label="Move up">${icon("chevron-up")}</button>
        <button class="icon-btn" data-move="down" data-world="${esc(w.key)}" data-key="${esc(t.key)}" ${i === w.triggers.length - 1 ? "disabled" : ""} aria-label="Move down">${icon("chevron-down")}</button>
        <button class="btn-cyan" data-open="trigger:${esc(t.key)}">Edit</button>
        <button class="btn-danger" data-open="delete:trigger:${esc(t.key)}">Delete</button>
      </span>
    </li>`;
  }

  // ---------- menu and drag ----------
  const closeMenus = () =>
    document.querySelectorAll("#app.v-C .c-menu:not([hidden])").forEach((m) => {
      m.hidden = true;
      m.parentElement.querySelector(".c-more").setAttribute("aria-expanded", "false");
    });

  V.onAct = (act, el, e) => {
    if (act !== "menu") return;
    const menu = el.parentElement.querySelector(".c-menu");
    const wasOpen = !menu.hidden;
    closeMenus();
    menu.hidden = wasOpen;
    el.setAttribute("aria-expanded", String(!wasOpen));
    e.stopPropagation();
  };

  V.mount = () => {
    if (bound) return;
    bound = true;
    document.addEventListener("click", (e) => !e.target.closest(".c-more") && closeMenus());
    document.addEventListener("keydown", (e) => e.key === "Escape" && closeMenus());
    let dragKey = null;
    document.addEventListener("dragstart", (e) => {
      const li = e.target.closest?.("#app.v-C .c-trig");
      if (!li) return;
      dragKey = li.dataset.key;
      e.dataTransfer.effectAllowed = "move";
      e.dataTransfer.setData("text/plain", dragKey);
      li.classList.add("is-dragging");
    });
    document.addEventListener("dragover", (e) => {
      const li = e.target.closest?.("#app.v-C .c-trig");
      if (!li || !dragKey) return;
      e.preventDefault();
      document.querySelectorAll(".c-trig.is-over").forEach((x) => x.classList.remove("is-over"));
      li.classList.add("is-over");
    });
    document.addEventListener("dragend", () => {
      dragKey = null;
      document.querySelectorAll(".c-trig.is-dragging, .c-trig.is-over").forEach((x) => x.classList.remove("is-dragging", "is-over"));
    });
    document.addEventListener("drop", (e) => {
      const li = e.target.closest?.("#app.v-C .c-trig");
      if (!li || !dragKey) return;
      e.preventDefault();
      const list = P.world(P.ctx.world).triggers;
      const from = list.findIndex((t) => t.key === dragKey);
      const to = list.findIndex((t) => t.key === li.dataset.key);
      if (from >= 0 && to >= 0 && from !== to) list.splice(to, 0, list.splice(from, 1)[0]);
      dragKey = null;
      P.refresh();
    });
  };

  // ---------- editors: two columns ----------
  const blank = (kind) => ({
    name: "", description: "", personality: "", scenario: "", example_dialogue: "", secrets: "",
    profile_image: "", headshot_image: "", inventory: [], ...(kind === "character" ? { id: "", relationships: [] } : { key: "" }),
  });
  const portraitCol = (c) => `
    <div class="c-edit-left">
      ${P.w.slot("profile_image", "Profile picture", c.profile_image, { cls: "slot-profile" })}
      ${P.w.slot("headshot_image", "Headshot", c.headshot_image, { cls: "slot-headshot" })}
      ${P.w.portraitHint()}
    </div>`;

  V.editCharacter = (wk, id, spec) => {
    const world = P.world(wk);
    const isNew = !id;
    const c = isNew ? blank("character") : P.character(wk, id);
    const inner = `
      <div class="c-edit">
        ${portraitCol(c)}
        <div class="c-edit-right">
          ${P.w.cardText(c, { isNew, kind: "character" })}
          <section class="c-sub"><h3>Relationships</h3>
            <p class="form-field-hint">What this Character knows of each other Character in ${esc(world.name)}. A missing Character is kept and flagged.</p>
            ${P.w.relRows(world, c)}</section>
          <section class="c-sub"><h3>Inventory</h3>${P.w.invRows(c)}</section>
          <section class="c-sub"><h3>Triggers naming ${esc(c.name || "this Character")}</h3>${P.w.triggerLinks(world, c, isNew)}</section>
        </div>
      </div>`;
    P.dialog.open(
      P.w.formShell(isNew ? "New Character" : `Edit Character \u2014 ${esc(c.name)}`, inner, {
        cls: "c-wide",
        lead: `<p class="place-line">${P.w.placeLine("character", wk)}</p>`,
        submit: isNew ? "Create Character" : "Save",
      }),
      spec,
    );
  };

  V.editPersona = (wk, key, spec) => {
    const isNew = !key;
    const c = isNew ? blank("persona") : P.persona(key).card;
    const inner = `
      <div class="c-edit">
        ${portraitCol(c)}
        <div class="c-edit-right">
          ${P.w.cardText(c, { isNew, kind: "persona" })}
          <section class="c-sub"><h3>Inventory</h3>${P.w.invRows(c)}</section>
        </div>
      </div>`;
    P.dialog.open(
      P.w.formShell(isNew ? "New Persona" : `Edit Persona \u2014 ${esc(c.name)}`, inner, {
        cls: "c-wide",
        lead: `<p class="place-line">${P.w.placeLine("persona", wk)}${c.prototype ? " " + badge() : ""}</p>`,
        submit: isNew ? "Create Persona" : "Save",
      }),
      spec,
    );
  };
})();

// Variant A — Stacked sections.
// Worlds tab: a list of Worlds and a "Free Personas" block. A World opens as a page of stacked
// sections (Characters, World Personas, Triggers) made of short rows. The Character editor is one
// long form of fieldsets.
(function () {
  const P = window.Proto;
  const { esc, icon, badge } = P;
  const V = (P.variants.A = {});

  const oneLine = (t) => esc(String(t || "").replace(/\{\{user\}\}/g, "the player").split("\n")[0]);
  const gamesNote = (w) => `<em>(${P.count(w.games.length, "game")})</em> ${w.games_prototype ? badge() : ""}`;

  const cardRow = (kind, card, key) => `
    <li class="a-row">
      ${P.thumb(card, "s")}
      <div class="a-row-main">
        <strong>${esc(card.name)}</strong> ${card.prototype ? badge() : ""}
        <span class="a-row-line">${oneLine(card.description)}</span>
      </div>
      <div class="a-row-actions">
        <button class="btn-cyan" data-open="${kind}:${esc(key)}">Edit</button>
        <button class="btn-cyan" data-open="copy:${kind}:${esc(key)}">Copy\u2026</button>
        <button class="btn-danger" data-open="delete:${kind}:${esc(key)}">Delete</button>
      </div>
    </li>`;

  const triggerRow = (w, t, i, n) => {
    const flags = P.triggerFlags(w, t);
    return `
    <li class="a-row a-trigger ${flags.length ? "is-flagged" : ""}">
      <div class="a-order">
        <button class="icon-btn" data-move="up" data-key="${esc(t.key)}" ${i === 0 ? "disabled" : ""} aria-label="Move up" title="Move up">${icon("chevron-up")}</button>
        <button class="icon-btn" data-move="down" data-key="${esc(t.key)}" ${i === n - 1 ? "disabled" : ""} aria-label="Move down" title="Move down">${icon("chevron-down")}</button>
      </div>
      <span class="a-num">${i + 1}</span>
      <div class="a-row-main">
        <strong>${esc(t.narration.name)}</strong> ${t.prototype ? badge() : ""}
        ${flags.map((f) => `<span class="flag-chip">${icon("triangle-alert")} ${f}</span>`).join("")}
        <span class="a-row-line a-sentence">${P.triggerSentence(w, t)}</span>
      </div>
      <div class="a-row-actions">
        <button class="btn-cyan" data-open="trigger:${esc(t.key)}">Edit</button>
        <button class="btn-danger" data-open="delete:trigger:${esc(t.key)}">Delete</button>
      </div>
    </li>`;
  };

  const section = (title, count, newSpec, newLabel, inner, hint) => `
    <section class="a-section">
      <div class="a-section-head">
        <h3>${title} <span class="a-count">${count}</span></h3>
        <button class="btn-cyan" data-open="${newSpec}">${icon("plus")} ${newLabel}</button>
      </div>
      ${hint ? `<p class="form-field-hint">${hint}</p>` : ""}
      ${inner}
    </section>`;

  V.render = (root) => {
    const c = P.ctx;
    if (c.view === "world" && P.world(c.world)) root.innerHTML = worldPage(P.world(c.world));
    else if (c.view === "free") root.innerHTML = freePage();
    else root.innerHTML = listPage();
  };

  function listPage() {
    const free = P.data.free_personas;
    return `
    <div class="worlds-panel">
      <button class="btn-primary btn-new-world" data-open="new:world">Create New World</button>
      <ul class="worlds-list">
        ${P.data.worlds
          .map(
            (w) => `
        <li class="world-item" id="world-${esc(w.key)}">
          <div class="world-item-head">
            <strong>${esc(w.name)}</strong> ${gamesNote(w)}
            <button class="btn-cyan" data-view="world:${esc(w.key)}">Open</button>
            <button class="btn-cyan" data-open="world:${esc(w.key)}">Edit</button>
            <button class="btn-danger" data-open="delete:world:${esc(w.key)}">Delete</button>
          </div>
          ${esc(w.description.slice(0, 160))}\u2026
          <span class="a-facts">${P.count(w.characters.length, "Character")} \u00b7 ${P.count(w.personas.length, "World Persona")} \u00b7 ${P.count(w.triggers.length, "Trigger")}</span>
        </li>`,
          )
          .join("")}
        <li class="world-item a-free-block" id="free-personas">
          <div class="world-item-head">
            <strong>Free Personas</strong> <em>(${P.count(free.length, "Persona")}, no World)</em> ${free.some((p) => p.prototype) ? badge() : ""}
            <button class="btn-cyan" data-view="free">Open</button>
            <button class="btn-cyan" data-open="new:free-persona">New Persona</button>
          </div>
          Personas that belong to no World and can play in any World. <div class="a-chips">${free.map((p) => `<span class="a-chip">${esc(p.name)}</span>`).join("")}</div>
        </li>
      </ul>
    </div>`;
  }

  function crumbs(last) {
    return `<nav class="a-crumbs" aria-label="Breadcrumb"><button class="link-btn" data-view="worlds">Worlds</button><span aria-hidden="true">\u203a</span><span>${esc(last)}</span></nav>`;
  }

  function worldPage(w) {
    return `
    <div class="worlds-panel a-page">
      ${crumbs(w.name)}
      <header class="world-item a-summary">
        <div class="world-item-head">
          <strong class="a-title">${esc(w.name)}</strong> ${gamesNote(w)}
          <button class="btn-cyan" data-open="world:${esc(w.key)}">Edit World</button>
        </div>
        <p>${esc(w.description.slice(0, 240))}\u2026</p>
        <span class="a-facts">${P.count(w.rooms.length, "Room")} \u00b7 ${P.count(w.characters.length, "Character")} \u00b7 ${P.count(w.personas.length, "World Persona")} \u00b7 ${P.count(w.triggers.length, "Trigger")}</span>
      </header>
      ${section("Characters", w.characters.length, "new:character", "New Character", `<ul class="a-rows">${w.characters.map((x) => cardRow("character", x, x.id)).join("")}</ul>`)}
      ${section(
        "World Personas",
        w.personas.length,
        "new:persona",
        "New Persona",
        w.personas.length
          ? `<ul class="a-rows">${w.personas.map((x) => cardRow("persona", x, x.key)).join("")}</ul>`
          : `<p class="muted a-empty">No World Persona yet. A new Game also offers the free Personas.</p>`,
        "A World Persona belongs to this World and ships with it.",
      )}
      ${section(
        "Triggers",
        w.triggers.length,
        "new:trigger",
        "New Trigger",
        w.triggers.length
          ? `<ul class="a-rows">${w.triggers.map((t, i) => triggerRow(w, t, i, w.triggers.length)).join("")}</ul>`
          : `<p class="muted a-empty">No Triggers.</p>`,
        "The first matching Trigger in this order fires. Move a Trigger to change its place.",
      )}
    </div>`;
  }

  function freePage() {
    const free = P.data.free_personas;
    return `
    <div class="worlds-panel a-page">
      ${crumbs("Free Personas")}
      <header class="world-item a-summary">
        <div class="world-item-head"><strong class="a-title">Free Personas</strong> <em>(${P.count(free.length, "Persona")})</em></div>
        <p>A free Persona belongs to no World and can play in any World. Copy one into a World to make it a World Persona.</p>
      </header>
      ${section("Free Personas", free.length, "new:free-persona", "New Persona", `<ul class="a-rows">${free.map((x) => cardRow("persona", x, x.key)).join("")}</ul>`)}
    </div>`;
  }

  // ---------- editors ----------
  const blank = (kind) => ({
    name: "", description: "", personality: "", scenario: "", example_dialogue: "", secrets: "",
    profile_image: "", headshot_image: "", inventory: [], ...(kind === "character" ? { id: "", relationships: [] } : { key: "" }),
  });

  const portraitFieldset = (card) => `
    <fieldset>
      <legend>Portrait</legend>
      <div class="a-slots">
        ${P.w.slot("headshot_image", "Headshot", card.headshot_image)}
        ${P.w.slot("profile_image", "Profile picture", card.profile_image)}
      </div>
      ${P.w.portraitHint()}
    </fieldset>`;

  V.editCharacter = (wk, id, spec) => {
    const world = P.world(wk);
    const isNew = !id;
    const card = isNew ? blank("character") : P.character(wk, id);
    const inner = `
      ${portraitFieldset(card)}
      <fieldset><legend>Card text</legend>${P.w.cardText(card, { isNew, kind: "character" })}</fieldset>
      <fieldset>
        <legend>Relationships</legend>
        <p class="form-field-hint">What this Character knows of each other Character in ${esc(world.name)}. A relationship that names a missing Character is kept and flagged.</p>
        ${P.w.relRows(world, card)}
      </fieldset>
      <fieldset><legend>Inventory</legend>${P.w.invRows(card)}</fieldset>
      <fieldset><legend>Triggers naming ${esc(card.name || "this Character")}</legend>${P.w.triggerLinks(world, card, isNew)}</fieldset>`;
    P.dialog.open(
      P.w.formShell(isNew ? "New Character" : `Edit Character \u2014 ${esc(card.name)}`, inner, {
        lead: `<p class="place-line">${P.w.placeLine("character", wk)}</p>`,
        submit: isNew ? "Create Character" : "Save",
      }),
      spec,
    );
  };

  V.editPersona = (wk, key, spec) => {
    const isNew = !key;
    const card = isNew ? blank("persona") : P.persona(key).card;
    const inner = `
      ${portraitFieldset(card)}
      <fieldset><legend>Card text</legend>${P.w.cardText(card, { isNew, kind: "persona" })}</fieldset>
      <fieldset><legend>Inventory</legend>${P.w.invRows(card)}</fieldset>`;
    P.dialog.open(
      P.w.formShell(isNew ? "New Persona" : `Edit Persona \u2014 ${esc(card.name)}`, inner, {
        lead: `<p class="place-line">${P.w.placeLine("persona", wk)}${card.prototype ? " " + badge() : ""}</p>`,
        submit: isNew ? "Create Persona" : "Save",
      }),
      spec,
    );
  };
})();

// Variant B — Master-detail.
// Worlds tab: a rail tree on the left (each World expands into Characters, World Personas and Triggers;
// a separate "Free Personas" node) and a read-only preview on the right with Edit / Copy / Delete in the
// pane header. The editor dialog is tabbed.
(function () {
  const P = window.Proto;
  const { esc, icon, badge } = P;
  const V = (P.variants.B = {});

  const oneLine = (t) => esc(String(t || "").replace(/\{\{user\}\}/g, "the player").split("\n")[0]);
  const curWorld = () => (P.ctx.view === "world" ? P.ctx.world : P.ctx.view === "free" ? null : P.data.worlds[0].key);
  const isOpen = (key) => P.ctx.expanded[key] ?? (key === "free" ? P.ctx.view === "free" : key === curWorld());
  const view = (wk) => (wk ? `world:${wk}` : "free");

  // ---------- rail ----------
  function leaf(wk, sel, inner, flagged) {
    const on = (P.ctx.sel || "") === sel && curWorld() === wk;
    return `<li><button class="b-leaf ${on ? "is-sel" : ""}" data-view="${view(wk)}" data-sel="${esc(sel)}" ${on ? 'aria-current="true"' : ""}>${inner}${
      flagged ? `<span class="b-flag" title="Never fires">${icon("triangle-alert")}</span>` : ""
    }</button></li>`;
  }
  function group(w, sel, label, count, leaves) {
    const on = P.ctx.sel === sel && curWorld() === w.key;
    return `<li class="b-group"><button class="b-gl ${on ? "is-sel" : ""}" data-view="world:${esc(w.key)}" data-sel="${sel}">${label} <span class="b-n">${count}</span></button>
      <ul>${leaves}</ul></li>`;
  }
  function worldNode(w) {
    const open = isOpen(w.key);
    const on = curWorld() === w.key && (!P.ctx.sel || P.ctx.sel === "world");
    return `
    <li class="b-world">
      <div class="b-node ${on ? "is-sel" : ""}">
        <button class="b-chev" data-act="toggle" data-key="${esc(w.key)}" aria-expanded="${open}" aria-label="${open ? "Collapse" : "Expand"} ${esc(w.name)}">${icon(open ? "chevron-down" : "chevron-right")}</button>
        <button class="b-label" data-view="world:${esc(w.key)}" data-sel="world">${esc(w.name)}</button>
      </div>
      ${
        open
          ? `<ul class="b-children">
        ${group(w, "characters", "Characters", w.characters.length, w.characters.map((c) => leaf(w.key, "character:" + c.id, `${P.thumb(c, "s")}<span>${esc(c.name)}</span>`)).join(""))}
        ${group(w, "personas", "World Personas", w.personas.length, w.personas.map((p) => leaf(w.key, "persona:" + p.key, `${P.thumb(p, "s")}<span>${esc(p.name)}</span>`)).join(""))}
        ${group(w, "triggers", "Triggers", w.triggers.length, w.triggers.map((t, i) => leaf(w.key, "trigger:" + t.key, `<span class="b-num">${i + 1}</span><span>${esc(t.narration.name)}</span>`, P.triggerFlags(w, t).length)).join(""))}
      </ul>`
          : ""
      }
    </li>`;
  }
  function freeNode() {
    const open = isOpen("free");
    const on = P.ctx.view === "free" && !P.ctx.sel;
    return `
    <li class="b-world b-freeroot">
      <div class="b-node ${on ? "is-sel" : ""}">
        <button class="b-chev" data-act="toggle" data-key="free" aria-expanded="${open}" aria-label="Toggle Free Personas">${icon(open ? "chevron-down" : "chevron-right")}</button>
        <button class="b-label" data-view="free">Free Personas <span class="b-n">${P.data.free_personas.length}</span></button>
      </div>
      ${open ? `<ul class="b-children">${P.data.free_personas.map((p) => leaf(null, "persona:" + p.key, `${P.thumb(p, "s")}<span>${esc(p.name)}</span>${p.prototype ? badge() : ""}`)).join("")}</ul>` : ""}
    </li>`;
  }

  // ---------- pane ----------
  const paneHead = (title, sub, actions) => `
    <header class="b-pane-head">
      <div><h2>${title}</h2><div class="b-sub">${sub}</div></div>
      <div class="b-pane-actions">${actions}</div>
    </header>`;
  const textBlock = (label, text, hint) =>
    text
      ? `<section class="b-block"><h4>${label}${hint ? ` <span class="muted">${hint}</span>` : ""}</h4><p>${esc(text)}</p></section>`
      : `<section class="b-block"><h4>${label}</h4><p class="muted">Empty.</p></section>`;

  function portraits(card) {
    const prof = card.profile_image,
      head = card.headshot_image;
    return `
      <aside class="b-portraits">
        <figure class="b-fig b-fig-prof">${prof ? `<img src="${esc(P.imgUrl(prof))}" alt="" />` : `<span class="b-noimg">${icon("image")}No profile picture</span>`}<figcaption>Profile picture</figcaption></figure>
        <figure class="b-fig b-fig-head">${head ? `<img src="${esc(P.imgUrl(head))}" alt="" />` : `<span class="b-noimg">${icon("image")}No headshot</span>`}<figcaption>Headshot</figcaption></figure>
        <p class="muted b-hint">The portrait strip in play shows the headshot, else the profile picture.</p>
      </aside>`;
  }

  function cardPreview(kind, wk, card) {
    const world = wk && P.world(wk);
    const key = kind === "character" ? card.id : card.key;
    const rels =
      kind === "character"
        ? `<section class="b-block"><h4>Relationships</h4>${
            card.relationships.length
              ? `<ul class="b-rels">${card.relationships
                  .map((r) => {
                    const missing = !P.charExists(world, r.with);
                    return `<li class="${missing ? "is-flagged" : ""}"><b>\u2192 ${esc(missing ? r.with : P.charName(world, r.with))}</b>
                      ${missing ? `<span class="flag-chip">${icon("triangle-alert")} names nobody: not in this World</span> ${r.prototype ? badge() : ""}` : ""}
                      <span class="b-reltext">${esc(r.static)}</span></li>`;
                  })
                  .join("")}</ul>`
              : '<p class="muted">None.</p>'
          }</section>`
        : "";
    const linked =
      kind === "character"
        ? `<section class="b-block"><h4>Triggers naming ${esc(card.name)}</h4>${
            world.triggers.some((t) => t.character_id === card.id)
              ? `<ul class="b-links">${world.triggers
                  .filter((t) => t.character_id === card.id)
                  .map((t) => `<li><button class="link-btn" data-open="trigger:${esc(t.key)}">${esc(t.narration.name)}</button></li>`)
                  .join("")}</ul>`
              : '<p class="muted">None.</p>'
          }</section>`
        : "";
    const actions = `<button class="btn-cyan" data-open="${kind}:${esc(key)}">Edit</button>
      <button class="btn-cyan" data-open="copy:${kind}:${esc(key)}">Copy\u2026</button>
      <button class="btn-danger" data-open="delete:${kind}:${esc(key)}">Delete</button>`;
    return `${paneHead(`${esc(card.name)} ${card.prototype ? badge() : ""}`, w_place(kind, wk), actions)}
      <div class="b-pane-body b-preview">
        ${portraits(card)}
        <div class="b-card">
          ${textBlock("Description", card.description)}
          ${textBlock("Personality", card.personality)}
          ${textBlock("Scenario", card.scenario)}
          ${textBlock("Example dialogue", card.example_dialogue)}
          ${textBlock("Secrets", card.secrets, "\u2014 hidden from the other Characters at the start")}
          ${rels}
          <section class="b-block"><h4>Inventory</h4>${
            card.inventory.length ? `<div class="b-chips">${card.inventory.map((i) => `<span class="a-chip">${esc(i)}</span>`).join("")}</div>` : '<p class="muted">Nothing carried.</p>'
          }</section>
          ${linked}
        </div>
      </div>`;
  }
  const w_place = (kind, wk) => P.w.placeLine(kind, wk);

  function triggerList(w, withMove) {
    return `<ol class="b-trigs">${w.triggers
      .map((t, i) => {
        const flags = P.triggerFlags(w, t);
        return `<li class="${flags.length ? "is-flagged" : ""}">
          <span class="b-order">
            <button class="icon-btn" data-move="up" data-world="${esc(w.key)}" data-key="${esc(t.key)}" ${i === 0 ? "disabled" : ""} aria-label="Move up">${icon("chevron-up")}</button>
            <button class="icon-btn" data-move="down" data-world="${esc(w.key)}" data-key="${esc(t.key)}" ${i === w.triggers.length - 1 ? "disabled" : ""} aria-label="Move down">${icon("chevron-down")}</button>
          </span>
          <span class="a-num">${i + 1}</span>
          <div class="b-trig-main"><strong>${esc(t.narration.name)}</strong> ${t.prototype ? badge() : ""}
            ${flags.map((f) => `<span class="flag-chip">${icon("triangle-alert")} ${f}</span>`).join("")}
            <div class="muted">${P.triggerSentence(w, t)}</div></div>
          <div class="b-pane-actions"><button class="btn-cyan" data-view="world:${esc(w.key)}" data-sel="trigger:${esc(t.key)}">Preview</button>
          <button class="btn-cyan" data-open="trigger:${esc(t.key)}">Edit</button></div>
        </li>`;
      })
      .join("")}</ol>`;
  }

  function cardList(kind, wk, cards) {
    return `<ul class="b-cardlist">${cards
      .map((c) => {
        const key = kind === "character" ? c.id : c.key;
        return `<li>${P.thumb(c, "s")}<div><strong>${esc(c.name)}</strong> ${c.prototype ? badge() : ""}<div class="b-line">${oneLine(c.description)}</div></div>
        <button class="btn-cyan" data-view="${view(wk)}" data-sel="${kind}:${esc(key)}">Preview</button></li>`;
      })
      .join("")}</ul>`;
  }

  function pane() {
    const c = P.ctx;
    const wk = curWorld();
    const w = wk && P.world(wk);
    const sel = c.sel || "";
    if (wk === null) {
      if (sel.startsWith("persona:")) {
        const p = P.persona(sel.slice(8));
        if (p) return cardPreview("persona", null, p.card);
      }
      return `${paneHead("Free Personas", `${P.count(P.data.free_personas.length, "Persona")} that belong to no World and can play in any World`, `<button class="btn-primary" data-open="new:free-persona">New Persona</button>`)}
        <div class="b-pane-body">${cardList("persona", null, P.data.free_personas)}</div>`;
    }
    if (sel.startsWith("character:")) {
      const card = P.character(wk, sel.slice(10));
      if (card) return cardPreview("character", wk, card);
    }
    if (sel.startsWith("persona:")) {
      const card = w.personas.find((p) => p.key === sel.slice(8));
      if (card) return cardPreview("persona", wk, card);
    }
    if (sel.startsWith("trigger:")) {
      const t = P.trigger(wk, sel.slice(8));
      if (t) {
        const flags = P.triggerFlags(w, t);
        const i = w.triggers.indexOf(t);
        return `${paneHead(`${esc(t.narration.name)} ${t.prototype ? badge() : ""}`, `Trigger of ${esc(w.name)} \u00b7 position ${i + 1} of ${w.triggers.length}`,
          `<button class="btn-cyan" data-open="trigger:${esc(t.key)}">Edit</button><button class="btn-danger" data-open="delete:trigger:${esc(t.key)}">Delete</button>`)}
          <div class="b-pane-body b-card">
            ${flags.map((f) => `<p class="flag-banner">${icon("triangle-alert")} <span>Kept, but ${f}.</span></p>`).join("")}
            <section class="b-block"><h4>Condition</h4><p>${P.triggerSentence(w, t)}</p></section>
            ${textBlock("Direction", t.narration.narration_prompt)}
            <section class="b-block"><h4>Key</h4><p><code>${esc(t.key)}</code></p></section>
          </div>`;
      }
    }
    if (sel === "characters")
      return `${paneHead(`Characters of ${esc(w.name)}`, P.count(w.characters.length, "Character"), `<button class="btn-primary" data-open="new:character">New Character</button>`)}
        <div class="b-pane-body">${cardList("character", wk, w.characters)}</div>`;
    if (sel === "personas")
      return `${paneHead(`World Personas of ${esc(w.name)}`, P.count(w.personas.length, "World Persona"), `<button class="btn-primary" data-open="new:persona">New Persona</button>`)}
        <div class="b-pane-body">${w.personas.length ? cardList("persona", wk, w.personas) : '<p class="muted">No World Persona yet.</p>'}</div>`;
    if (sel === "triggers")
      return `${paneHead(`Triggers of ${esc(w.name)}`, `${P.count(w.triggers.length, "Trigger")} in order`, `<button class="btn-primary" data-open="new:trigger">New Trigger</button>`)}
        <div class="b-pane-body"><p class="muted b-hint">The first matching Trigger in this order fires.</p>${triggerList(w)}</div>`;
    // the World itself
    const link = (s, label, n) => `<button class="b-tile" data-view="world:${esc(w.key)}" data-sel="${s}"><strong>${n}</strong><span>${label}</span></button>`;
    return `${paneHead(esc(w.name), `World ${w.games_prototype ? `\u00b7 ${P.count(w.games.length, "Game")} ${badge()}` : ""}`,
      `<button class="btn-cyan" data-open="world:${esc(w.key)}">Edit World</button><button class="btn-danger" data-open="delete:world:${esc(w.key)}">Delete</button>`)}
      <div class="b-pane-body b-card">
        <section class="b-block"><h4>Description</h4><p>${esc(w.description)}</p></section>
        <div class="b-tiles">${link("characters", "Characters", w.characters.length)}${link("personas", "World Personas", w.personas.length)}${link("triggers", "Triggers", w.triggers.length)}
          <div class="b-tile b-tile-static"><strong>${w.rooms.length}</strong><span>Rooms</span></div></div>
        <section class="b-block"><h4>Global Rules</h4><p class="muted">${P.count(w.global_rules.length, "rule")}. Edit them in Edit World.</p></section>
      </div>`;
  }

  V.render = (root) => {
    const keepRail = root.querySelector(".b-rail")?.scrollTop || 0;
    root.innerHTML = `
      <div class="b-layout">
        <nav class="b-rail" aria-label="Worlds, Characters, Personas and Triggers">
          <div class="b-rail-top"><button class="btn-primary btn-new-world" data-open="new:world">Create New World</button></div>
          <ul class="b-tree">${P.data.worlds.map(worldNode).join("")}</ul>
          <div class="b-rail-sep"></div>
          <ul class="b-tree">${freeNode()}</ul>
        </nav>
        <section class="b-pane" aria-live="polite">${pane()}</section>
      </div>`;
    root.querySelector(".b-rail").scrollTop = keepRail;
  };

  V.onAct = (act, el) => {
    if (act === "toggle") {
      P.ctx.expanded[el.dataset.key] = !isOpen(el.dataset.key);
      P.refresh();
    } else if (act === "dtab") {
      const form = el.closest("form");
      form.querySelectorAll("[data-tab]").forEach((b) => b.setAttribute("aria-selected", String(b === el)));
      form.querySelectorAll("[data-panel]").forEach((p) => (p.hidden = p.dataset.panel !== el.dataset.tab));
    }
  };

  // ---------- editors: tabbed ----------
  const blank = (kind) => ({
    name: "", description: "", personality: "", scenario: "", example_dialogue: "", secrets: "",
    profile_image: "", headshot_image: "", inventory: [], ...(kind === "character" ? { id: "", relationships: [] } : { key: "" }),
  });
  // ?tab=relinv|portrait|triggers opens the editor on that tab (for screenshots and quick checks).
  const startTab = (list) => (list.some(([id]) => id === P.params().get("tab")) ? P.params().get("tab") : "card");
  let activeTab = "card";
  const tabs = (list) => {
    activeTab = startTab(list);
    return `<div class="b-dtabs" role="tablist">${list
      .map(([id, label]) => `<button type="button" role="tab" class="settings-subtab" data-act="dtab" data-tab="${id}" aria-selected="${id === activeTab}">${label}</button>`)
      .join("")}</div>`;
  };
  const panel = (id, _first, inner) => `<div class="b-tabpanel" data-panel="${id}" ${id === activeTab ? "" : "hidden"}>${inner}</div>`;
  const portraitPanel = (card) => `
    <div class="b-slots">${P.w.slot("headshot_image", "Headshot", card.headshot_image)}${P.w.slot("profile_image", "Profile picture", card.profile_image)}</div>
    ${P.w.portraitHint()}`;

  V.editCharacter = (wk, id, spec) => {
    const world = P.world(wk);
    const isNew = !id;
    const card = isNew ? blank("character") : P.character(wk, id);
    const inner = `
      ${tabs([["card", "Card"], ["relinv", "Relationships &amp; Inventory"], ["portrait", "Portrait"], ["triggers", "Triggers"]])}
      ${panel("card", true, P.w.cardText(card, { isNew, kind: "character" }))}
      ${panel(
        "relinv",
        false,
        `<h3 class="b-h">Relationships</h3>
         <p class="form-field-hint">What this Character knows of each other Character in ${esc(world.name)}. A relationship that names a missing Character is kept and flagged.</p>
         ${P.w.relRows(world, card)}
         <h3 class="b-h">Inventory</h3>${P.w.invRows(card)}`,
      )}
      ${panel("portrait", false, portraitPanel(card))}
      ${panel("triggers", false, `<h3 class="b-h">Triggers naming ${esc(card.name || "this Character")}</h3>${P.w.triggerLinks(world, card, isNew)}`)}`;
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
      ${tabs([["card", "Card"], ["relinv", "Inventory"], ["portrait", "Portrait"]])}
      ${panel("card", true, P.w.cardText(card, { isNew, kind: "persona" }))}
      ${panel("relinv", false, `<h3 class="b-h">Inventory</h3>${P.w.invRows(card)}`)}
      ${panel("portrait", false, portraitPanel(card))}`;
    P.dialog.open(
      P.w.formShell(isNew ? "New Persona" : `Edit Persona \u2014 ${esc(card.name)}`, inner, {
        lead: `<p class="place-line">${P.w.placeLine("persona", wk)}${card.prototype ? " " + badge() : ""}</p>`,
        submit: isNew ? "Create Persona" : "Save",
      }),
      spec,
    );
  };
})();

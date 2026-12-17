// Prototype widgets shared by the three variants. They are form parts and small dialogs, not page layouts:
// the portrait slot, the card text fields, relationship / inventory rows, the Trigger editor, the World
// editor (today's long form), the delete confirmations and the copy dialog.
// Each variant composes them into its own editor; the page layouts live in variant-a/b/c.js.
(function () {
  const P = window.Proto;
  const { esc, icon, badge } = P;
  const w = (P.w = {});
  const ACCEPT = ["image/png", "image/jpeg", "image/webp"];
  const MAX_BYTES = 10 * 1024 * 1024;

  // ---------- dialog shell ----------
  w.formShell = (title, inner, opts = {}) => `
    <div class="world-form-container proto-editor ${opts.cls || ""}" data-dialog-form>
      <h2 id="edit-dialog-title">${title}</h2>
      ${opts.lead || ""}
      <form ${opts.attrs || ""}>
        ${inner}
        <div class="inline-error-slot" data-error-slot hidden></div>
        <div class="form-actions">
          <button type="submit" class="btn-primary">${opts.submit || "Save"}</button>
          <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
      </form>
    </div>`;

  // The "of <World>" line that names where a card lives.
  w.placeLine = (kind, worldKey) => {
    if (kind === "character") return `Character of ${esc(P.world(worldKey).name)}`;
    return worldKey ? `World Persona of ${esc(P.world(worldKey).name)}` : "Free Persona (no World)";
  };

  // ---------- card text ----------
  w.cardText = (card, { isNew, kind }) => {
    const keyName = kind === "character" ? "id" : "key";
    const key = card[keyName] || "";
    const keyHint = isNew
      ? "Filled from the name. Fixed once you create it."
      : kind === "character"
        ? "Fixed after create. Triggers and relationships name this key."
        : "Fixed after create. Games name this key.";
    const ta = (name, label, rows, hint) =>
      `<label>${label}<textarea name="${name}" rows="${rows}">${esc(card[name] || "")}</textarea>${
        hint ? `<span class="form-field-hint">${hint}</span>` : ""
      }</label>`;
    return `
      <div class="field-row">
        <label>Name<input type="text" name="name" value="${esc(card.name || "")}" required data-autokey-src /></label>
        <label>Key<input type="text" name="${keyName}" value="${esc(key)}" ${isNew ? "data-autokey" : "readonly"} required /></label>
      </div>
      <p class="form-field-hint">${keyHint}</p>
      ${ta("description", "Description", 4)}
      ${ta("personality", "Personality", 2)}
      ${ta("scenario", "Scenario", 4)}
      ${ta("example_dialogue", "Example dialogue", 4)}
      ${ta("secrets", "Secrets", 3, "Hidden from the other Characters at the start. It shapes how the owner acts until the story reveals it.")}`;
  };

  // ---------- portrait slots ----------
  const fileName = (p) => String(p).split("/").pop();
  w.portraitHint = () =>
    `<p class="form-field-hint portrait-hint">The portrait strip in play shows the headshot, else the profile picture. PNG, JPEG or WebP, up to 10&nbsp;MB. No crop.</p>`;

  w.slot = (name, label, value, opts = {}) => {
    const src = value ? P.imgUrl(value) : "";
    const picker = P.data.images
      .map(
        (im) => `<button type="button" class="pick ${im.path === value ? "is-picked" : ""}" data-slot-choose="${esc(im.path)}" title="${esc(im.path)}">
          <img src="${esc(P.imgUrl(im.path))}" alt="" loading="lazy" /><span>${esc(im.label)}</span>
          ${im.source === "uploaded" ? `<em class="pick-tag">uploaded</em>${badge()}` : ""}</button>`,
      )
      .join("");
    return `
      <div class="slot ${opts.cls || ""}" data-slot="${name}">
        <div class="slot-head"><span class="slot-label">${label}</span><span class="slot-opt">optional</span></div>
        <div class="slot-preview">${
          src ? `<img src="${esc(src)}" alt="" />` : `<span class="slot-empty">${icon("image")}<span>No image</span></span>`
        }</div>
        <div class="slot-state" data-slot-state>${value ? `Current: <code>${esc(fileName(value))}</code>` : "No image set."}</div>
        <input type="hidden" name="${name}" value="${esc(value || "")}" />
        <div class="slot-actions">
          <label class="btn-cyan slot-upload">${icon("upload")} Upload\u2026
            <input type="file" accept="${ACCEPT.join(",")}" hidden data-slot-file /></label>
          <button type="button" class="btn-cyan" data-slot-pick aria-expanded="false">${icon("image")} Pick existing\u2026</button>
          <button type="button" class="btn-cyan" data-slot-clear ${value ? "" : "disabled"}>Remove</button>
        </div>
        <div class="slot-error" role="alert" hidden></div>
        <div class="slot-picker" hidden>
          <div class="slot-picker-head">Seed images in <code>data/images/</code> and uploaded ones</div>
          <div class="slot-picker-grid">${picker}</div>
        </div>
      </div>`;
  };

  function slotSet(slot, { src, state, value, canClear }) {
    const prev = slot.querySelector(".slot-preview");
    prev.innerHTML = src
      ? `<img src="${esc(src)}" alt="" />`
      : `<span class="slot-empty">${icon("image")}<span>No image</span></span>`;
    slot.querySelector("[data-slot-state]").innerHTML = state;
    if (value !== undefined) slot.querySelector('input[type="hidden"]').value = value;
    slot.querySelector("[data-slot-clear]").disabled = !canClear;
    slot.querySelectorAll(".pick").forEach((b) => b.classList.toggle("is-picked", b.dataset.slotChoose === value));
  }

  // ---------- relationships and inventory ----------
  w.relRow = (world, selfId, rel) => {
    const missing = rel.with && !P.charExists(world, rel.with);
    const opts = world.characters
      .filter((c) => c.id !== selfId)
      .map((c) => `<option value="${esc(c.id)}" ${c.id === rel.with ? "selected" : ""}>${esc(c.name)}</option>`)
      .join("");
    const lead = !rel.with
      ? `<option value="" selected disabled>Choose a Character\u2026</option>`
      : missing
        ? `<option value="${esc(rel.with)}" selected>${esc(rel.with)} (missing)</option>`
        : "";
    return `
      <div class="row-item rel-row ${missing ? "is-flagged" : ""}" data-row>
        <div class="rel-fields">
          <select name="rel_with" aria-label="Character">${lead}${opts}</select>
          <textarea name="rel_static" rows="2" aria-label="What this Character knows of the other">${esc(rel.static || "")}</textarea>
        </div>
        <button type="button" class="icon-btn" data-remove-row aria-label="Remove this relationship" title="Remove">${icon("x")}</button>
        ${
          missing
            ? `<p class="row-flag">${icon("triangle-alert")} <span>Kept, but it names nobody: Character <code>${esc(rel.with)}</code> is not in this World. Pick a Character or remove it. ${rel.prototype ? badge() : ""}</span></p>`
            : ""
        }
      </div>`;
  };
  w.relRows = (world, card) => `
    <div class="rows" data-rows="rel" data-world="${esc(world.key)}" data-self="${esc(card.id || "")}">
      ${(card.relationships || []).map((r) => w.relRow(world, card.id, r)).join("") || `<p class="rows-empty muted">No relationships yet.</p>`}
    </div>
    <div class="rows-foot"><button type="button" class="btn-cyan" data-add="rel">${icon("plus")} Add relationship</button></div>`;

  w.invRow = (value) => `
    <div class="row-item inv-row" data-row>
      <input type="text" name="inventory" value="${esc(value)}" aria-label="Inventory item" />
      <button type="button" class="icon-btn" data-remove-row aria-label="Remove this item" title="Remove">${icon("x")}</button>
    </div>`;
  w.invRows = (card) => `
    <div class="rows" data-rows="inv">
      ${(card.inventory || []).map(w.invRow).join("") || `<p class="rows-empty muted">Nothing carried.</p>`}
    </div>
    <div class="rows-foot"><button type="button" class="btn-cyan" data-add="inv">${icon("plus")} Add item</button></div>`;

  w.triggerLinks = (world, card, isNew) => {
    if (isNew) return `<p class="muted">Save the Character first. Then add Triggers that name ${esc(card.name || "it")} from the World page.</p>`;
    const list = world.triggers.filter((t) => t.character_id === card.id);
    if (!list.length) return `<p class="muted">No Trigger names ${esc(card.name)}. Add one in the Triggers section of ${esc(world.name)}.</p>`;
    return `
      <ul class="trigger-links">
        ${list
          .map(
            (t) => `<li><button type="button" class="link-btn" data-open="trigger:${esc(t.key)}">${esc(t.narration.name)}</button>
            <span class="muted">${P.triggerSentence(world, t).replace(/^When the player /, "when the player ")}</span>${t.prototype ? badge() : ""}</li>`,
          )
          .join("")}
      </ul>
      <p class="form-field-hint">Links, not fields: a Trigger belongs to the World. Opening one replaces this form, so Save here first.</p>`;
  };

  // ---------- the Trigger editor (one layout for all variants: the controls are decided) ----------
  const OPS = [
    ["Eq", "exactly"],
    ["Lt", "fewer than"],
    ["Gte", "at least"],
  ];
  w.editTrigger = (wk, key, spec) => {
    const world = P.world(wk);
    const isNew = !key;
    const t = isNew
      ? { key: "", character_id: world.characters[0]?.id || "", requirement: { operator: "Eq", threshold: 0 }, narration: { name: "", narration_prompt: "" }, repeat: false, room_id: null }
      : P.trigger(wk, key);
    const flags = isNew ? [] : P.triggerFlags(world, t);
    const missingChar = t.character_id && !P.charExists(world, t.character_id);
    const charOpts =
      (missingChar ? `<option value="${esc(t.character_id)}" selected>${esc(t.character_id)} \u2014 not in this World</option>` : "") +
      world.characters.map((c) => `<option value="${esc(c.id)}" ${c.id === t.character_id ? "selected" : ""}>${esc(c.name)}</option>`).join("");
    const missingRoom = t.room_id && !world.rooms.some((r) => r.id === t.room_id);
    const regions = [...new Set(world.rooms.map((r) => r.region))];
    const roomOpts =
      `<option value="">Any Room</option>` +
      (missingRoom ? `<option value="${esc(t.room_id)}" selected>${esc(t.room_id)} \u2014 not on the map</option>` : "") +
      regions
        .map(
          (reg) =>
            `<optgroup label="${esc(reg)}">${world.rooms
              .filter((r) => r.region === reg)
              .map((r) => `<option value="${esc(r.id)}" ${r.id === t.room_id ? "selected" : ""}>${esc(r.name)}</option>`)
              .join("")}</optgroup>`,
        )
        .join("");
    const inner = `
      ${flags.map((f) => `<p class="flag-banner">${icon("triangle-alert")} <span>Kept, but ${f}. ${t.prototype ? badge() : ""}</span></p>`).join("")}
      <label>Name<input type="text" name="name" value="${esc(t.narration.name)}" required data-autokey-src /></label>
      <label>Key<input type="text" name="key" value="${esc(t.key)}" ${isNew ? "data-autokey" : "readonly"} required />
        <span class="form-field-hint">${isNew ? "Filled from the name. Fixed once you create it." : "Fixed after create: Games record firings against this key."}</span></label>
      <fieldset class="trigger-cond">
        <legend>Condition</legend>
        <div class="cond-line">
          <span>Fires when the player has met</span>
          <select name="character_id" aria-label="Character">${charOpts}</select>
          <select name="operator" aria-label="How many times">${OPS.map(([v, l]) => `<option value="${v}" ${v === t.requirement.operator ? "selected" : ""}>${l}</option>`).join("")}</select>
          <input type="number" name="threshold" min="0" step="1" value="${t.requirement.threshold}" aria-label="Number of times" />
          <span>times.</span>
        </div>
        <label><span>Only in this Room <span class="muted">(optional)</span></span><select name="room_id">${roomOpts}</select></label>
        <label class="checkbox-label"><input type="checkbox" name="repeat" ${t.repeat ? "checked" : ""} /> Repeat: it may fire again each time the condition holds</label>
      </fieldset>
      <label>Direction<textarea name="narration_prompt" rows="5">${esc(t.narration.narration_prompt)}</textarea>
        <span class="form-field-hint">What the narrator is told to write when this Trigger fires.</span></label>
      <p class="trigger-preview" data-trigger-preview></p>
      <p class="form-field-hint">The first matching Trigger in the World\u2019s list fires. Order it in the Triggers section of ${esc(world.name)}.</p>`;
    P.dialog.open(
      w.formShell(isNew ? "New Trigger" : "Edit Trigger", inner, {
        cls: "trigger-editor",
        lead: `<p class="place-line">Trigger of ${esc(world.name)}${t.prototype ? " " + badge() : ""}</p>`,
        attrs: `data-trigger-form data-world="${esc(wk)}"`,
        submit: isNew ? "Create Trigger" : "Save",
      }),
      spec,
    );
    w.updateTriggerPreview();
  };
  w.updateTriggerPreview = () => {
    const f = document.querySelector("#edit-dialog [data-trigger-form]");
    if (!f) return;
    const world = P.world(f.dataset.world);
    const v = (n) => f.elements[n];
    const t = {
      character_id: v("character_id").value,
      room_id: v("room_id").value || null,
      requirement: { operator: v("operator").value, threshold: Math.max(0, parseInt(v("threshold").value || "0", 10)) },
      narration: { name: v("name").value || "(unnamed)" },
      repeat: v("repeat").checked,
    };
    f.querySelector("[data-trigger-preview]").innerHTML = `<span class="muted">Reads as:</span> ${P.triggerSentence(world, t)}`;
  };

  // ---------- the World editor: today's long form, reproduced roughly ----------
  w.editWorld = (key, spec) => {
    const wd = key ? P.world(key) : { key: "", name: "", description: "", global_rules: [], default_room_image: "", map_json: "", scenarios_json: "" };
    const isNew = !key;
    const sel = (name, opts) => `<select name="${name}">${opts.map((o) => `<option>${o}</option>`).join("")}</select>`;
    const inner = `
      <label>Key: <input type="text" name="key" value="${esc(wd.key)}" ${isNew ? "" : "readonly"} required /></label>
      <label>Name: <input type="text" name="name" value="${esc(wd.name)}" required /></label>
      <label>Description: <textarea name="description">${esc(wd.description)}</textarea></label>
      <label>Global Rules (one per line): <textarea name="global_rules">${esc(wd.global_rules.join("\n"))}</textarea></label>
      <label>Default Room Image: <input type="text" name="default_room_image" value="${esc(wd.default_room_image)}" /></label>
      <label>Narrator Mode: ${sel("narrator_mode", ["Novel", "Interactive Fiction"])}</label>
      <label>Perspective: ${sel("narrative_perspective", ["Third", "Second"])}</label>
      <label>Tense: ${sel("narrative_tense", ["Past", "Present"])}</label>
      <p class="form-field-hint">New Games in this World start with this Narrator Mode, Perspective and Tense.</p>
      <div class="form-group"><label class="checkbox-label"><input type="checkbox" name="options_always_on" value="true" /> Generate options after each narration</label></div>
      <label>Map JSON: <textarea name="map_json" class="json-editor">${esc(wd.map_json)}</textarea></label>
      <label>Scenarios JSON: <textarea name="scenarios_json" class="json-editor">${esc(wd.scenarios_json)}</textarea></label>`;
    P.dialog.open(w.formShell(isNew ? "Create New World" : "Edit World", inner, { submit: isNew ? "Create World" : "Save" }), spec);
  };

  // ---------- delete confirmations ----------
  w.confirmDelete = (kind, id, spec) => {
    let title, body, confirm, attrs = "";
    if (kind === "character") {
      const wk = P.worldForSpec("character", id);
      const card = P.character(wk, id);
      const f = P.deleteFacts(wk, card);
      const items = [];
      if (f.games.length)
        items.push(`The ${P.count(f.games.length, "Game")} of ${esc(f.world.name)} go on without ${esc(card.name)}. ${f.world.games_prototype ? badge() : ""}`);
      if (f.triggers.length)
        items.push(`${esc(card.name)}\u2019s Triggers stay but no longer fire: ${f.triggers.map(esc).join(", ")}.`);
      if (f.rels.length) items.push(`These relationships will name nobody: ${f.rels.map(esc).join(", ")}.`);
      if (!items.length) items.push("Nothing else names this Character.");
      title = `Delete ${esc(card.name)}?`;
      body = `<p>This removes the Character from ${esc(f.world.name)}. It cannot be undone.</p><ul class="effects">${items.map((i) => `<li>${i}</li>`).join("")}</ul>`;
      confirm = `Delete ${esc(card.name)}`;
      attrs = `data-kind="character" data-world="${esc(wk)}" data-id="${esc(id)}"`;
    } else if (kind === "persona") {
      const p = P.persona(id);
      const card = p.card;
      const games = card.games_using || [];
      if (games.length) {
        title = `${esc(card.name)} cannot be deleted`;
        const world = P.world(p.worldKey);
        P.dialog.open(
          `<div class="world-form-container proto-confirm" data-dialog-form>
            <h2 id="edit-dialog-title">${title}</h2>
            <p class="refusal">${icon("triangle-alert")} <span>A Persona that Games use is refused. ${P.count(games.length, "Game")} of ${esc(world.name)} use ${esc(card.name)}: ${badge()}</span></p>
            <ul class="effects">${games.map((g) => `<li>${esc(g)}</li>`).join("")}</ul>
            <p class="muted">Delete those Games first, then delete the Persona.</p>
            <div class="form-actions"><button type="button" class="btn-cyan" data-close-dialog data-focus>Close</button></div>
          </div>`,
          spec,
        );
        return;
      }
      title = `Delete ${esc(card.name)}?`;
      body = `<p>${w.placeLine("persona", p.worldKey)}. No Game uses this Persona. It cannot be undone.</p>`;
      confirm = `Delete ${esc(card.name)}`;
      attrs = `data-kind="persona" data-id="${esc(id)}"`;
    } else if (kind === "trigger") {
      const wk = P.worldForSpec("trigger", id);
      const t = P.trigger(wk, id);
      title = `Delete the Trigger \u201c${esc(t.narration.name)}\u201d?`;
      body = `<p>${P.triggerSentence(P.world(wk), t)}</p><ul class="effects"><li>Games keep the story it already told. Its fired marks are ignored from now on.</li></ul>`;
      confirm = "Delete Trigger";
      attrs = `data-kind="trigger" data-world="${esc(wk)}" data-id="${esc(id)}"`;
    } else {
      const wd = P.world(id);
      if (wd.games.length) {
        P.dialog.open(
          `<div class="world-form-container proto-confirm" data-dialog-form>
            <h2 id="edit-dialog-title">${esc(wd.name)} cannot be deleted</h2>
            <p class="refusal">${icon("triangle-alert")} <span>A World with Games is refused. ${P.count(wd.games.length, "Game")}: ${badge()}</span></p>
            <ul class="effects">${wd.games.map((g) => `<li>${esc(g)}</li>`).join("")}</ul>
            <div class="form-actions"><button type="button" class="btn-cyan" data-close-dialog data-focus>Close</button></div>
          </div>`,
          spec,
        );
        return;
      }
      title = `Delete ${esc(wd.name)}?`;
      body = "<p>This also deletes its Characters, World Personas and Triggers.</p>";
      confirm = "Delete World";
      attrs = `data-kind="world" data-id="${esc(id)}"`;
    }
    P.dialog.open(
      `<div class="world-form-container proto-confirm" data-dialog-form>
        <h2 id="edit-dialog-title">${title}</h2>
        <form data-handler="delete" ${attrs}>
          ${body}
          <div class="form-actions">
            <button type="submit" class="btn-danger">${confirm}</button>
            <button type="button" class="btn-cyan" data-close-dialog data-focus>Cancel</button>
          </div>
        </form>
      </div>`,
      spec,
    );
  };

  P.handlers.delete = (form) => {
    const { kind, world, id } = form.dataset;
    const d = P.data;
    if (kind === "character") {
      const wd = P.world(world);
      wd.characters = wd.characters.filter((c) => c.id !== id);
    } else if (kind === "persona") {
      d.worlds.forEach((x) => (x.personas = x.personas.filter((p) => p.key !== id)));
      d.free_personas = d.free_personas.filter((p) => p.key !== id);
    } else if (kind === "trigger") {
      const wd = P.world(world);
      wd.triggers = wd.triggers.filter((t) => t.key !== id);
    } else {
      d.worlds = d.worlds.filter((x) => x.key !== id);
    }
    if (P.ctx.sel && P.ctx.sel.endsWith(":" + id)) P.ctx.sel = null;
    P.dialog.close();
    P.toast("Deleted (prototype, in memory only)");
    if (kind === "world" && P.ctx.world === id) P.go("worlds");
    else P.refresh();
  };

  // ---------- the copy dialog: it asks only for the target ----------
  w.copyDialog = (kind, id, spec) => {
    let card, from;
    if (kind === "character") {
      from = P.worldForSpec("character", id);
      card = P.character(from, id);
    } else {
      const p = P.persona(id);
      card = p.card;
      from = p.worldKey;
    }
    const targets = P.copyTargets(kind, from);
    const lead =
      kind === "character"
        ? "A copy is an independent Character: the whole card word for word. Its Triggers stay behind. Relationships that name a Character the target World lacks are kept and flagged."
        : "A copy is an independent Persona: the whole card word for word. A Persona never copies into the place it already is.";
    const key = kind === "character" ? card.id : card.key;
    P.dialog.open(
      `<div class="world-form-container proto-confirm" data-dialog-form>
        <h2 id="edit-dialog-title">Copy ${esc(card.name)}</h2>
        <p class="place-line">${w.placeLine(kind, from)}</p>
        <form data-handler="copy" data-kind="${kind}" data-id="${esc(key)}" data-from="${esc(from || "")}">
          <p class="form-field-hint">${lead}</p>
          <label>Copy to
            <select name="target">${targets.map((t) => `<option value="${esc(t.value)}">${esc(t.label)}</option>`).join("")}</select>
          </label>
          <div class="inline-error-slot" data-error-slot hidden></div>
          <div class="form-actions">
            <button type="submit" class="btn-primary">Copy</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
          </div>
        </form>
      </div>`,
      spec,
    );
  };

  const uniqueKey = (base, taken) => {
    if (!taken.includes(base)) return base;
    let n = 2;
    while (taken.includes(`${base}_${n}`)) n++;
    return `${base}_${n}`;
  };
  P.handlers.copy = (form) => {
    const { kind, id, from } = form.dataset;
    const target = form.elements.target.value;
    const targetWorld = target.startsWith("world:") ? P.world(target.slice(6)) : null;
    const src = kind === "character" ? P.character(from, id) : P.persona(id).card;
    const peers = kind === "character" ? targetWorld.characters : targetWorld ? targetWorld.personas : P.data.free_personas;
    const place = targetWorld ? targetWorld.name : "Free Personas";
    if (peers.some((c) => c.name === src.name)) {
      P.dialog.error(`${esc(place)} already has ${kind === "character" ? "a Character" : "a Persona"} named ${esc(src.name)}. Nothing was copied.`);
      return;
    }
    const copy = structuredClone(src);
    delete copy.prototype;
    delete copy.games_using;
    if (kind === "character") {
      copy.id = uniqueKey(src.id, targetWorld.characters.map((c) => c.id));
      targetWorld.characters.push(copy);
    } else {
      copy.key = uniqueKey(src.key, P.allPersonas().map((p) => p.key));
      (targetWorld ? targetWorld.personas : P.data.free_personas).push(copy);
    }
    P.refresh();
    P.toast(`Copied to ${place}. Opening the copy.`);
    // After a copy the dashboard opens the copy's editor.
    if (kind === "character") P.V().editCharacter(targetWorld.key, copy.id, null);
    else P.V().editPersona(targetWorld ? targetWorld.key : null, copy.key, null);
  };

  // ---------- delegated events inside the dialog ----------
  w.bindDialogEvents = (d) => {
    d.addEventListener("click", (e) => {
      const slot = e.target.closest(".slot");
      if (slot) {
        if (e.target.closest("[data-slot-pick]")) {
          const picker = slot.querySelector(".slot-picker");
          picker.hidden = !picker.hidden;
          slot.querySelector("[data-slot-pick]").setAttribute("aria-expanded", String(!picker.hidden));
        } else if (e.target.closest("[data-slot-choose]")) {
          const path = e.target.closest("[data-slot-choose]").dataset.slotChoose;
          slotSet(slot, {
            src: P.imgUrl(path),
            state: `Picked: <code>${esc(fileName(path))}</code> <span class="muted">(saved with Save)</span>`,
            value: path,
            canClear: true,
          });
          slot.querySelector(".slot-error").hidden = true;
          slot.querySelector(".slot-picker").hidden = true;
          slot.querySelector("[data-slot-pick]").setAttribute("aria-expanded", "false");
        } else if (e.target.closest("[data-slot-clear]")) {
          slotSet(slot, { src: "", state: "No image set. <span class=\"muted\">(saved with Save)</span>", value: "", canClear: false });
        }
        return;
      }
      const add = e.target.closest("[data-add]");
      if (add) {
        const rows = add.closest(".rows-foot").previousElementSibling;
        rows.querySelector(".rows-empty")?.remove();
        const html =
          add.dataset.add === "rel"
            ? w.relRow(P.world(rows.dataset.world), rows.dataset.self, { with: "", static: "" })
            : w.invRow("");
        rows.insertAdjacentHTML("beforeend", html);
        rows.lastElementChild.querySelector("select, input")?.focus();
        return;
      }
      const rm = e.target.closest("[data-remove-row]");
      if (rm) {
        const rows = rm.closest("[data-rows]");
        rm.closest("[data-row]").remove();
        if (!rows.querySelector("[data-row]"))
          rows.insertAdjacentHTML("beforeend", `<p class="rows-empty muted">${rows.dataset.rows === "rel" ? "No relationships yet." : "Nothing carried."}</p>`);
      }
    });
    d.addEventListener("change", (e) => {
      if (!e.target.matches("[data-slot-file]")) {
        if (e.target.closest("[data-trigger-form]")) w.updateTriggerPreview();
        return;
      }
      const slot = e.target.closest(".slot");
      const err = slot.querySelector(".slot-error");
      const file = e.target.files[0];
      err.hidden = true;
      if (!file) return;
      if (!ACCEPT.includes(file.type)) {
        err.textContent = `${file.name} is not PNG, JPEG or WebP. Nothing changed.`;
        err.hidden = false;
        e.target.value = "";
        return;
      }
      if (file.size > MAX_BYTES) {
        err.textContent = `${file.name} is ${(file.size / 1048576).toFixed(1)} MB. The limit is 10 MB. Nothing changed.`;
        err.hidden = false;
        e.target.value = "";
        return;
      }
      const url = URL.createObjectURL(file);
      P.blobUrls.push(url);
      slotSet(slot, {
        src: url,
        state: `New file: <code>${esc(file.name)}</code> (${(file.size / 1024).toFixed(0)} KB). <span class="muted">Not saved yet: Save keeps it, Cancel discards it.</span>`,
        value: `upload:${file.name}`,
        canClear: true,
      });
    });
    d.addEventListener("input", (e) => {
      const el = e.target;
      const form = el.closest("form");
      if (!form) return;
      if (el.matches("[data-autokey-src]")) {
        const key = form.querySelector("[data-autokey]");
        if (key && !key.dataset.touched) key.value = P.slug(el.value);
      } else if (el.matches("[data-autokey]")) {
        el.dataset.touched = "1";
      }
      if (form.matches("[data-trigger-form]")) w.updateTriggerPreview();
    });
  };
})();

function gameSettingsForm(element) {
  const form = element.closest("form[data-game-settings]");
  return form && form.closest("#edit-dialog") ? form : null;
}

function modeTaggedSelects(form) {
  return Array.from(form.querySelectorAll("select[data-mode-tagged]"));
}

// The server renders missing stored presets, so synthesize one rather than submitting an empty value.
function chooseValue(select, value) {
  if (!select || value === undefined) return;
  if (!Array.from(select.options).some((option) => option.value === value)) {
    const missing = new Option(`(missing) ${value}`, value);
    missing.dataset.modes = "";
    select.prepend(missing);
  }
  select.value = value;
}

function showPresetsOf(form, mode) {
  for (const field of modeTaggedSelects(form)) {
    for (const option of field.options) {
      const modes = option.dataset.modes.split(" ");
      option.hidden = !option.selected && !modes.includes(mode);
    }
  }
}

// The server computes each World's per-Mode defaults with the World's own System preset rule.
function modeDefaultsFor(form, mode) {
  const worldSelect = form.elements.world_key;
  const option = worldSelect && worldSelect.selectedOptions[0];
  const defaults = JSON.parse((option && option.dataset.modeDefaults) || form.dataset.modeDefaults || "{}");
  return { ...(defaults[mode] || {}) };
}

function switchMode(form, select) {
  const to = modeDefaultsFor(form, select.value);
  for (const field of modeTaggedSelects(form)) chooseValue(field, to[field.name]);
  chooseValue(form.elements.narrative_perspective, to.narrative_perspective);
  showPresetsOf(form, select.value);
}

function filterPersonasForWorld(form, worldKey) {
  const select = form.elements.persona_key;
  if (!select) return;
  let firstVisible = null;
  for (const option of select.options) {
    const worlds = JSON.parse(option.dataset.worlds || "[]");
    const visible = worlds.includes(worldKey);
    option.hidden = !visible;
    if (visible && !firstVisible) firstVisible = option;
  }
  for (const group of select.querySelectorAll("optgroup")) {
    group.hidden = !Array.from(group.querySelectorAll("option")).some(
      (option) => !option.hidden,
    );
  }
  const picker = form.querySelector(".game-settings-persona-picker");
  const empty = form.querySelector(".game-settings-persona-empty");
  const submit = form.querySelector("button[type=submit]");
  const hasPersona = firstVisible !== null;
  if (picker) picker.hidden = !hasPersona;
  if (empty) empty.hidden = hasPersona;
  select.disabled = !hasPersona;
  if (submit) submit.disabled = !hasPersona;
  if (!hasPersona) {
    select.value = "";
    showDescription(select);
    return;
  }
  if (select.selectedOptions[0]?.hidden || !select.value) {
    select.value = firstVisible.value;
  }
  showDescription(select);
}

function fillWorldDefaults(form, select) {
  const option = select.selectedOptions[0];
  if (!option) return;
  const settings = JSON.parse(option.dataset.settings);
  for (const [name, value] of Object.entries(settings)) {
    const field = form.elements[name];
    if (!field) continue;
    // `data-settings` carries form-post strings, not JSON booleans.
    if (field.type === "checkbox") field.checked = value === "true";
    else chooseValue(field, String(value));
  }
  const mode = form.elements.narrator_mode;
  if (mode) {
    showPresetsOf(form, mode.value);
    showDescription(mode);
  }
  filterPersonasForWorld(form, option.value);
}

function showDescription(select) {
  const group = select.closest(".form-group");
  const description = group && group.querySelector(".game-settings-description");
  const option = select.selectedOptions[0];
  if (description) description.textContent = option ? option.dataset.description || "" : "";
}

document.addEventListener("change", function (evt) {
  const target = evt.target;
  if (!(target instanceof HTMLSelectElement)) return;
  const form = gameSettingsForm(target);
  if (form) {
    if (target.name === "narrator_mode") switchMode(form, target);
    if (target.name === "world_key") fillWorldDefaults(form, target);
    showDescription(target);
    return;
  }
  const dialogForm = target.closest("[data-dialog-form] form");
  if (!dialogForm || !dialogForm.querySelector("select[data-mode-tagged]")) return;
  if (target.name === "narrator_mode") {
    for (const field of modeTaggedSelects(dialogForm)) {
      const option = field.selectedOptions[0];
      const modes = option ? option.dataset.modes.split(" ") : [];
      if (!modes.includes(target.value) && Array.from(field.options).some((o) => o.value === "")) field.value = "";
    }
  }
  if (target.name === "narrator_mode" || target.hasAttribute("data-mode-tagged")) {
    showPresetsOf(dialogForm, dialogForm.elements.narrator_mode.value);
  }
});

// The dialog sits outside every part, so it reads lock changes from the Games panel's
// `data-settings-held` marker rather than re-rendering.
function followTheRunOfTheDialog(evt) {
  if (!evt.detail.parts.includes("games")) return;
  const form = document.querySelector("#edit-dialog .game-settings-form form[data-game-id]");
  const row = form && document.getElementById(`game-row-${form.dataset.gameId}`);
  if (!row) return;
  const held = row.hasAttribute("data-settings-held");
  const save = form.querySelector("button[type=submit]");
  if (save) {
    save.disabled = held;
    if (held) save.setAttribute("aria-describedby", "game-settings-held");
    else save.removeAttribute("aria-describedby");
  }
  const reason = document.getElementById("game-settings-held");
  if (reason) reason.hidden = !held;
}

document.addEventListener("screen:loaded", followTheRunOfTheDialog);

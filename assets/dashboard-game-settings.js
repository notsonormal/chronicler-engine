function gameSettingsForm(element) {
  const form = element.closest("form[data-mode-defaults]");
  return form && form.closest("#edit-dialog") ? form : null;
}

// The server marks every Mode-tagged preset slot, so a new Mode-tagged preset type
// needs no change here.
function modeTaggedSelects(form) {
  return Array.from(form.querySelectorAll("select[data-mode-tagged]"));
}

// A value that no option has gets its own first option, as the server renders a
// stored preset that is gone, so the form never sends an empty preset.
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
      const modes = (option.dataset.modes || "").split(" ");
      option.hidden = !option.selected && !modes.includes(mode);
    }
  }
}

function switchMode(form, select) {
  const defaults = JSON.parse(form.dataset.modeDefaults);
  const to = defaults[select.value] || {};
  for (const field of modeTaggedSelects(form)) chooseValue(field, to[field.name]);
  chooseValue(form.elements.narrative_perspective, to.narrative_perspective);
  showPresetsOf(form, select.value);
}

function fillWorldDefaults(form, select) {
  const option = select.selectedOptions[0];
  if (!option) return;
  const settings = JSON.parse(option.dataset.settings);
  for (const [name, value] of Object.entries(settings)) {
    const field = form.elements[name];
    if (!field) continue;
    // The settings carry each field as the form posts it: a checked box posts "true".
    if (field.type === "checkbox") field.checked = value === "true";
    else chooseValue(field, String(value));
  }
  const mode = form.elements.narrator_mode;
  if (mode) {
    showPresetsOf(form, mode.value);
    showDescription(mode);
  }
}

function showDescription(select) {
  const group = select.closest(".form-group");
  const description = group && group.querySelector(".game-settings-description");
  const option = select.selectedOptions[0];
  if (description && option) description.textContent = option.dataset.description || "";
}

document.addEventListener("change", function (evt) {
  const target = evt.target;
  if (!(target instanceof HTMLSelectElement)) return;
  const form = gameSettingsForm(target);
  if (!form) return;
  if (target.name === "narrator_mode") switchMode(form, target);
  if (target.name === "world_key") fillWorldDefaults(form, target);
  showDescription(target);
});

// The dialog sits outside every part, so a load cannot re-render it. It follows the row of its
// Game instead: the Games panel marks a Game that a run holds, and it loads when the set of
// held Games changes, so a run that starts or ends while the dialog is open moves Save and the
// reason line with it. Only a load of that part carries the marker, so no other load follows.
// The server stays the authority: a Save that it refuses keeps the values and shows the reason
// again.
function followTheRunOfTheDialog(evt) {
  if (!evt.detail.parts.includes("games")) return;
  const form = document.querySelector("#edit-dialog .game-settings-form form[data-game-id]");
  const row = form && document.getElementById(`game-row-${form.dataset.gameId}`);
  if (!row) return;
  const held = row.hasAttribute("data-run-held");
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

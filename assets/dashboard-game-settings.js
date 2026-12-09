// The Game settings dialog: one form for New Game and for the Game settings of a Game. A World change fills the Game settings with the defaults of the new World. A Narrator Mode change switches the System, Quantifier and Impersonate presets to the presets of the new Mode, sets the Perspective to the default of the new Mode, shows only the presets that the new Mode allows, and shows the sentence of the new Mode.

const MODE_PRESET_FIELDS = ["system_preset_id", "quantifier_preset_id", "impersonate_preset_id"];

function gameSettingsForm(element) {
  const form = element.closest("form[data-mode-defaults]");
  return form && form.closest("#edit-dialog") ? form : null;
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
  for (const name of MODE_PRESET_FIELDS) {
    const select = form.elements[name];
    if (!select) continue;
    for (const option of select.options) {
      const modes = (option.dataset.modes || "").split(" ");
      option.hidden = !option.selected && !modes.includes(mode);
    }
  }
}

function switchMode(form, select) {
  const defaults = JSON.parse(form.dataset.modeDefaults);
  const to = defaults[select.value] || {};
  for (const name of MODE_PRESET_FIELDS) chooseValue(form.elements[name], to[name]);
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

// The description of a select is the paragraph under it in the same field group, where the World,
// Persona and Narrator Mode descriptions show.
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

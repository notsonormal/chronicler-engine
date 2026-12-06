// The Game settings dialog: one form for New Game and for the Game settings of a Game. A World change fills the Game settings with the defaults of the new World. A Narrator Mode change switches the System, Quantifier and Impersonate presets to the presets of the new Mode, sets the Perspective to the default of the new Mode, and shows only the presets that the new Mode allows.

const MODE_PRESET_FIELDS = ["system_preset_id", "quantifier_preset_id", "impersonate_preset_id"];

function gameSettingsForm(element) {
  const form = element.closest("form[data-mode-defaults]");
  return form && form.closest("#edit-dialog") ? form : null;
}

function readJson(text) {
  try {
    return JSON.parse(text || "{}");
  } catch (_error) {
    return {};
  }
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
  const defaults = readJson(form.dataset.modeDefaults);
  const to = defaults[select.value] || {};
  for (const name of MODE_PRESET_FIELDS) chooseValue(form.elements[name], to[name]);
  chooseValue(form.elements.narrative_perspective, to.narrative_perspective);
  showPresetsOf(form, select.value);
}

function fillWorldDefaults(form, select) {
  const option = select.selectedOptions[0];
  if (!option) return;
  const settings = readJson(option.dataset.settings);
  for (const [name, value] of Object.entries(settings)) {
    const field = form.elements[name];
    if (!field) continue;
    if (field.type === "checkbox") field.checked = value === true;
    else chooseValue(field, String(value));
  }
  const mode = form.elements.narrator_mode;
  if (mode) showPresetsOf(form, mode.value);
}

function showDescription(select) {
  const describedBy = select.getAttribute("aria-describedby");
  const description = describedBy && document.getElementById(describedBy);
  const option = select.selectedOptions[0];
  if (description && option) description.textContent = option.dataset.description || "";
}

document.addEventListener("change", function (evt) {
  const target = evt.target;
  if (!(target instanceof HTMLSelectElement)) return;
  const form = gameSettingsForm(target);
  if (!form) return;
  if (target.name === "narrator_mode") switchMode(form, target);
  if (target.name === "world_key") {
    fillWorldDefaults(form, target);
    showDescription(target);
  }
  if (target.name === "persona_key") showDescription(target);
});

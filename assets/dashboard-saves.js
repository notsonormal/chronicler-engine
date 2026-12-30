const FIELD_WITHOUT_VALUE = "input[type=hidden], input[type=button], input[type=submit]";

function editFieldsOf(element) {
  if (element.matches("input, textarea, select")) return [element];
  return Array.from(element.querySelectorAll("input, textarea, select"));
}

function settleField(field) {
  if (field.matches("input[type=checkbox], input[type=radio]")) {
    field.defaultChecked = field.checked;
  } else if (field.tagName === "SELECT") {
    Array.from(field.options).forEach((option) => {
      option.defaultSelected = option.selected;
    });
  } else if (!field.matches(FIELD_WITHOUT_VALUE)) {
    field.defaultValue = field.value;
  }
}

function restoreRenderedValue(field) {
  if (field.matches("input[type=checkbox], input[type=radio]")) {
    field.checked = field.defaultChecked;
  } else if (field.tagName === "SELECT") {
    const rendered = Array.from(field.options).findIndex(
      (option) => option.defaultSelected,
    );
    field.selectedIndex = rendered < 0 ? 0 : rendered;
  } else if (!field.matches(FIELD_WITHOUT_VALUE)) {
    field.value = field.defaultValue;
  }
}

function differsFromRendered(field) {
  if (field.matches("input[type=checkbox], input[type=radio]")) return field.checked !== field.defaultChecked;
  if (field.tagName === "SELECT") {
    const rendered = Array.from(field.options).findIndex((option) => option.defaultSelected);
    return field.selectedIndex !== Math.max(0, rendered);
  }
  return !field.matches(FIELD_WITHOUT_VALUE) && field.value !== field.defaultValue;
}

// Autosaves do not re-render controls, so update `default*` on success for future rollbacks.
function settleSavedFields(element) {
  editFieldsOf(element).forEach(settleField);
}

const savedFlagVersions = new Map();
const saveRequestVersions = new WeakMap();

function bumpSavedFlagVersion(id) {
  const next = (savedFlagVersions.get(id) || 0) + 1;
  savedFlagVersions.set(id, next);
  return next;
}

// `data-saved` is listed in the status element's `data-keep` so screen loads preserve it.
function flagSaved(element, saved) {
  const id = element.getAttribute("data-saved-flag");
  if (!id) return null;
  const flag = document.getElementById(id);
  if (saved) {
    if (flag) flag.setAttribute("data-saved", "");
    return savedFlagVersions.get(id) || 0;
  }
  if (flag) flag.removeAttribute("data-saved");
  return bumpSavedFlagVersion(id);
}

function isSavingControl(element) {
  return element.tagName === "FORM" || element.matches("input, textarea, select");
}

function savingControlOf(evt) {
  const element = evt.detail && evt.detail.elt;
  if (!element || !element.closest) return null;
  if (!element.closest("[data-part], #edit-dialog")) return null;
  return isSavingControl(element) ? element : null;
}

function settleSave(evt) {
  const element = savingControlOf(evt);
  if (!element) return;
  const answer = requestAnswer(evt);
  if (answer.outcome === "done") {
    settleSavedFields(element);
    const id = element.getAttribute("data-saved-flag");
    const xhr = evt.detail && evt.detail.xhr;
    const startedVersion =
      xhr && saveRequestVersions.has(xhr)
        ? saveRequestVersions.get(xhr)
        : id
          ? savedFlagVersions.get(id) || 0
          : 0;
    afterScreenShows(answer.stamp).then(() => {
      if (!id || (savedFlagVersions.get(id) || 0) === startedVersion) {
        flagSaved(element, true);
      }
    });
    return;
  }
  flagSaved(element, false);
  if (element.tagName !== "FORM") restoreRenderedValue(element);
  else if (element.hasAttribute("data-autosave")) editFieldsOf(element).forEach(restoreRenderedValue);
}

// A form with `data-keeps-typing` holds its typing until the server has it: `data-editing` keeps a
// screen load from overwriting the form.
const typingSent = new WeakMap();

function typingOf(form) {
  return editFieldsOf(form).map((field) => field.value).join("\n");
}

document.addEventListener("input", function (evt) {
  const form = evt.target.closest("form[data-keeps-typing]");
  if (!form) return;
  // While a save runs, the rendered value is not yet the one that the server has.
  const isDraft = form.matches(".htmx-request") || editFieldsOf(form).some(differsFromRendered);
  form.toggleAttribute("data-editing", isDraft);
  flagSaved(form, false);
});

window.addEventListener("beforeunload", function (evt) {
  if (document.querySelector("form[data-keeps-typing][data-editing]")) evt.preventDefault();
});

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr } = evt.detail;
  if (!element.matches("[data-keeps-typing]") || requestAnswer(evt).outcome !== "done") return;
  if (typingOf(element) === typingSent.get(xhr)) element.removeAttribute("data-editing");
});

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  const element = savingControlOf(evt);
  if (!element) return;
  if (element.matches("[data-keeps-typing]")) typingSent.set(evt.detail.xhr, typingOf(element));
  const version = flagSaved(element, false);
  if (version !== null && evt.detail && evt.detail.xhr) {
    saveRequestVersions.set(evt.detail.xhr, version);
  }
});

document.body.addEventListener("htmx:afterRequest", settleSave);

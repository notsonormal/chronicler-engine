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

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  const element = savingControlOf(evt);
  if (!element) return;
  const version = flagSaved(element, false);
  if (version !== null && evt.detail && evt.detail.xhr) {
    saveRequestVersions.set(evt.detail.xhr, version);
  }
});

document.body.addEventListener("htmx:afterRequest", settleSave);

const TYPED_FIELD = "textarea, input[type=text], input[type=number]";

function fireSaveEvent(name, detail) {
  document.dispatchEvent(new CustomEvent(name, { detail: detail }));
}

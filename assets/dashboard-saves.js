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
  const unsaved = saveQueue.length || textWasLost() || document.querySelector("form[data-keeps-typing][data-editing]");
  if (unsaved) evt.preventDefault();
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

// Every edit of the Worlds tab goes through one queue of the page, so that no screen load or
// navigation can drop one. The URL and the values are those of the moment of the edit, and htmx
// sends them from `#save-queue`, which is outside the parts of the screen.
const saveQueue = [];
// The typed texts of the saves that did not happen, by the id of the form that had them.
const failedSaves = new Map();

function fireSaveEvent(name, detail) {
  document.dispatchEvent(new CustomEvent(name, { detail: detail }));
}

function typedFieldsOf(element) {
  return editFieldsOf(element)
    .filter((field) => field.matches("textarea, input[type=text]"))
    .map((field) => [field.name, field.value]);
}

// What the notice calls a save whose form the person has left.
function nameOfSave(element) {
  const screen = element.closest(".world-screen");
  const part = screen.querySelector(".frame-page h2")?.textContent
    || screen.querySelector('.lines-drawer input[name="name"]')?.value
    || screen.querySelector(".frame-title")?.textContent;
  const field = element.querySelector("label, legend")?.textContent
    || element.closest(".frame-list-field")?.querySelector(".frame-label")?.textContent
    || element.getAttribute("aria-label")
    || element.textContent;
  return field.trim() + " of “" + part.trim() + "”";
}

const textWasLost = () => Array.from(failedSaves.values()).some((failure) => failure.typed.length);

function showFailedSave(id, failure) {
  const here = failure.address === screenRoot.dataset.worldsAddress;
  const element = here ? document.getElementById(id) : null;
  const slot = element && anySlotOf(element);
  if (!slot) return false;
  failure.typed.forEach(([name, value]) => {
    const field = element.querySelector('[name="' + name + '"]');
    // A text that the person has typed since is newer than the one that failed.
    if (!field || field.value !== field.defaultValue) return;
    field.value = value;
    if (element.matches("[data-keeps-typing]") && differsFromRendered(field)) element.setAttribute("data-editing", "");
  });
  renderInlineError(slot, failure.message, failure.detail);
  return true;
}

function tellFailedSave(save, xhr) {
  const [sentence, ...engineLines] = xhr && xhr.status ? plainResponseText(xhr.responseText).split("\n") : [];
  const failure = {
    address: save.address,
    typed: save.fields,
    message: sentence || "The engine is unreachable, so this was not saved.",
    detail: engineLines.join("\n").trim(),
  };
  // The reason stays at the field through the screen loads that follow.
  failedSaves.set(save.element.id, failure);
  // What was not found is gone from the screen with its slot, after the load that follows.
  if (xhr?.status !== NOT_FOUND_STATUS && showFailedSave(save.element.id, failure)) return;
  showNotice(save.name + ": " + failure.message, failure.detail, "save");
  if (!failure.typed.length) return;
  const link = document.createElement("a");
  link.href = "#" + failure.address;
  link.textContent = "Open it, with your text";
  noticeElement().querySelector("[data-report]").append(link);
}

function finishSave(save, xhr) {
  const { element } = save;
  const done = outcomeOfStatus(xhr ? xhr.status : 0) === "done";
  fireSaveEvent("save:answered", { element: element, xhr: xhr, done: done });
  if (done) {
    // A text that was typed on after the save began is still to be saved.
    if (save.typed === null || typingOf(element) === save.typed) {
      settleSavedFields(element);
      element.removeAttribute("data-editing");
    }
    afterScreenShows(xhr.getResponseHeader("X-Revision")).then(() => {
      const flag = element.getAttribute("data-saved-flag");
      if (flag && !saveQueue.length && !textWasLost() && (savedFlagVersions.get(flag) || 0) === save.version) {
        flagSaved(element, true);
      }
    });
    return;
  }
  flagSaved(element, false);
  if (element.hasAttribute("data-autosave")) {
    editFieldsOf(element).forEach(restoreRenderedValue);
    element.removeAttribute("data-editing");
  }
  // The same file can be chosen again.
  element.querySelectorAll("input[type=file]").forEach((field) => (field.value = ""));
  tellFailedSave(save, xhr);
}

async function sendSaves() {
  const source = document.getElementById("save-queue");
  while (saveQueue.length) {
    const save = saveQueue[0];
    let xhr = null;
    const takeRequest = (evt) => (xhr = evt.detail.xhr);
    source.setAttribute("hx-encoding", save.encoding);
    source.addEventListener("htmx:beforeSend", takeRequest);
    // A request that does not arrive rejects, and its status says so.
    await htmx.ajax("POST", save.path, { source: source, values: save.values, swap: "none" }).catch(() => {});
    source.removeEventListener("htmx:beforeSend", takeRequest);
    saveQueue.shift();
    finishSave(save, xhr);
  }
}

document.body.addEventListener("htmx:configRequest", function (evt) {
  const { elt: element, verb, path, parameters } = evt.detail;
  if (verb !== "post" || !element.closest(".world-frame, .story-lines")) return;
  evt.preventDefault();
  const values = { ...parameters };
  const key = path + JSON.stringify(values);
  const last = saveQueue[saveQueue.length - 1];
  // Enter in a field fires both `change` and `submit`.
  const files = element.querySelector("input[type=file]");
  if (element.tagName === "FORM" && !files && last && last.element === element && last.key === key) return;
  failedSaves.delete(element.id);
  clearInlineError(anySlotOf(element));
  if (element.matches("[data-keeps-typing], [data-autosave]")) element.setAttribute("data-editing", "");
  saveQueue.push({
    element: element,
    path: path,
    values: values,
    key: key,
    encoding: files ? "multipart/form-data" : "application/x-www-form-urlencoded",
    address: screenRoot.dataset.worldsAddress,
    name: nameOfSave(element),
    typed: element.matches("[data-keeps-typing]") ? typingOf(element) : null,
    fields: typedFieldsOf(element),
    version: flagSaved(element, false),
  });
  fireSaveEvent("save:queued", { element: element });
  if (saveQueue.length === 1) sendSaves();
});

document.addEventListener("screen:loaded", function () {
  failedSaves.forEach((failure, id) => {
    // Without a text to give back, a failure ends when the person leaves its page.
    if (!failure.typed.length && failure.address !== screenRoot.dataset.worldsAddress) failedSaves.delete(id);
    else if (showFailedSave(id, failure) && noticeElement().dataset.source === "save") clearNotice();
  });
});

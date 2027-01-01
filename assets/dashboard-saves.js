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

// Every edit of the Worlds tab goes through one queue of the page, so that no screen load or
// navigation can drop one. The URL and the values are those of the moment of the edit, and htmx
// sends them from `#save-queue`, which is outside the parts of the screen.
const saveQueue = [];

// A record holds what a person typed in one form until the server has it. It is made when the
// typing starts, under the screen and the id of the form: what to call it, the typed fields, and
// whether they are typing, waiting in the queue, sent or failed. Screen loads,
// Undo, navigation and notices read the record, not the page. A save that is not typed, such as a
// choice or a button, has a record without fields while it runs.
const unsavedForms = new Map();

const TYPED_FIELD = "textarea, input[type=text], input[type=number]";

function fireSaveEvent(name, detail) {
  document.dispatchEvent(new CustomEvent(name, { detail: detail }));
}

// What the notice calls a save whose form the person has left.
function nameOfSave(element) {
  const screen = element.closest(".world-screen");
  const part = screen.querySelector(".frame-page h2, .map-drawer h2")?.textContent
    || screen.querySelector('.lines-drawer input[name="name"]')?.value
    || screen.querySelector(".frame-title")?.textContent
    || screen.querySelector("h2")?.textContent;
  const field = element.querySelector("label, legend, .slot-head strong")?.textContent
    || element.closest(".frame-list-field")?.querySelector(".frame-label")?.textContent
    || element.getAttribute("aria-label")
    || element.textContent;
  return field.trim() + " of “" + part.trim() + "”";
}

const unsavedKey = (address, id) => address + "\n" + id;

// The record of a form, made if it has none. A form that the screen dropped still has its own.
function recordOf(element) {
  const address = screenRoot.dataset.worldsAddress;
  const own = Array.from(unsavedForms.values()).find(
    (unsaved) => unsaved.form === element && (unsaved.address === address || !element.isConnected),
  );
  if (own) return own;
  const key = unsavedKey(address, element.id);
  let unsaved = unsavedForms.get(key);
  if (!unsaved) {
    unsaved = { key: key, id: element.id, address: address, name: nameOfSave(element), fields: new Map(), state: "typing" };
    unsavedForms.set(key, unsaved);
  }
  unsaved.form = element;
  return unsaved;
}

const hasText = (unsaved) => unsaved.fields.size > 0;
const textWasLost = () => Array.from(unsavedForms.values()).some((unsaved) => unsaved.state === "failed" && hasText(unsaved));
const queued = (unsaved) => saveQueue.some((save) => save.unsaved === unsaved);
const dropUnsaved = (unsaved) => unsavedForms.get(unsaved.key) === unsaved && unsavedForms.delete(unsaved.key);

// A screen load leaves the form alone while its record is for the screen that shows.
function holdsUnsaved(node) {
  if (node.nodeType !== 1 || !node.id) return false;
  const unsaved = unsavedForms.get(unsavedKey(screenRoot.dataset.worldsAddress, node.id));
  if (!unsaved) return false;
  return hasText(unsaved) || (unsaved.state !== "failed" && node.matches("[data-autosave]"));
}

function noteTyping(evt) {
  const field = evt.target;
  const form = field.closest("form[data-keeps-typing]");
  if (!form || !field.name || !field.matches(TYPED_FIELD + ", select")) return;
  flagSaved(form, false);
  const unsaved = recordOf(form);
  // A field that is back at what the server has holds no unsaved text, unless a save is still under way.
  const saving = queued(unsaved);
  if (!saving && unsaved.state !== "failed" && !differsFromRendered(field)) unsaved.fields.delete(field.name);
  else unsaved.fields.set(field.name, field.value);
  if (saving) return;
  if (hasText(unsaved)) unsaved.state = "typing";
  else dropUnsaved(unsaved);
}

document.addEventListener("input", noteTyping);

window.addEventListener("beforeunload", function (evt) {
  if (saveQueue.length || Array.from(unsavedForms.values()).some(hasText)) evt.preventDefault();
});

// Before the person leaves a screen. A field that saves when it is left saves now, because a move
// of the browser, such as Back, takes the field away without that.
function sendUnsaved() {
  unsavedForms.forEach((unsaved) => {
    const form = document.getElementById(unsaved.id);
    if (unsaved.state !== "typing" || !form?.getAttribute("hx-trigger")?.includes("change, submit")) return;
    htmx.trigger(form, "submit");
  });
}

// Undo and Redo of a World replace what is typed in that World and not yet sent with what they
// bring back. A failed text is not among it: it stays until it is saved or given back.
function typedIn(address) {
  const world = worldOfAddress(address);
  return Array.from(unsavedForms.values())
    .filter((unsaved) => unsaved.state === "typing" && worldOfAddress(unsaved.address) === world)
    .map((unsaved) => ({ unsaved: unsaved, typed: JSON.stringify([...unsaved.fields]) }));
}

// What the person has typed since the step was pressed stays.
function dropReplaced(replaced) {
  const gone = replaced.filter(
    ({ unsaved, typed }) => unsaved.state === "typing" && JSON.stringify([...unsaved.fields]) === typed,
  );
  gone.forEach(({ unsaved }) => dropUnsaved(unsaved));
  // A load that came before the answer has left these forms as they were.
  if (gone.length) {
    forgetScreenStamp();
    askNow();
  }
}

// Puts the text of a record into its form, where the screen has it without one.
function fillUnsaved(form, unsaved) {
  unsaved.fields.forEach((value, name) => {
    const field = form.querySelector('[name="' + name + '"]');
    // A text that the person has typed since is newer than that of the record.
    if (field && !differsFromRendered(field)) field.value = value;
  });
}

function showUnsaved(unsaved) {
  if (unsaved.address !== screenRoot.dataset.worldsAddress) return false;
  const form = document.getElementById(unsaved.id);
  if (!form) return false;
  unsaved.form = form;
  fillUnsaved(form, unsaved);
  if (unsaved.state !== "failed") return true;
  const slot = anySlotOf(form);
  if (!slot) return false;
  renderInlineError(slot, unsaved.message, unsaved.detail);
  return true;
}

// Shows typed text in the notice, to copy, when there is no field left for it.
function showTextToCopy(unsaved) {
  const box = document.createElement("textarea");
  box.className = "notice-text";
  box.readOnly = true;
  box.rows = 3;
  box.setAttribute("aria-label", "Your text");
  box.value = Array.from(unsaved.fields.values()).join("\n");
  noticeElement().querySelector("[data-report]").append(box);
}

function tellFailedSave(save, xhr, late) {
  const { unsaved } = save;
  unsavedForms.set(unsaved.key, unsaved);
  const [sentence, ...engineLines] = xhr && xhr.status ? plainResponseText(xhr.responseText).split("\n") : [];
  unsaved.state = "failed";
  unsaved.message = sentence || (late
    ? "The engine did not answer in time, so it is not known whether this was saved."
    : "The engine is unreachable, so this was not saved.");
  unsaved.detail = engineLines.join("\n").trim();
  // What was not found is gone from the screen with its form, after the load that follows.
  const gone = xhr?.status === NOT_FOUND_STATUS;
  // The reason stays at the field through the screen loads that follow.
  if (!gone && showUnsaved(unsaved)) return;
  showNotice(unsaved.name + ": " + unsaved.message, unsaved.detail, "save");
  noticedUnsaved = unsaved.key;
  if (gone) {
    dropUnsaved(unsaved);
    if (hasText(unsaved)) showTextToCopy(unsaved);
    return;
  }
  if (!hasText(unsaved)) return;
  const link = document.createElement("a");
  link.href = "#" + unsaved.address;
  link.textContent = "Open it, with your text";
  noticeElement().querySelector("[data-report]").append(link);
}

// The unsaved text whose failure the notice tells, when a screen has no field to tell it at.
let noticedUnsaved = "";

function endNoticeOf(key) {
  if (noticedUnsaved !== key || noticeElement().dataset.source !== "save") return;
  noticedUnsaved = "";
  clearNotice();
}

// A refusal with no text to give back, such as that of a delete, ends when the person goes on to a
// dialog, which would show it under its buttons.
document.addEventListener("dialog:opening", function () {
  const unsaved = unsavedForms.get(noticedUnsaved);
  if (unsaved && hasText(unsaved)) return;
  if (unsaved) dropUnsaved(unsaved);
  endNoticeOf(noticedUnsaved);
});

// The server has what save sent. The record ends unless the person has typed since.
function settleSent(save) {
  const { element, unsaved } = save;
  if (JSON.stringify([...unsaved.fields]) === save.typed) {
    settleSavedFields(element);
    dropUnsaved(unsaved);
    return;
  }
  editFieldsOf(element).forEach((field) => {
    if (field.matches(TYPED_FIELD) && field.name in save.values) field.defaultValue = save.values[field.name];
  });
  unsaved.state = queued(unsaved) ? "waiting" : "typing";
}

function finishSave(save, xhr, late) {
  const { element } = save;
  const done = outcomeOfStatus(xhr ? xhr.status : 0) === "done";
  fireSaveEvent("save:answered", { element: element, xhr: xhr, done: done });
  if (done) {
    endNoticeOf(save.unsaved.key);
    settleSent(save);
    dropReplaced(save.replaces);
    afterScreenShows(xhr.getResponseHeader("X-Revision")).then(() => {
      const flag = element.getAttribute("data-saved-flag");
      if (flag && !saveQueue.length && !textWasLost() && (savedFlagVersions.get(flag) || 0) === save.version) {
        flagSaved(element, true);
      }
    });
    return;
  }
  flagSaved(element, false);
  if (element.hasAttribute("data-autosave")) editFieldsOf(element).forEach(restoreRenderedValue);
  // The same file can be chosen again.
  element.querySelectorAll("input[type=file]").forEach((field) => (field.value = ""));
  tellFailedSave(save, xhr, late);
}

// An upload needs longer than a field.
const PATIENCE_MS = { field: 30000, upload: 180000 };

async function sendSaves() {
  const source = document.getElementById("save-queue");
  while (saveQueue.length) {
    const save = saveQueue[0];
    let xhr = null;
    let late = false;
    const takeRequest = (evt) => (xhr = evt.detail.xhr);
    const takeTimeout = () => (late = true);
    source.setAttribute("hx-encoding", save.encoding);
    // `data-patience` shortens the wait in a test.
    const patience = Number(source.dataset.patience) || (save.encoding.startsWith("multipart") ? PATIENCE_MS.upload : PATIENCE_MS.field);
    source.setAttribute("hx-request", JSON.stringify({ timeout: patience }));
    source.addEventListener("htmx:beforeSend", takeRequest);
    source.addEventListener("htmx:timeout", takeTimeout);
    save.unsaved.state = "sent";
    // A hidden field names what the server has by now, which an earlier save can have changed.
    const named = Array.from(save.element.querySelectorAll("[data-follows]"));
    named.forEach((field) => (save.values[field.name] = field.value));
    // A request that does not arrive rejects, and its status says so.
    await htmx.ajax("POST", save.path, { source: source, values: save.values, swap: "none" }).catch(() => {});
    source.removeEventListener("htmx:beforeSend", takeRequest);
    source.removeEventListener("htmx:timeout", takeTimeout);
    saveQueue.shift();
    if (xhr && outcomeOfStatus(xhr.status) === "done") {
      named.forEach((field) => (field.value = save.values[field.dataset.follows].trim()));
    }
    finishSave(save, xhr, late);
  }
}

document.body.addEventListener("htmx:configRequest", function (evt) {
  const { elt: element, verb, path, parameters } = evt.detail;
  if (verb !== "post" || !element.closest(".world-frame, .world-lines, [data-world-step]")) return;
  evt.preventDefault();
  const values = { ...parameters };
  const key = path + JSON.stringify(values);
  const last = saveQueue[saveQueue.length - 1];
  // Enter in a field fires both `change` and `submit`.
  const files = element.querySelector("input[type=file]");
  if (element.tagName === "FORM" && !files && last && last.element === element && last.key === key) return;
  clearInlineError(anySlotOf(element));
  const unsaved = recordOf(element);
  // The browser reads what is not a number as no text, which would take the value away.
  if (Array.from(element.querySelectorAll("input[type=number]")).some((field) => !field.checkValidity())) {
    dropUnsaved(unsaved);
    renderInlineError(anySlotOf(element), "This is not a whole number, so it was not saved.", "");
    return;
  }
  unsaved.state = "waiting";
  if (element.matches("[data-keeps-typing]")) {
    element.querySelectorAll(TYPED_FIELD + ", select").forEach((field) => {
      if (field.name && (unsaved.fields.has(field.name) || differsFromRendered(field))) unsaved.fields.set(field.name, field.value);
    });
  }
  saveQueue.push({
    element: element,
    unsaved: unsaved,
    path: path,
    values: values,
    key: key,
    encoding: files ? "multipart/form-data" : "application/x-www-form-urlencoded",
    typed: JSON.stringify([...unsaved.fields]),
    version: flagSaved(element, false),
    replaces: element.matches("[data-world-step]") ? typedIn(screenRoot.dataset.worldsAddress) : [],
  });
  fireSaveEvent("save:queued", { element: element });
  if (saveQueue.length === 1) sendSaves();
});

document.addEventListener("screen:loaded", function () {
  unsavedForms.forEach((unsaved) => {
    // Without a text to give back, a failure ends when the person leaves its page.
    if (unsaved.state === "failed" && !hasText(unsaved) && unsaved.address !== screenRoot.dataset.worldsAddress) dropUnsaved(unsaved);
    else if (unsaved.state === "typing" || unsaved.state === "failed") {
      if (showUnsaved(unsaved) && unsaved.state === "failed" && noticeElement().dataset.source === "save") clearNotice();
      // An edit, such as Undo, can take a form away from the screen that still shows.
      else if (unsaved.state === "failed" && unsaved.address === screenRoot.dataset.worldsAddress && !document.getElementById(unsaved.id)) tellGone(unsaved);
    }
  });
});

function dropUnsavedOf(id) {
  unsavedForms.forEach((unsaved) => {
    if (unsaved.id === id) dropUnsaved(unsaved);
  });
}

// There is no field left for a text that was not saved, so the notice holds it.
function tellGone(unsaved) {
  dropUnsaved(unsaved);
  showNotice(unsaved.name + ": it is no longer in this World, so this was not saved.", "", "save");
  showTextToCopy(unsaved);
}

// The screen shows another address than the asked one: what was there is gone.
function tellOrphaned(asked) {
  unsavedForms.forEach((unsaved) => {
    if (unsaved.address !== asked || document.getElementById(unsaved.id)) return;
    if (unsaved.state === "typing" || (unsaved.state === "failed" && hasText(unsaved))) tellGone(unsaved);
  });
}

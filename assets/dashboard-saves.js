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

// The address of the screen in the page. The asked one runs ahead of it while a screen loads.
const shownAddress = () => document.querySelector('[data-part="worlds"] > [data-world-address]')?.dataset.worldAddress || "";

// The record of a form, made if it has none. A form keeps its own while a load takes it away, when
// the screen can already have the address of the next one.
function recordOf(element) {
  const own = Array.from(unsavedForms.values()).find((unsaved) => unsaved.form === element && unsaved.id === element.id);
  if (own) return own;
  const address = shownAddress();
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
const NOT_SAVED = "This was not saved.";
const NO_LONGER_THERE = "it is no longer in this World, so this was not saved.";

function dropUnsaved(unsaved) {
  if (unsavedForms.get(unsaved.key) !== unsaved) return;
  unsavedForms.delete(unsaved.key);
  drawSaveNotice();
}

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
  if (!saving && !differsFromRendered(field)) unsaved.fields.delete(field.name);
  else unsaved.fields.set(field.name, field.value);
  if (saving) return;
  if (!hasText(unsaved)) return dropUnsaved(unsaved);
  unsaved.state = "typing";
  drawSaveNotice();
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
    if (unsaved.state === "failed" || !form?.getAttribute("hx-trigger")?.includes("change, submit")) return;
    // A text typed while an earlier one of the field is on its way is not in the queue yet.
    const last = saveQueue.filter((save) => save.unsaved === unsaved).pop();
    if (last?.typed === JSON.stringify([...unsaved.fields])) return;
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

// Puts a record into its form, where the screen that shows has it, and says whether the person sees it
// there. A failed save that is not seen, as on another page or tab, or after its part is gone, is told in
// the notice.
function showAtField(unsaved) {
  const form = unsaved.address === shownAddress() ? document.getElementById(unsaved.id) : null;
  if (!form) return false;
  unsaved.form = form;
  // Undo can bring back what was gone.
  if (unsaved.gone) {
    unsaved.gone = false;
    unsaved.message = NOT_SAVED;
  }
  fillUnsaved(form, unsaved);
  const slot = unsaved.state === "failed" && anySlotOf(form);
  if (!slot) return false;
  unsaved.atField = true;
  // Rendering it again would sound the alert again.
  if (slot.querySelector(".error-disclosure-text")?.textContent !== unsaved.message) {
    renderInlineError(slot, unsaved.message, unsaved.detail);
  }
  return form.checkVisibility();
}

function noticeEntry(entry) {
  const row = document.createElement("div");
  row.className = "notice";
  row.innerHTML = '<div class="notice-report"></div><button type="button" class="notice-close" aria-label="Close the notice">'
    + '<svg class="icon" aria-hidden="true"><use href="#i-x"></use></svg></button>';
  const report = row.firstChild;
  report.append(errorDisclosureNode(entry.sentence, entry.detail));
  // There can be no field left for the text, so the notice holds it, to copy.
  if (entry.text) {
    const box = document.createElement("textarea");
    box.className = "notice-text";
    box.readOnly = true;
    box.rows = 3;
    box.setAttribute("aria-label", "Your text");
    box.value = entry.text;
    report.append(box);
  }
  if (entry.href) {
    const link = document.createElement("a");
    link.href = entry.href;
    link.textContent = "Open it, with your text";
    link.addEventListener("click", showWorldsTab);
    report.append(link);
  }
  row.lastChild.addEventListener("click", () => {
    dropUnsaved(unsavedForms.get(entry.key));
    document.getElementById("main-content")?.focus();
  });
  return row;
}

let drawnNotice = "[]";

// Shows every failed save, each at its field or in the notice, which is a picture of the rest.
function drawSaveNotice() {
  const failed = Array.from(unsavedForms.values()).filter((unsaved) => unsaved.state === "failed");
  const entries = failed.filter((unsaved) => !showAtField(unsaved)).map((unsaved) => ({
    key: unsaved.key,
    sentence: unsaved.name + ": " + unsaved.message,
    detail: unsaved.detail || "",
    text: Array.from(unsaved.fields.values()).join("\n"),
    href: hasText(unsaved) && !unsaved.gone ? "#" + unsaved.address : "",
  }));
  const picture = JSON.stringify(entries);
  // Drawing again would close open details and sound the alert again.
  if (picture === drawnNotice) return;
  drawnNotice = picture;
  const place = document.getElementById("save-notice");
  place.replaceChildren(...entries.map(noticeEntry));
  place.hidden = entries.length === 0;
  fireSaveEvent("save-notice:changed", { summary: entries.map((entry) => entry.sentence).join(" ") });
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
  unsaved.gone = xhr?.status === NOT_FOUND_STATUS;
  drawSaveNotice();
}

// A refusal with no text to give back, such as that of a delete, ends when the person goes on to a
// dialog, which would show it under its buttons.
document.addEventListener("dialog:opening", function () {
  unsavedForms.forEach((unsaved) => {
    if (unsaved.state === "failed" && !hasText(unsaved) && !showAtField(unsaved)) dropUnsaved(unsaved);
  });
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
    // A request that does not arrive rejects, and its status says so.
    await htmx.ajax("POST", save.path, { source: source, values: save.values, swap: "none" }).catch(() => {});
    source.removeEventListener("htmx:beforeSend", takeRequest);
    source.removeEventListener("htmx:timeout", takeTimeout);
    saveQueue.shift();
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
    unsaved.state = "failed";
    unsaved.message = "This is not a whole number, so it was not saved.";
    unsaved.detail = "";
    drawSaveNotice();
    return;
  }
  unsaved.state = "waiting";
  drawSaveNotice();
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

// A person can type on a screen whose successor is on its way, which takes the field away with no event.
document.addEventListener("screen:beforemorph", function () {
  if (screenRoot.dataset.worldsAddress !== shownAddress()) sendUnsaved();
});

document.addEventListener("screen:loaded", function (evt) {
  const address = shownAddress();
  const loaded = evt.detail.parts.includes("worlds");
  unsavedForms.forEach((unsaved) => {
    // Without a text to give back, a failure that a field told ends when the person leaves its page.
    if (unsaved.state === "failed" && !hasText(unsaved) && unsaved.atField && unsaved.address !== address) {
      return dropUnsaved(unsaved);
    }
    // The field of a text on its way shows it too, or the person types over the old one without seeing
    // theirs. An add box stays empty, because nothing would clear it after the add.
    if (unsaved.state === "waiting" || unsaved.state === "sent") {
      if (!unsaved.form.matches("[data-adds]")) showAtField(unsaved);
      return;
    }
    if (unsaved.state !== "typing") return;
    // An edit, such as Undo, can take a form away from the screen that still shows.
    if (loaded && unsaved.address === address && !document.getElementById(unsaved.id)) {
      Object.assign(unsaved, { state: "failed", message: NOT_SAVED, detail: "" });
    } else showAtField(unsaved);
  });
  drawSaveNotice();
});

function dropUnsavedOf(id) {
  unsavedForms.forEach((unsaved) => {
    if (unsaved.id === id) dropUnsaved(unsaved);
  });
}

// The screen shows another address than the asked one: what was there is gone.
function tellOrphaned(asked) {
  unsavedForms.forEach((unsaved) => {
    if (unsaved.address !== asked || document.getElementById(unsaved.id)) return;
    if (unsaved.state !== "typing" && unsaved.state !== "failed") return;
    if (!hasText(unsaved)) return dropUnsaved(unsaved);
    Object.assign(unsaved, { state: "failed", gone: true, message: NO_LONGER_THERE, detail: "" });
  });
  drawSaveNotice();
}

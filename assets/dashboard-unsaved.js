// A record holds what a person typed in one form until the server has it. It is made when the
// typing starts, under the screen and the id of the form: what to call it, the typed fields, and
// whether they are typing, waiting in the queue, sent or failed. Screen loads,
// Undo, navigation and notices read the record, not the page. A save that is not typed, such as a
// choice or a button, has a record without fields while it runs.
// `dashboard-save-queue.js` holds a record only as a handle: it changes one with the functions here.
const unsavedForms = new Map();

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
  const saving = lastQueued(unsaved) !== undefined;
  if (!saving && !differsFromRendered(field)) unsaved.fields.delete(field.name);
  else unsaved.fields.set(field.name, field.value);
  if (saving) return;
  if (!hasText(unsaved)) return dropUnsaved(unsaved);
  unsaved.state = "typing";
  drawSaveNotice();
}

document.addEventListener("input", noteTyping);

window.addEventListener("beforeunload", function (evt) {
  if (Array.from(unsavedForms.values()).some(hasText)) evt.preventDefault();
});

// Before the person leaves a screen. A field that saves when it is left saves now, because a move
// of the browser, such as Back, takes the field away without that.
function sendUnsaved() {
  unsavedForms.forEach((unsaved) => {
    const form = document.getElementById(unsaved.id);
    if (unsaved.state === "failed" || !form?.getAttribute("hx-trigger")?.includes("change, submit")) return;
    // A text typed while an earlier one of the field is on its way is not in the queue yet.
    if (lastQueued(unsaved) === typedOf(unsaved)) return;
    htmx.trigger(form, "submit");
  });
}

// Undo and Redo of a World replace what is typed in that World and not yet sent with what they
// bring back. A failed text is not among it: it stays until it is saved or given back.
function typedIn(address) {
  const world = worldOfAddress(address);
  return Array.from(unsavedForms.values())
    .filter((unsaved) => unsaved.state === "typing" && worldOfAddress(unsaved.address) === world)
    .map((unsaved) => ({ unsaved: unsaved, typed: typedOf(unsaved) }));
}

// What the person has typed since the step was pressed stays.
function dropReplaced(replaced) {
  const gone = replaced.filter(
    ({ unsaved, typed }) => unsaved.state === "typing" && typedOf(unsaved) === typed,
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
  // A screen load can have kept the slot and drawn its field again.
  markInvalid(slot, true);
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

const typedOf = (unsaved) => JSON.stringify([...unsaved.fields]);

// The record goes into the queue with what the form holds now, which is returned to be compared.
function noteQueued(unsaved, element) {
  unsaved.state = "waiting";
  drawSaveNotice();
  if (element.matches("[data-keeps-typing]")) {
    element.querySelectorAll(TYPED_FIELD + ", select").forEach((field) => {
      if (field.name && (unsaved.fields.has(field.name) || differsFromRendered(field))) unsaved.fields.set(field.name, field.value);
    });
  }
  return typedOf(unsaved);
}

function noteSending(unsaved) {
  unsaved.state = "sent";
}

// The save of the record failed. `gone` says that what it was for is no longer there.
function noteFailed(unsaved, message, detail, gone) {
  unsavedForms.set(unsaved.key, unsaved);
  Object.assign(unsaved, { state: "failed", message: message, detail: detail, gone: gone });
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
  if (typedOf(unsaved) === save.typed) {
    settleSavedFields(element);
    dropUnsaved(unsaved);
    return;
  }
  editFieldsOf(element).forEach((field) => {
    if (field.matches(TYPED_FIELD) && field.name in save.values) field.defaultValue = save.values[field.name];
  });
  unsaved.state = lastQueued(unsaved) === undefined ? "typing" : "waiting";
}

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

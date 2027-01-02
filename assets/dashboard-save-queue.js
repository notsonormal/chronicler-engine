// Every edit of the Worlds tab goes through one queue of the page, so that no screen load or
// navigation can drop one. The URL and the values are those of the moment of the edit, and htmx
// sends them from `#save-queue`, which is outside the parts of the screen. What the person typed is
// in the records of `dashboard-unsaved.js`.
const saveQueue = [];

// What the newest queued save of a record sends, if it has one in the queue.
const lastQueued = (unsaved) => saveQueue.filter((save) => save.unsaved === unsaved).pop()?.typed;

window.addEventListener("beforeunload", function (evt) {
  if (saveQueue.length) evt.preventDefault();
});

function tellFailedSave(save, xhr, late) {
  const [sentence, ...engineLines] = xhr && xhr.status ? plainResponseText(xhr.responseText).split("\n") : [];
  const message = sentence || (late
    ? "The engine did not answer in time, so it is not known whether this was saved."
    : "The engine is unreachable, so this was not saved.");
  noteFailed(save.unsaved, message, engineLines.join("\n").trim(), xhr?.status === NOT_FOUND_STATUS);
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
    noteSending(save.unsaved);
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
  const wrong = Array.from(element.querySelectorAll("input[type=number]")).find((field) => !field.checkValidity());
  if (wrong) {
    noteFailed(unsaved, "Use a whole number, " + wrong.min + " or higher. Not saved.", "", false);
    return;
  }
  const typed = noteQueued(unsaved, element);
  saveQueue.push({
    element: element,
    unsaved: unsaved,
    path: path,
    values: values,
    key: key,
    encoding: files ? "multipart/form-data" : "application/x-www-form-urlencoded",
    typed: typed,
    version: flagSaved(element, false),
    replaces: element.matches("[data-world-step]") ? typedIn(screenRoot.dataset.worldsAddress) : [],
  });
  fireSaveEvent("save:queued", { element: element });
  if (saveQueue.length === 1) sendSaves();
});

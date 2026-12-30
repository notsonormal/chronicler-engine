const editDialog = document.getElementById("edit-dialog");
const editDialogBody = document.getElementById("edit-dialog-body");

const FOCUSABLE = "input:not([type=hidden]), select, textarea, button, a[href]";
// An Edit that opens a form puts the caret in its first field.
const FOCUSABLE_FIELD = "input:not([type=hidden]), select, textarea";

// `focus()` is a no-op on a hidden or detached control, so a candidate counts
// only once it holds focus.
function focusFirstIn(root, selector) {
  if (!root || !root.querySelectorAll) return false;
  for (const next of root.querySelectorAll(selector)) {
    if (next.disabled) continue;
    next.focus();
    if (document.activeElement === next) return true;
  }
  return false;
}

function focusInto(root) {
  return (
    focusFirstIn(root, "[autofocus]") ||
    focusFirstIn(root, FOCUSABLE_FIELD) ||
    focusFirstIn(root, FOCUSABLE)
  );
}

function openEditDialogWithTemplate(template, opener) {
  if (!editDialog || !editDialogBody || !template || !template.content) return false;
  dialogOpenerId = opener && opener.id ? opener.id : "";
  editDialogBody.replaceChildren(template.content.cloneNode(true));
  if (!editDialog.open) {
    editDialog.showModal();
    editDialog.scrollTop = 0;
  }
  renderDialogStatus();
  focusInto(editDialogBody);
  return true;
}

// A load can replace the opener node, but the server renders the same id on the
// control that replaces it.
let dialogOpenerId = "";

document.body.addEventListener("htmx:afterSwap", function (evt) {
  if (!evt.detail || evt.detail.target !== editDialogBody) return;
  const request = evt.detail.requestConfig;
  const fromOutside = !(request && request.elt && editDialog.contains(request.elt));
  if (!editDialog.open || fromOutside) {
    dialogOpenerId = request && request.elt ? request.elt.id : "";
  }
  if (!editDialog.open) {
    editDialog.showModal();
    // A closed dialog keeps its scroll position, so the last form's scroll would hide this form's title.
    editDialog.scrollTop = 0;
  }
  renderDialogStatus();
  focusInto(editDialogBody);
  const field = document.activeElement;
  if (request && request.elt && request.elt.hasAttribute("data-select-text") && field
      && editDialogBody.contains(field) && typeof field.select === "function") {
    field.select();
  }
});

// The dialog is modal, so an answer that comes from a control outside it was sent
// before the dialog opened. It must not replace the form that the player is
// working in.
document.body.addEventListener("htmx:beforeSwap", function (evt) {
  if (!evt.detail) return;
  const xhr = evt.detail.xhr;
  const request = evt.detail.requestConfig;
  if (xhr && xhr.status === 409 && xhr.getResponseHeader("X-Chronicler-Card-Conflict") === "1"
      && request && request.elt && editDialog.contains(request.elt)) {
    evt.detail.shouldSwap = false;
    document.dispatchEvent(new CustomEvent("card-conflict:beforeswap", { detail: { elt: request.elt } }));
    editDialogBody.innerHTML = xhr.responseText;
    htmx.process(editDialogBody);
    document.dispatchEvent(new CustomEvent("card-conflict:afterswap"));
    editDialog.scrollTop = 0;
    renderDialogStatus();
    focusInto(editDialogBody);
    return;
  }
  if (evt.detail.target !== editDialogBody || !editDialog.open) return;
  if (request && request.elt && editDialog.contains(request.elt)) return;
  evt.detail.shouldSwap = false;
});

// The dialog finds its opener by the id that the server renders on it, so focus
// returns also when the opener had no focus at the click.
function returnFocusAfterClose() {
  const opener = document.getElementById(dialogOpenerId);
  dialogOpenerId = "";
  if (opener) opener.focus();
}

// Each open of the dialog is one session. A save that waits for the screen closes
// only the session that sent it, so it never closes a dialog that opened after it.
let dialogSession = 0;
let noticeSummary = "";
let unreachableText = "";

// The modal hides the banner, so the status line repeats the summary of the notice
// and the Unreachable text of the banner.
function renderDialogStatus() {
  const status = document.getElementById("edit-dialog-status");
  if (!status) return;
  const lines = [];
  if (editDialog.hasAttribute("data-saving")) lines.push("Saving…");
  if (editDialog.open && noticeSummary) lines.push(noticeSummary);
  if (editDialog.open && unreachableText) lines.push(unreachableText);
  const text = lines.join(" ");
  if (status.textContent !== text) status.textContent = text;
}

document.addEventListener("notice:changed", function (evt) {
  noticeSummary = evt.detail.summary;
  renderDialogStatus();
});

document.addEventListener("banner:changed", function (evt) {
  unreachableText = evt.detail.text;
  renderDialogStatus();
});

// Copy returns the new selection and edit URL; the dashboard opens it on the first screen
// load after the copy dialog closes (or drops it if Worlds selection changes first).
let pendingCopiedEditor = null;
let readyCopiedEditor = null;

function copiedEditControl(editUrl) {
  if (!editUrl) return null;
  return Array.from(document.querySelectorAll(".world-pane-actions [hx-get]")).find(
    (control) => control.getAttribute("hx-get") === editUrl,
  ) || null;
}

function clearCopiedEditor() {
  pendingCopiedEditor = null;
  readyCopiedEditor = null;
}

function takePendingCopiedEditor() {
  if (!pendingCopiedEditor) return;
  const pending = pendingCopiedEditor;
  pendingCopiedEditor = null;
  if (screenRoot.dataset.worldsSelection !== pending.selection) return;
  readyCopiedEditor = copiedEditControl(pending.editUrl);
}

function maybeOpenCopiedEditor() {
  if (!readyCopiedEditor || editDialog.open) return;
  const editControl = readyCopiedEditor;
  readyCopiedEditor = null;
  editControl.click();
}

document.addEventListener("screen:loaded", function () {
  takePendingCopiedEditor();
  maybeOpenCopiedEditor();
});

editDialog.addEventListener("close", function () {
  returnFocusAfterClose();
  editDialogBody.replaceChildren();
  editDialog.removeAttribute("data-saving");
  dialogSession += 1;
  renderDialogStatus();
  maybeOpenCopiedEditor();
});

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;
  if (target.closest("[data-worlds-sel]")) clearCopiedEditor();
  const cancel = target.closest("[data-close-dialog]");
  if (cancel && editDialog.contains(cancel)) editDialog.close();
});

// A save holds "Saving…" and takes no second submit, because the form is still on
// screen and a second save would repeat the write.
document.body.addEventListener("htmx:confirm", function (evt) {
  const element = evt.detail && evt.detail.elt;
  if (!element || element.tagName !== "FORM") return;
  if (editDialog.hasAttribute("data-saving") && editDialog.contains(element)) {
    evt.preventDefault();
  }
});

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const form = evt.detail && evt.detail.elt;
  if (!form || form.tagName !== "FORM" || !editDialog.contains(form)) return;
  const answer = requestAnswer(evt);
  if (answer.outcome !== "done") return;
  const xhr = evt.detail && evt.detail.xhr;
  const copySelection = xhr && xhr.getResponseHeader("X-Chronicler-Copy-Selection");
  const worldSelection = xhr && xhr.getResponseHeader("X-Chronicler-World-Selection");
  if (copySelection) {
    pendingCopiedEditor = {
      selection: copySelection,
      editUrl: xhr.getResponseHeader("X-Chronicler-Copy-Edit") || "",
    };
    readyCopiedEditor = null;
    screenRoot.dataset.worldsSelection = copySelection;
    rememberWorldsSelection(copySelection);
    forgetScreenStamp();
    askNow();
  } else if (worldSelection) {
    clearCopiedEditor();
    screenRoot.dataset.worldsSelection = worldSelection;
    rememberWorldsSelection(worldSelection);
    forgetScreenStamp();
    askNow();
  }
  const session = dialogSession;
  editDialog.setAttribute("data-saving", "");
  renderDialogStatus();
  afterScreenShows(answer.stamp).then(() => {
    if (editDialog.open && session === dialogSession) editDialog.close();
  });
});

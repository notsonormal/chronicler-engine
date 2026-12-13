// Only the close control closes the panel, and a reload starts it closed.

function rewritePanel() {
  return document.getElementById("rewrite-panel");
}

function rewritePart() {
  const panel = rewritePanel();
  return panel ? panel.querySelector('[data-part="rewrite-panel"]') : null;
}

function rewriteForm() {
  return document.getElementById("rewrite-form");
}

function rewriteRequest() {
  return document.getElementById("rewrite-request");
}

function clearRewriteRefusal() {
  clearInlineError(panelSlotOf(rewritePanel()));
}

// The Message changes, so the chat of the old one must not show while the new one
// loads, and the stamp must not skip the load.
function showRewriteOf(message) {
  const panel = rewritePanel();
  const part = rewritePart();
  const form = rewriteForm();
  if (!panel || !part || !form) return;
  const nextMessage = String(message);
  const request = rewriteRequest();
  if (request && part.dataset.rewriteMessage !== nextMessage) request.value = "";
  panel.hidden = false;
  part.hidden = false;
  part.dataset.rewriteMessage = nextMessage;
  part.replaceChildren();
  form.elements.message.value = nextMessage;
  clearRewriteRefusal();
  syncRewriteForm();
  forgetScreenStamp();
  askNow();
}

function openRewrite(message) {
  showRewriteOf(message);
  const request = rewriteRequest();
  if (request) request.focus();
}

function closeRewrite() {
  const panel = rewritePanel();
  const part = rewritePart();
  if (!panel || !part) return;
  panel.hidden = true;
  part.hidden = true;
  delete part.dataset.rewriteMessage;
  part.replaceChildren();
  const request = rewriteRequest();
  if (request) request.value = "";
  clearRewriteRefusal();
}

// A request in flight counts as busy: the load that shows its Job comes after it.
function rewriteIsBusy() {
  const part = rewritePart();
  const body = part ? part.querySelector(".rewrite-body") : null;
  const form = rewriteForm();
  return (
    !body ||
    body.dataset.busy === "true" ||
    (!!form && requestIsInFlight(form))
  );
}

function rewriteCanSend() {
  const request = rewriteRequest();
  return !!request && request.value.trim() !== "" && !rewriteIsBusy();
}

// `aria-disabled` keeps the request's text and focus while a Draft is written; the
// submit guard refuses the send.
function syncRewriteForm() {
  const request = rewriteRequest();
  const send = document.getElementById("rewrite-send");
  const busy = rewriteIsBusy();
  if (request) {
    request.readOnly = busy;
    request.setAttribute("aria-disabled", String(busy));
  }
  if (send) send.setAttribute("aria-disabled", String(!rewriteCanSend()));
}

function sendRewriteRequest() {
  const form = rewriteForm();
  if (form && rewriteCanSend()) form.requestSubmit();
}

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;
  if (target.closest(".rewrite-close")) {
    closeRewrite();
    return;
  }
  // A toggle button keeps its label, and `aria-pressed` carries its state, so a load
  // that keeps the state matches a fresh render.
  const toggle = target.closest(".rewrite-diff-toggle");
  if (toggle) {
    const shown = toggle.getAttribute("aria-pressed") === "true";
    toggle.setAttribute("aria-pressed", String(!shown));
  }
});

// htmx sends the form on its submit event, so a blank request stops here, before
// htmx sees it.
document.addEventListener(
  "submit",
  function (evt) {
    if (evt.target !== rewriteForm() || rewriteCanSend()) return;
    evt.preventDefault();
    evt.stopPropagation();
  },
  true,
);

document.addEventListener("keydown", function (evt) {
  if (evt.target !== rewriteRequest() || evt.key !== "Enter" || evt.shiftKey) return;
  if (evt.isComposing) return;
  evt.preventDefault();
  sendRewriteRequest();
});

document.addEventListener("input", function (evt) {
  if (evt.target === rewriteRequest()) syncRewriteForm();
});

// `dashboard-screen.js` registers its `beforeSend` hold before this file loads, so
// `requestIsInFlight` already reflects the new request here and clears before our `loadend`.
document.body.addEventListener("htmx:beforeSend", function (evt) {
  const detail = evt.detail;
  if (!detail || detail.elt !== rewriteForm()) return;
  syncRewriteForm();
  if (detail.xhr) {
    detail.xhr.addEventListener("loadend", syncRewriteForm);
  }
});

// Only a successful answer clears the request, so a refused one can be sent again.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  if (evt.detail.elt !== rewriteForm()) return;
  const request = rewriteRequest();
  if (evt.detail.successful && request) request.value = "";
  syncRewriteForm();
});

document.addEventListener("screen:loaded", function (evt) {
  if (evt.detail.parts.includes("rewrite-panel")) syncRewriteForm();
});

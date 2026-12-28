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

let rewriteKnownKey = null;
let rewriteKnownDraftIds = new Set();
let rewriteSwapBefore = null;

function resetRewriteScrollState() {
  rewriteKnownKey = null;
  rewriteKnownDraftIds.clear();
  rewriteSwapBefore = null;
}

function rewriteScroller(part) {
  if (!part) return null;
  return part.querySelector(".rewrite-scroll") || part;
}

function rewriteKeyOf(body) {
  return (body.dataset.message || "") + ":" + (body.dataset.swipe || "");
}

function clearRewriteRefusal() {
  clearInlineError(panelSlotOf(rewritePanel()));
}

// Drop the stamp so an unchanged server revision still loads the new Message.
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
  resetRewriteScrollState();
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
  resetRewriteScrollState();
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

// `aria-disabled` keeps the request's text and focus while a Draft is written.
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
  const toggle = target.closest(".rewrite-diff-toggle");
  if (toggle) {
    const shown = toggle.getAttribute("aria-pressed") === "true";
    toggle.setAttribute("aria-pressed", String(!shown));
    const more = toggle.closest(".rewrite-draft")?.querySelector(".rewrite-draft-more");
    if (more) syncDraftMoreButton(more);
    return;
  }
  const more = target.closest(".rewrite-draft-more");
  if (more) {
    const expanded = more.getAttribute("aria-expanded") === "true";
    more.setAttribute("aria-expanded", String(!expanded));
    syncDraftMoreButton(more);
  }
});

function syncDraftMoreButton(button) {
  const draft = button.closest(".rewrite-draft");
  const text = draft ? draft.querySelector(".rewrite-draft-text") : null;
  if (!text) return;
  const expanded = button.getAttribute("aria-expanded") === "true";
  button.textContent = expanded ? "Show less" : "Show more";
  const changes = draft.querySelector(".rewrite-diff-toggle");
  if (changes && changes.getAttribute("aria-pressed") === "true") {
    button.hidden = true;
    return;
  }
  if (text.getClientRects().length === 0) return;
  const lineHeight = parseFloat(getComputedStyle(text).lineHeight) || 20;
  button.hidden = text.scrollHeight <= 2 * lineHeight + 1;
}

function syncDraftMoreButtons(root) {
  if (!root) return;
  root.querySelectorAll(".rewrite-draft-more").forEach(syncDraftMoreButton);
}

window.addEventListener("resize", function () {
  syncDraftMoreButtons(rewritePart());
});

// Capture phase stops blank or busy submits before htmx's bubble-phase listener sees them.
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

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const request = rewriteRequest();
  if (evt.detail.successful && request && evt.detail.elt.matches(".rewrite-clear")) request.focus();
  if (evt.detail.elt !== rewriteForm()) return;
  if (evt.detail.successful && request) request.value = "";
  syncRewriteForm();
});

// Prev/next controls name existing Drafts not currently in the DOM, so stepping through them does not look like a new Draft.
function readDraftIdsInPart(part) {
  const ids = new Set();
  part.querySelectorAll(".rewrite-draft[data-draft]").forEach((el) => {
    if (el.dataset.draft) ids.add(el.dataset.draft);
  });
  part
    .querySelectorAll(".rewrite-draft-prev[hx-vals], .rewrite-draft-next[hx-vals]")
    .forEach((btn) => {
      try {
        const vals = JSON.parse(btn.getAttribute("hx-vals"));
        if (vals && vals.draft !== undefined && vals.draft !== null) {
          ids.add(String(vals.draft));
        }
      } catch (_error) {}
    });
  return ids;
}

function findEntryWithNewDraft(part, knownDraftIds) {
  const drafts = part.querySelectorAll(".rewrite-draft[data-draft]");
  for (let i = drafts.length - 1; i >= 0; i -= 1) {
    const id = drafts[i].dataset.draft;
    if (id && !knownDraftIds.has(id)) {
      return drafts[i].closest(".rewrite-turn");
    }
  }
  return null;
}

function rewritePartPadding(scroller) {
  const style = getComputedStyle(scroller);
  return {
    top: parseFloat(style.paddingTop) || 0,
    bottom: parseFloat(style.paddingBottom) || 0,
  };
}

function rewriteBoxInScrollContent(scroller, element) {
  const partRect = scroller.getBoundingClientRect();
  const rect = element.getBoundingClientRect();
  return {
    top: scroller.scrollTop + (rect.top - partRect.top),
    bottom: scroller.scrollTop + (rect.bottom - partRect.top),
  };
}

function scrollPendingEntryIntoView(part, entry) {
  const scroller = rewriteScroller(part);
  const request = entry.querySelector(".rewrite-request");
  const pending = entry.querySelector(".rewrite-pending");
  if (!scroller || !pending) return;
  const topBox = rewriteBoxInScrollContent(scroller, request || pending);
  const bottomBox = rewriteBoxInScrollContent(scroller, pending);
  const pad = rewritePartPadding(scroller);
  const viewTop = scroller.scrollTop;
  const viewBottom = viewTop + scroller.clientHeight;
  if (topBox.top >= viewTop && bottomBox.bottom <= viewBottom) return;
  if (bottomBox.bottom - topBox.top <= scroller.clientHeight) {
    if (bottomBox.bottom > viewBottom) {
      const ideal = Math.min(
        topBox.top - pad.top,
        bottomBox.bottom + pad.bottom - scroller.clientHeight,
      );
      const target =
        bottomBox.bottom - ideal > scroller.clientHeight
          ? bottomBox.bottom - scroller.clientHeight
          : ideal;
      scroller.scrollTop = Math.max(0, target);
    } else if (topBox.top < viewTop) {
      let target = Math.max(0, topBox.top - pad.top);
      if (bottomBox.bottom - target > scroller.clientHeight) {
        target = Math.max(0, bottomBox.bottom - scroller.clientHeight);
      }
      scroller.scrollTop = target;
    }
    return;
  }
  // When an existing Draft makes the entry taller than the view, keep the new pending line in view.
  if (bottomBox.bottom > viewBottom) {
    scroller.scrollTop = bottomBox.bottom + pad.bottom - scroller.clientHeight;
  } else if (bottomBox.top < viewTop) {
    scroller.scrollTop = Math.max(0, bottomBox.top - pad.top);
  }
}

function scrollDraftIntoView(part, entry) {
  const scroller = rewriteScroller(part);
  const request = entry.querySelector(".rewrite-request");
  const draft = entry.querySelector(".rewrite-draft");
  if (!scroller || !draft) return;
  const topBox = rewriteBoxInScrollContent(scroller, request || draft);
  const bottomBox = rewriteBoxInScrollContent(scroller, draft);
  const pad = rewritePartPadding(scroller);
  let target = Math.max(0, topBox.top - pad.top);
  if (
    bottomBox.bottom - topBox.top <= scroller.clientHeight &&
    bottomBox.bottom - target > scroller.clientHeight
  ) {
    target = Math.max(0, bottomBox.bottom - scroller.clientHeight);
  }
  scroller.scrollTop = target;
}

function updateRewriteScrollOnLoad(part, before) {
  const body = part ? part.querySelector(".rewrite-body") : null;
  if (!part || !body) {
    resetRewriteScrollState();
    return;
  }
  const key = rewriteKeyOf(body);
  const same = !!before && before.key === key;
  const knownIds = same ? before.draftIds : new Set();
  const hadPending = same ? before.hadPending : false;
  const currentIds = readDraftIdsInPart(part);
  rewriteKnownKey = key;
  rewriteKnownDraftIds = same ? new Set([...knownIds, ...currentIds]) : currentIds;

  if (!same) {
    const scroller = rewriteScroller(part);
    if (scroller) scroller.scrollTop = 0;
    return;
  }
  const newDraftEntry = findEntryWithNewDraft(part, knownIds);
  if (newDraftEntry) {
    scrollDraftIntoView(part, newDraftEntry);
    return;
  }
  const pending = part.querySelector(".rewrite-pending");
  if (pending && !hadPending) {
    const pendingEntry = pending.closest(".rewrite-turn");
    if (pendingEntry) scrollPendingEntryIntoView(part, pendingEntry);
  }
}

document.addEventListener("screen:beforemorph", function (evt) {
  if (!evt.detail.parts.includes("rewrite-panel")) return;
  const part = rewritePart();
  const body = part ? part.querySelector(".rewrite-body") : null;
  if (!part || !body) {
    rewriteSwapBefore = null;
    return;
  }
  const key = rewriteKeyOf(body);
  rewriteSwapBefore = {
    key: key,
    hadPending: !!part.querySelector(".rewrite-pending"),
    draftIds: new Set(
      rewriteKnownKey === key ? rewriteKnownDraftIds : readDraftIdsInPart(part),
    ),
  };
});

// The server moves the open panel to the last Message when the shown Message is gone.
function syncRewritePanelTarget() {
  const panel = rewritePanel();
  const part = rewritePart();
  const form = rewriteForm();
  if (!panel || !part || !form || panel.hidden) return;
  const body = part.querySelector(".rewrite-body");
  if (!body) {
    closeRewrite();
    return;
  }
  const rendered = body.dataset.message || "";
  const current = part.dataset.rewriteMessage || "";
  if (!rendered || rendered === current) return;
  part.dataset.rewriteMessage = rendered;
  form.elements.message.value = rendered;
  clearRewriteRefusal();
}

document.addEventListener("screen:loaded", function (evt) {
  const before = rewriteSwapBefore;
  rewriteSwapBefore = null;
  if (!evt.detail.parts.includes("rewrite-panel")) return;
  syncRewritePanelTarget();
  syncRewriteForm();
  syncDraftMoreButtons(rewritePart());
  updateRewriteScrollOnLoad(rewritePart(), before);
});

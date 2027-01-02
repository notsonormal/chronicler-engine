// The shell template holds the markup of one disclosure, the one the server writes,
// which the status column's line clamp and the Details popover both key off.
function errorDisclosureNode(message, details) {
  const template = document.getElementById("error-disclosure");
  const node = template.content.firstElementChild.cloneNode(true);
  node.querySelector(".error-disclosure-text").textContent = message;
  const toggle = node.querySelector(".error-details-toggle");
  const popover = node.querySelector(".error-detail-popover");
  if (details) {
    toggle.setAttribute("aria-controls", details.popoverId);
    popover.id = details.popoverId;
    popover.querySelector(".error-detail-raw").textContent = details.rawText;
  } else {
    toggle.remove();
    popover.remove();
  }
  return node;
}

// The field that an error is about: the one that the slot names, or the only one of its form.
// Without either, the slot alone tells the error.
function markInvalid(slot, invalid) {
  const form = slot.closest("form");
  if (!form) return;
  const fields = form.querySelectorAll(slot.dataset.errorFor
    ? '[name="' + slot.dataset.errorFor + '"]'
    : "textarea, select, input:not([type=hidden], [type=checkbox], [type=radio], [type=submit], [type=button], [type=file])");
  if (fields.length !== 1) return;
  if (invalid) fields[0].setAttribute("aria-invalid", "true");
  else fields[0].removeAttribute("aria-invalid");
}

function renderInlineError(slot, message, rawText) {
  if (!slot) return;
  const id = slot.dataset.errorSlot || "inline-error";
  const node = errorDisclosureNode(
    message,
    rawText ? { popoverId: id + "-popover", rawText: rawText } : null,
  );
  if (!rawText) node.classList.add("error-disclosure-plain");
  slot.replaceChildren(node);
  slot.hidden = false;
  markInvalid(slot, true);
}

function clearInlineError(slot) {
  if (!slot) return;
  slot.innerHTML = "";
  slot.hidden = true;
  markInvalid(slot, false);
}

function formSlotOf(elt) {
  const container = elt && elt.closest ? elt.closest("form, .edit-actions") : null;
  return container ? container.querySelector(":scope > [data-error-slot]") : null;
}

function panelSlotOf(elt) {
  const panel = elt && elt.closest ? elt.closest("[data-report-slot]") : null;
  return panel
    ? panel.querySelector('[data-error-slot="' + panel.dataset.reportSlot + '"]')
    : null;
}

function anySlotOf(elt) {
  return panelSlotOf(elt) || formSlotOf(elt);
}

// A refusal of the server can name the field where the person can put it right. The report then
// shows at that field, if the form has a slot for it, because a long form hides one end of itself.
function refusedFieldOf(elt, xhr) {
  const name = xhr && xhr.getResponseHeader("X-Chronicler-Error-Field");
  return name && elt.tagName === "FORM" ? elt.elements.namedItem(name) : null;
}

function fieldSlotOf(field) {
  return field ? field.form.querySelector('[data-error-for="' + field.name + '"]') : null;
}

const NOT_FOUND_STATUS = 404;

// A form in a part goes away with the thing it edits, so "not found" needs a place that stays.
function reportSlotOf(elt, status) {
  if (status === NOT_FOUND_STATUS && elt.closest("[data-part]")) return null;
  return panelSlotOf(elt) || (outcomeOfStatus(status) === "invalid" ? formSlotOf(elt) : null);
}

const DISMISSED_ROLE_FAILURES_KEY = "chronicle.dismissedRoleFailures";
let dismissedRoleFailuresFallback = {};

function readDismissedRoleFailures() {
  try {
    const raw = window.localStorage.getItem(DISMISSED_ROLE_FAILURES_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? parsed : {};
  } catch (_error) {
    return { ...dismissedRoleFailuresFallback };
  }
}

function writeDismissedRoleFailures(map) {
  dismissedRoleFailuresFallback = { ...map };
  try {
    window.localStorage.setItem(DISMISSED_ROLE_FAILURES_KEY, JSON.stringify(map));
  } catch (_error) {}
}

function parsePositiveId(value) {
  if (value === null || value === undefined || typeof value === "boolean") return null;
  if (typeof value === "string") {
    const trimmed = value.trim();
    if (!/^\d+$/.test(trimmed)) return null;
    const num = Number(trimmed);
    return Number.isSafeInteger(num) && num > 0 ? num : null;
  }
  if (typeof value === "number") {
    return Number.isSafeInteger(value) && value > 0 ? value : null;
  }
  return null;
}

function dismissedFailureIdFor(dismissed, role) {
  if (!role || !Object.prototype.hasOwnProperty.call(dismissed, role)) return null;
  return parsePositiveId(dismissed[role]);
}

function isRoleFailureDismissed(dismissed, role, idValue) {
  const watermark = dismissedFailureIdFor(dismissed, role);
  if (watermark === null) return false;
  const currentId = parsePositiveId(idValue);
  if (currentId === null) return false;
  return currentId <= watermark;
}

function dismissRoleFailure(role, idValue) {
  if (!role) return;
  const id = parsePositiveId(idValue);
  if (id === null) return;
  const dismissed = readDismissedRoleFailures();
  const prev = dismissedFailureIdFor(dismissed, role);
  dismissed[role] = prev === null ? id : Math.max(prev, id);
  writeDismissedRoleFailures(dismissed);
  refreshFailureBanner();
}

function syncDegradedBannerVisibility(degraded) {
  if (!degraded) return false;
  const disclosure = degraded.querySelector(".error-disclosure");
  if (!disclosure) return false;
  const roleLines = Array.from(degraded.querySelectorAll(".failure-banner-role"));
  if (roleLines.length === 0) {
    disclosure.hidden = false;
    return true;
  }
  const dismissed = readDismissedRoleFailures();
  let anyVisible = false;
  for (const line of roleLines) {
    const hidden = isRoleFailureDismissed(
      dismissed,
      line.dataset.role,
      line.dataset.failureId,
    );
    line.hidden = hidden;
    if (!hidden) anyVisible = true;
  }
  disclosure.hidden = !anyVisible;
  if (!anyVisible) {
    closeErrorPopover(document.getElementById("failure-banner-popover"));
  }
  return anyVisible;
}

function refreshFailureBanner() {
  const banner = document.getElementById("failure-banner");
  const degraded = document.getElementById("failure-banner-degraded");
  const unreachable = document.getElementById("failure-banner-unreachable");
  if (!banner) return;
  const degradedUp = syncDegradedBannerVisibility(degraded);
  const unreachableUp = !!unreachable && unreachable.innerHTML.trim() !== "";
  banner.hidden = !(degradedUp || unreachableUp);
  banner.classList.toggle("unreachable", unreachableUp);
  banner.setAttribute("role", unreachableUp ? "alert" : "status");
  fireScreenEvent("banner:changed", {
    text: unreachableUp ? unreachable.textContent.trim() : "",
  });
}

function markUnreachable() {
  const unreachable = document.getElementById("failure-banner-unreachable");
  if (!unreachable) return;
  if (unreachable.innerHTML.trim() === "") {
    unreachable.replaceChildren(
      errorDisclosureNode("The engine is unreachable. Nothing you do is being saved.", null),
    );
  }
  refreshFailureBanner();
}

function clearUnreachable() {
  const unreachable = document.getElementById("failure-banner-unreachable");
  if (!unreachable || unreachable.innerHTML.trim() === "") return;
  unreachable.innerHTML = "";
  refreshFailureBanner();
}

// The body is escaped HTML, so only a parse gives the real characters and keeps
// the line break between the two lines.
function plainResponseText(body) {
  if (!body) return "";
  return new DOMParser().parseFromString(body, "text/html").body.textContent.trim();
}

const REFUSED_STATUS = 409;

function outcomeOfStatus(status) {
  if (status === 0) return "none";
  if (status < 400) return "done";
  if (status === REFUSED_STATUS) return "refused";
  return status < 500 ? "invalid" : "failed";
}

function requestAnswer(event) {
  const xhr = event && event.detail ? event.detail.xhr : null;
  const status = xhr ? xhr.status : 0;
  return {
    outcome: outcomeOfStatus(status),
    status: status,
    stamp: xhr ? xhr.getResponseHeader("X-Revision") : null,
  };
}

function noticeElement() {
  return document.getElementById("notice");
}

function noticeShows(place, summary, detail, source) {
  if (place.hidden || place.dataset.source !== source) return false;
  const shownSummary = place.querySelector(".error-disclosure-text");
  const shownDetail = place.querySelector(".error-detail-raw");
  return (
    !!shownSummary &&
    shownSummary.textContent === summary &&
    (shownDetail ? shownDetail.textContent : "") === detail
  );
}

// Rewriting the report would close an open Details and fire the alert again, so a
// notice that already shows it is left alone. The dialog is modal, so it hears the
// summary through `notice:changed`.
function showNotice(summary, detail, source) {
  const place = noticeElement();
  const report = place ? place.querySelector("[data-report]") : null;
  if (!place || !report || noticeShows(place, summary, detail, source)) return;
  renderInlineError(report, summary, detail);
  place.dataset.source = source;
  place.hidden = false;
  fireScreenEvent("notice:changed", { summary: summary });
}

function clearNotice() {
  const place = noticeElement();
  if (!place || place.hidden) return;
  clearInlineError(place.querySelector("[data-report]"));
  delete place.dataset.source;
  place.hidden = true;
  fireScreenEvent("notice:changed", { summary: "" });
}

function reportAnswer(element, xhr) {
  const status = xhr ? xhr.status : 0;
  const outcome = outcomeOfStatus(status);
  if (outcome === "none") {
    markUnreachable();
    return;
  }
  clearUnreachable();
  // dashboard-unsaved.js says at the field, or in its own notice, that a queued save failed.
  if (outcome === "done" || element?.id === "save-queue") return;
  if (xhr && xhr.status === REFUSED_STATUS && xhr.getResponseHeader("X-Chronicler-Card-Conflict") === "1") return;
  const text = plainResponseText(xhr.responseText);
  const [sentence, ...engineLines] = text.split("\n");
  const summary = sentence.trim() || "The server answered " + status + ".";
  const detail = engineLines.join("\n").trim();
  const connected = element && element.isConnected;
  const field = connected ? refusedFieldOf(element, xhr) : null;
  field?.focus();
  const slot = connected ? fieldSlotOf(field) || reportSlotOf(element, status) : null;
  if (slot) {
    renderInlineError(slot, summary, detail);
    // A long form scrolls, and its slot can sit below the visible part of a dialog.
    slot.scrollIntoView({ block: "nearest" });
  } else showNotice(summary, detail, "request");
}

// A detached form never bubbles htmx:afterRequest, so XHR loadend reports late answers.
document.body.addEventListener("htmx:beforeSend", function (evt) {
  const detail = evt.detail;
  const xhr = detail && detail.xhr;
  if (!xhr) return;
  const element = detail.elt;
  xhr.addEventListener("loadend", function () {
    reportAnswer(element, xhr);
  });
});

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  clearNotice();
  clearInlineError(anySlotOf(evt.detail.elt));
  evt.detail.elt.querySelectorAll("[data-error-for]").forEach(clearInlineError);
});

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;
  const dismiss = target.closest("[data-dismiss-role]");
  if (dismiss) {
    const banner = document.getElementById("failure-banner");
    const wasFocused = banner && banner.contains(document.activeElement);
    dismissRoleFailure(dismiss.dataset.dismissRole, dismiss.dataset.dismissId);
    if (wasFocused) {
      const next = document.querySelector(".failure-banner-role:not([hidden]) .failure-banner-dismiss");
      const fallback = next || document.getElementById("main-content");
      if (fallback) fallback.focus();
    }
    return;
  }
  if (!target.closest("[data-close-notice]")) return;
  clearNotice();
  const main = document.getElementById("main-content");
  if (main) main.focus();
});

document.addEventListener("screen:loaded", refreshFailureBanner);
document.addEventListener("DOMContentLoaded", refreshFailureBanner);

function errorToggleOf(popover) {
  return document.querySelector('.error-details-toggle[aria-controls="' + popover.id + '"]');
}

function closeErrorPopover(popover) {
  if (!popover) return;
  popover.hidden = true;
  const toggle = errorToggleOf(popover);
  if (toggle) toggle.setAttribute("aria-expanded", "false");
}

function closeAllErrorPopovers() {
  document
    .querySelectorAll(".error-detail-popover:not([hidden])")
    .forEach(closeErrorPopover);
}

const POPOVER_MARGIN = 8;
const POPOVER_GAP = 6;

// The popover is already shown when this runs, so its width is known.
function positionErrorPopover(popover, toggle) {
  const rect = toggle.getBoundingClientRect();
  const rightmost = window.innerWidth - popover.offsetWidth - POPOVER_MARGIN;
  popover.style.left = Math.max(POPOVER_MARGIN, Math.min(rect.left, rightmost)) + "px";
  const spaceBelow = window.innerHeight - rect.bottom;
  if (spaceBelow < 220) {
    popover.style.bottom = window.innerHeight - rect.top + POPOVER_GAP + "px";
    popover.style.top = "";
    popover.style.maxHeight = "min(320px, " + (rect.top - POPOVER_GAP - POPOVER_MARGIN) + "px)";
  } else {
    popover.style.top = rect.bottom + POPOVER_GAP + "px";
    popover.style.bottom = "";
    popover.style.maxHeight = "min(320px, " + (spaceBelow - POPOVER_GAP - POPOVER_MARGIN) + "px)";
  }
}

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof HTMLElement)) return;
  const toggle = target.closest(".error-details-toggle");
  if (toggle) {
    const popover = document.getElementById(toggle.getAttribute("aria-controls"));
    if (popover) {
      const open = popover.hidden;
      popover.hidden = !open;
      toggle.setAttribute("aria-expanded", String(open));
      if (open) {
        positionErrorPopover(popover, toggle);
      } else {
        closeErrorPopover(popover);
      }
    }
    return;
  }
  if (!target.closest(".error-detail-popover")) closeAllErrorPopovers();
});

// Escape must not also reach the modal dialog, which would close and discard the
// draft that the error is about.
document.addEventListener("keydown", function (evt) {
  if (evt.key !== "Escape") return;
  const anyOpen = document.querySelector(".error-detail-popover:not([hidden])");
  closeAllErrorPopovers();
  if (anyOpen) evt.preventDefault();
});

window.addEventListener("resize", closeAllErrorPopovers);
// The popover has a fixed place in the window, so it closes when its toggle moves away from it.
window.addEventListener(
  "scroll",
  function (evt) {
    document.querySelectorAll(".error-detail-popover:not([hidden])").forEach(function (popover) {
      const toggle = errorToggleOf(popover);
      if (!toggle || evt.target.contains(toggle)) closeErrorPopover(popover);
    });
  },
  true,
);

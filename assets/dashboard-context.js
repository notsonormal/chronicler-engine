const DEFAULT_CONTEXT_SLICE = "characters";
let selectedContextSlice = DEFAULT_CONTEXT_SLICE;
const openContextItems = new Set();
let pendingContextReset = false;

function resetContextViewState() {
  selectedContextSlice = DEFAULT_CONTEXT_SLICE;
  openContextItems.clear();
  pendingContextReset = true;
}

function selectContextSlice(panel, sliceKind) {
  if (!panel) return;
  const buttons = Array.from(panel.querySelectorAll("[data-context-slice]"));
  const panels = Array.from(panel.querySelectorAll("[data-context-panel]"));
  if (buttons.length === 0 || panels.length === 0) return;

  const hasTarget = buttons.some((b) => b.dataset.contextSlice === sliceKind);
  const chosen = hasTarget ? sliceKind : DEFAULT_CONTEXT_SLICE;
  selectedContextSlice = chosen;

  buttons.forEach((btn) => {
    btn.setAttribute("aria-pressed", btn.dataset.contextSlice === chosen ? "true" : "false");
  });
  panels.forEach((sec) => {
    sec.hidden = sec.dataset.contextPanel !== chosen;
  });
}

function syncOpenContextItems(panel) {
  if (!panel) return;
  panel.querySelectorAll(".context-item-details").forEach((details) => {
    if (!details.id) return;
    if (details.open) openContextItems.add(details.id);
    else openContextItems.delete(details.id);
  });
}

function applyContextViewState(panel, forceReset) {
  if (!panel) return;
  selectContextSlice(panel, selectedContextSlice);
  panel.querySelectorAll(".context-item-details").forEach((details) => {
    if (!details.id) return;
    if (forceReset) {
      details.open = false;
      return;
    }
    if (openContextItems.has(details.id)) details.open = true;
    else if (details.open) openContextItems.add(details.id);
  });
}

document.addEventListener("click", function (event) {
  const modeBtn = event.target.closest('[data-part="context"] [data-context-mode]');
  if (modeBtn) {
    const targetMode = modeBtn.dataset.contextMode === "sent" ? "sent" : "next";
    const currentMode = screenRoot.dataset.contextMode === "sent" ? "sent" : "next";
    if (targetMode === currentMode) return;
    if (targetMode === "sent") screenRoot.dataset.contextMode = "sent";
    else delete screenRoot.dataset.contextMode;
    resetContextViewState();
    forgetScreenStamp();
    askNow();
    return;
  }
  const btn = event.target.closest('[data-part="context"] [data-context-slice]');
  if (!btn) return;
  const panel = btn.closest('[data-part="context"]');
  if (!panel) return;
  selectContextSlice(panel, btn.dataset.contextSlice);
});

document.addEventListener(
  "toggle",
  function (event) {
    const details = event.target;
    if (!details || details.tagName !== "DETAILS") return;
    if (!details.classList.contains("context-item-details") || !details.id) return;
    if (!details.closest('[data-part="context"]')) return;
    if (details.open) openContextItems.add(details.id);
    else openContextItems.delete(details.id);
  },
  true,
);

document.addEventListener("screen:beforemorph", function (event) {
  if (!event.detail) return;
  if (event.detail.activeGameChanged) {
    resetContextViewState();
    return;
  }
  if (pendingContextReset || !event.detail.parts.includes("context")) return;
  const panel = document.querySelector('[data-part="context"]');
  syncOpenContextItems(panel);
});

document.addEventListener("screen:loaded", function (event) {
  if (!event.detail || !event.detail.parts.includes("context")) return;
  const panel = document.querySelector('[data-part="context"]');
  const forceReset = pendingContextReset;
  pendingContextReset = false;
  applyContextViewState(panel, forceReset);
});

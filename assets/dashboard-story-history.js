let pendingHistoryJump = null;
let pendingHistoryPageScroll = false;
let historyHighlightTimer = null;

function jumpToStoryHistoryTarget(index, page, isMemory) {
  if (!index || !page) return;
  pendingHistoryPageScroll = false;
  pendingHistoryJump = isMemory
    ? '[data-mw-index="' + index + '"]'
    : '[data-msg-index="' + index + '"]';
  screenRoot.dataset.historyPage = String(page);
  forgetScreenStamp();
  askNow();
}

function clearStoryHistoryHighlight() {
  if (historyHighlightTimer !== null) {
    clearTimeout(historyHighlightTimer);
    historyHighlightTimer = null;
  }
  document
    .querySelectorAll('[data-part="story-history"] .is-highlighted')
    .forEach((el) => el.classList.remove("is-highlighted"));
}

document.addEventListener("click", function (event) {
  const btn = event.target.closest('[data-part="story-history"] [data-history-page]');
  if (!btn || btn.getAttribute("aria-disabled") === "true") return;
  const nextPage = btn.dataset.historyPage;
  if (!nextPage) return;
  pendingHistoryJump = null;
  pendingHistoryPageScroll = true;
  screenRoot.dataset.historyPage = nextPage;
  forgetScreenStamp();
  askNow();
});

document.addEventListener("click", function (event) {
  const track = event.target.closest(
    '[data-part="story-history"] .story-history-scrubber-track',
  );
  if (!track) return;
  const eventMarker = event.target.closest("[data-jump-index]");
  if (eventMarker) {
    jumpToStoryHistoryTarget(
      Number(eventMarker.dataset.jumpIndex),
      eventMarker.dataset.jumpPage,
      false,
    );
    return;
  }
  const memoryMarker = event.target.closest("[data-jump-memory]");
  if (memoryMarker) {
    jumpToStoryHistoryTarget(
      Number(memoryMarker.dataset.jumpMemory),
      memoryMarker.dataset.jumpPage,
      true,
    );
    return;
  }
  const total = Number(track.dataset.totalMessages);
  const pageSize = Number(track.dataset.pageSize) || 50;
  if (!total) return;
  const rect = track.getBoundingClientRect();
  const ratio =
    rect.width > 0
      ? Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width))
      : 0;
  const targetIndex = Math.max(
    1,
    Math.min(total, Math.floor(ratio * total) + 1),
  );
  const targetPage = String(Math.floor((targetIndex - 1) / pageSize) + 1);
  jumpToStoryHistoryTarget(targetIndex, targetPage, false);
});

document.addEventListener("mousemove", function (event) {
  const track = event.target.closest(
    '[data-part="story-history"] .story-history-scrubber-track',
  );
  if (!track) return;
  const panel = track.closest('[data-part="story-history"]');
  const tooltip = panel && panel.querySelector(".story-history-scrubber-tooltip");
  const readout = panel && panel.querySelector(".story-history-scrubber-readout");
  if (!tooltip || !readout) return;

  const rect = track.getBoundingClientRect();
  const ratio =
    rect.width > 0
      ? Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width))
      : 0;
  const clampedPct = Math.max(6, Math.min(94, ratio * 100));

  const marker = event.target.closest("[data-tooltip]");
  if (marker) {
    const text = marker.dataset.tooltip || "";
    tooltip.textContent = text;
    tooltip.style.left = clampedPct + "%";
    tooltip.hidden = false;
    readout.textContent = text;
    return;
  }

  const total = Number(track.dataset.totalMessages);
  if (!total) return;
  const idx = Math.max(1, Math.min(total, Math.floor(ratio * total) + 1));
  const band = Array.from(
    track.querySelectorAll(".story-history-band"),
  ).find(
    (el) => idx >= Number(el.dataset.start) && idx <= Number(el.dataset.end),
  );
  const label = band ? band.dataset.label : "";
  const text = label ? "#" + idx + " · " + label : "#" + idx;
  tooltip.textContent = text;
  tooltip.style.left = clampedPct + "%";
  tooltip.hidden = false;
  readout.textContent = text;
});

document.addEventListener(
  "mouseleave",
  function (event) {
    const target = event.target;
    if (
      !(target instanceof Element) ||
      !target.matches(".story-history-scrubber-track")
    ) {
      return;
    }
    const panel = target.closest('[data-part="story-history"]');
    const tooltip = panel && panel.querySelector(".story-history-scrubber-tooltip");
    const readout = panel && panel.querySelector(".story-history-scrubber-readout");
    if (tooltip) tooltip.hidden = true;
    if (readout && readout.dataset.defaultReadout) {
      readout.textContent = readout.dataset.defaultReadout;
    }
  },
  true,
);

document.addEventListener("keydown", function (event) {
  const track = event.target.closest(
    '[data-part="story-history"] .story-history-scrubber-track',
  );
  if (!track) return;
  const currentPage = Number(track.dataset.currentPage) || 1;
  const totalPages = Number(track.dataset.totalPages) || 1;
  if (event.key === "ArrowRight" && currentPage < totalPages) {
    event.preventDefault();
    pendingHistoryJump = null;
    pendingHistoryPageScroll = true;
    screenRoot.dataset.historyPage = String(currentPage + 1);
    forgetScreenStamp();
    askNow();
  } else if (event.key === "ArrowLeft" && currentPage > 1) {
    event.preventDefault();
    pendingHistoryJump = null;
    pendingHistoryPageScroll = true;
    screenRoot.dataset.historyPage = String(currentPage - 1);
    forgetScreenStamp();
    askNow();
  }
});

document.addEventListener("screen:loaded", function (event) {
  if (!event.detail.parts.includes("story-history")) return;
  const panel = document.querySelector('[data-part="story-history"]');
  if (!panel) return;
  if (pendingHistoryJump) {
    const selector = pendingHistoryJump;
    pendingHistoryJump = null;
    const target = panel.querySelector(selector);
    if (target) {
      clearStoryHistoryHighlight();
      target.scrollIntoView({ behavior: "auto", block: "center" });
      target.classList.add("is-highlighted");
      historyHighlightTimer = setTimeout(clearStoryHistoryHighlight, 2400);
    }
    return;
  }
  if (pendingHistoryPageScroll) {
    pendingHistoryPageScroll = false;
    const stream = panel.querySelector(".story-history-stream");
    if (stream) stream.scrollTop = 0;
  }
});

document.addEventListener("screen:beforemorph", function (event) {
  if (event.detail && event.detail.activeGameChanged) {
    pendingHistoryJump = null;
    pendingHistoryPageScroll = false;
    clearStoryHistoryHighlight();
  }
});

document.addEventListener("screen:cleared", function (event) {
  if (event.detail.parts.includes("story-history")) {
    pendingHistoryJump = null;
    pendingHistoryPageScroll = false;
    clearStoryHistoryHighlight();
  }
});

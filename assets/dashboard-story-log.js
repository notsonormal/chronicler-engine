const noticeClearTimers = new WeakMap();

function scheduleNoticeClear(element, onClear, delayMs) {
  const pending = noticeClearTimers.get(element);
  if (pending !== undefined) clearTimeout(pending);
  noticeClearTimers.set(
    element,
    setTimeout(() => {
      noticeClearTimers.delete(element);
      onClear();
    }, delayMs)
  );
}

let editState = null;

function autoResizeTextarea(textarea) {
  const log = storyLogRoot();
  const beforeScrollTop = log ? log.scrollTop : 0;
  // Setting height to "auto" transiently shrinks the textarea, clamping #story-log.scrollTop downward before height is restored.
  textarea.style.height = "auto";
  // scrollHeight excludes borders while border-box height includes them, so add border to prevent an inner scrollbar.
  const border = textarea.offsetHeight - textarea.clientHeight;
  textarea.style.height = textarea.scrollHeight + border + "px";
  if (log) {
    log.scrollTop = beforeScrollTop;
    storyLogLastScrollTop = log.scrollTop;
  }
}

function storyLogRoot() {
  return document.getElementById("story-log");
}

// The edit lock sits on the root because a load morphs only its children.
function lockEditing() {
  const root = storyLogRoot();
  if (root) root.setAttribute("data-editing-entry", "");
}

function unlockEditing() {
  const root = storyLogRoot();
  if (root) root.removeAttribute("data-editing-entry");
}

document.addEventListener(
  "click",
  function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;
    const locked = target.closest(
      "#story-log[data-editing-entry] :is(.edit-btn, .swipe-controls .action-btn)",
    );
    if (!locked) return;
    evt.preventDefault();
    evt.stopPropagation();
  },
  true,
);

function showEditForm(id) {
  if (editState !== null) return;
  const entry = document.querySelector(`[data-id="${id}"]`);
  if (!entry) return;
  const log = storyLogRoot();
  editState = {
    id: id,
    text: null,
    pinnedToBottom: !!log && storyLogPinned(log),
    focusScrollTop: null,
  };
  const textSpan = entry.querySelector(".text");

  const rawText = entry.getAttribute("data-raw-text") || "";
  editState.text = textSpan.innerHTML;

  textSpan.innerHTML = "";
  const textarea = document.createElement("textarea");
  textarea.id = "edit-textarea";
  textarea.name = "text";
  textarea.className = "edit-textarea";
  textarea.textContent = rawText;
  textSpan.appendChild(textarea);
  autoResizeTextarea(textarea);

  textarea.addEventListener("input", function () {
    autoResizeTextarea(this);
  });
  textarea.addEventListener("keydown", function (evt) {
    if (evt.key === "Escape") {
      evt.preventDefault();
      cancelEdit();
    } else if (evt.key === "Enter" && (evt.ctrlKey || evt.metaKey)) {
      evt.preventDefault();
      if (editState === null) return;
      entry.querySelector(".save-btn").click();
    }
  });

  // A load skips the entry in edit, so new narration shows around the draft.
  entry.setAttribute("data-editing", "");
  entry.setAttribute("data-draft-game", screenRoot.dataset.game || "");
  lockEditing();
  const beforeFocusScrollTop = log ? log.scrollTop : null;
  textarea.focus();
  if (log) {
    if (beforeFocusScrollTop !== null && log.scrollTop !== beforeFocusScrollTop) {
      editState.focusScrollTop = log.scrollTop;
    }
    storyLogLastScrollTop = log.scrollTop;
  }
}

function clearEditState(reload = true) {
  document
    .querySelectorAll("#story-log [data-editing], #story-log [data-draft-game]")
    .forEach((entry) => {
      entry.removeAttribute("data-editing");
      entry.removeAttribute("data-draft-game");
    });
  editState = null;
  if (typeof clearStoryToken === "function") clearStoryToken();
  if (reload) {
    forgetScreenStamp();
    askNow();
  }
}

function revertEdit(reload = true) {
  if (editState === null) {
    clearEditState(false);
    unlockEditing();
    return;
  }
  const wasPinned = editState.pinnedToBottom;
  const entry = document.querySelector(`[data-id="${editState.id}"]`);
  if (entry) {
    const textSpan = entry.querySelector(".text");
    textSpan.innerHTML = editState.text;
  }
  setStoryLogPinnedToBottom(wasPinned);
  clearEditState(reload);
  unlockEditing();
  const log = storyLogRoot();
  if (log) {
    if (wasPinned) returnStoryLogToItsBottom(log);
    else storyLogLastScrollTop = log.scrollTop;
  }
}

function cancelEdit() {
  if (editState === null) return;
  const entryId = editState.id;
  revertEdit();
  const entry = document.querySelector(`[data-id="${entryId}"]`);
  const editBtn = entry ? entry.querySelector(".edit-btn") : null;
  if (editBtn) editBtn.focus({ preventScroll: true });
}

// Wait for the morph before unlocking so a new editor cannot open while the old textarea is still in the DOM.
function onEditSaved(event) {
  if (editState === null) return;
  const answer = requestAnswer(event);
  if (answer.outcome === "refused" || answer.outcome === "invalid") return;
  if (answer.outcome !== "done") {
    revertEdit();
    return;
  }
  const wasPinned = editState.pinnedToBottom;
  setStoryLogPinnedToBottom(wasPinned);
  clearEditState();
  afterScreenShows(answer.stamp).then(unlockEditing);
}

function announceSwipeRestore() {
  const notice = document.getElementById("restore-notice");
  if (!notice) return;
  const counter = document.querySelector("#story-log .swipe-counter");
  const label = counter ? counter.textContent.trim() : "";
  notice.textContent = label ? `Restored swipe ${label}` : "Swipe restored";
  scheduleNoticeClear(notice, () => {
    notice.textContent = "";
  }, 4000);
}

function onSwipeSwitched(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "done") afterScreenShows(answer.stamp).then(announceSwipeRestore);
}

function focusAfterLogDelete() {
  const entries = document.querySelectorAll("#story-log .log-entry[data-id]");
  const lastEntry = entries.length ? entries[entries.length - 1] : null;
  const landing =
    (lastEntry && lastEntry.querySelector(".edit-btn")) ||
    document.getElementById("command-input");
  if (landing) landing.focus({ preventScroll: true });
  const log = storyLogRoot();
  if (log && storyLogPinnedToBottom && editState === null) {
    returnStoryLogToItsBottom(log);
  }
}

function onMessageDeleted(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "done") afterScreenShows(answer.stamp).then(focusAfterLogDelete);
}

const STORY_LOG_BOTTOM_SLACK_PX = 8;
let storyLogSwapStart = null;
let storyLogPrependAnchor = null;
let storyLogPinnedToBottom = false;
let storyLogLastFollowPosition = null;
let storyLogLastScrollTop = null;

function topVisibleStoryEntry(log) {
  const logRect = log.getBoundingClientRect();
  const entries = log.querySelectorAll(".log-entry[data-id]");
  if (!entries.length) return null;
  for (const entry of entries) {
    const rect = entry.getBoundingClientRect();
    if (rect.bottom > logRect.top && rect.top < logRect.bottom) {
      return { id: entry.dataset.id, offset: rect.top - logRect.top };
    }
  }
  const first = entries[0];
  return { id: first.dataset.id, offset: first.getBoundingClientRect().top - logRect.top };
}

document.addEventListener("click", function (event) {
  const btn = event.target.closest("#story-log .load-earlier-btn");
  if (!btn) return;
  const earlierFrom = btn.dataset.earlierFrom;
  if (!earlierFrom) return;
  const log = storyLogRoot();
  const anchor = log ? topVisibleStoryEntry(log) : null;
  storyLogPrependAnchor = anchor
    ? { id: anchor.id, offset: anchor.offset, targetFrom: earlierFrom }
    : { id: null, offset: 0, targetFrom: earlierFrom };
  setStoryLogPinnedToBottom(false);
  screenRoot.dataset.storyFrom = earlierFrom;
  if (typeof clearStoryToken === "function") clearStoryToken();
  forgetScreenStamp();
  askNow();
});

// CSS reads data-pinned-to-bottom on the root (the unmorphed scroll container) to toggle overflow-anchor.
function setStoryLogPinnedToBottom(pinned) {
  storyLogPinnedToBottom = pinned;
  const root = storyLogRoot();
  if (root) root.toggleAttribute("data-pinned-to-bottom", pinned);
}

function storyLogIsAtBottom(log) {
  return (
    log.scrollHeight - log.scrollTop - log.clientHeight <=
    STORY_LOG_BOTTOM_SLACK_PX
  );
}

function storyLogPinned(log) {
  return storyLogPinnedToBottom || storyLogIsAtBottom(log);
}

function storyLogCanScroll(log) {
  return log.scrollHeight > log.clientHeight;
}

// Surrounding layout settles after the swap, so an immediate scroll assignment can clamp to 0 before the log overflows.
const STORY_LOG_FOLLOW_TIMEOUT_MS = 1000;

function storyLogWriteBottom(log) {
  const before = log.scrollTop;
  log.scrollTop = log.scrollHeight;
  if (log.scrollTop !== before) storyLogLastFollowPosition = log.scrollTop;
  storyLogLastScrollTop = log.scrollTop;
}

function followStoryLogBottom(log) {
  setStoryLogPinnedToBottom(true);
  storyLogWriteBottom(log);
  if (storyLogCanScroll(log)) return;
  const deadline = performance.now() + STORY_LOG_FOLLOW_TIMEOUT_MS;
  const retry = () => {
    if (editState !== null || !storyLogPinnedToBottom) return;
    if (storyLogCanScroll(log)) {
      storyLogWriteBottom(log);
      return;
    }
    if (performance.now() < deadline) requestAnimationFrame(retry);
  };
  requestAnimationFrame(retry);
}

// Pin state must be recorded on scroll before DOM growth, because image load and resize callbacks see the already-grown scrollHeight.
function pinStoryLogToItsScrollPosition(evt) {
  const log = storyLogRoot();
  if (!log || evt.target !== log) return;
  // Programmatic scrollTop writes queue an async scroll event during which an image can grow
  // scrollHeight; consume the saved offset once so returning to it later does not falsely pin.
  const writesTheFollow =
    storyLogLastFollowPosition !== null &&
    log.scrollTop === storyLogLastFollowPosition;
  storyLogLastFollowPosition = null;
  const atBottom = storyLogIsAtBottom(log);
  if (editState !== null) {
    // Focusing #edit-textarea can synchronously scroll it into view and queue an async scroll event that would falsely unpin.
    const matchesFocusScroll =
      editState.focusScrollTop !== null &&
      log.scrollTop === editState.focusScrollTop;
    editState.focusScrollTop = null;
    if (matchesFocusScroll && !atBottom) {
      storyLogLastScrollTop = log.scrollTop;
      return;
    }
  }
  const wasPinned =
    editState !== null ? editState.pinnedToBottom : storyLogPinnedToBottom;
  // Layout growth (e.g., narrowing the viewport) fires scroll before ResizeObserver runs; non-decreasing scrollTop is not a scroll-up.
  const keptByLayout =
    wasPinned &&
    storyLogLastScrollTop !== null &&
    log.scrollTop >= storyLogLastScrollTop;
  const pinned = atBottom || writesTheFollow || keptByLayout;
  if (editState !== null) editState.pinnedToBottom = pinned;
  setStoryLogPinnedToBottom(pinned);
  storyLogLastScrollTop = log.scrollTop;
  if (editState === null && pinned && !atBottom) returnStoryLogToItsBottom(log);
}

// Skip subpixel writes that may raise no scroll event and leave storyLogLastFollowPosition armed.
function returnStoryLogToItsBottom(log) {
  if (log.scrollHeight - log.scrollTop - log.clientHeight > 0.5) storyLogWriteBottom(log);
  else storyLogLastScrollTop = log.scrollTop;
}

function followStoryLogBottomWhenAnImageSettles(evt) {
  if (!storyLogPinnedToBottom || editState !== null) return;
  const image = evt.target;
  if (!(image instanceof HTMLImageElement)) return;
  const log = storyLogRoot();
  if (!log || !log.contains(image)) return;
  returnStoryLogToItsBottom(log);
}

document.addEventListener("scroll", pinStoryLogToItsScrollPosition, true);
document.addEventListener("load", followStoryLogBottomWhenAnImageSettles, true);
document.addEventListener("error", followStoryLogBottomWhenAnImageSettles, true);

document.addEventListener("screen:beforemorph", function (evt) {
  const log = storyLogRoot();
  if (!log || !evt.detail.parts.includes("story-log")) return;
  if (evt.detail.activeGameChanged) {
    storyLogPrependAnchor = null;
  }
  const isPrepending =
    !!storyLogPrependAnchor &&
    screenRoot.dataset.storyFrom === storyLogPrependAnchor.targetFrom;
  storyLogSwapStart = {
    wasPinned: isPrepending ? false : storyLogPinned(log),
    prependAnchor: isPrepending ? storyLogPrependAnchor : null,
  };
  if (isPrepending) {
    storyLogPrependAnchor = null;
    setStoryLogPinnedToBottom(false);
  }
  storyLogLastScrollTop = log.scrollTop;
});

document.addEventListener("screen:loaded", function (evt) {
  const start = storyLogSwapStart;
  storyLogSwapStart = null;
  const log = storyLogRoot();
  if (!start || !log || !evt.detail.parts.includes("story-log")) return;
  if (start.prependAnchor) {
    const anchor = start.prependAnchor;
    if (anchor.id) {
      const entry = log.querySelector(`.log-entry[data-id="${CSS.escape(anchor.id)}"]`);
      if (entry) {
        const newOffset = entry.getBoundingClientRect().top - log.getBoundingClientRect().top;
        log.scrollTop += newOffset - anchor.offset;
      }
    }
    setStoryLogPinnedToBottom(false);
    storyLogLastScrollTop = log.scrollTop;
    return;
  }
  if (editState !== null) {
    storyLogLastScrollTop = log.scrollTop;
    return;
  }
  if (start.wasPinned) {
    followStoryLogBottom(log);
    return;
  }
  setStoryLogPinnedToBottom(storyLogIsAtBottom(log));
  storyLogLastScrollTop = log.scrollTop;
});

document.addEventListener("screen:cleared", function () {
  editState = null;
  setStoryLogPinnedToBottom(false);
  storyLogLastFollowPosition = null;
  storyLogSwapStart = null;
  storyLogPrependAnchor = null;
  storyLogLastScrollTop = null;
  unlockEditing();
});

// Observe #options-dock separately because ResizeObserver on #story-log ignores child height changes.
const storyLogRootElement = storyLogRoot();
if (storyLogRootElement) {
  const keepBottom = function () {
    if (storyLogPinnedToBottom && editState === null) {
      returnStoryLogToItsBottom(storyLogRootElement);
    } else {
      storyLogLastScrollTop = storyLogRootElement.scrollTop;
    }
  };
  const observer = new ResizeObserver(keepBottom);
  observer.observe(storyLogRootElement);
  const optionsDock = storyLogRootElement.querySelector("#options-dock");
  if (optionsDock) observer.observe(optionsDock);
}

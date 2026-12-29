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
  textarea.style.height = "auto";
  // `box-sizing: border-box` excludes the border from `height`, so add it
  // back or the textarea overflows and grows its own scrollbar.
  const border = textarea.offsetHeight - textarea.clientHeight;
  textarea.style.height = textarea.scrollHeight + border + "px";
}

// The edit lock sits on the root because a load morphs only its children.
function storyLogRoot() {
  return document.getElementById("story-log");
}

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
  editState = { id: id, text: null };
  const entry = document.querySelector(`[data-id="${id}"]`);
  if (entry) {
    const textSpan = entry.querySelector(".text");

    // The save round-trips the original markdown, so the textarea takes the raw text.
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
    textarea.focus();
  }
}

function clearEditState() {
  document
    .querySelectorAll("#story-log [data-editing]")
    .forEach((entry) => {
      entry.removeAttribute("data-editing");
      entry.removeAttribute("data-draft-game");
    });
  editState = null;
  forgetScreenStamp();
  askNow();
}

function revertEdit() {
  if (editState === null) return;
  const entry = document.querySelector(`[data-id="${editState.id}"]`);
  if (entry) {
    const textSpan = entry.querySelector(".text");
    textSpan.innerHTML = editState.text;
  }
  clearEditState();
  unlockEditing();
}

function cancelEdit() {
  if (editState === null) return;
  const entryId = editState.id;
  revertEdit();
  const entry = document.querySelector(`[data-id="${entryId}"]`);
  const editBtn = entry ? entry.querySelector(".edit-btn") : null;
  if (editBtn) editBtn.focus();
}

// The lock of a done Save is released only once the screen shows the saved entry, so a
// second editor cannot open on a stale textarea.
function onEditSaved(event) {
  if (editState === null) return;
  const answer = requestAnswer(event);
  if (answer.outcome === "refused" || answer.outcome === "invalid") return;
  if (answer.outcome !== "done") {
    revertEdit();
    return;
  }
  clearEditState();
  afterScreenShows(answer.stamp).then(unlockEditing);
}

// A restored swipe leaves no state signal, so the restore is announced explicitly.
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

// The Delete control lives on the last entry, so the swap replaces the node that had
// focus. The entry that becomes the last one carries the equivalent controls.
function focusAfterLogDelete() {
  const entries = document.querySelectorAll("#story-log .log-entry[data-id]");
  const lastEntry = entries.length ? entries[entries.length - 1] : null;
  const landing =
    (lastEntry && lastEntry.querySelector(".edit-btn")) ||
    document.getElementById("command-input");
  if (landing) landing.focus();
}

function onMessageDeleted(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "done") afterScreenShows(answer.stamp).then(focusAfterLogDelete);
}

// A load morphs the log in place, so a new entry would land below the fold.
const STORY_LOG_BOTTOM_SLACK_PX = 8;
let storyLogSwapStart = null;
let storyLogPinnedToBottom = false;
let storyLogLastFollowPosition = null;

// The attribute tells the stylesheet when the follow owns the log's position. It sits on
// the root because a load morphs only its children.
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

function storyLogSavedEntryCount(log) {
  return log.querySelectorAll(".log-entry[data-id]").length;
}

function storyLogShowsMemoryLine(log) {
  return !!log.querySelector(".story-memory-line");
}

function storyLogPendingEntryCount(log) {
  return log.querySelectorAll(".log-entry[data-pending]").length;
}

function storyLogOptionsContent(log) {
  const dock = log.querySelector("#options-dock");
  if (!dock) return "";
  return dock.childElementCount + "|" + dock.textContent;
}

function storyLogCanScroll(log) {
  return log.scrollHeight > log.clientHeight;
}

// The log's box settles only once the layout around it has loaded, so a scroll
// assignment made in the swap or in the next frame can measure a log that does not
// overflow yet and clamp to the top. The follow retries each frame until the box can
// hold the bottom.
const STORY_LOG_FOLLOW_TIMEOUT_MS = 1000;

function storyLogWriteBottom(log) {
  log.scrollTop = log.scrollHeight;
  storyLogLastFollowPosition = log.scrollTop;
}

function followStoryLogBottom(log) {
  setStoryLogPinnedToBottom(true);
  storyLogWriteBottom(log);
  if (storyLogCanScroll(log)) return;
  const deadline = performance.now() + STORY_LOG_FOLLOW_TIMEOUT_MS;
  const retry = () => {
    // An edit opened meanwhile owns the log's position.
    if (editState !== null) return;
    if (storyLogCanScroll(log)) {
      storyLogWriteBottom(log);
      return;
    }
    if (performance.now() < deadline) requestAnimationFrame(retry);
  };
  requestAnimationFrame(retry);
}

// The pin holds the answer of "at its end" from before the growth that follows it. A
// check made when an image's event runs measures the log that the image already grew.
// The player's scroll owns the pin, and a follow sets it.
function pinStoryLogToItsScrollPosition(evt) {
  const log = storyLogRoot();
  if (!log || evt.target !== log) return;
  // A write of a follow reports itself as a scroll event, and an image can grow the log
  // before that event runs: the equality keeps the pin that the follow set. It holds for
  // that one event, so a player who later lands on the position of an old follow scrolls
  // the log and does not pin it. A player who comes back to the end pins it again, even
  // when the log has not grown.
  const writesTheFollow = log.scrollTop === storyLogLastFollowPosition;
  if (writesTheFollow) storyLogLastFollowPosition = null;
  setStoryLogPinnedToBottom(storyLogIsAtBottom(log) || writesTheFollow);
}

// A write that moves nothing raises no scroll event, so it would leave the follow position
// armed for a later scroll of the player.
function returnStoryLogToItsBottom(log) {
  if (log.scrollHeight - log.scrollTop - log.clientHeight > 0.5) storyLogWriteBottom(log);
}

// A picture of the World's author has no size until it loads or fails, so the log grows
// after the follow of the swap has given up. An entry in edit owns the log's position.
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
  storyLogSwapStart = {
    atBottom: storyLogIsAtBottom(log),
    scrollHeight: log.scrollHeight,
    savedEntries: storyLogSavedEntryCount(log),
    memoryLine: storyLogShowsMemoryLine(log),
    pendingEntries: storyLogPendingEntryCount(log),
    options: storyLogOptionsContent(log),
  };
});

document.addEventListener("screen:loaded", function (evt) {
  const start = storyLogSwapStart;
  storyLogSwapStart = null;
  const log = storyLogRoot();
  if (!start || !log || !evt.detail.parts.includes("story-log")) return;
  if (editState !== null) return;
  const addsSavedEntry = storyLogSavedEntryCount(log) > start.savedEntries;
  const addsMemoryLine = !start.memoryLine && storyLogShowsMemoryLine(log);
  const addsPendingEntry = storyLogPendingEntryCount(log) > start.pendingEntries;
  const optionsChanged = storyLogOptionsContent(log) !== start.options;
  if (
    start.atBottom &&
    (addsSavedEntry || addsMemoryLine || addsPendingEntry || optionsChanged)
  ) {
    followStoryLogBottom(log);
    return;
  }
  // A swipe, a saved edit or a retrigger loads a longer text into an entry that the log
  // already holds, so no follow runs and the end of the log moves below the position the
  // player reads. The pin of the follow before that load no longer holds. A load that
  // changed only the Options keeps it, and the observer on the dock moves the log.
  setStoryLogPinnedToBottom(
    storyLogIsAtBottom(log) ||
      (start.atBottom && log.scrollHeight <= start.scrollHeight)
  );
});

document.addEventListener("screen:cleared", function () {
  editState = null;
  setStoryLogPinnedToBottom(false);
  storyLogLastFollowPosition = null;
  unlockEditing();
});

// The log's box changes without a swap when the Rewrite panel narrows the log, and the
// Options dock inside it changes the height of the content. A log at its end keeps its
// end, so the last Narration and the Options stay in view. The observers come last, so
// that a throw here cannot drop the listeners above.
const storyLogRootElement = storyLogRoot();
if (storyLogRootElement) {
  const keepBottom = function () {
    if (!storyLogPinnedToBottom || editState !== null) return;
    returnStoryLogToItsBottom(storyLogRootElement);
  };
  new ResizeObserver(keepBottom).observe(storyLogRootElement);
  const optionsElement = storyLogRootElement.querySelector("#options-dock");
  if (optionsElement) new ResizeObserver(keepBottom).observe(optionsElement);
}

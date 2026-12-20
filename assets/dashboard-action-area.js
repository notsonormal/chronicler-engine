let actionAreaState = {
  checking: false,
  pending: 0,
  preview: false,
};

function reduceActionArea(state, event) {
  switch (event.type) {
    case "checkStarted":
      return { checking: true, pending: state.pending, preview: state.preview };
    case "checkFailed":
      return { checking: false, pending: state.pending, preview: state.preview };
    case "checkDone":
      return {
        checking: false,
        pending: event.preview ? state.pending : state.pending + 1,
        preview: event.preview,
      };
    case "previewSendDone":
      return { checking: state.checking, pending: state.pending + 1, preview: false };
    case "previewClosed":
      return { checking: state.checking, pending: state.pending, preview: false };
    case "pendingStarted":
      return { checking: state.checking, pending: state.pending + 1, preview: state.preview };
    case "pendingEnded":
      return {
        checking: state.checking,
        pending: Math.max(0, state.pending - 1),
        preview: state.preview,
      };
    default:
      return state;
  }
}

function endPending() {
  moveActionArea({ type: "pendingEnded" });
  giveBackAnUnsavedAction();
}

const unsavedActions = new Map();

function lastStoryEntryId() {
  const log = document.getElementById("story-log");
  if (!log) return null;
  const entries = log.querySelectorAll(".log-entry[data-id]");
  return entries.length === 0 ? null : entries[entries.length - 1].dataset.id;
}

function gameOfRequest(event) {
  const headers = event.detail.requestConfig && event.detail.requestConfig.headers;
  return (headers && headers[GAME_HEADER]) || screenRoot.dataset.game || "";
}

function rememberUnsavedAction(event, text) {
  const game = gameOfRequest(event);
  if (game !== (screenRoot.dataset.game || "")) return;
  unsavedActions.set(game, {
    text: text,
    lastEntryId: lastStoryEntryId(),
    stopInFlight: false,
    stopped: false,
  });
}

// A screen poll can show idle before the Stop response arrives, so hold the entry until it settles.
function onStopBeforeRequest(event) {
  const action = unsavedActions.get(gameOfRequest(event));
  if (action) action.stopInFlight = true;
}

function onStopAfterRequest(event) {
  const action = unsavedActions.get(gameOfRequest(event));
  if (!action) return;
  action.stopInFlight = false;
  if (requestAnswer(event).outcome === "done") action.stopped = true;
  giveBackAnUnsavedAction();
}

function giveBackAnUnsavedAction() {
  const game = screenRoot.dataset.game || "";
  const action = unsavedActions.get(game);
  if (!action || action.stopInFlight) return;
  if (actionAreaState.pending > 0 || statusIsGenerating() || statusIsAutoplay()) return;
  if (
    !document.getElementById("story-log") ||
    document.querySelector("#story-log .log-entry[data-pending]")
  ) {
    return;
  }
  unsavedActions.delete(game);
  if (lastStoryEntryId() !== action.lastEntryId) return;
  if (!action.stopped && endedWithItsEffect(action)) return;
  const input = commandInput();
  if (!input || input.value !== "") return;
  input.value = action.text;
  syncCommandDraft();
}

// A Job that ended on its own without a new story entry has failed, even when its failure
// line could not be saved. Only /options ends that way when it works: its set is the effect.
function endedWithItsEffect(action) {
  if (statusShows("failed")) return false;
  const dock = document.getElementById("options-dock");
  return (
    /^\s*\/options(\s|$)/i.test(action.text) &&
    !(dock && dock.querySelector(".options-notice"))
  );
}

function endPendingWhenScreenShows(stamp) {
  afterScreenShows(stamp).then(endPending);
}

function statusShows(state) {
  const statusDisplay = document.getElementById("status-display");
  return !!(
    statusDisplay && statusDisplay.querySelector('[data-status="' + state + '"]')
  );
}

function commandInput() {
  return document.querySelector('#command-form input[name="command"]');
}

function sendIsLocked() {
  const sendControl = document.getElementById("send-control");
  const submit = sendControl && sendControl.querySelector("#submit-btn");
  return !submit || submit.disabled;
}

function statusIsGenerating() {
  return statusShows("thinking") && sendIsLocked();
}

function statusIsAutoplay() {
  return statusShows("autoplay");
}

function actionIsGenerating() {
  return actionAreaState.pending > 0 || statusIsGenerating();
}

function previewIsOpen() {
  const preview = document.getElementById("action-preview");
  return !!(preview && preview.firstElementChild !== null);
}

function deriveActionState(state, status) {
  if (state.checking) return "checking";
  if (status.autoplay) return "autoplay";
  if (state.pending > 0 || status.generating) return "generating";
  if (state.preview) return "preview";
  return "idle";
}

function applyActionState(state) {
  const area = document.getElementById("action-area");
  if (area) {
    area.dataset.state = deriveActionState(state, {
      autoplay: statusIsAutoplay(),
      generating: statusIsGenerating(),
    });
  }
  const own = document.getElementById("action-status");
  if (own) {
    own.innerHTML =
      state.pending > 0 ? '<span class="status thinking">Thinking...</span>' : "";
  }
}

function focusCorrectedTextarea() {
  const textarea = document.getElementById("corrected-textarea");
  if (textarea) textarea.focus();
}

function focusCommandInput() {
  const input = commandInput();
  if (input) input.focus();
}

let previewWasOpen = false;

const CONTINUE_LABEL = "Continue — the narrator writes what happens next (Enter)";
const SEND_LABEL = "Send your action (Enter)";

function syncSubmitButtonLabel() {
  const btn = document.getElementById("submit-btn");
  const input = commandInput();
  if (!btn || !input) return;
  const label = input.value === "" ? CONTINUE_LABEL : SEND_LABEL;
  if (btn.getAttribute("title") !== label) btn.setAttribute("title", label);
  if (btn.getAttribute("aria-label") !== label) btn.setAttribute("aria-label", label);
}

function syncActionState() {
  applyActionState(actionAreaState);
  syncSubmitButtonLabel();
  const open = actionAreaState.preview;
  if (open && !previewWasOpen) {
    focusCorrectedTextarea();
  } else if (!open && previewWasOpen) {
    focusCommandInput();
  }
  previewWasOpen = open;
}

function moveActionArea(event) {
  actionAreaState = reduceActionArea(actionAreaState, event);
  syncActionState();
}

function writeLiveRegion(id, text) {
  const region = document.getElementById(id);
  if (!region || region.textContent === text) return;
  region.textContent = text;
}

// The page starts at the label of an idle display, so a page that opens during a
// Job announces the step at its first load, and an idle page announces nothing.
let announcedStatusLabel = "Ready";

function announceStatusDisplay() {
  const statusDisplay = document.getElementById("status-display");
  if (!statusDisplay) return;
  if (statusDisplay.querySelector(".error-disclosure")) {
    announcedStatusLabel = "";
    writeLiveRegion("status-announcer", "");
    return;
  }
  const label = statusDisplay.textContent.trim();
  if (label === "") return;
  if (label === announcedStatusLabel) return;
  announcedStatusLabel = label;
  writeLiveRegion("status-announcer", label);
}

function announceGenerationError(statusDisplay) {
  const message = statusDisplay.querySelector(".error-disclosure-message");
  writeLiveRegion(
    "status-error-announcer",
    message ? message.textContent.trim() : "",
  );
}

function applyStatusDisplay() {
  const statusDisplay = document.getElementById("status-display");
  if (!statusDisplay) return;
  syncActionState();
  announceGenerationError(statusDisplay);
  announceStatusDisplay();
}

let announcedEntryIds = null;

function announceNewNarration() {
  const log = document.getElementById("story-log");
  if (!log) return;
  const entries = Array.from(log.querySelectorAll(".log-entry[data-id]"));
  const ids = entries.map((entry) => entry.dataset.id);
  if (announcedEntryIds === null) {
    announcedEntryIds = new Set(ids);
    return;
  }
  const added = entries.filter(
    (entry) => !announcedEntryIds.has(entry.dataset.id),
  );
  announcedEntryIds = new Set(ids);
  const narration = added.filter((entry) =>
    entry.classList.contains("narration"),
  );
  if (narration.length === 0) return;
  writeLiveRegion(
    "narration-announcer",
    narration
      .map((entry) => {
        const text = entry.querySelector(".text");
        return text ? text.textContent.trim() : "";
      })
      .filter((text) => text.length > 0)
      .join("\n\n"),
  );
}

let announcedOptions = null;

function announceOptions() {
  const dock = document.getElementById("options-dock");
  if (!dock) return;
  const options = Array.from(dock.querySelectorAll(".option-btn")).map(
    (btn) => btn.textContent.trim(),
  );
  if (announcedOptions === null) {
    announcedOptions = options;
    return;
  }
  const unchanged =
    options.length === announcedOptions.length &&
    options.every((option, index) => option === announcedOptions[index]);
  if (unchanged) return;
  announcedOptions = options;
  if (options.length === 0) return;
  writeLiveRegion(
    "options-announcer",
    options.length + " options available: " + options.join("; "),
  );
}

let announcedGame = null;

function resetAnnouncementMemories() {
  announcedStatusLabel = "Ready";
  announcedEntryIds = null;
  announcedOptions = null;
  writeLiveRegion("status-announcer", "");
  writeLiveRegion("status-error-announcer", "");
  writeLiveRegion("narration-announcer", "");
  writeLiveRegion("options-announcer", "");
}

function updateToThinking() {
  moveActionArea({ type: "pendingStarted" });
}

document.addEventListener("screen:loaded", function (evt) {
  const currentGame = screenRoot.dataset.game || "";
  if (announcedGame !== currentGame) {
    announcedGame = currentGame;
    resetAnnouncementMemories();
  }
  const parts = evt.detail.parts;
  if (parts.includes("status-display")) applyStatusDisplay();
  else syncActionState();
  if (parts.includes("story-log")) announceNewNarration();
  if (parts.includes("story-log") && parts.includes("status-display")) {
    giveBackAnUnsavedAction();
  }
  if (parts.includes("options-dock")) announceOptions();
});

let checkDraftGame = "";

function onCommandBeforeRequest() {
  const form = document.getElementById("command-form");
  checkDraftGame =
    (form && form.getAttribute("data-draft-game")) ||
    screenRoot.dataset.game ||
    "";
  moveActionArea({ type: "checkStarted" });
}

// The player can type the next action before the screen shows the last one.
function clearCommandInputAfterScreenShows(stamp, sentText) {
  afterScreenShows(stamp).then(() => {
    const input = commandInput();
    if (input && input.value === sentText) clearCommandInput();
  });
}

function clearCommandInput() {
  const form = document.getElementById("command-form");
  if (form) form.reset();
  syncCommandDraft();
}

// The draft pins the Game that the screen showed when it began, so a send names
// that Game even after a load shows another one.
function syncCommandDraft() {
  const form = document.getElementById("command-form");
  const input = commandInput();
  if (!form || !input) return;
  if (input.value === "") form.removeAttribute("data-draft-game");
  else if (!form.hasAttribute("data-draft-game")) {
    form.setAttribute("data-draft-game", screenRoot.dataset.game || "");
  }
  syncSubmitButtonLabel();
}

function setCommandInputAndFocus(input, value) {
  input.value = value;
  input.focus({ preventScroll: true });
  const len = input.value.length;
  input.setSelectionRange(len, len);
  syncCommandDraft();
}

function fillCommandPrefix(cmd, input) {
  setCommandInputAndFocus(input, cmd + " ");
}

function prependCommandPrefix(cmd, input) {
  const trimmed = input.value.trimStart();
  let nextValue;
  if (trimmed === "") {
    nextValue = cmd + " ";
  } else {
    const match = trimmed.match(/^\/(?:options|impersonate|guide)(?:\s+([\s\S]*))?$/i);
    if (match) {
      const rest = match[1] || "";
      nextValue = rest ? cmd + " " + rest : cmd + " ";
    } else {
      nextValue = cmd + " " + trimmed;
    }
  }
  setCommandInputAndFocus(input, nextValue);
}

// An Option comes from the screen of the current Game, so it starts a new draft.
function startNewCommandDraft() {
  const form = document.getElementById("command-form");
  if (form) form.removeAttribute("data-draft-game");
  syncCommandDraft();
}

function clearActionPreview() {
  const preview = document.getElementById("action-preview");
  if (!preview) return;
  preview.innerHTML = "";
  preview.removeAttribute("data-draft-game");
}

// A `409` means the Game is busy or inactive, so rebind the draft once the screen reflects that answer.
function retakeDraftGameWhenScreenShows(stamp, targetId) {
  afterScreenShows(stamp).then(() => {
    const element = document.getElementById(targetId);
    if (element && element.hasAttribute("data-draft-game")) {
      element.setAttribute("data-draft-game", screenRoot.dataset.game || "");
    }
  });
}

document.addEventListener("input", function (event) {
  if (event.target === commandInput()) syncCommandDraft();
});

// A swap that throws skips the form's after-request event, which would strand the area in "checking".
function onCommandLoadError() {
  moveActionArea({ type: "checkFailed" });
}

function onCommandAfterRequest(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "refused") {
    retakeDraftGameWhenScreenShows(answer.stamp, "command-form");
  }
  if (answer.outcome !== "done") {
    moveActionArea({ type: "checkFailed" });
    return;
  }
  const preview = previewIsOpen();
  const previewNode = document.getElementById("action-preview");
  if (preview && previewNode) {
    previewNode.setAttribute("data-draft-game", checkDraftGame);
  } else {
    clearActionPreview();
    const sentText = event.detail.requestConfig.parameters.command;
    rememberUnsavedAction(event, sentText);
    clearCommandInputAfterScreenShows(answer.stamp, sentText);
    endPendingWhenScreenShows(answer.stamp);
  }
  moveActionArea({ type: "checkDone", preview: preview });
}

// The player can type on while a preview send is in flight, so snapshot the input before send.
let previewSentText = "";

function onPreviewBeforeRequest() {
  const input = commandInput();
  previewSentText = input ? input.value : "";
}

function onPreviewSendAfterRequest(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "refused") {
    retakeDraftGameWhenScreenShows(answer.stamp, "action-preview");
  }
  if (answer.outcome !== "done") return;
  rememberUnsavedAction(event, previewSentText);
  clearCommandInputAfterScreenShows(answer.stamp, previewSentText);
  clearActionPreview();
  moveActionArea({ type: "previewSendDone" });
  endPendingWhenScreenShows(answer.stamp);
}

function onAutoplayAfterRequest(event) {
  const answer = requestAnswer(event);
  if (answer.outcome !== "done") return;
  if (typeof closeMoreActionsMenu === "function") {
    closeMoreActionsMenu({ restoreFocus: false });
  }
  moveActionArea({ type: "pendingStarted" });
  endPendingWhenScreenShows(answer.stamp);
}

function endPendingAfterRequest(event) {
  const answer = requestAnswer(event);
  if (answer.outcome === "done") endPendingWhenScreenShows(answer.stamp);
  else endPending();
}

function closeActionPreview() {
  clearActionPreview();
  moveActionArea({ type: "previewClosed" });
}

function useOption(btn) {
  const input = commandInput();
  if (!input || actionAreaState.checking || actionIsGenerating()) return;
  input.value = btn.dataset.rawText;
  startNewCommandDraft();
  document.getElementById("command-form").requestSubmit();
}

function editOption(btn) {
  const input = commandInput();
  if (!input || actionAreaState.checking) return;
  const optionBtn = btn.closest(".option-item").querySelector(".option-btn");
  input.value = optionBtn.dataset.rawText;
  startNewCommandDraft();
  input.focus();
}

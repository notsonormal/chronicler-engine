const DEFAULT_POLL_MS = 1000;
const DEFAULT_ASK_TIMEOUT_MS = 10000;
const GAMES_PAGE_KEY = "chronicle.gamesPage";
const WORLDS_SELECTION_KEY = "chronicle.worldsSelection";
const GAME_HEADER = "X-Chronicler-Game";
const screenRoot = document.documentElement;
let tabGame = readUrlGame();

function readUrlGame() {
  try {
    return (new URLSearchParams(window.location.search).get("game") || "").trim();
  } catch (e) {
    return "";
  }
}

function writeUrlGame(id) {
  try {
    const url = new URL(window.location.href);
    if (id) url.searchParams.set("game", id);
    else url.searchParams.delete("game");
    const next = url.pathname + url.search + url.hash;
    if (next !== window.location.pathname + window.location.search + window.location.hash) {
      window.history.replaceState(window.history.state, "", next);
    }
  } catch (e) {
    // Ignore history restrictions in synthetic environments.
  }
}

function pollIntervalMs() {
  const value = Number(screenRoot.dataset.pollMs);
  return value > 0 ? value : DEFAULT_POLL_MS;
}

function askTimeoutMs() {
  const value = Number(screenRoot.dataset.askTimeoutMs);
  return value > 0 ? value : DEFAULT_ASK_TIMEOUT_MS;
}

// An ask that never ends keeps the next ask from starting, so silence for the
// limit is "No answer", the Unreachable banner. The limit counts only silence: an
// answer that is still arriving shows that the engine is reachable, and on a slow
// connection a large screen takes longer than the limit to arrive.
async function readGoodAnswer(label, send) {
  let answer;
  try {
    answer = await readWithSilenceLimit(send);
  } catch (error) {
    markUnreachable();
    return null;
  }
  clearUnreachable();
  if (!answer.response.ok) {
    showScreenFailure(label, answer.response, answer.body);
    return null;
  }
  return answer;
}

async function readWithSilenceLimit(send) {
  const controller = new AbortController();
  let timer = null;
  const restartLimit = () => {
    clearTimeout(timer);
    timer = setTimeout(
      () => controller.abort(new DOMException("No answer", "TimeoutError")),
      askTimeoutMs(),
    );
  };
  restartLimit();
  try {
    const response = await send(controller.signal);
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let body = "";
    for (;;) {
      restartLimit();
      const { done, value } = await reader.read();
      if (done) break;
      body += decoder.decode(value, { stream: true });
    }
    return { response: response, body: body + decoder.decode() };
  } finally {
    clearTimeout(timer);
  }
}

function rememberGamesPage(page) {
  try {
    sessionStorage.setItem(GAMES_PAGE_KEY, page);
  } catch (e) {
    // Without storage the page lasts until the page reloads.
  }
}

function restoreGamesPage() {
  try {
    const saved = sessionStorage.getItem(GAMES_PAGE_KEY);
    if (saved) screenRoot.dataset.gamesPage = saved;
  } catch (e) {
    // Without storage the Games tab opens on page 1.
  }
}

function rememberWorldsSelection(selection) {
  try {
    sessionStorage.setItem(WORLDS_SELECTION_KEY, selection);
  } catch (e) {
    // Without storage the selection lasts until the page reloads.
  }
}

function restoreWorldsSelection() {
  try {
    const saved = sessionStorage.getItem(WORLDS_SELECTION_KEY);
    if (saved) screenRoot.dataset.worldsSelection = saved;
  } catch (e) {
    // Without storage the Worlds tab opens on the first World.
  }
}

restoreGamesPage();
restoreWorldsSelection();

function fireScreenEvent(name, detail) {
  document.dispatchEvent(new CustomEvent(name, { detail: detail }));
}

function visibleSection() {
  return document.querySelector(".tab-content.active");
}

function visibleParts() {
  const section = visibleSection();
  return Array.from(document.querySelectorAll("[data-part]")).filter((part) => {
    if (part.hidden) return false;
    const owner = part.closest(".tab-content");
    return !owner || owner === section;
  });
}

function partQuery(parts) {
  const panel = parts.find((part) => part.dataset.rewriteMessage);
  return panel
    ? "&rewrite_message=" + encodeURIComponent(panel.dataset.rewriteMessage)
    : "";
}

// The server renders a view-state attribute at most as the first value of a new
// element, so a morph would overwrite the player's value unless `data-keep` lists it.
Idiomorph.defaults.callbacks.beforeAttributeUpdated = function (
  attributeName,
  node,
) {
  const keep = node.getAttribute ? node.getAttribute("data-keep") : null;
  if (keep && keep.split(/\s+/).includes(attributeName)) return false;
};

// The htmx class `htmx-request` is not enough, because the settle of a swap that
// lands during a request writes the old `class` back onto the element after the
// request ended: the page counts the requests itself.
const requestsInFlight = new Map();

function holdInFlight(node) {
  requestsInFlight.set(node, (requestsInFlight.get(node) || 0) + 1);
}

function releaseInFlight(node) {
  const count = requestsInFlight.get(node) || 0;
  if (count > 1) requestsInFlight.set(node, count - 1);
  else requestsInFlight.delete(node);
}

function endRequest(element, config) {
  if (element && requestsInFlight.has(element)) releaseInFlight(element);
  if (!config || config.verb !== "get") forgetScreenStamp();
  askNow();
}

// A detached control never bubbles htmx:afterRequest, so XHR loadend releases its hold and refreshes the screen.
document.body.addEventListener("htmx:beforeSend", function (evt) {
  const detail = evt.detail;
  const element = detail && detail.elt;
  const xhr = detail && detail.xhr;
  const config = detail && detail.requestConfig;
  if (element) holdInFlight(element);
  if (xhr) {
    xhr.addEventListener("loadend", function () {
      if (config && config.verb !== "get" && xhr.status >= 200 && xhr.status < 400) {
        const answerGame = (xhr.getResponseHeader("X-Game") || "").trim();
        if (answerGame && answerGame !== tabGame) {
          tabGame = answerGame;
          writeUrlGame(tabGame);
        }
      }
      endRequest(element, config);
    });
  } else {
    endRequest(element, config);
  }
});

function requestIsInFlight(node) {
  return !!node && node.nodeType === 1 && requestsInFlight.has(node);
}

function isBeingEdited(node) {
  return !!node && node.nodeType === 1 && node.hasAttribute("data-editing");
}

function loadKeeps(node) {
  return isBeingEdited(node) || requestIsInFlight(node);
}

Idiomorph.defaults.callbacks.beforeNodeMorphed = function (oldNode) {
  if (loadKeeps(oldNode)) return false;
};

Idiomorph.defaults.callbacks.beforeNodeRemoved = function (node) {
  if (loadKeeps(node)) return false;
};

const SCREEN_FOCUSABLE =
  "input:not([type=hidden]), select, textarea, button, a[href], [tabindex]";

// Morph keeps a row with an id or a `data-id` by identity.
function rowOfFocused(focused, part) {
  let node = focused.parentElement;
  while (node && node !== part) {
    if (node.id || node.hasAttribute("data-id")) return node;
    node = node.parentElement;
  }
  return null;
}

function planFocusAfterLoad(part) {
  const focused = document.activeElement;
  if (!focused || focused === part || !part.contains(focused)) return null;
  const row = rowOfFocused(focused, part);
  const rows = row ? Array.from(row.parentElement.children) : [];
  return { focused: focused, rows: rows, index: rows.indexOf(row) };
}

function focusFirstControlIn(row) {
  for (const control of row.querySelectorAll(SCREEN_FOCUSABLE)) {
    if (control.disabled) continue;
    control.focus();
    if (document.activeElement === control) return true;
  }
  return false;
}

function applyFocusPlan(part, plan) {
  if (!plan || plan.focused.isConnected) return;
  for (let distance = 0; distance < plan.rows.length; distance += 1) {
    for (const index of [plan.index + distance, plan.index - distance]) {
      const row = plan.rows[index];
      if (row && row.isConnected && part.contains(row)) {
        if (focusFirstControlIn(row)) return;
      }
    }
  }
  if (!part.hasAttribute("tabindex")) part.setAttribute("tabindex", "-1");
  part.focus();
}

function forgetScreenStamp() {
  delete screenRoot.dataset.revision;
}

function splitStamp(stamp) {
  const at = stamp.lastIndexOf(":");
  return { server: stamp.slice(0, at), revision: Number(stamp.slice(at + 1)) };
}

function screenShows(stamp) {
  const shown = screenRoot.dataset.revision;
  if (!shown) return false;
  const have = splitStamp(shown);
  const want = splitStamp(stamp);
  return have.server === want.server && have.revision >= want.revision;
}

// The server id differs after a restart, and the revision of the old server means
// nothing to the new one, so such a stamp is shown only by a load that started
// after the wait began: an earlier load may still carry the old server.
let loadsStarted = 0;
const screenWaiters = [];

function afterScreenShows(stamp) {
  if (!stamp) return Promise.resolve();
  if (screenShows(stamp)) return Promise.resolve();
  return new Promise((resolve) =>
    screenWaiters.push({ stamp: stamp, loadsStartedBefore: loadsStarted, resolve: resolve }),
  );
}

function resolveScreenWaiters(loadNumber) {
  const shown = screenRoot.dataset.revision;
  const waiting = screenWaiters.splice(0);
  for (const waiter of waiting) {
    const restarted =
      !!shown &&
      loadNumber > waiter.loadsStartedBefore &&
      splitStamp(shown).server !== splitStamp(waiter.stamp).server;
    if (screenShows(waiter.stamp) || restarted) waiter.resolve();
    else screenWaiters.push(waiter);
  }
}

function reportScreenError(summary, detail) {
  showNotice(summary, detail, "screen");
}

function showScreenFailure(request, response, body) {
  reportScreenError(
    request + " answered " + response.status + ". The screen was not updated.",
    plainResponseText(body),
  );
}

function showScreenException(request, outcome, error) {
  console.error(request + " " + outcome + ":", error);
  reportScreenError(
    request + " " + outcome + ". The screen was not updated.",
    String((error && error.message) || error),
  );
}

function clearScreenError() {
  const place = noticeElement();
  if (place && place.dataset.source === "screen") clearNotice();
}

function partKey(part) {
  const name = part.dataset.part || "";
  return name === "rewrite-panel" ? name + ":" + (part.dataset.rewriteMessage || "") : name;
}

function visibleScreen() {
  const parts = visibleParts();
  return {
    tabGame: tabGame,
    section: visibleSection(),
    gamesPage: screenRoot.dataset.gamesPage,
    llmGame: screenRoot.dataset.llmGame,
    worldsSelection: screenRoot.dataset.worldsSelection,
    parts: parts,
    keys: parts.map(partKey),
  };
}

function sameScreenLook(asked, now) {
  return (
    asked.tabGame === now.tabGame &&
    asked.section === now.section &&
    asked.gamesPage === now.gamesPage &&
    asked.llmGame === now.llmGame &&
    asked.worldsSelection === now.worldsSelection
  );
}

// Safe to drop stale answers here because every change of what is visible triggers a fresh ask.
async function loadScreen() {
  const asked = visibleScreen();
  const number = (loadsStarted += 1);
  const query =
    "parts=" +
    asked.parts.map((part) => part.dataset.part).join(",") +
    (asked.tabGame ? "&game=" + encodeURIComponent(asked.tabGame) : "") +
    (asked.gamesPage ? "&games_page=" + asked.gamesPage : "") +
    (asked.llmGame ? "&llm_game=" + encodeURIComponent(asked.llmGame) : "") +
    (asked.worldsSelection
      ? "&worlds_selection=" + encodeURIComponent(asked.worldsSelection)
      : "") +
    partQuery(asked.parts);
  const headers = asked.tabGame ? { [GAME_HEADER]: asked.tabGame } : undefined;
  const answer = await readGoodAnswer("GET /screen", (signal) =>
    fetch("/screen?" + query, { cache: "no-store", signal: signal, headers: headers }),
  );
  if (!answer) return;
  const { response, body } = answer;
  const now = visibleScreen();
  const askedKeys = new Set(asked.keys);
  if (!sameScreenLook(asked, now) || !now.parts.every((part) => askedKeys.has(partKey(part)))) {
    return;
  }
  try {
    morphParts(now.parts, body, response, number);
  } catch (error) {
    showScreenException("GET /screen", "could not be shown", error);
  }
}

function morphParts(parts, body, response, loadNumber) {
  const previousGame = screenRoot.dataset.game;
  const nextGame = response.headers.get("X-Game") || "";
  const activeGameChanged = previousGame !== undefined && previousGame !== nextGame;
  if (activeGameChanged && nextGame !== "") {
    if (typeof revertEdit === "function") revertEdit();
    document.querySelectorAll("#story-log [data-editing]").forEach((entry) => {
      entry.removeAttribute("data-editing");
      entry.removeAttribute("data-draft-game");
    });
    if (typeof unlockEditing === "function") unlockEditing();
    if (typeof closeActionPreview === "function") closeActionPreview();
    const commandForm = document.getElementById("command-form");
    if (commandForm) commandForm.removeAttribute("data-draft-game");
  }
  const answer = document.createElement("template");
  answer.innerHTML = body;
  const templates = new Map(
    Array.from(answer.content.children)
      .filter((child) => child.matches("template[data-part]"))
      .map((child) => [child.dataset.part, child]),
  );
  const written = parts.filter((part) => templates.has(part.dataset.part));
  const names = written.map((part) => part.dataset.part);
  fireScreenEvent("screen:beforemorph", { parts: names });
  const plans = written.map((part) => planFocusAfterLoad(part));
  written.forEach((part) => {
    // After the morph, htmx.process(part) no longer finds a control that lost its route, and that
    // control would keep posting the old one.
    const routed = part.querySelectorAll("[hx-get], [hx-post]");
    Idiomorph.morph(part, templates.get(part.dataset.part).innerHTML, { morphStyle: "innerHTML" });
    routed.forEach((control) => {
      if (control.isConnected) htmx.process(control);
    });
    htmx.process(part);
  });
  written.forEach((part, index) => applyFocusPlan(part, plans[index]));
  const hadLlmFilter = activeGameChanged && screenRoot.dataset.llmGame !== undefined;
  if (activeGameChanged) delete screenRoot.dataset.llmGame;
  screenRoot.dataset.game = nextGame;
  if (activeGameChanged && nextGame !== "" && typeof syncCommandDraft === "function") {
    syncCommandDraft();
  }
  if (!tabGame && nextGame) {
    tabGame = nextGame;
    writeUrlGame(tabGame);
  }
  const stamp = response.headers.get("X-Revision");
  if (stamp) screenRoot.dataset.revision = stamp;
  clearScreenError();
  const gameMissing = response.headers.get("X-Game-Missing") === "1";
  const notice = noticeElement();
  if (gameMissing) {
    if (!notice || notice.hidden || notice.dataset.source !== "request") {
      showNotice(
        "This Game no longer exists.",
        "Open another Game or create a new one in the Games tab.",
        "game-gone",
      );
    }
  } else if (nextGame && notice && notice.dataset.source === "game-gone") {
    clearNotice();
  }
  fireScreenEvent("screen:loaded", { parts: names });
  resolveScreenWaiters(loadNumber);
  if (hadLlmFilter && names.includes("llm-messages")) {
    forgetScreenStamp();
    askNow();
  }
}

async function runAsk() {
  const headers = tabGame ? { [GAME_HEADER]: tabGame } : undefined;
  const answer = await readGoodAnswer("GET /changes", (signal) =>
    tabGame
      ? fetch("/changes?game=" + encodeURIComponent(tabGame), {
          cache: "no-store",
          signal: signal,
          headers: headers,
        })
      : fetch("/changes", { cache: "no-store", signal: signal }),
  );
  if (!answer) return;
  let stamp;
  try {
    stamp = JSON.parse(answer.body);
  } catch (error) {
    showScreenException("GET /changes", "could not be read", error);
    return;
  }
  if (stamp.server + ":" + stamp.revision === screenRoot.dataset.revision) {
    clearScreenError();
    return;
  }
  await loadScreen();
}

// An ask that has not started yet serves every caller that comes before it starts,
// because it starts after each of their requests has ended.
let askChain = Promise.resolve();
let asksPending = 0;
let queuedAsk = null;

function markScreenBusy() {
  if (asksPending > 0) screenRoot.setAttribute("data-screen-busy", "");
  else screenRoot.removeAttribute("data-screen-busy");
}

function askNow() {
  if (queuedAsk) return queuedAsk;
  asksPending += 1;
  markScreenBusy();
  const run = askChain
    .then(() => {
      queuedAsk = null;
      return runAsk();
    })
    .catch((error) => {
      console.error("The screen ask failed:", error);
    })
    .finally(() => {
      asksPending -= 1;
      markScreenBusy();
    });
  askChain = run;
  queuedAsk = run;
  return run;
}

function screenTick() {
  if (document.visibilityState === "visible" && asksPending === 0) askNow();
  setTimeout(screenTick, pollIntervalMs());
}

setTimeout(screenTick, pollIntervalMs());

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", () => askNow());
} else {
  askNow();
}

document.addEventListener("visibilitychange", function () {
  if (document.visibilityState === "visible") askNow();
});

// A control that cannot move is `aria-disabled`, not `disabled`: it keeps keyboard
// focus through the morph.
document.addEventListener("click", function (event) {
  const control = event.target.closest('[data-part="games"] [data-page]');
  if (!control || control.getAttribute("aria-disabled") === "true") return;
  screenRoot.dataset.gamesPage = control.dataset.page;
  rememberGamesPage(control.dataset.page);
  forgetScreenStamp();
  askNow();
});

document.addEventListener("click", function (event) {
  const control = event.target.closest('[data-part="worlds"] [data-worlds-sel]');
  if (!control) return;
  const selection = control.dataset.worldsSel;
  screenRoot.dataset.worldsSelection = selection;
  rememberWorldsSelection(selection);
  forgetScreenStamp();
  askNow();
});

document.addEventListener("change", function (event) {
  const filter = event.target.closest("#llm-messages-game-filter");
  if (!filter) return;
  screenRoot.dataset.llmGame = filter.value;
  forgetScreenStamp();
  askNow();
});

document.addEventListener("screen:loaded", function (event) {
  if (!event.detail.parts.includes("llm-messages")) return;
  const filter = document.getElementById("llm-messages-game-filter");
  if (!filter) return;
  const chosen = screenRoot.dataset.llmGame;
  if (chosen && Array.from(filter.options).some((opt) => opt.value === chosen)) {
    filter.value = chosen;
  } else {
    delete screenRoot.dataset.llmGame;
    const serverSelected = filter.querySelector("option[selected]");
    if (serverSelected) filter.value = serverSelected.value;
  }
});

function leaveSection(section) {
  if (!section) return;
  const cleared = [];
  section.querySelectorAll("[data-part]").forEach((part) => {
    part.replaceChildren();
    cleared.push(part.dataset.part);
  });
  forgetScreenStamp();
  fireScreenEvent("screen:cleared", { parts: cleared });
}

// Every tab names its Game via X-Chronicler-Game so the server acts on that tab's
// Game, and a draft names the Game shown when editing began.
function draftOfRequest(element) {
  return element.closest("[data-draft-game]");
}

document.body.addEventListener("htmx:configRequest", function (evt) {
  const draft = draftOfRequest(evt.detail.elt);
  const game =
    draft && draft.hasAttribute("data-draft-game")
      ? draft.dataset.draftGame
      : screenRoot.dataset.game || tabGame;
  if (game) evt.detail.headers[GAME_HEADER] = game;
});

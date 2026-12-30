const DEFAULT_POLL_MS = 1000;
const DEFAULT_ASK_TIMEOUT_MS = 10000;
const GAMES_PAGE_KEY = "chronicle.gamesPage";
const WORLDS_SELECTION_KEY = "chronicle.worldsSelection";
const GAME_HEADER = "X-Chronicler-Game";
const screenRoot = document.documentElement;
let tabGame = readUrlGame();
let storyToken = "";

function clearStoryToken() {
  storyToken = "";
}

function clearGameViewState() {
  clearStoryToken();
  delete screenRoot.dataset.storyFrom;
  delete screenRoot.dataset.llmGame;
  delete screenRoot.dataset.historyPage;
  delete screenRoot.dataset.contextMode;
  if (typeof resetContextViewState === "function") resetContextViewState();
}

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

// A hung ask stalls askChain; a large screen on a slow connection outlasts a single total timeout.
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
  }
}

function restoreGamesPage() {
  try {
    const saved = sessionStorage.getItem(GAMES_PAGE_KEY);
    if (saved) screenRoot.dataset.gamesPage = saved;
  } catch (e) {
  }
}

function rememberWorldsSelection(selection) {
  try {
    sessionStorage.setItem(WORLDS_SELECTION_KEY, selection);
  } catch (e) {
  }
}

function restoreWorldsSelection() {
  try {
    const saved = sessionStorage.getItem(WORLDS_SELECTION_KEY);
    if (saved) screenRoot.dataset.worldsSelection = saved;
  } catch (e) {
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

Idiomorph.defaults.callbacks.beforeAttributeUpdated = function (
  attributeName,
  node,
) {
  const keep = node.getAttribute ? node.getAttribute("data-keep") : null;
  if (keep && keep.split(/\s+/).includes(attributeName)) return false;
};

// A swap that settles during a request restores the element's old class after the request ends.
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

// A detached control never bubbles htmx:afterRequest to document.body.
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
          clearGameViewState();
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

function focusFirstControlIn(row, preventScroll) {
  for (const control of row.querySelectorAll(SCREEN_FOCUSABLE)) {
    if (control.disabled) continue;
    control.focus({ preventScroll: preventScroll });
    if (document.activeElement === control) return true;
  }
  return false;
}

function applyFocusPlan(part, plan) {
  if (!plan || plan.focused.isConnected) return;
  // A tall surviving story-log entry would jump the scroll to its top on focus.
  const preventScroll = part.dataset.part === "story-log";
  for (let distance = 0; distance < plan.rows.length; distance += 1) {
    for (const index of [plan.index + distance, plan.index - distance]) {
      const row = plan.rows[index];
      if (row && row.isConnected && part.contains(row)) {
        if (focusFirstControlIn(row, preventScroll)) return;
      }
    }
  }
  if (!part.hasAttribute("tabindex")) part.setAttribute("tabindex", "-1");
  part.focus({ preventScroll: preventScroll });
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

// An in-flight load started before the wait can still carry the pre-restart server ID.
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
    historyPage: screenRoot.dataset.historyPage,
    llmGame: screenRoot.dataset.llmGame,
    worldsSelection: screenRoot.dataset.worldsSelection,
    storyFrom: screenRoot.dataset.storyFrom,
    contextMode: screenRoot.dataset.contextMode,
    parts: parts,
    keys: parts.map(partKey),
  };
}

function sameScreenLook(asked, now) {
  return (
    asked.tabGame === now.tabGame &&
    asked.section === now.section &&
    asked.gamesPage === now.gamesPage &&
    asked.historyPage === now.historyPage &&
    asked.llmGame === now.llmGame &&
    asked.worldsSelection === now.worldsSelection &&
    asked.storyFrom === now.storyFrom &&
    asked.contextMode === now.contextMode
  );
}

// Safe to drop stale answers here because every change of what is visible triggers a fresh ask.
async function loadScreen() {
  const asked = visibleScreen();
  const number = (loadsStarted += 1);
  const hasStoryLog = asked.parts.some((part) => part.dataset.part === "story-log");
  const hasStoryHistory = asked.parts.some((part) => part.dataset.part === "story-history");
  const hasContext = asked.parts.some((part) => part.dataset.part === "context");
  const sentStoryToken = hasStoryLog ? storyToken : "";
  const query =
    "parts=" +
    asked.parts.map((part) => part.dataset.part).join(",") +
    (asked.tabGame ? "&game=" + encodeURIComponent(asked.tabGame) : "") +
    (asked.gamesPage ? "&games_page=" + asked.gamesPage : "") +
    (hasStoryHistory && asked.historyPage
      ? "&history_page=" + encodeURIComponent(asked.historyPage)
      : "") +
    (asked.llmGame ? "&llm_game=" + encodeURIComponent(asked.llmGame) : "") +
    (asked.worldsSelection
      ? "&worlds_selection=" + encodeURIComponent(asked.worldsSelection)
      : "") +
    (hasStoryLog && asked.storyFrom
      ? "&story_from=" + encodeURIComponent(asked.storyFrom)
      : "") +
    (hasContext && asked.contextMode === "sent" ? "&context_mode=sent" : "") +
    (sentStoryToken ? "&story_token=" + encodeURIComponent(sentStoryToken) : "") +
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
    morphParts(now.parts, body, response, number, sentStoryToken);
  } catch (error) {
    showScreenException("GET /screen", "could not be shown", error);
  }
}

function morphParts(parts, body, response, loadNumber, sentStoryToken) {
  const previousGame = screenRoot.dataset.game;
  const nextGame = response.headers.get("X-Game") || "";
  const activeGameChanged = previousGame !== undefined && previousGame !== nextGame;
  const hadStoryFrom = activeGameChanged && screenRoot.dataset.storyFrom !== undefined;
  const hadLlmFilter = activeGameChanged && screenRoot.dataset.llmGame !== undefined;
  const hadHistoryPage = activeGameChanged && screenRoot.dataset.historyPage !== undefined;
  const hadContextMode = activeGameChanged && screenRoot.dataset.contextMode !== undefined;
  if (activeGameChanged) {
    clearGameViewState();
  }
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
  const storyTpl = templates.get("story-log");
  const storyUnchanged = !!storyTpl && storyTpl.hasAttribute("data-unchanged");
  const needFreshStoryLog = storyUnchanged && (!sentStoryToken || storyToken !== sentStoryToken);
  const written = parts.filter((part) => {
    const tpl = templates.get(part.dataset.part);
    return tpl && !tpl.hasAttribute("data-unchanged");
  });
  const names = written.map((part) => part.dataset.part);
  const staleCrossGameStory = hadStoryFrom && nextGame !== "" && names.includes("story-log");
  fireScreenEvent("screen:beforemorph", { parts: names, activeGameChanged: activeGameChanged });
  const plans = written.map((part) => planFocusAfterLoad(part));
  written.forEach((part) => {
    // A control whose route attribute was removed by the morph is missed by htmx.process(part) and would keep its old route.
    const routed = part.querySelectorAll("[hx-get], [hx-post]");
    Idiomorph.morph(part, templates.get(part.dataset.part).innerHTML, { morphStyle: "innerHTML" });
    routed.forEach((control) => {
      if (control.isConnected) htmx.process(control);
    });
    htmx.process(part);
  });
  if (!staleCrossGameStory) {
    if (storyTpl && !storyUnchanged) {
      storyToken = storyTpl.dataset.token || "";
    }
    if (names.includes("story-log")) {
      const firstEntry = document.querySelector("#story-log .log-entry[data-id]");
      if (firstEntry) {
        const firstId = firstEntry.dataset.id;
        if (!screenRoot.dataset.storyFrom || Number(firstId) < Number(screenRoot.dataset.storyFrom)) {
          if (screenRoot.dataset.storyFrom) clearStoryToken();
          screenRoot.dataset.storyFrom = firstId;
        }
      } else if (nextGame === "") {
        delete screenRoot.dataset.storyFrom;
      }
    }
  }
  written.forEach((part, index) => applyFocusPlan(part, plans[index]));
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
  if (
    (hadLlmFilter && names.includes("llm-messages")) ||
    staleCrossGameStory ||
    (hadHistoryPage && names.includes("story-history")) ||
    (hadContextMode && names.includes("context")) ||
    needFreshStoryLog
  ) {
    if (hadContextMode && names.includes("context") && typeof resetContextViewState === "function") {
      resetContextViewState();
    }
    forgetScreenStamp();
    askNow();
  }
}

const browserStorageClient = {
  manifest() {
    return fetch("/browser-storage/manifest", { cache: "no-store" });
  },
  state() {
    return fetch("/browser-storage/state", { cache: "no-store" });
  },
  game(id) {
    return fetch("/browser-storage/game?id=" + encodeURIComponent(id), { cache: "no-store" });
  },
  image(hash) {
    return fetch("/browser-storage/image?hash=" + encodeURIComponent(hash), { cache: "no-store" });
  },
  restore(body, headers) {
    return fetch("/browser-storage/restore", {
      method: "POST",
      cache: "no-store",
      headers: headers,
      body: body,
    });
  },
  forget() {
    return fetch("/browser-storage/forget", { method: "POST", cache: "no-store" });
  },
};

if (typeof setBrowserStorageTransport === "function") {
  setBrowserStorageTransport(browserStorageClient);
}

async function runAsk() {
  const answer = await readGoodAnswer("GET /changes", (signal) =>
    fetch("/changes", { cache: "no-store", signal: signal }),
  );
  if (!answer) return;
  let stamp;
  try {
    stamp = JSON.parse(answer.body);
  } catch (error) {
    showScreenException("GET /changes", "could not be read", error);
    return;
  }
  if (stamp.browser_storage && typeof beforeBrowserScreenLoad === "function") {
    const pre = await beforeBrowserScreenLoad(stamp, browserStorageClient);
    if (pre && pre.server) {
      stamp.server = pre.server;
      if (typeof pre.revision === "number") stamp.revision = pre.revision;
    }
    if (pre && pre.restored) {
      forgetScreenStamp();
    }
  }
  if (stamp.server + ":" + stamp.revision === screenRoot.dataset.revision) {
    clearScreenError();
    if (stamp.browser_storage && typeof afterBrowserScreenChange === "function") {
      await afterBrowserScreenChange(stamp, browserStorageClient);
    }
    return;
  }
  await loadScreen();
  if (stamp.browser_storage && typeof afterBrowserScreenChange === "function") {
    await afterBrowserScreenChange(stamp, browserStorageClient);
  }
}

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

// Pagination controls use aria-disabled so they keep keyboard focus across morphs.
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
  clearStoryToken();
  forgetScreenStamp();
  fireScreenEvent("screen:cleared", { parts: cleared });
}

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

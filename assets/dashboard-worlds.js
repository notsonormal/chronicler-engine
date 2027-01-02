// The Worlds tab keeps the screen it shows in the URL's fragment, so that Back and a reload work.
// The server reads the address (application/worldeditor) and says which one it showed.
const WORLDS_ADDRESS_KEY = "chronicle.worldsAddress";
const WORLDS_HASH = /^#(worlds|quick-setup|world\/.+)$/;

function worldsHashAddress() {
  return WORLDS_HASH.test(window.location.hash) ? window.location.hash.slice(1) : "";
}

function rememberedWorldsAddress() {
  try {
    // A browser can hold its place under the second key, and the server reads it.
    return sessionStorage.getItem(WORLDS_ADDRESS_KEY) || sessionStorage.getItem("chronicle.worldsSelection") || "worlds";
  } catch (e) {
    return "worlds";
  }
}

// An empty fragment takes the address out of the URL. It does not move in the browser's history.
function writeWorldsHash(address) {
  const next = window.location.pathname + window.location.search + (address ? "#" + address : "");
  if (next === window.location.pathname + window.location.search + window.location.hash) return;
  window.history.replaceState(window.history.state, "", next);
}

function worldOfAddress(address) {
  return address.split("/")[1] || "";
}

// What the head of the editor says about the last edit. It is an attribute that the element lists
// in `data-keep`, so that a screen load leaves it.
function writeWorldNote(text) {
  const note = document.querySelector('[data-part="worlds"] .frame-note');
  if (!note) return;
  if (text) note.setAttribute("data-note", text);
  else note.removeAttribute("data-note");
}

// Returns whether the address is new. Spoilers are asked for again on each screen, and what was
// typed on the screen that the person leaves goes with it.
function adoptWorldsAddress(address) {
  try {
    sessionStorage.setItem(WORLDS_ADDRESS_KEY, address);
  } catch (e) {
  }
  const before = screenRoot.dataset.worldsAddress || "";
  if (before === address) return false;
  sendUnsaved();
  screenRoot.dataset.worldsAddress = address;
  if (worldOfAddress(before) !== worldOfAddress(address)) {
    delete screenRoot.dataset.worldFind;
    const find = document.getElementById("world-find");
    if (find) find.value = "";
  }
  document.getElementById("world-list-button")?.setAttribute("aria-expanded", "false");
  delete screenRoot.dataset.spoilers;
  return true;
}

function showWorldsTab() {
  if (document.querySelector('.tab[data-tab="worlds"]').classList.contains("active")) askNow();
  else openTab("worlds");
}

// A move of the person ends what the head said. A move of the dashboard does not fire this.
window.addEventListener("hashchange", function () {
  const address = worldsHashAddress();
  if (!address) sendUnsaved();
  if (!address || !adoptWorldsAddress(address)) return;
  forgetScreenStamp();
  writeWorldNote("");
  document.getElementById("world-saved")?.removeAttribute("data-saved");
  showWorldsTab();
});

// A button that goes to another screen of the tab, so that Back comes back.
document.addEventListener("click", function (evt) {
  const control = evt.target.closest('[data-part="worlds"] [data-world-go]');
  if (control) window.location.hash = control.dataset.worldGo;
});

// On a phone the button opens the list of parts, and a part that is chosen closes it, also the one
// that is shown already.
document.addEventListener("click", function (evt) {
  const button = evt.target.closest("[data-world-parts]");
  if (button) button.setAttribute("aria-expanded", String(button.getAttribute("aria-expanded") !== "true"));
  else if (evt.target.closest('[data-part="worlds"] .frame-list a')) {
    document.getElementById("world-list-button")?.setAttribute("aria-expanded", "false");
  }
});

// Back and Forward skip an entry that shows what is shown already, such as the page of a deleted
// World. Each entry has its number, so a skip keeps its direction and cannot trap.
let historyEntry = window.history.state?.entry ?? 0;
let historyStep = 0;
window.history.replaceState({ ...window.history.state, entry: historyEntry }, "");

window.addEventListener("popstate", function () {
  const number = window.history.state?.entry;
  if (number === undefined) {
    historyEntry += 1;
    historyStep = 0;
    window.history.replaceState({ entry: historyEntry }, "");
    return;
  }
  historyStep = Math.sign(number - historyEntry);
  historyEntry = number;
  const address = worldsHashAddress();
  const shown = document.querySelector('[data-part="worlds"] > [data-world-address]');
  if (historyStep && address && shown?.dataset.worldAddress === address) window.history.go(historyStep);
});

document.addEventListener("input", function (evt) {
  if (evt.target.id !== "world-find") return;
  screenRoot.dataset.worldFind = evt.target.value;
  forgetScreenStamp();
  askNow();
});

// A warning leads to the field where the person puts it right, on this screen or on the one that
// its link opens.
let focusAfterLoad = "";

document.addEventListener("click", function (evt) {
  const control = evt.target.closest("[data-world-focus]");
  if (!control) return;
  if (control.hasAttribute("href")) focusAfterLoad = control.dataset.worldFocus;
  else document.getElementById(control.dataset.worldFocus)?.focus();
});

document.addEventListener("click", function (evt) {
  const control = evt.target.closest('[data-part="worlds"] [data-spoilers]');
  if (!control) return;
  screenRoot.dataset.spoilers = control.dataset.spoilers;
  forgetScreenStamp();
  askNow();
});

let shownWorldsAddress = "";

document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("worlds")) return;
  const screen = document.querySelector('[data-part="worlds"] > [data-world-address]');
  if (!screen) return;
  const address = screen.dataset.worldAddress;
  // The server shows the nearest screen when what the address names is gone.
  const asked = screenRoot.dataset.worldsAddress || "";
  if (address !== asked) {
    adoptWorldsAddress(address);
    writeWorldsHash(address);
    tellOrphaned(asked);
    const note = screen.querySelector(".frame-note");
    if (note && !note.hasAttribute("data-note") && asked.startsWith(address + "/")) {
      writeWorldNote("That part is no longer in this World.");
    }
  }
  // An entry of the history whose part or World is gone resolves to what was shown.
  if (historyStep && address !== asked && address === shownWorldsAddress) window.history.go(historyStep);
  historyStep = 0;
  if (shownWorldsAddress && shownWorldsAddress !== address) {
    document.getElementById("worlds-tab").scrollTop = 0;
    const part = screen.parentElement;
    if (!part.contains(document.activeElement) || document.activeElement === part) {
      screen.querySelector("h2")?.focus({ preventScroll: true });
    }
    screen.scrollTop = 0;
  }
  shownWorldsAddress = address;
  if (focusAfterLoad) document.getElementById(focusAfterLoad)?.focus();
  focusAfterLoad = "";
  // A pressed button may be off or gone after what it did, so the keyboard goes to Undo or Redo.
  // At this moment a button that the load turned off is still the focused element.
  if (stepHadFocus && (!screen.contains(document.activeElement) || document.activeElement.disabled)) {
    screen.querySelector("[data-world-step]:enabled")?.focus();
  }
  stepHadFocus = false;
});

let stepHadFocus = false;

document.addEventListener("save:queued", function (evt) {
  const { element } = evt.detail;
  writeWorldNote("");
  // Before the screen loads, because they disable the pressed button.
  stepHadFocus = element.matches("button") && element.contains(document.activeElement);
});

document.addEventListener("save:answered", function (evt) {
  const { element, xhr, done } = evt.detail;
  if (!done) {
    stepHadFocus = false;
    return;
  }
  if (element.isConnected) writeWorldNote(plainResponseText(xhr.responseText));
});

// A dialog of a World, such as the delete question, says here what else its edit changed.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { xhr, requestConfig: request, elt: element } = evt.detail;
  if (element.closest("#edit-dialog") && request.path.startsWith("/worlds/") && requestAnswer(evt).outcome === "done") {
    writeWorldNote(plainResponseText(xhr.responseText));
  }
});

// A button outside the editor whose edit opens the screen that the server names, such as Restore on
// the page of a version. Back comes back to the page of the button.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { xhr, elt: element } = evt.detail;
  const answer = requestAnswer(evt);
  if (!element.matches("[data-world-open]") || answer.outcome !== "done") return;
  window.location.hash = xhr.getResponseHeader("X-Chronicler-World-Address");
  afterScreenShows(answer.stamp).then(() => writeWorldNote(plainResponseText(xhr.responseText)));
});

// What was typed in the Quick setup stays, through other tabs and screens, until the World is made
// or the person presses Cancel.
document.addEventListener("click", function (evt) {
  if (evt.target.closest("[data-quick-cancel]")) dropUnsavedOf("world-quick-setup");
});

// A refused Quick setup keeps what was typed. A made World opens, and Back skips the empty form.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr } = evt.detail;
  if (!element.matches("[data-quick-setup]") || requestAnswer(evt).outcome !== "done") return;
  dropUnsavedOf(element.id);
  element.querySelector("button[type=submit]").disabled = true;
  window.location.replace("#" + xhr.getResponseHeader("X-Chronicler-World-Address"));
  afterScreenShows(requestAnswer(evt).stamp).then(() => {
    const line = document.querySelector('[data-part="worlds"] .frame-welcome');
    if (line) line.hidden = false;
  });
});

document.addEventListener("click", function (evt) {
  const close = evt.target.closest("[data-welcome-close]");
  if (close) close.closest(".frame-welcome").hidden = true;
});

// Read now: restoring the last tab rewrites the fragment before DOMContentLoaded ends.
const openedAddress = worldsHashAddress();
screenRoot.dataset.worldsAddress = openedAddress || rememberedWorldsAddress();

document.addEventListener("DOMContentLoaded", function () {
  if (openedAddress) {
    adoptWorldsAddress(openedAddress);
    openTab("worlds");
  }
});

// A time that the server wrote in UTC reads in the time zone of the person.
function showLocalTimes() {
  const two = (n) => String(n).padStart(2, "0");
  document.querySelectorAll("time[data-local-time]").forEach((time) => {
    const at = new Date(time.getAttribute("datetime"));
    time.textContent =
      at.getFullYear() + "-" + two(at.getMonth() + 1) + "-" + two(at.getDate()) + " " + two(at.getHours()) + ":" + two(at.getMinutes());
  });
}

document.addEventListener("screen:loaded", showLocalTimes);
document.body.addEventListener("htmx:afterSettle", showLocalTimes);

// The groups that the person opened in "Check this World" are open again when they come back.
const openCheckGroups = new Set();

document.addEventListener(
  "toggle",
  function (evt) {
    if (!evt.target.matches(".check-common")) return;
    const key = evt.target.closest("[data-world-address]").dataset.worldAddress + " " + evt.target.id;
    if (evt.target.open) openCheckGroups.add(key);
    else openCheckGroups.delete(key);
  },
  true,
);

document.addEventListener("screen:loaded", function () {
  for (const group of document.querySelectorAll(".check-common")) {
    const address = group.closest("[data-world-address]").dataset.worldAddress;
    if (openCheckGroups.has(address + " " + group.id)) group.open = true;
  }
});

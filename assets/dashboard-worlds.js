// The Worlds tab keeps the screen it shows in the URL's fragment, so that Back and a reload work.
// The server reads the address (application/worldeditor) and says which one it showed.
const WORLDS_ADDRESS_KEY = "chronicle.worldsAddress";
const WORLDS_HASH = /^#(worlds|quick-setup|world\/.+)$/;

function worldsHashAddress() {
  return WORLDS_HASH.test(window.location.hash) ? window.location.hash.slice(1) : "";
}

function rememberedWorldsAddress() {
  try {
    // The second key holds a selection of the former tree, which the server still reads.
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
  screenRoot.dataset.worldsAddress = address;
  if (worldOfAddress(before) !== worldOfAddress(address)) {
    delete screenRoot.dataset.worldFind;
    const find = document.getElementById("world-find");
    if (find) find.value = "";
  }
  document.getElementById("world-list-button")?.setAttribute("aria-expanded", "false");
  delete screenRoot.dataset.spoilers;
  document.querySelectorAll('[data-part="worlds"] [data-editing]').forEach((form) => form.removeAttribute("data-editing"));
  return true;
}

function showWorldsTab() {
  if (document.querySelector('.tab[data-tab="worlds"]').classList.contains("active")) askNow();
  else openTab("worlds");
}

// A move of the person ends what the head said. A move of the dashboard does not fire this.
window.addEventListener("hashchange", function () {
  const address = worldsHashAddress();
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

document.addEventListener("click", function (evt) {
  const button = evt.target.closest("[data-world-parts]");
  if (button) button.setAttribute("aria-expanded", String(button.getAttribute("aria-expanded") !== "true"));
});

document.addEventListener("input", function (evt) {
  if (evt.target.id !== "world-find") return;
  screenRoot.dataset.worldFind = evt.target.value;
  forgetScreenStamp();
  askNow();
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
    const note = screen.querySelector(".frame-note");
    if (note && !note.hasAttribute("data-note") && asked.startsWith(address + "/")) {
      writeWorldNote("That part is no longer in this World.");
    }
  }
  if (shownWorldsAddress && shownWorldsAddress !== address) {
    document.getElementById("worlds-tab").scrollTop = 0;
    const part = screen.parentElement;
    if (!part.contains(document.activeElement) || document.activeElement === part) {
      screen.querySelector("h2")?.focus({ preventScroll: true });
    }
    screen.scrollTop = 0;
  }
  shownWorldsAddress = address;
  // A pressed button may be off or gone after what it did, so the keyboard goes to Undo or Redo.
  if (stepHadFocus && !screen.contains(document.activeElement)) {
    screen.querySelector("[data-world-step]:enabled")?.focus();
  }
  stepHadFocus = false;
});

let stepHadFocus = false;

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  const element = evt.detail.elt;
  const screen = element.closest(".world-screen");
  if (!screen || evt.detail.requestConfig.verb === "get") return;
  writeWorldNote("");
  // Before the request, because it disables the pressed button.
  stepHadFocus = element.matches("button") && screen.contains(document.activeElement);
});

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr, requestConfig: request } = evt.detail;
  if (!xhr || request.verb === "get") return;
  if (requestAnswer(evt).outcome !== "done") {
    stepHadFocus = false;
    return;
  }
  const screen = document.querySelector('[data-part="worlds"] > .world-screen');
  if (!screen) return;
  // Undo and Redo replace what is typed and not yet saved with what they bring back.
  if (element.matches("[data-world-step]")) {
    screen.querySelectorAll("[data-editing]").forEach((form) => form.removeAttribute("data-editing"));
  }
  if (screen.contains(element) || request.path.endsWith("/objectives")) {
    writeWorldNote(plainResponseText(xhr.responseText));
  }
});

// A refused Quick setup keeps what was typed. A made World opens, and Back skips the empty form.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr } = evt.detail;
  if (!element.matches("[data-quick-setup]") || requestAnswer(evt).outcome !== "done") return;
  element.querySelector("button[type=submit]").disabled = true;
  element.removeAttribute("data-editing");
  window.location.replace("#" + xhr.getResponseHeader("X-Chronicler-World-Address"));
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

// A refusal of the server can name the field where the person can put it right.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr } = evt.detail;
  const field = xhr && xhr.getResponseHeader("X-Chronicler-Error-Field");
  if (field && element.tagName === "FORM") element.elements.namedItem(field)?.focus();
});

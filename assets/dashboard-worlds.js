// The Worlds tab keeps the screen it shows in the URL's fragment, so that Back and a reload work.
// The server reads the address (application/worldeditor) and says which one it showed.
const WORLDS_ADDRESS_KEY = "chronicle.worldsAddress";
const WORLDS_HASH = /^#(worlds|quick-setup|world\/.+)$/;

function worldsHashAddress() {
  return WORLDS_HASH.test(window.location.hash) ? window.location.hash.slice(1) : "";
}

function rememberedWorldsAddress() {
  try {
    return sessionStorage.getItem(WORLDS_ADDRESS_KEY) || "worlds";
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

// Returns whether the address is new. Spoilers are asked for again on each screen, and what was
// typed on the screen that the person leaves goes with it.
function adoptWorldsAddress(address) {
  try {
    sessionStorage.setItem(WORLDS_ADDRESS_KEY, address);
  } catch (e) {
  }
  if (screenRoot.dataset.worldsAddress === address) return false;
  screenRoot.dataset.worldsAddress = address;
  delete screenRoot.dataset.spoilers;
  document.querySelectorAll('[data-part="worlds"] [data-editing]').forEach((form) => form.removeAttribute("data-editing"));
  forgetScreenStamp();
  return true;
}

function showWorldsTab() {
  if (document.querySelector('.tab[data-tab="worlds"]').classList.contains("active")) askNow();
  else openTab("worlds");
}

window.addEventListener("hashchange", function () {
  const address = worldsHashAddress();
  if (address && adoptWorldsAddress(address)) showWorldsTab();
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
  if (address !== screenRoot.dataset.worldsAddress) {
    adoptWorldsAddress(address);
    writeWorldsHash(address);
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

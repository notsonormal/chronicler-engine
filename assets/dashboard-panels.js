// Tab state is client-only, so the active tab and the Settings sub-tab are
// remembered for a reload of the page. The Settings sub-tab is also what a load of
// the Settings part restores: the part is empty while the tab is closed.
const ACTIVE_TAB_KEY = "chronicle.activeTab";
const SETTINGS_SUBTAB_KEY = "chronicle.settingsSubtab";
const WORLDS_OPEN_NODES_KEY = "chronicle.worldsOpenNodes";

function activateTab(btn) {
  const leaving = document.querySelector(".tab-content.active");
  const panel = document.getElementById(btn.dataset.tab + "-tab");
  document.querySelectorAll(".tab").forEach((b) => {
    b.classList.remove("active");
    b.setAttribute("aria-selected", b === btn ? "true" : "false");
  });
  document
    .querySelectorAll(".tab-content")
    .forEach((c) => c.classList.remove("active"));
  btn.classList.add("active");
  if (!panel) return;
  panel.classList.add("active");
  if (leaving && leaving !== panel) leaveSection(leaving);
  askNow();
}

function rememberSettingsSubtab(subtab) {
  try {
    sessionStorage.setItem(SETTINGS_SUBTAB_KEY, subtab.getAttribute("aria-controls"));
  } catch (e) {
    // Without storage the sub-tab lasts until the Settings tab closes.
  }
}

function selectSettingsSubtab(panel, subtab) {
  panel.querySelectorAll(".settings-subtab").forEach((b) => {
    b.setAttribute("aria-selected", b === subtab ? "true" : "false");
  });
  const target = subtab.getAttribute("aria-controls");
  panel.querySelectorAll(".settings-subtab-panel").forEach((p) => {
    p.hidden = p.id !== target;
  });
}

// A fresh render of the Settings part shows the first sub-tab. The sub-tab the
// player chose comes back in the same task as the morph, so it never shows.
document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("settings")) return;
  let saved = null;
  try {
    saved = sessionStorage.getItem(SETTINGS_SUBTAB_KEY);
  } catch (e) {
    return;
  }
  const panel = document.querySelector('[data-part="settings"]');
  if (!saved || !panel) return;
  const subtab = Array.from(panel.querySelectorAll(".settings-subtab")).find(
    (b) => b.getAttribute("aria-controls") === saved,
  );
  if (subtab && subtab.getAttribute("aria-selected") !== "true") {
    selectSettingsSubtab(panel, subtab);
  }
});

function readWorldsOpenNodes() {
  try {
    const raw = sessionStorage.getItem(WORLDS_OPEN_NODES_KEY);
    return raw ? JSON.parse(raw) : {};
  } catch (e) {
    return {};
  }
}

function writeWorldsOpenNodes(map) {
  try {
    sessionStorage.setItem(WORLDS_OPEN_NODES_KEY, JSON.stringify(map));
  } catch (e) {
    // Without storage the open nodes last until the Worlds tab closes.
  }
}

document.addEventListener(
  "toggle",
  function (event) {
    const details = event.target;
    if (!details || details.tagName !== "DETAILS") return;
    const nodeKey = details.dataset.treeNode;
    if (!nodeKey || !details.closest('[data-part="worlds"]')) return;
    const saved = readWorldsOpenNodes();
    saved[nodeKey] = details.open;
    writeWorldsOpenNodes(saved);
  },
  true,
);

// The selection that the last load of the Worlds part showed. The first load only
// records it, so a node that the person folded stays folded across a reload.
let shownWorldsSelection = null;

function revealWorldsSelection(panel, saved) {
  const selected = panel.querySelector('.world-tree [aria-current="true"]');
  const selection = selected ? selected.dataset.worldsSel : "";
  const changed = shownWorldsSelection !== null && selection !== shownWorldsSelection;
  shownWorldsSelection = selection;
  if (!changed) return;
  let node = selected ? selected.closest("details[data-tree-node]") : null;
  while (node) {
    saved[node.dataset.treeNode] = true;
    node.open = true;
    node = node.parentElement.closest("details[data-tree-node]");
  }
  writeWorldsOpenNodes(saved);
  const pane = panel.querySelector(".world-pane");
  if (pane) pane.scrollTop = 0;
}

document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("worlds")) return;
  const panel = document.querySelector('[data-part="worlds"]');
  if (!panel) return;
  const saved = readWorldsOpenNodes();
  panel.querySelectorAll("details[data-tree-node]").forEach((details) => {
    const key = details.dataset.treeNode;
    if (Object.prototype.hasOwnProperty.call(saved, key)) {
      details.open = Boolean(saved[key]);
    }
  });
  revealWorldsSelection(panel, saved);
});

function rememberActiveTab(tab) {
  try {
    sessionStorage.setItem(ACTIVE_TAB_KEY, tab);
  } catch (e) {
    // Without storage the active tab lasts for the page only.
  }
}

function openTab(tab) {
  const btn = document.querySelector('.tab[data-tab="' + tab + '"]');
  if (!btn) return;
  activateTab(btn);
  rememberActiveTab(tab);
}

function openSettingsSubtab(target) {
  try {
    sessionStorage.setItem(SETTINGS_SUBTAB_KEY, target);
  } catch (e) {
    // Without storage the sub-tab lasts until the Settings tab closes.
  }
  openTab("settings");
  const panel = document.querySelector('[data-part="settings"]');
  if (!panel) return;
  const subtab = Array.from(panel.querySelectorAll(".settings-subtab")).find(
    (b) => b.getAttribute("aria-controls") === target,
  );
  if (subtab && subtab.getAttribute("aria-selected") !== "true") {
    selectSettingsSubtab(panel, subtab);
  }
}

// A create, a switch and a reset make a Game active, and play happens on the Game tab.
document.body.addEventListener("htmx:afterRequest", function (evt) {
  const element = evt.detail && evt.detail.elt;
  if (!element || !element.closest || !element.closest("[data-shows-game-tab]")) return;
  if (requestAnswer(evt).outcome === "done") openTab("game");
});

function restoreActiveTab() {
  let saved = null;
  try {
    saved = sessionStorage.getItem(ACTIVE_TAB_KEY);
  } catch (e) {
    return;
  }
  if (!saved) return;
  const btn = document.querySelector('.tab[data-tab="' + saved + '"]');
  if (btn) activateTab(btn);
}

function slugKeyFromName(name) {
  return String(name || "")
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^[^a-z]+/, "")
    .replace(/_+$/, "")
    .slice(0, 64)
    .replace(/_+$/, "");
}

document.addEventListener("input", function (event) {
  const target = event.target;
  if (!(target instanceof Element)) return;
  const dialog = document.getElementById("edit-dialog");
  if (!dialog || !dialog.contains(target)) return;
  const form = target.closest("form");
  if (!form) return;
  if (target.matches("[data-autokey-src]")) {
    const keyField = form.querySelector("[data-autokey]");
    if (keyField && !keyField.dataset.touched) {
      keyField.value = slugKeyFromName(target.value);
    }
  } else if (target.matches("[data-autokey]")) {
    target.dataset.touched = "1";
  }
});

document.addEventListener("DOMContentLoaded", function () {

  restoreActiveTab();

  document.querySelectorAll(".tab").forEach((btn) => {
    btn.addEventListener("click", () => openTab(btn.dataset.tab));
  });

  // The selected sub-tab is view state in `aria-selected` (buttons) and `hidden`
  // (panels). Both are in `data-keep`, so a load of the Settings panel keeps them.
  document.addEventListener("click", (event) => {
    const subtab = event.target.closest(".settings-subtab");
    if (!subtab) return;
    const panel = subtab.closest(".settings-panel");
    if (!panel) return;
    selectSettingsSubtab(panel, subtab);
    rememberSettingsSubtab(subtab);
  });
});

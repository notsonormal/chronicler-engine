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
  // The row of tabs scrolls on a phone.
  btn.scrollIntoView({ block: "nearest", inline: "nearest" });
  writeWorldsHash(btn.dataset.tab === "worlds" ? screenRoot.dataset.worldsAddress : "");
  if (!panel) return;
  panel.classList.add("active");
  if (leaving && leaving !== panel) leaveSection(leaving);
  askNow();
}

function rememberSettingsSubtab(subtab) {
  try {
    sessionStorage.setItem(SETTINGS_SUBTAB_KEY, subtab.getAttribute("aria-controls"));
  } catch (e) {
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

// The list scrolls to the part that is shown, and its group opens once, even if the person had
// folded it. The part of that opening is kept over a reload, so that a group that the person closes
// after it stays closed.
const WORLDS_OPENED_KEY = "chronicle.worldsRevealed";
let revealedWorldPart = "";

function openGroupOnce(selected, saved) {
  try {
    if (sessionStorage.getItem(WORLDS_OPENED_KEY) === selected.id) return;
    sessionStorage.setItem(WORLDS_OPENED_KEY, selected.id);
  } catch (e) {
  }
  const group = selected.closest("details[data-tree-node]");
  if (!group) return;
  group.open = true;
  saved[group.dataset.treeNode] = true;
  writeWorldsOpenNodes(saved);
}

function revealWorldPart(panel, saved) {
  const selected = panel.querySelector('.frame-list [aria-current="true"]');
  const id = selected ? selected.id : "";
  if (id === revealedWorldPart) return;
  revealedWorldPart = id;
  if (!selected) return;
  openGroupOnce(selected, saved);
  selected.scrollIntoView({ block: "nearest" });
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
  revealWorldPart(panel, saved);
});

function rememberActiveTab(tab) {
  try {
    sessionStorage.setItem(ACTIVE_TAB_KEY, tab);
  } catch (e) {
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

  document.addEventListener("click", (event) => {
    const subtab = event.target.closest(".settings-subtab");
    if (!subtab) return;
    const panel = subtab.closest(".settings-panel");
    if (!panel) return;
    selectSettingsSubtab(panel, subtab);
    rememberSettingsSubtab(subtab);
  });
});

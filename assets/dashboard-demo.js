const DEMO_PRIVACY_ACK_KEY = "chronicle.demoPrivacyAck";
let demoPrivacyAckFallback = false;
let demoPrivacyGated = false;

function hasDemoPrivacyAck() {
  if (demoPrivacyAckFallback) return true;
  try {
    return window.localStorage.getItem(DEMO_PRIVACY_ACK_KEY) === "1";
  } catch (_error) {
    return demoPrivacyAckFallback;
  }
}

function recordDemoPrivacyAck() {
  demoPrivacyAckFallback = true;
  try {
    window.localStorage.setItem(DEMO_PRIVACY_ACK_KEY, "1");
  } catch (_error) {}
}

function readDemoState() {
  const el = document.getElementById("demo-state");
  if (!el) return null;
  return {
    providerLabel: el.dataset.providerLabel || "OpenRouter",
    termsUrl: el.dataset.termsUrl || "",
    privacyUrl: el.dataset.privacyUrl || "",
    needsPrivacyAck: el.dataset.needsPrivacyAck === "true",
    budgetExhausted: el.dataset.budgetExhausted === "true",
  };
}

const DEMO_PRIVACY_GATED_SELECTOR = [
  "#command-input",
  "#submit-btn",
  "#more-actions-btn",
  "#options-dock .option-btn",
  "#options-dock .options-strip .mini-btn",
  "#story-log .rewrite-btn",
  '#story-log [hx-post="/swipe/new"]',
  '#story-log [hx-post="/retrigger"]',
  "#ready-events .ready-event-btn",
].join(", ");

function applyDemoPrivacyGate(gated) {
  demoPrivacyGated = gated;
  const controls = document.querySelectorAll(DEMO_PRIVACY_GATED_SELECTOR);
  for (const control of controls) {
    if (gated) {
      if (!control.disabled) {
        control.disabled = true;
        control.setAttribute("data-demo-gated", "true");
      }
    } else if (control.hasAttribute("data-demo-gated")) {
      control.disabled = false;
      control.removeAttribute("data-demo-gated");
    }
  }
}

function removeElementById(id) {
  const existing = document.getElementById(id);
  if (existing) existing.remove();
}

function buildDemoLink(href, label) {
  const link = document.createElement("a");
  link.href = href;
  link.target = "_blank";
  link.rel = "noopener noreferrer";
  link.textContent = label;
  return link;
}

function ensureDemoPrivacyNotice(state) {
  if (!state || !state.needsPrivacyAck || hasDemoPrivacyAck()) {
    removeElementById("demo-privacy-notice");
    applyDemoPrivacyGate(false);
    return;
  }
  applyDemoPrivacyGate(true);

  const gameTab = document.getElementById("game-tab");
  const actionArea = document.getElementById("action-area");
  if (!gameTab || !actionArea) return;

  const existing = document.getElementById("demo-privacy-notice");
  if (
    existing &&
    existing.dataset.providerLabel === state.providerLabel &&
    existing.dataset.termsUrl === state.termsUrl &&
    existing.dataset.privacyUrl === state.privacyUrl
  ) {
    return;
  }
  if (existing) existing.remove();

  const notice = document.createElement("section");
  notice.id = "demo-privacy-notice";
  notice.className = "demo-privacy-notice";
  notice.setAttribute("role", "region");
  notice.setAttribute("aria-labelledby", "demo-privacy-title");
  notice.dataset.providerLabel = state.providerLabel;
  notice.dataset.termsUrl = state.termsUrl;
  notice.dataset.privacyUrl = state.privacyUrl;

  const title = document.createElement("div");
  title.id = "demo-privacy-title";
  title.className = "demo-banner-title";
  title.textContent = "Before you play this public demo";
  notice.appendChild(title);

  const list = document.createElement("ul");
  list.className = "demo-privacy-list";
  const facts = [
    "Your saves stay in this browser (browser storage).",
    "The server holds your open Game in memory only while you play.",
    "Prompts are sent to " + state.providerLabel + " to write the story.",
  ];
  for (const fact of facts) {
    const li = document.createElement("li");
    li.textContent = fact;
    list.appendChild(li);
  }
  notice.appendChild(list);

  if (state.termsUrl || state.privacyUrl) {
    const links = document.createElement("p");
    links.className = "demo-privacy-links";
    links.appendChild(document.createTextNode("Review "));
    if (state.termsUrl) {
      links.appendChild(buildDemoLink(state.termsUrl, state.providerLabel + " Terms of Service"));
    }
    if (state.termsUrl && state.privacyUrl) {
      links.appendChild(document.createTextNode(" and "));
    }
    if (state.privacyUrl) {
      links.appendChild(buildDemoLink(state.privacyUrl, "Privacy Policy"));
    }
    links.appendChild(document.createTextNode("."));
    notice.appendChild(links);
  }

  const actions = document.createElement("div");
  actions.className = "demo-banner-actions";
  const ackBtn = document.createElement("button");
  ackBtn.type = "button";
  ackBtn.id = "demo-privacy-ack";
  ackBtn.className = "btn-primary";
  ackBtn.textContent = "I understand — start playing";
  actions.appendChild(ackBtn);
  notice.appendChild(actions);

  gameTab.insertBefore(notice, actionArea);
}

function ensureDemoBudgetBanner(state) {
  if (!state) {
    removeElementById("demo-budget-banner");
    return;
  }

  const statusDisplay = document.getElementById("status-display");
  const failedEl = statusDisplay ? statusDisplay.querySelector('[data-status="failed"]') : null;
  const busyEl = statusDisplay
    ? statusDisplay.querySelector('[data-status="thinking"], [data-status="autoplay"]')
    : null;
  let showBudget = false;
  if (failedEl) {
    showBudget = failedEl.hasAttribute("data-demo-budget-exhausted");
  } else if (!busyEl) {
    showBudget = state.budgetExhausted;
  }

  if (!showBudget) {
    removeElementById("demo-budget-banner");
    return;
  }

  if (document.getElementById("demo-budget-banner")) return;

  const gameTab = document.getElementById("game-tab");
  const actionArea = document.getElementById("action-area");
  if (!gameTab || !actionArea) return;

  const banner = document.createElement("section");
  banner.id = "demo-budget-banner";
  banner.className = "demo-budget-banner";
  banner.setAttribute("role", "status");
  banner.setAttribute("aria-live", "polite");

  const title = document.createElement("div");
  title.className = "demo-banner-title";
  title.textContent = "Today's demo budget has been used up";
  banner.appendChild(title);

  const body = document.createElement("p");
  body.className = "demo-banner-text";
  body.textContent =
    "To keep playing right away, enter an OpenRouter or OpenCode Go API key in Settings.";
  banner.appendChild(body);

  const actions = document.createElement("div");
  actions.className = "demo-banner-actions";
  const addKeyBtn = document.createElement("button");
  addKeyBtn.type = "button";
  addKeyBtn.id = "demo-budget-add-key";
  addKeyBtn.className = "btn-primary";
  addKeyBtn.textContent = "Add your own key";
  actions.appendChild(addKeyBtn);

  const alt = document.createElement("span");
  alt.className = "demo-budget-alt";
  alt.textContent = "or come back tomorrow when the daily budget resets.";
  actions.appendChild(alt);
  banner.appendChild(actions);

  gameTab.insertBefore(banner, actionArea);
}

function syncDemoUI() {
  const state = readDemoState();
  ensureDemoPrivacyNotice(state);
  ensureDemoBudgetBanner(state);
}

document.addEventListener("screen:loaded", syncDemoUI);
document.body.addEventListener("htmx:afterSwap", syncDemoUI);

function isDemoPrivacyGatedTrigger(element) {
  if (!(element instanceof Element)) return false;
  return element.matches(
    '#command-form, #autoplay-form, #rewrite-form, .options-regen-form, [hx-post="/swipe/new"], [hx-post="/retrigger"], [hx-post="/events/trigger"]',
  );
}

function blockIfDemoPrivacyGated(evt, element) {
  if (!demoPrivacyGated || !isDemoPrivacyGatedTrigger(element)) return;
  evt.preventDefault();
  evt.stopImmediatePropagation();
  const ackBtn = document.getElementById("demo-privacy-ack");
  if (ackBtn) ackBtn.focus();
}

document.addEventListener(
  "submit",
  function (evt) {
    blockIfDemoPrivacyGated(evt, evt.target);
  },
  true,
);

document.body.addEventListener(
  "htmx:confirm",
  function (evt) {
    const element = evt.detail && evt.detail.elt;
    blockIfDemoPrivacyGated(evt, element);
  },
  true,
);

document.addEventListener(
  "click",
  function (evt) {
    if (!demoPrivacyGated) return;
    const target = evt.target;
    if (!(target instanceof Element)) return;
    if (
      target.closest(
        '#options-dock .option-btn, #options-dock .options-strip .mini-btn, #story-log .rewrite-btn, #story-log [hx-post="/swipe/new"], #story-log [hx-post="/retrigger"], #ready-events .ready-event-btn',
      )
    ) {
      evt.preventDefault();
      evt.stopImmediatePropagation();
      const ackBtn = document.getElementById("demo-privacy-ack");
      if (ackBtn) ackBtn.focus();
    }
  },
  true,
);

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;

  if (target.closest("#demo-privacy-ack")) {
    recordDemoPrivacyAck();
    syncDemoUI();
    const input = document.getElementById("command-input");
    if (input && !input.disabled) input.focus();
    return;
  }

  if (target.closest("#demo-budget-add-key")) {
    if (typeof openSettingsSubtab === "function") {
      openSettingsSubtab("settings-connections");
    } else if (typeof openTab === "function") {
      openTab("settings");
    } else {
      const btn = document.querySelector('.tab[data-tab="settings"]');
      if (btn) btn.click();
    }
  }
});

// Evaluated in the page by `convergence.rs`, which `include_str!`s it.
async ({ timeoutMs }) => {
  const HTMX_CLASSES = ["htmx-request", "htmx-settling", "htmx-swapping", "htmx-added"];
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
  const quote = (text) => JSON.stringify(text.length > 70 ? text.slice(0, 70) + "…" : text);

  const partName = (part) => part.dataset.part;

  // As in dashboard-screen.js, a closed part (`hidden`) is not asked for, so it stays empty.
  const visibleParts = () =>
    Array.from(document.querySelectorAll("[data-part]")).filter((part) => {
      if (part.hidden) return false;
      const section = part.closest(".tab-content");
      return !section || section.classList.contains("active");
    });

  async function reasonsNotQuiet() {
    const root = document.documentElement;
    if (root.hasAttribute("data-screen-busy")) return ["an ask or a load is in flight"];
    let answer;
    try {
      const response = await fetch("/changes", { cache: "no-store" });
      if (!response.ok) return ["GET /changes answered " + response.status];
      answer = await response.json();
    } catch (error) {
      return ["GET /changes failed: " + error.message];
    }
    const stamp = answer.server + ":" + answer.revision;
    if (root.dataset.revision !== stamp) {
      return ["the page shows " + quote(String(root.dataset.revision)) + ", the server is at " + stamp];
    }
    return [];
  }

  // `Idiomorph.defaults.callbacks` in dashboard-screen.js keeps the attributes that the
  // element's `data-keep` names and skips a story-log entry in edit (`data-editing`), so a
  // fresh render legitimately differs there.

  function comparableAttributes(element) {
    const keep = (element.getAttribute("data-keep") || "").split(/\s+/);
    const entries = [];
    for (const { name, value } of Array.from(element.attributes)) {
      if (keep.includes(name)) continue;
      if (name === "class") {
        const classes = value.split(/\s+/).filter((c) => c && !HTMX_CLASSES.includes(c));
        if (classes.length > 0) entries.push([name, classes.join(" ")]);
        continue;
      }
      entries.push([name, value]);
    }
    return entries.sort((a, b) => (a[0] < b[0] ? -1 : 1));
  }

  function describe(node) {
    if (node.nodeType === 1) {
      return "<" + node.localName + (node.id ? "#" + node.id : "") + ">";
    }
    return node.nodeType === 3 ? "text " + quote(node.nodeValue) : "node type " + node.nodeType;
  }

  const isBeingEdited = (node) => node.nodeType === 1 && node.hasAttribute("data-editing");

  function comparableChildren(liveKids, freshKids) {
    for (const entry of liveKids.filter(isBeingEdited)) {
      freshKids = freshKids.filter((node) => node.nodeType !== 1 || node.id !== entry.id);
    }
    liveKids = liveKids.filter((node) => !isBeingEdited(node));
    return [liveKids, freshKids];
  }

  function diffChildren(allLiveKids, allFreshKids, path) {
    const [liveKids, freshKids] = comparableChildren(allLiveKids, allFreshKids);
    const shared = Math.min(liveKids.length, freshKids.length);
    let elementIndex = 0;
    for (let index = 0; index < shared; index += 1) {
      const step =
        liveKids[index].nodeType === 1
          ? path + " > " + describe(liveKids[index]).slice(1, -1) + "[" + elementIndex + "]"
          : path;
      if (liveKids[index].nodeType === 1) elementIndex += 1;
      const diff = diffNodes(liveKids[index], freshKids[index], step);
      if (diff) return diff;
    }
    if (liveKids.length !== freshKids.length) {
      const extra = liveKids.length > freshKids.length ? liveKids[shared] : freshKids[shared];
      const side = liveKids.length > freshKids.length ? "only the page has" : "only the server renders";
      return path + ": " + side + " " + describe(extra) + " (child " + shared + ")";
    }
    return null;
  }

  function diffNodes(live, fresh, path) {
    if (live.nodeType !== fresh.nodeType) {
      return path + ": the page has " + describe(live) + ", the server renders " + describe(fresh);
    }
    if (live.nodeType !== 1) {
      return live.nodeValue === fresh.nodeValue
        ? null
        : path + ": text " + quote(live.nodeValue) + " vs " + quote(fresh.nodeValue);
    }
    if (live.localName !== fresh.localName) {
      return path + ": the page has " + describe(live) + ", the server renders " + describe(fresh);
    }
    const liveAttributes = new Map(comparableAttributes(live));
    const freshAttributes = new Map(comparableAttributes(fresh));
    for (const name of new Set([...liveAttributes.keys(), ...freshAttributes.keys()])) {
      if (liveAttributes.get(name) !== freshAttributes.get(name)) {
        return (
          path + ": attribute " + name + " " + quote(String(liveAttributes.get(name))) +
          " vs " + quote(String(freshAttributes.get(name))) +
          " on " + quote(live.cloneNode(false).outerHTML)
        );
      }
    }
    return diffChildren(
      Array.from(live.childNodes),
      Array.from(fresh.childNodes),
      path,
    );
  }

  async function diffPart(part) {
    const name = partName(part);
    const gamesPage = document.documentElement.dataset.gamesPage;
    const llmGame = document.documentElement.dataset.llmGame;
    const message = part.dataset.rewriteMessage;
    const route =
      "/screen?parts=" + name +
      (name === "games" && gamesPage ? "&games_page=" + gamesPage : "") +
      (name === "llm-messages" && llmGame ? "&llm_game=" + encodeURIComponent(llmGame) : "") +
      (message ? "&rewrite_message=" + encodeURIComponent(message) : "");
    const response = await fetch(route, { cache: "no-store" });
    if (!response.ok) return "GET " + route + " answered " + response.status;
    const answer = document.createElement("template");
    answer.innerHTML = await response.text();
    const fresh = answer.content.querySelector("template[data-part]");
    return diffChildren(
      Array.from(part.childNodes),
      Array.from(fresh.content.childNodes),
      "[data-part=" + name + "]",
    );
  }

  // A script sets these on a part element (the focus fallback of a load, the lock of the
  // Edit controls), so the shell does not carry them.
  const SCRIPT_ATTRIBUTES = ["tabindex", "data-editing-entry"];
  // The Rewrite panel script toggles these on the rewrite-panel part alone.
  const REWRITE_PANEL_SCRIPT_ATTRIBUTES = ["hidden", "data-rewrite-message"];

  function diffPartElement(part, shellPart) {
    const expected = new Map(comparableAttributes(shellPart));
    const live = new Map(comparableAttributes(part));
    for (const name of SCRIPT_ATTRIBUTES) {
      live.delete(name);
      expected.delete(name);
    }
    if (partName(part) === "rewrite-panel") {
      for (const name of REWRITE_PANEL_SCRIPT_ATTRIBUTES) {
        live.delete(name);
        expected.delete(name);
      }
    }
    const editing = part.querySelector("[data-editing]") !== null;
    const locked = part.hasAttribute("data-editing-entry");
    if (locked !== editing) {
      return editing
        ? "an entry is in edit and the part is not locked"
        : "the part is locked and no entry is in edit";
    }
    for (const name of new Set([...live.keys(), ...expected.keys()])) {
      if (live.get(name) !== expected.get(name)) {
        return (
          "attribute " + name + " " + quote(String(live.get(name))) +
          " on the part element, the shell has " + quote(String(expected.get(name)))
        );
      }
    }
    return null;
  }

  async function shellParts() {
    const response = await fetch("/", { cache: "no-store" });
    const shell = new DOMParser().parseFromString(await response.text(), "text/html");
    return new Map(
      Array.from(shell.querySelectorAll("[data-part]")).map((part) => [partName(part), part]),
    );
  }

  const deadline = Date.now() + timeoutMs;
  let notQuiet = [];
  let blocking = [];
  for (;;) {
    const parts = visibleParts();
    notQuiet = await reasonsNotQuiet();
    blocking = [];
    if (notQuiet.length === 0) {
      const shell = await shellParts();
      for (const part of Array.from(document.querySelectorAll("[data-part]"))) {
        if (parts.includes(part)) continue;
        if (part.childNodes.length > 0) {
          blocking.push({
            part: partName(part),
            route: "(closed tab or part)",
            diff: "a part of a closed tab, or a closed part, holds " + part.childNodes.length + " nodes",
          });
        }
      }
      for (const part of parts) {
        const rootDiff = diffPartElement(part, shell.get(partName(part)));
        if (rootDiff) {
          blocking.push({ part: partName(part), route: "/", diff: rootDiff });
        }
        const diff = await diffPart(part);
        if (!diff) continue;
        blocking.push({
          part: partName(part),
          route: "/screen?parts=" + partName(part),
          diff,
        });
      }
      if (blocking.length === 0) return JSON.stringify({ ok: true, notQuiet, blocking });
    }
    if (Date.now() > deadline) {
      return JSON.stringify({ ok: false, notQuiet, blocking });
    }
    // The page asks every 100 ms in the stub, so a fixed pause could meet each ask in flight.
    await sleep(60 + Math.random() * 80);
  }
}

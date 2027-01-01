(function () {
  "use strict";

  const draw = window.chronicleRoomDraw;
  const TAB_KEY = "chronicle.roomBoxTab";
  const PHONE_QUERY = "(max-width: 768px)";
  const EDGE = draw.EDGE;
  const FADE = 30;
  const KEY_STEP = 40;

  const pan = { key: null, dragged: false, x: 0, y: 0 };
  let active = null;
  let observedRoot = null;
  let observer = null;
  let scheduledFrame = 0;
  let held = null;
  let restoreMapFocus = false;

  function readStoredTab() {
    try {
      return localStorage.getItem(TAB_KEY) === "picture" ? "picture" : "map";
    } catch (err) {
      return "map";
    }
  }

  let tabChoice = readStoredTab();

  function rememberTab(tab) {
    tabChoice = tab;
    try {
      localStorage.setItem(TAB_KEY, tab);
    } catch (err) {
      // The choice lasts until the page reloads when storage is unavailable.
    }
  }

  function sidebarPart() {
    return document.querySelector('[data-part="visual-sidebar"]');
  }

  function showMapPanel(part) {
    const panel = part.querySelector('[data-room-panel="map"]');
    if (panel) panel.hidden = false;
  }

  function selectTab(part, name, remember) {
    const tabs = Array.from(part.querySelectorAll("[data-room-tab]"));
    if (!tabs.length) {
      showMapPanel(part);
      return;
    }
    const chosen = tabs.find(function (tab) { return tab.dataset.roomTab === name; }) || tabs[0];
    for (const tab of tabs) {
      const selected = tab === chosen;
      tab.setAttribute("aria-selected", selected ? "true" : "false");
      tab.tabIndex = selected ? 0 : -1;
    }
    for (const panel of part.querySelectorAll("[data-room-panel]")) {
      panel.hidden = panel.id !== chosen.getAttribute("aria-controls");
    }
    if (remember) rememberTab(chosen.dataset.roomTab);
    if (chosen.dataset.roomTab === "map") drawMap(part.querySelector("[data-room-map]"));
  }

  function syncOrientation(tablist) {
    tablist.setAttribute("aria-orientation", window.matchMedia(PHONE_QUERY).matches ? "vertical" : "horizontal");
  }

  function clamp(value, bounds) {
    return Math.round(Math.max(bounds[0], Math.min(bounds[1], value)));
  }

  function bounds(space, total) {
    if (total <= space - EDGE * 2) {
      const center = (space - total) / 2;
      return [center, center];
    }
    return [space - total - EDGE, EDGE];
  }

  function shift() {
    return "translate(" + pan.x + " " + pan.y + ")";
  }

  function setFades() {
    if (!active) return;
    const sides = [
      ["l", active.range.x[1] - pan.x],
      ["r", pan.x - active.range.x[0]],
      ["t", active.range.y[1] - pan.y],
      ["b", pan.y - active.range.y[0]]
    ];
    for (const pair of sides) {
      const fade = Math.min(FADE, Math.max(0, pair[1] - 1));
      active.view.style.setProperty("--" + pair[0], fade.toFixed(1) + "px");
    }
  }

  function moveView(view, x, y) {
    if (!active || active.view !== view) return;
    pan.x = clamp(x, active.range.x);
    pan.y = clamp(y, active.range.y);
    pan.dragged = true;
    active.g.setAttribute("transform", shift());
    setFades();
  }

  function stopHeld(view) {
    if (!held || held.view !== view) return;
    if (view.isConnected) {
      view.classList.remove("held");
      try {
        view.releasePointerCapture(held.id);
      } catch (err) {
        // The pointer was already released.
      }
    }
    held = null;
  }

  function clearView(view) {
    stopHeld(view);
    view.replaceChildren();
    view.className = "room-map-view";
    view.removeAttribute("tabindex");
    view.removeAttribute("role");
    view.removeAttribute("aria-label");
    delete view.dataset.drag;
    view.style.removeProperty("--l");
    view.style.removeProperty("--r");
    view.style.removeProperty("--t");
    view.style.removeProperty("--b");
  }

  function drawMap(root) {
    const width = root.clientWidth;
    const also = root.querySelector(".room-map-also");
    let height = root.clientHeight;
    for (const line of [root.querySelector(".room-map-title"), also]) {
      if (!line) continue;
      const style = getComputedStyle(line);
      height -= line.offsetHeight + parseFloat(style.marginTop) + parseFloat(style.marginBottom);
    }
    if (!width || !height) return;
    const map = draw.readMap(root);
    let view = root.querySelector(".room-map-view");
    if (!view) {
      view = document.createElement("div");
      view.className = "room-map-view";
      if (also) root.insertBefore(view, also);
      else root.appendChild(view);
    }
    if (!map.rooms.length) {
      clearView(view);
      root.removeAttribute("data-drawn");
      active = null;
      pan.key = null;
      pan.dragged = false;
      pan.x = 0;
      pan.y = 0;
      return;
    }
    const phone = window.matchMedia(PHONE_QUERY).matches;
    const font = getComputedStyle(document.body).fontFamily;
    const plan = draw.layoutMap(map, width, height, phone, font);
    const boxes = draw.boxesOf(map, plan);
    const here = boxes.find(function (box) { return box.here; }) || boxes[0];
    const gameId = document.documentElement.dataset.game || "";
    const range = { x: bounds(width, plan.x.total), y: bounds(height, plan.y.total) };
    const key = gameId + "/" + here.id;
    if (pan.key !== key) {
      stopHeld(view);
      pan.key = key;
      pan.dragged = false;
      pan.x = 0;
      pan.y = 0;
    }
    if (!pan.dragged) {
      pan.x = clamp(width / 2 - here.l - here.w / 2, range.x);
      pan.y = clamp(height / 2 - here.t - here.h / 2, range.y);
    } else {
      pan.x = clamp(pan.x, range.x);
      pan.y = clamp(pan.y, range.y);
    }
    const movesX = range.x[1] - range.x[0] > 1;
    const movesY = range.y[1] - range.y[0] > 1;

    const keepFocus = restoreMapFocus || view.contains(document.activeElement);
    restoreMapFocus = false;
    view.className = "room-map-view" + (held && held.view === view ? " held" : "");
    if (movesX || movesY) {
      view.tabIndex = 0;
      view.setAttribute("role", "group");
      view.setAttribute("aria-label", "Map. Drag it or use the arrow keys to see more.");
      view.dataset.drag = movesX && movesY ? "both" : movesX ? "x" : "y";
    } else {
      view.removeAttribute("tabindex");
      view.removeAttribute("role");
      view.removeAttribute("aria-label");
      delete view.dataset.drag;
    }
    const svg = draw.svgElement("svg", {
      class: "room-map-svg",
      width: width,
      height: height,
      viewBox: "0 0 " + width + " " + height,
      "aria-hidden": "true"
    });
    const g = draw.svgElement("g", { transform: shift() });
    draw.paint(g, map, boxes, plan);
    svg.appendChild(g);
    view.replaceChildren(svg);
    root.setAttribute("data-drawn", "");
    active = { view: view, g: g, range: range };
    setFades();
    if (keepFocus && (movesX || movesY)) view.focus({ preventScroll: true });
  }

  function scheduleDraw() {
    if (scheduledFrame) return;
    scheduledFrame = requestAnimationFrame(function () {
      scheduledFrame = 0;
      // The sidebar has no map on a screen that shows something else, such as the World editor.
      const root = sidebarPart()?.querySelector("[data-room-map]");
      if (root) drawMap(root);
    });
  }

  function observeMap(root) {
    if (root === observedRoot) return;
    if (observer) observer.disconnect();
    observedRoot = root;
    observer = new ResizeObserver(scheduleDraw);
    observer.observe(root);
  }

  function syncSidebar() {
    const part = sidebarPart();
    if (!part) return;
    const box = part.querySelector(".room-box");
    if (!box) {
      active = null;
      if (observer) observer.disconnect();
      observedRoot = null;
      return;
    }
    const tablist = box.querySelector('[role="tablist"]');
    if (tablist) {
      syncOrientation(tablist);
      selectTab(part, tabChoice, false);
    } else {
      showMapPanel(part);
    }
    const root = part.querySelector("[data-room-map]");
    observeMap(root);
    if (!tablist) drawMap(root);
  }

  document.addEventListener("click", function (event) {
    const tab = event.target.closest && event.target.closest("[data-room-tab]");
    if (!tab) return;
    const part = tab.closest('[data-part="visual-sidebar"]');
    if (!part) return;
    selectTab(part, tab.dataset.roomTab, true);
  });

  document.addEventListener("keydown", function (event) {
    const target = event.target;
    if (!(target instanceof Element) || event.ctrlKey || event.metaKey || event.altKey) return;
    const view = target.closest(".room-map-view[data-drag]");
    if (view) {
      const step = { ArrowLeft: [1, 0], ArrowRight: [-1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] }[event.key];
      if (!step || !active || active.view !== view) return;
      const axis = step[0] ? active.range.x : active.range.y;
      if (axis[1] - axis[0] <= 1) return;
      event.preventDefault();
      moveView(view, pan.x + step[0] * KEY_STEP, pan.y + step[1] * KEY_STEP);
      return;
    }
    const tab = target.closest("[data-room-tab]");
    if (!tab) return;
    const list = tab.closest('[role="tablist"]');
    if (!list) return;
    const tabs = Array.from(list.querySelectorAll("[data-room-tab]"));
    const index = tabs.indexOf(tab);
    if (index < 0) return;
    let next = -1;
    if (event.key === "ArrowRight" || event.key === "ArrowDown") next = (index + 1) % tabs.length;
    else if (event.key === "ArrowLeft" || event.key === "ArrowUp") next = (index - 1 + tabs.length) % tabs.length;
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = tabs.length - 1;
    if (next < 0) return;
    event.preventDefault();
    const part = tab.closest('[data-part="visual-sidebar"]');
    if (!part) return;
    selectTab(part, tabs[next].dataset.roomTab, true);
    tabs[next].focus();
  });

  document.addEventListener("pointerdown", function (event) {
    if (event.button !== 0 || held || !(event.target instanceof Element)) return;
    const view = event.target.closest(".room-map-view[data-drag]");
    if (!view || !view.isConnected) return;
    held = { id: event.pointerId, x: event.clientX - pan.x, y: event.clientY - pan.y, view: view };
    try {
      view.setPointerCapture(event.pointerId);
    } catch (err) {
      // A pointer the browser is not tracking as active keeps the drag without capture.
    }
    view.classList.add("held");
  });

  document.addEventListener("pointermove", function (event) {
    if (!held || event.pointerId !== held.id) return;
    if (!held.view.isConnected) {
      held = null;
      return;
    }
    moveView(held.view, event.clientX - held.x, event.clientY - held.y);
  });

  function releasePointer(event) {
    if (!held || event.pointerId !== held.id) return;
    if (held.view.isConnected) held.view.classList.remove("held");
    held = null;
  }

  document.addEventListener("pointerup", releasePointer);
  document.addEventListener("pointercancel", releasePointer);
  document.addEventListener("lostpointercapture", releasePointer);

  window.addEventListener("resize", function () {
    const part = sidebarPart();
    if (!part) return;
    const tablist = part.querySelector('[role="tablist"]');
    if (tablist) syncOrientation(tablist);
    scheduleDraw();
  });

  document.addEventListener("screen:beforemorph", function (event) {
    const parts = event.detail && event.detail.parts;
    if (!parts || !parts.includes("visual-sidebar")) return;
    restoreMapFocus = Boolean(active && active.view.contains(document.activeElement));
  });
  document.addEventListener("screen:loaded", function (event) {
    const parts = event.detail && event.detail.parts;
    if (!parts || !parts.includes("visual-sidebar")) return;
    syncSidebar();
  });
  document.addEventListener("screen:cleared", function (event) {
    const parts = event.detail && event.detail.parts;
    if (!parts || !parts.includes("visual-sidebar")) return;
    active = null;
    restoreMapFocus = false;
    if (observer) observer.disconnect();
    observedRoot = null;
  });
  document.addEventListener("DOMContentLoaded", syncSidebar);
})();

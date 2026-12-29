(function () {
  "use strict";

  const TAB_KEY = "chronicle.roomBoxTab";
  const EDGE = 4;
  const FADE = 30;
  const KEY_STEP = 40;
  const SVG_NS = "http://www.w3.org/2000/svg";

  const measureCanvas = document.createElement("canvas").getContext("2d");
  const pan = { key: null, dragged: false, x: 0, y: 0 };
  let active = null;
  let observedRoot = null;
  let observer = null;
  let scheduledFrame = 0;
  let held = null;
  let restoreMapFocus = false;

  function savedTab() {
    try {
      return localStorage.getItem(TAB_KEY) === "picture" ? "picture" : "map";
    } catch (err) {
      return "map";
    }
  }

  function rememberTab(tab) {
    try {
      localStorage.setItem(TAB_KEY, tab);
    } catch (err) {
      // The choice lasts until reload when storage is unavailable.
    }
  }

  function sidebarPart() {
    return document.querySelector('[data-part="visual-sidebar"]');
  }

  function selectTab(part, name, remember) {
    const tabs = Array.from(part.querySelectorAll("[data-room-tab]"));
    if (!tabs.length) return;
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
    if (chosen.dataset.roomTab === "map" && part.querySelector("[data-room-map]")) drawMap(part);
  }

  function syncOrientation(tablist) {
    tablist.setAttribute("aria-orientation", window.matchMedia("(max-width: 768px)").matches ? "vertical" : "horizontal");
  }

  function measureLabel(text, size, bold, font) {
    measureCanvas.font = (bold ? "700 " : "400 ") + size + "px " + font;
    return measureCanvas.measureText(text).width;
  }

  function axis(sizes, space, tight, roomy) {
    const mix = function (a, b, t) { return a + (b - a) * t; };
    const total = function (t) {
      const air = sizes.reduce(function (sum, size) { return sum + size + mix(tight.pad, roomy.pad, t); }, 0);
      return air + mix(tight.gap, roomy.gap, t) * (sizes.length - 1);
    };
    const t = sizes.length > 1 ? (space - total(0)) / (total(1) - total(0)) : (space >= total(1) ? 1 : 0);
    const air = t < 0 ? 0.6 : Math.min(1, t);
    const spans = [];
    let at = 0;
    for (const size of sizes) {
      const span = size + mix(tight.pad, roomy.pad, air);
      spans.push({ at: at, size: span });
      at += span + mix(tight.gap, roomy.gap, air);
    }
    return { spans: spans, total: total(air), fits: t >= 0 };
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

  function readMap(root) {
    const rooms = Array.from(root.querySelectorAll(".room-map-room")).map(function (el) {
      const label = el.querySelector(".room-map-label");
      return {
        id: el.dataset.roomId,
        name: label ? label.textContent : el.textContent.trim(),
        col: Number(el.dataset.column),
        row: Number(el.dataset.row),
        here: el.hasAttribute("data-here"),
        highlight: el.hasAttribute("data-highlight")
      };
    });
    const ways = Array.from(root.querySelectorAll(".room-map-way")).map(function (el) {
      return { from: el.dataset.wayFrom, to: el.dataset.wayTo };
    });
    const cols = rooms.length ? Math.max.apply(null, rooms.map(function (room) { return room.col; })) + 1 : 0;
    const rows = rooms.length ? Math.max.apply(null, rooms.map(function (room) { return room.row; })) + 1 : 0;
    return { rooms: rooms, ways: ways, cols: cols, rows: rows };
  }

  function layoutMap(map, width, height, phone, font) {
    function planAt(size) {
      const nameWidths = Array.from({ length: map.cols }, function (_, col) {
        const names = map.rooms.filter(function (room) { return room.col === col; }).map(function (room) {
          return measureLabel(room.name, size, room.here || room.highlight, font);
        });
        return names.length ? Math.max.apply(null, names) : 0;
      });
      const rowHeights = Array.from({ length: map.rows }, function () { return size; });
      const x = axis(nameWidths, width - EDGE * 2, { pad: 9, gap: 9 }, { pad: 24, gap: 26 });
      const y = axis(rowHeights, height - EDGE * 2, { pad: 8, gap: 7 }, { pad: 18, gap: 16 });
      return { size: size, x: x, y: y, fits: x.fits && y.fits };
    }
    if (!phone) return planAt(14);
    const big = planAt(14);
    return big.fits ? big : planAt(13);
  }

  function boxesOf(map, plan) {
    return map.rooms.map(function (room) {
      const x = plan.x.spans[room.col];
      const y = plan.y.spans[room.row];
      return Object.assign({}, room, { l: x.at, w: x.size, t: y.at, h: y.size });
    });
  }

  function svgElement(name, attrs) {
    const el = document.createElementNS(SVG_NS, name);
    for (const key in attrs) el.setAttribute(key, attrs[key]);
    return el;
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

  function drawMap(part) {
    const root = part.querySelector("[data-room-map]");
    if (!root) {
      active = null;
      return;
    }
    const width = root.clientWidth;
    const also = root.querySelector(".room-map-also");
    const height = root.clientHeight - (also ? also.offsetHeight : 0);
    if (!width || !height) return;
    const map = readMap(root);
    if (!map.rooms.length) {
      const old = root.querySelector(".room-map-view");
      if (old) old.remove();
      root.removeAttribute("data-drawn");
      active = null;
      pan.key = (root.dataset.mapTitle || "") + "/";
      pan.dragged = false;
      pan.x = 0;
      pan.y = 0;
      return;
    }
    const phone = window.matchMedia("(max-width: 768px)").matches;
    const font = getComputedStyle(document.body).fontFamily;
    const plan = layoutMap(map, width, height, phone, font);
    const boxes = boxesOf(map, plan);
    const byId = new Map(boxes.map(function (box) { return [box.id, box]; }));
    const here = boxes.find(function (box) { return box.here; }) || boxes[0];
    const range = { x: bounds(width, plan.x.total), y: bounds(height, plan.y.total) };
    const key = (root.dataset.mapTitle || "") + "/" + here.id;
    if (pan.key !== key) {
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

    const oldView = root.querySelector(".room-map-view");
    const keepFocus = restoreMapFocus || Boolean(oldView && oldView.contains(document.activeElement));
    restoreMapFocus = false;
    const view = document.createElement("div");
    view.className = "room-map-view";
    if (movesX || movesY) {
      view.tabIndex = 0;
      view.setAttribute("role", "group");
      view.setAttribute("aria-label", "Map. Drag it or use the arrow keys to see more.");
      view.dataset.drag = movesX && movesY ? "both" : movesX ? "x" : "y";
    }
    const svg = svgElement("svg", {
      class: "room-map-svg",
      width: width,
      height: height,
      viewBox: "0 0 " + width + " " + height,
      "aria-hidden": "true"
    });
    const g = svgElement("g", { transform: shift() });
    for (const way of map.ways) {
      const a = byId.get(way.from);
      const b = byId.get(way.to);
      if (!a || !b) continue;
      g.appendChild(svgElement("line", {
        class: "room-map-way-line",
        x1: a.l + a.w / 2,
        y1: a.t + a.h / 2,
        x2: b.l + b.w / 2,
        y2: b.t + b.h / 2
      }));
    }
    for (const box of boxes) {
      g.appendChild(svgElement("rect", {
        class: "room-box-mark" + (box.here ? " here" : "") + (box.highlight ? " highlight" : ""),
        x: box.l,
        y: box.t,
        width: box.w,
        height: box.h,
        rx: 3
      }));
      const text = svgElement("text", {
        class: (box.here ? "here" : "") + (box.highlight ? " highlight" : ""),
        x: box.l + box.w / 2,
        y: box.t + box.h / 2 + plan.size * 0.35,
        "font-size": plan.size
      });
      text.textContent = box.name;
      g.appendChild(text);
    }
    svg.appendChild(g);
    view.appendChild(svg);
    if (oldView) oldView.replaceWith(view);
    else if (also) root.insertBefore(view, also);
    else root.appendChild(view);
    root.setAttribute("data-drawn", "");
    active = { root: root, view: view, g: g, range: range, width: width, height: height };
    setFades();
    if (keepFocus && (movesX || movesY)) view.focus({ preventScroll: true });
  }

  function scheduleDraw() {
    if (scheduledFrame) return;
    scheduledFrame = requestAnimationFrame(function () {
      scheduledFrame = 0;
      const part = sidebarPart();
      if (part) drawMap(part);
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
      selectTab(part, savedTab(), false);
    }
    const root = part.querySelector("[data-room-map]");
    if (!root) {
      active = null;
      return;
    }
    observeMap(root);
    if (!tablist) drawMap(part);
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
      event.stopPropagation();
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
    event.stopPropagation();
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

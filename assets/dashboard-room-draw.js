// The drawing of a Room map: where each box goes, and the SVG of the ways, the boxes and the
// names. The map of a Game in the sidebar and the map of a World in its editor both use it.
window.chronicleRoomDraw = (function () {
  "use strict";

  const EDGE = 4;
  const ARROW = 10;
  const SVG_NS = "http://www.w3.org/2000/svg";

  const WRAP_AT_14 = 130;
  // A column that the layout keeps empty holds a way off the corner of a Room.
  const EMPTY_COLUMN = 30;
  const X_TIGHT = { pad: 9, gap: 9 };
  const X_ROOMY = { pad: 24, gap: 26 };
  const Y_TIGHT = { pad: 8, gap: 7 };
  const Y_ROOMY = { pad: 18, gap: 16 };
  // internal/domain/roommap/geometry.go closeTo assumes these pads and gaps.

  const measureCanvas = document.createElement("canvas").getContext("2d");

  function measureLabel(text, size, bold, font) {
    measureCanvas.font = (bold ? "700 " : "400 ") + size + "px " + font;
    return measureCanvas.measureText(text).width;
  }

  function wrapLabel(text, size, bold, font, limit) {
    if (measureLabel(text, size, bold, font) <= limit) return [text];
    const lines = [];
    let line = "";
    const words = text.split(" ");
    for (const word of words) {
      const candidate = line ? line + " " + word : word;
      if (measureLabel(candidate, size, bold, font) <= limit) {
        line = candidate;
        continue;
      }
      if (line) {
        lines.push(line);
        line = "";
      }
      if (measureLabel(word, size, bold, font) <= limit) {
        line = word;
        continue;
      }
      let chunk = "";
      for (const ch of word) {
        const next = chunk + ch;
        if (chunk && measureLabel(next, size, bold, font) > limit) {
          lines.push(chunk);
          chunk = ch;
        } else {
          chunk = next;
        }
      }
      line = chunk;
    }
    if (line) lines.push(line);
    return lines.length ? lines : [text];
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

  function readMap(root) {
    const rooms = Array.from(root.querySelectorAll(".room-map-room")).map(function (el) {
      const label = el.querySelector(".room-map-label");
      return {
        id: el.dataset.roomId,
        name: label ? label.textContent : el.textContent.trim(),
        col: Number(el.dataset.column),
        row: Number(el.dataset.row),
        here: el.hasAttribute("data-here"),
        highlight: el.hasAttribute("data-highlight"),
        exit: el.hasAttribute("data-travel-exit"),
        hidden: el.hasAttribute("data-hidden")
      };
    });
    const ways = Array.from(root.querySelectorAll(".room-map-way")).map(function (el) {
      return {
        from: el.dataset.wayFrom,
        to: el.dataset.wayTo,
        route: el.hasAttribute("data-route"),
        oneWay: el.hasAttribute("data-way-oneway")
      };
    });
    const cols = rooms.length ? Math.max.apply(null, rooms.map(function (room) { return room.col; })) + 1 : 0;
    const rows = rooms.length ? Math.max.apply(null, rooms.map(function (room) { return room.row; })) + 1 : 0;
    return { rooms: rooms, ways: ways, cols: cols, rows: rows };
  }

  function layoutMap(map, width, height, phone, font, spacing) {
    const space = spacing || { x: [X_TIGHT, X_ROOMY], y: [Y_TIGHT, Y_ROOMY] };
    function planAt(size) {
      const lineHeight = size * 1.2;
      const wrapLimit = Math.min((WRAP_AT_14 * size) / 14, Math.max(20, width - EDGE * 2 - 24));
      const labels = new Map();
      const nameWidths = Array.from({ length: map.cols }, function () { return EMPTY_COLUMN; });
      const rowHeights = Array.from({ length: map.rows }, function () { return 0; });
      for (const room of map.rooms) {
        const bold = room.here || room.highlight;
        const lines = wrapLabel(room.name, size, bold, font, wrapLimit);
        const widths = lines.map(function (line) { return measureLabel(line, size, bold, font); });
        const label = {
          lines: lines,
          width: Math.max.apply(null, widths),
          height: size + (lines.length - 1) * lineHeight
        };
        labels.set(room.id, label);
        nameWidths[room.col] = Math.max(nameWidths[room.col], label.width);
        rowHeights[room.row] = Math.max(rowHeights[room.row], label.height);
      }
      const x = axis(nameWidths, width - EDGE * 2, space.x[0], space.x[1]);
      const y = axis(rowHeights, height - EDGE * 2, space.y[0], space.y[1]);
      return { size: size, lineHeight: lineHeight, x: x, y: y, labels: labels, tallest: rowHeights, fits: x.fits && y.fits };
    }
    if (!phone) return planAt(14);
    const big = planAt(14);
    return big.fits ? big : planAt(13);
  }

  function boxesOf(map, plan) {
    return map.rooms.map(function (room) {
      const x = plan.x.spans[room.col];
      const y = plan.y.spans[room.row];
      const h = y.size - (plan.tallest[room.row] - plan.labels.get(room.id).height);
      return Object.assign({}, room, { l: x.at, w: x.size, t: y.at + (y.size - h) / 2, h: h });
    });
  }

  function svgElement(name, attrs) {
    const el = document.createElementNS(SVG_NS, name);
    for (const key in attrs) el.setAttribute(key, attrs[key]);
    return el;
  }

  /** Where the line between the middles of two boxes crosses the edge of the first. */
  function edgePoint(box, other) {
    const x = box.l + box.w / 2;
    const y = box.t + box.h / 2;
    const dx = other.l + other.w / 2 - x;
    const dy = other.t + other.h / 2 - y;
    const share = Math.min(dx ? box.w / 2 / Math.abs(dx) : Infinity, dy ? box.h / 2 / Math.abs(dy) : Infinity);
    return { x: x + dx * share, y: y + dy * share };
  }

  function drawRoute(g, from, to) {
    const start = edgePoint(from, to);
    const tip = edgePoint(to, from);
    const length = Math.hypot(tip.x - start.x, tip.y - start.y);
    if (!length) return;
    const ux = (tip.x - start.x) / length;
    const uy = (tip.y - start.y) / length;
    const head = Math.min(ARROW, Math.max(length * 0.55, Math.min(6, length)));
    const neck = { x: tip.x - ux * head, y: tip.y - uy * head };
    const side = head * 0.65;
    g.appendChild(svgElement("line", {
      class: "room-map-route-line" + (to.exit ? " exit" : ""),
      x1: start.x, y1: start.y, x2: neck.x, y2: neck.y
    }));
    g.appendChild(svgElement("path", {
      class: "room-map-route-head",
      d: "M" + tip.x + " " + tip.y +
        "L" + (neck.x - uy * side) + " " + (neck.y + ux * side) +
        "L" + (neck.x + uy * side) + " " + (neck.y - ux * side) + "Z"
    }));
  }

  // Appends the ways, then the boxes with their names, to the group g.
  function paint(g, map, boxes, plan) {
    const byId = new Map(boxes.map(function (box) { return [box.id, box]; }));
    for (const way of map.ways) {
      const a = byId.get(way.from);
      const b = byId.get(way.to);
      if (!a || !b) continue;
      if (way.route || way.oneWay) {
        drawRoute(g, a, b);
        continue;
      }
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
        class: "room-box-mark" + (box.here ? " here" : "") + (box.highlight ? " highlight" : "") + (box.hidden ? " hidden-room" : ""),
        x: box.l,
        y: box.t,
        width: box.w,
        height: box.h,
        rx: 3
      }));
      const label = plan.labels.get(box.id);
      const text = svgElement("text", {
        class: (box.here ? "here" : "") + (box.highlight ? " highlight" : ""),
        "font-size": plan.size
      });
      const blockTop = box.t + box.h / 2 - (label.lines.length * plan.lineHeight) / 2;
      label.lines.forEach(function (line, index) {
        const span = svgElement("tspan", {
          x: box.l + box.w / 2,
          y: blockTop + index * plan.lineHeight + plan.lineHeight / 2 + plan.size * 0.35
        });
        span.textContent = line;
        text.appendChild(span);
      });
      g.appendChild(text);
    }
  }

  return {
    EDGE: EDGE,
    readMap: readMap,
    layoutMap: layoutMap,
    boxesOf: boxesOf,
    svgElement: svgElement,
    paint: paint
  };
})();

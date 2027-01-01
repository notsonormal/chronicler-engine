// The map of a World in its editor: the drawing of the sidebar, larger, with each box a link.
(function () {
  "use strict";

  const draw = window.chronicleRoomDraw;
  const LARGEST_SCALE = 1.25;
  // So tall that the rows of a drawing get their full air: the picture scrolls instead.
  const ANY_HEIGHT = 100000;
  const PHONE_QUERY = "(max-width: 768px)";

  function drawArea(root) {
    const map = draw.readMap(root);
    if (!map.rooms.length) return;
    const style = getComputedStyle(root);
    // The drawing has margins for the plus signs, and they are no room for it.
    const available = root.parentElement.clientWidth - parseFloat(style.marginLeft) - parseFloat(style.marginRight);
    if (available <= 0) return;
    const narrow = window.matchMedia(PHONE_QUERY).matches;
    const plan = draw.layoutMap(map, available, ANY_HEIGHT, narrow, style.fontFamily);
    const width = plan.x.total + draw.EDGE * 2;
    const height = plan.y.total + draw.EDGE * 2;
    const scale = Math.max(1, Math.min(LARGEST_SCALE, available / width));
    const boxes = draw.boxesOf(map, plan);

    const svg = draw.svgElement("svg", {
      class: "room-map-svg",
      width: width * scale,
      height: height * scale,
      viewBox: "0 0 " + width + " " + height,
      "aria-hidden": "true"
    });
    const g = draw.svgElement("g", { transform: "translate(" + draw.EDGE + " " + draw.EDGE + ")" });
    draw.paint(g, map, boxes, plan);
    svg.appendChild(g);
    root.querySelector("svg")?.remove();
    root.prepend(svg);
    root.style.width = width * scale + "px";

    // Each item of the list lies on its box, so that its link is the box for a pointer and a key.
    const items = new Map(Array.from(root.querySelectorAll(".room-map-room")).map(function (el) {
      return [el.dataset.roomId, el];
    }));
    for (const box of boxes) {
      const item = items.get(box.id);
      item.style.left = (box.l + draw.EDGE) * scale + "px";
      item.style.top = (box.t + draw.EDGE) * scale + "px";
      item.style.width = box.w * scale + "px";
      item.style.height = box.h * scale + "px";
    }
    root.setAttribute("data-drawn", "");
  }

  let observed = null;
  const observer = new ResizeObserver(function () {
    observed?.querySelectorAll("[data-map-draw]").forEach(drawArea);
  });

  document.addEventListener("screen:loaded", function (evt) {
    if (!evt.detail.parts.includes("worlds")) return;
    const picture = document.getElementById("world-map-picture");
    if (picture !== observed) {
      observer.disconnect();
      observed = picture;
      if (picture) observer.observe(picture);
    }
    picture?.querySelectorAll("[data-map-draw]").forEach(drawArea);
    picture?.querySelector(".map-room.is-selected")?.scrollIntoView({ block: "nearest", inline: "nearest" });
  });

  document.addEventListener("change", function (evt) {
    const jump = evt.target.closest("select[data-world-jump]");
    if (jump) window.location.hash = jump.value;
  });
})();

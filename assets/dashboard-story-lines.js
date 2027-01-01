document.addEventListener("click", function (evt) {
  // A click without a pointer comes from the keyboard, which goes on to the form.
  if (evt.target.closest(".story-lines [data-world-go]")) openedByKeyboard = evt.detail === 0;
});

let openedByKeyboard = false;

const SMALLEST_STORY_ZOOM = 0.85;

function fitStoryPicture() {
  const canvas = document.querySelector(".story-canvas");
  if (!canvas) return;
  const room = canvas.parentElement.clientWidth;
  canvas.style.zoom = Math.max(SMALLEST_STORY_ZOOM, Math.min(1, room / parseFloat(getComputedStyle(canvas).width)));
}

const ROOM_FOR_PLUS = 36;

let shownObjective = "";
let shownSpot = "";

function isInView(box) {
  const { top, bottom, left, right } = box.getBoundingClientRect();
  const view = box.closest(".story-picture").getBoundingClientRect();
  return top >= view.top && left >= view.left && right <= view.right && bottom + ROOM_FOR_PLUS <= view.bottom;
}

function showSelectedObjective() {
  const selected = document.querySelector(".story-box.is-selected");
  const id = selected ? selected.id : "";
  const spot = selected ? selected.getAttribute("style") : "";
  const isNew = id !== shownObjective;
  const moved = spot !== shownSpot;
  shownObjective = id;
  shownSpot = spot;
  if (!selected) return;
  if (isNew || moved) {
    if (!isInView(selected)) selected.scrollIntoView({ block: "center", inline: "center" });
  }
  if (!isNew) return;
  document.querySelector(".lines-drawer").scrollTop = 0;
  if (openedByKeyboard) document.querySelector('.lines-drawer input[name="name"]').focus();
  openedByKeyboard = false;
}

document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("worlds")) return;
  fitStoryPicture();
  showSelectedObjective();
});

window.addEventListener("resize", fitStoryPicture);

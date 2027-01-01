document.addEventListener("input", function (evt) {
  if (evt.target.id === "story-find") findObjectives();
});

document.addEventListener("click", function (evt) {
  // A click without a pointer comes from the keyboard, which goes on to the form.
  if (evt.target.closest(".story-editor [data-world-go]")) openedByKeyboard = evt.detail === 0;
});

let openedByKeyboard = false;

function findObjectives() {
  const find = document.getElementById("story-find");
  if (!find) return;
  const list = find.closest(".story-list");
  const words = find.value.trim().toLowerCase();
  list.classList.toggle("is-finding", words !== "");
  let found = 0;
  const goals = list.querySelectorAll("[data-find]");
  goals.forEach((goal) => {
    const lines = goal.dataset.find.split("\n");
    const line = lines.findIndex((text) => text.includes(words));
    goal.hidden = line < 0;
    if (!goal.hidden) found += 1;
    if (words && line > 0) goal.setAttribute("data-match", aroundWords(lines[line], words));
    else goal.removeAttribute("data-match");
    const box = document.getElementById(goal.id.replace("story-goal-", "story-box-"));
    if (box) box.classList.toggle("is-dimmed", goal.hidden);
  });
  document.getElementById("story-find-none").hidden = found > 0 || goals.length === 0;
}

function aroundWords(text, words) {
  const at = text.indexOf(words);
  const from = Math.max(0, at - 24);
  const to = at + words.length + 36;
  return `${from > 0 ? "…" : ""}${text.slice(from, to)}${to < text.length ? "…" : ""}`;
}

const SMALLEST_STORY_ZOOM = 0.85;

function fitStoryPicture() {
  const canvas = document.querySelector(".story-canvas");
  if (!canvas) return;
  const room = canvas.parentElement.clientWidth;
  canvas.style.zoom = Math.max(SMALLEST_STORY_ZOOM, Math.min(1, room / canvas.dataset.width));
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
    document.querySelector(".story-goal.is-selected").scrollIntoView({ block: "nearest" });
  }
  if (!isNew) return;
  document.querySelector(".story-pane").scrollTop = 0;
  if (openedByKeyboard) document.querySelector('.story-form input[name="name"]').focus();
  openedByKeyboard = false;
}

document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("worlds")) return;
  findObjectives();
  fitStoryPicture();
  showSelectedObjective();
});

window.addEventListener("resize", fitStoryPicture);

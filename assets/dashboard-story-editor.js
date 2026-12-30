document.addEventListener("input", function (evt) {
  if (evt.target.id === "story-find") findObjectives();
});

// What the head says is about the last edit, so it goes when the person moves on.
document.addEventListener("click", function (evt) {
  const link = evt.target.closest(".story-editor [data-worlds-sel]");
  if (!link) return;
  const editor = link.closest(".story-editor");
  writeStoryNote(editor, "");
  editor.querySelector(".story-saved").removeAttribute("data-saved");
  // A click without a pointer comes from the keyboard, which goes on to the form.
  openedByKeyboard = evt.detail === 0;
});

let openedByKeyboard = false;
let storyHadFocus = false;

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  const element = evt.detail.elt;
  const editor = element.closest(".story-editor");
  if (!editor) return;
  if (evt.detail.requestConfig.verb === "get") return;
  writeStoryNote(editor, "");
  // Before the request, because it disables the pressed button.
  storyHadFocus = editor.contains(document.activeElement);
});

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr, requestConfig: request } = evt.detail;
  if (!xhr || request.verb === "get") return;
  if (requestAnswer(evt).outcome !== "done") {
    storyHadFocus = false;
    return;
  }
  const editor = document.querySelector(".story-editor");
  if (!editor) return;
  if (element.matches("[data-story-undo]")) {
    editor.querySelectorAll("[data-editing]").forEach((form) => form.removeAttribute("data-editing"));
  }
  if (editor.contains(element) || request.path.endsWith("/objectives")) {
    writeStoryNote(editor, plainResponseText(xhr.responseText));
  }
});

// The note is an attribute that the element lists in `data-keep`, so a screen load leaves it.
function writeStoryNote(editor, text) {
  const note = editor.querySelector(".story-note");
  if (text) note.setAttribute("data-note", text);
  else note.removeAttribute("data-note");
}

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
  // A pressed button may go with what it removed, so the keyboard goes to the button that brings it back.
  if (storyHadFocus && !document.activeElement.closest(".story-editor")) document.getElementById("story-undo")?.focus();
  storyHadFocus = false;
});

window.addEventListener("resize", fitStoryPicture);

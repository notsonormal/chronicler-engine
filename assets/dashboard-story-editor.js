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
});

let storyDeleted = false;

document.body.addEventListener("htmx:beforeRequest", function (evt) {
  const element = evt.detail.elt;
  const editor = element.closest(".story-editor");
  if (!editor) return;
  if (evt.detail.requestConfig.verb !== "get") writeStoryNote(editor, "");
});

document.body.addEventListener("htmx:afterRequest", function (evt) {
  const { elt: element, xhr, requestConfig: request } = evt.detail;
  if (!xhr || request.verb === "get" || requestAnswer(evt).outcome !== "done") return;
  const editor = document.querySelector(".story-editor");
  if (!editor) return;
  if (element.matches("[data-story-undo]")) {
    editor.querySelectorAll("[data-editing]").forEach((form) => form.removeAttribute("data-editing"));
  }
  if (element.id === "story-delete") storyDeleted = true;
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
    goal.hidden = !goal.dataset.find.includes(words);
    if (!goal.hidden) found += 1;
  });
  document.getElementById("story-find-none").hidden = found > 0 || goals.length === 0;
}

const SMALLEST_STORY_ZOOM = 0.85;

function fitStoryPicture() {
  const canvas = document.querySelector(".story-canvas");
  if (!canvas) return;
  const room = canvas.parentElement.clientWidth;
  canvas.style.zoom = Math.max(SMALLEST_STORY_ZOOM, Math.min(1, room / canvas.dataset.width));
}

let shownObjective = "";

function showSelectedObjective() {
  const selected = document.querySelector(".story-box.is-selected");
  const id = selected ? selected.id : "";
  if (id === shownObjective) return;
  shownObjective = id;
  if (!selected) return;
  document.querySelector(".story-pane").scrollTop = 0;
  for (const element of [selected, document.querySelector(".story-goal.is-selected")]) {
    element.scrollIntoView({ block: "nearest", inline: "nearest" });
  }
}

document.addEventListener("screen:loaded", function (evt) {
  if (!evt.detail.parts.includes("worlds")) return;
  findObjectives();
  fitStoryPicture();
  showSelectedObjective();
  // The pressed button went with the Objective, so the keyboard goes to the button that brings it back.
  if (storyDeleted && !document.activeElement.closest(".story-editor")) document.getElementById("story-undo")?.focus();
  storyDeleted = false;
});

window.addEventListener("resize", fitStoryPicture);

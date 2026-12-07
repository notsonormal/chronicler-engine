// The Game menu: the Display name in the header opens it. The header is a part, so
// a screen load morphs the menu. The open state lives in `hidden` on the menu and
// `aria-expanded` on the button, which `data-keep` keeps through a load, and the
// listeners sit on the document, so a load never drops them.

function gameMenuButton() {
  return document.getElementById("game-menu-button");
}

function gameMenu() {
  return document.getElementById("game-menu");
}

function gameMenuIsOpen() {
  const menu = gameMenu();
  return !!menu && !menu.hidden;
}

function gameMenuItems() {
  const menu = gameMenu();
  return menu ? Array.from(menu.querySelectorAll('[role="menuitem"]')) : [];
}

function openGameMenu(focusIndex) {
  const menu = gameMenu();
  const button = gameMenuButton();
  if (!menu || !button) return;
  menu.hidden = false;
  button.setAttribute("aria-expanded", "true");
  const items = gameMenuItems();
  const item = items[(focusIndex + items.length) % items.length];
  if (item) item.focus();
}

function closeGameMenu(returnFocus) {
  const menu = gameMenu();
  const button = gameMenuButton();
  if (!menu || !button || menu.hidden) return;
  menu.hidden = true;
  button.setAttribute("aria-expanded", "false");
  if (returnFocus) button.focus();
}

function moveGameMenuFocus(key) {
  const items = gameMenuItems();
  if (items.length === 0) return;
  const at = items.indexOf(document.activeElement);
  const last = items.length - 1;
  const next = {
    ArrowDown: at < 0 || at === last ? 0 : at + 1,
    ArrowUp: at <= 0 ? last : at - 1,
    Home: 0,
    End: last,
  }[key];
  items[next].focus();
}

// htmx sends the request of an item in its own click listener, before this one runs.
// An item that opens the edit dialog names its focus target in `data-return-focus`, and
// leaves focus to the dialog until the dialog closes.
document.addEventListener("click", function (event) {
  const target = event.target instanceof Element ? event.target : null;
  if (!target) return;
  if (target.closest("#game-menu-button")) {
    if (gameMenuIsOpen()) closeGameMenu(true);
    else openGameMenu(0);
    return;
  }
  if (!gameMenuIsOpen()) return;
  const item = target.closest('#game-menu [role="menuitem"]');
  if (item) {
    closeGameMenu(!item.hasAttribute("data-return-focus"));
    return;
  }
  if (!target.closest("#game-menu")) closeGameMenu(false);
});

const GAME_MENU_KEYS = ["ArrowDown", "ArrowUp", "Home", "End"];

document.addEventListener("keydown", function (event) {
  const target = event.target instanceof Element ? event.target : null;
  if (!target) return;
  if (target.closest("#game-menu-button")) {
    if (gameMenuIsOpen() && event.key === "Escape") {
      event.preventDefault();
      closeGameMenu(true);
    } else if (!gameMenuIsOpen() && (event.key === "ArrowDown" || event.key === "ArrowUp")) {
      event.preventDefault();
      openGameMenu(event.key === "ArrowDown" ? 0 : -1);
    }
    return;
  }
  if (!gameMenuIsOpen() || !target.closest("#game-menu")) return;
  if (event.key === "Escape") {
    event.preventDefault();
    closeGameMenu(true);
  } else if (event.key === "Tab") {
    // Focus goes back to the button first, so the browser moves Tab on from there.
    closeGameMenu(true);
  } else if (GAME_MENU_KEYS.includes(event.key)) {
    event.preventDefault();
    moveGameMenuFocus(event.key);
  }
});

// A click elsewhere closes the menu, and so does focus that leaves it by other means.
document.addEventListener("focusin", function (event) {
  if (!gameMenuIsOpen()) return;
  const target = event.target instanceof Element ? event.target : null;
  if (target && target.closest(".game-menu-anchor")) return;
  closeGameMenu(false);
});

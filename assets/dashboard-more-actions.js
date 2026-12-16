function moreActionsElements() {
  const wrap = document.getElementById("more-actions");
  const btn = document.getElementById("more-actions-btn");
  const menu = document.getElementById("more-actions-menu");
  const autoplayToggle = document.getElementById("menu-action-autoplay");
  const autoplayForm = document.getElementById("autoplay-form");
  const cyclesInput = document.getElementById("autoplay-cycles");
  const items = menu ? Array.from(menu.querySelectorAll('.more-menu-item[role="menuitem"]')) : [];
  return { wrap, btn, menu, items, autoplayToggle, autoplayForm, cyclesInput };
}

function isMoreActionsOpen() {
  const { menu } = moreActionsElements();
  return !!(menu && !menu.hidden);
}

function setMoreMenuActive(index) {
  const { items } = moreActionsElements();
  items.forEach((item, i) => item.classList.toggle("active", i === index));
  if (index >= 0 && items[index]) {
    items[index].focus({ preventScroll: true });
  }
}

function setAutoplayPanelOpen(open) {
  const { autoplayToggle, autoplayForm, cyclesInput } = moreActionsElements();
  if (!autoplayForm || !autoplayToggle) return;
  autoplayForm.hidden = !open;
  autoplayToggle.setAttribute("aria-expanded", String(open));
  if (open && cyclesInput) {
    cyclesInput.focus({ preventScroll: true });
    cyclesInput.select();
  }
}

function closeMoreActionsMenu({ restoreFocus = false } = {}) {
  const { btn, menu, items } = moreActionsElements();
  if (!menu) return;
  menu.hidden = true;
  if (btn) btn.setAttribute("aria-expanded", "false");
  items.forEach((item) => item.classList.remove("active"));
  setAutoplayPanelOpen(false);
  if (restoreFocus && btn && !btn.disabled) btn.focus({ preventScroll: true });
}

function openMoreActionsMenu(focusIndex = -1) {
  const { btn, menu, items } = moreActionsElements();
  if (!btn || !menu || btn.disabled || actionIsGenerating()) return;
  if (typeof closeSlashMenu === "function") closeSlashMenu();
  menu.hidden = false;
  btn.setAttribute("aria-expanded", "true");
  if (focusIndex >= 0 && items[focusIndex]) {
    setMoreMenuActive(focusIndex);
  } else {
    items.forEach((item) => item.classList.remove("active"));
    menu.focus({ preventScroll: true });
  }
}

function handleMoreMenuItemClick(item) {
  const action = item.dataset.action;
  if (action === "immediate") {
    closeMoreActionsMenu({ restoreFocus: false });
    focusCommandInput();
  } else if (action === "prefix") {
    const prefix = item.dataset.prefix || "";
    closeMoreActionsMenu({ restoreFocus: false });
    const input = commandInput();
    if (input && prefix) fillCommandPrefix(prefix, input);
  } else if (action === "toggle-autoplay") {
    const { autoplayForm } = moreActionsElements();
    if (autoplayForm) setAutoplayPanelOpen(autoplayForm.hidden);
  }
}

document.addEventListener("click", function (e) {
  const target = e.target;
  if (!(target instanceof Element)) return;
  const trigger = target.closest("#more-actions-btn");
  if (trigger) {
    if (isMoreActionsOpen()) closeMoreActionsMenu({ restoreFocus: false });
    else openMoreActionsMenu(-1);
    return;
  }
  const item = target.closest('#more-actions-menu .more-menu-item[role="menuitem"]');
  if (item) {
    handleMoreMenuItemClick(item);
  }
});

document.addEventListener("keydown", function (e) {
  const target = e.target;
  if (!(target instanceof Element)) return;
  const { btn, menu, items } = moreActionsElements();
  if (btn && target === btn) {
    if (btn.disabled || actionIsGenerating()) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      openMoreActionsMenu(0);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      openMoreActionsMenu(items.length - 1);
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      if (isMoreActionsOpen()) closeMoreActionsMenu({ restoreFocus: true });
      else openMoreActionsMenu(0);
    } else if (e.key === "Escape" && isMoreActionsOpen()) {
      e.preventDefault();
      closeMoreActionsMenu({ restoreFocus: true });
    }
    return;
  }
  if (!isMoreActionsOpen() || !menu || !menu.contains(target)) return;
  if (e.key === "Escape") {
    e.preventDefault();
    closeMoreActionsMenu({ restoreFocus: true });
    return;
  }
  if (target.closest("#autoplay-form")) return;
  if (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Home" || e.key === "End") {
    e.preventDefault();
    const current = items.indexOf(document.activeElement);
    const next = nextMenuIndex(current, e.key, items.length);
    if (next >= 0) setMoreMenuActive(next);
  }
});

document.addEventListener("mousedown", function (e) {
  const target = e.target;
  if (!(target instanceof Node) || !isMoreActionsOpen()) return;
  const { wrap } = moreActionsElements();
  if (wrap && !wrap.contains(target)) closeMoreActionsMenu({ restoreFocus: false });
});

document.addEventListener("focusin", function (e) {
  const target = e.target;
  if (!(target instanceof Element) || !isMoreActionsOpen()) return;
  if (target.matches('#more-actions-menu .more-menu-item[role="menuitem"]')) {
    const { items } = moreActionsElements();
    items.forEach((item) => item.classList.toggle("active", item === target));
  }
});

document.addEventListener("focusout", function (e) {
  if (!isMoreActionsOpen()) return;
  const { wrap } = moreActionsElements();
  if (!wrap || !wrap.contains(e.target)) return;
  if (e.relatedTarget instanceof Node && !wrap.contains(e.relatedTarget)) {
    closeMoreActionsMenu({ restoreFocus: false });
  }
});

document.addEventListener("screen:loaded", function () {
  if (!isMoreActionsOpen()) return;
  const { btn } = moreActionsElements();
  if ((btn && btn.disabled) || statusIsAutoplay()) {
    closeMoreActionsMenu({ restoreFocus: false });
  }
});

document.addEventListener("screen:cleared", function () {
  if (isMoreActionsOpen()) closeMoreActionsMenu({ restoreFocus: false });
});

// Tabbed Character and Persona editor dialog widgets: tab switching, dynamic
// relationship rows synced to a JSON field, and seed image portrait slots.

(function () {
  function activateDialogTab(tablist, tabBtn) {
    const form = tablist.closest("form") || tablist.closest("[data-dialog-form]");
    if (!form) return;
    const key = tabBtn.getAttribute("data-dialog-tab");
    for (const btn of tablist.querySelectorAll("[data-dialog-tab]")) {
      btn.setAttribute("aria-selected", btn === tabBtn ? "true" : "false");
    }
    for (const panel of form.querySelectorAll("[data-dialog-tabpanel]")) {
      panel.hidden = panel.getAttribute("data-dialog-tabpanel") !== key;
    }
  }

  function syncRelationships(editor) {
    const jsonInput = editor.querySelector("[data-rel-json]");
    const emptyHint = editor.querySelector("[data-rel-empty]");
    const rows = Array.from(editor.querySelectorAll("[data-rel-rows] [data-rel-row]"));
    const items = rows.map(function (row) {
      const withEl = row.querySelector("[data-rel-with]");
      const textEl = row.querySelector("[data-rel-text]");
      return {
        with: withEl ? withEl.value : "",
        static: textEl ? textEl.value : "",
      };
    });
    if (jsonInput) jsonInput.value = JSON.stringify(items);
    if (emptyHint) emptyHint.hidden = rows.length > 0;
  }

  function releaseUploadPreview(img) {
    if (img && img.dataset.objectUrl) {
      URL.revokeObjectURL(img.dataset.objectUrl);
      delete img.dataset.objectUrl;
    }
  }

  // A chosen file takes the slot's place until Save, so the slot then shows the file and
  // leaves the stored path alone. Choosing a seed image or Remove drops the file again.
  function previewUploadedFile(slot, file) {
    const img = slot.querySelector("[data-slot-img]");
    const empty = slot.querySelector("[data-slot-empty]");
    const pathEl = slot.querySelector("[data-slot-path]");
    const clearBtn = slot.querySelector("[data-slot-clear]");
    const grid = slot.querySelector("[data-slot-grid]");
    const pickBtn = slot.querySelector("[data-slot-pick]");
    releaseUploadPreview(img);
    if (img) {
      img.dataset.objectUrl = URL.createObjectURL(file);
      img.src = img.dataset.objectUrl;
      img.hidden = false;
    }
    if (empty) empty.hidden = true;
    if (pathEl) pathEl.textContent = file.name;
    if (clearBtn) clearBtn.setAttribute("aria-disabled", "false");
    for (const option of slot.querySelectorAll("[data-slot-choose]")) {
      option.classList.remove("is-picked");
    }
    if (grid) grid.hidden = true;
    if (pickBtn) pickBtn.setAttribute("aria-expanded", "false");
  }

  function setPortraitSlot(slot, storedPath, previewUrl) {
    const input = slot.querySelector("[data-slot-input]");
    const fileInput = slot.querySelector("[data-slot-file]");
    const img = slot.querySelector("[data-slot-img]");
    if (fileInput) fileInput.value = "";
    releaseUploadPreview(img);
    const empty = slot.querySelector("[data-slot-empty]");
    const pathEl = slot.querySelector("[data-slot-path]");
    const clearBtn = slot.querySelector("[data-slot-clear]");
    const grid = slot.querySelector("[data-slot-grid]");
    const pickBtn = slot.querySelector("[data-slot-pick]");
    if (input) input.value = storedPath;
    if (img) {
      img.src = previewUrl || "";
      img.hidden = !storedPath;
    }
    if (empty) empty.hidden = Boolean(storedPath);
    if (pathEl) pathEl.textContent = storedPath;
    if (clearBtn) clearBtn.setAttribute("aria-disabled", storedPath ? "false" : "true");
    for (const option of slot.querySelectorAll("[data-slot-choose]")) {
      option.classList.toggle("is-picked", option.getAttribute("data-path") === storedPath);
    }
    if (grid) grid.hidden = true;
    if (pickBtn) pickBtn.setAttribute("aria-expanded", "false");
  }

  document.addEventListener("click", function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;

    const tabBtn = target.closest("[data-dialog-tab]");
    if (tabBtn) {
      const tablist = tabBtn.closest('[role="tablist"]');
      if (tablist) activateDialogTab(tablist, tabBtn);
      return;
    }

    const addRel = target.closest("[data-rel-add]");
    if (addRel) {
      const editor = addRel.closest("[data-rel-editor]");
      if (!editor) return;
      const tpl = editor.querySelector("[data-rel-row-template]");
      const rows = editor.querySelector("[data-rel-rows]");
      if (!tpl || !rows) return;
      rows.appendChild(tpl.content.cloneNode(true));
      syncRelationships(editor);
      const added = rows.lastElementChild;
      const select = added ? added.querySelector("[data-rel-with]") : null;
      if (select) select.focus();
      return;
    }

    const removeRel = target.closest("[data-rel-remove]");
    if (removeRel) {
      const row = removeRel.closest("[data-rel-row]");
      const editor = removeRel.closest("[data-rel-editor]");
      if (row) row.remove();
      if (editor) syncRelationships(editor);
      return;
    }

    const uploadBtn = target.closest("[data-slot-upload]");
    if (uploadBtn) {
      const fileInput = uploadBtn.closest("[data-slot]")?.querySelector("[data-slot-file]");
      if (fileInput) fileInput.click();
      return;
    }

    const pickBtn = target.closest("[data-slot-pick]");
    if (pickBtn) {
      const slot = pickBtn.closest("[data-slot]");
      const grid = slot ? slot.querySelector("[data-slot-grid]") : null;
      if (!grid) return;
      grid.hidden = !grid.hidden;
      pickBtn.setAttribute("aria-expanded", String(!grid.hidden));
      return;
    }

    const chooseBtn = target.closest("[data-slot-choose]");
    if (chooseBtn) {
      const slot = chooseBtn.closest("[data-slot]");
      if (!slot) return;
      setPortraitSlot(
        slot,
        chooseBtn.getAttribute("data-path") || "",
        chooseBtn.getAttribute("data-src") || ""
      );
      return;
    }

    const clearBtn = target.closest("[data-slot-clear]");
    if (clearBtn) {
      if (clearBtn.getAttribute("aria-disabled") === "true") return;
      const slot = clearBtn.closest("[data-slot]");
      if (slot) setPortraitSlot(slot, "", "");
    }
  });

  document.addEventListener("keydown", function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;
    const tabBtn = target.closest('[role="tablist"] [data-dialog-tab]');
    if (!tabBtn) return;
    const tablist = tabBtn.closest('[role="tablist"]');
    const tabs = Array.from(tablist.querySelectorAll("[data-dialog-tab]"));
    const index = tabs.indexOf(tabBtn);
    if (index < 0) return;

    let nextIndex = -1;
    if (evt.key === "ArrowRight") nextIndex = (index + 1) % tabs.length;
    else if (evt.key === "ArrowLeft") nextIndex = (index - 1 + tabs.length) % tabs.length;
    else if (evt.key === "Home") nextIndex = 0;
    else if (evt.key === "End") nextIndex = tabs.length - 1;
    if (nextIndex < 0) return;

    evt.preventDefault();
    tabs[nextIndex].focus();
    activateDialogTab(tablist, tabs[nextIndex]);
  });

  document.addEventListener("input", function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;
    const relEditor = target.closest("[data-rel-editor]");
    if (relEditor) syncRelationships(relEditor);
  });

  document.addEventListener("change", function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;
    if (target.matches("[data-slot-file]")) {
      const slot = target.closest("[data-slot]");
      const file = target.files && target.files[0];
      if (slot && file) previewUploadedFile(slot, file);
      return;
    }
    const relEditor = target.closest("[data-rel-editor]");
    if (relEditor) syncRelationships(relEditor);
  });

  document.body.addEventListener("htmx:configRequest", function (evt) {
    const elt = evt.detail && evt.detail.elt;
    if (!elt || typeof elt.closest !== "function") return;
    const form = elt.closest("form[data-card-editor-form]");
    if (!form) return;
    for (const editor of form.querySelectorAll("[data-rel-editor]")) {
      syncRelationships(editor);
      const jsonInput = editor.querySelector("[data-rel-json]");
      if (jsonInput && jsonInput.name && evt.detail.parameters) {
        evt.detail.parameters[jsonInput.name] = jsonInput.value;
      }
    }
  });
})();

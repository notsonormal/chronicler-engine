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

  function syncGamePartnerControls(editor) {
    const addBtn = editor.querySelector("[data-rel-add]");
    const selects = Array.from(editor.querySelectorAll("[data-rel-rows] [data-rel-with]"));
    const chosen = new Set(selects.map((sel) => sel.value).filter(Boolean));
    for (const sel of selects) {
      for (const opt of sel.options) {
        if (!opt.value) continue;
        opt.disabled = chosen.has(opt.value) && sel.value !== opt.value;
      }
    }
    if (addBtn) {
      const tpl = editor.querySelector("[data-rel-row-template]");
      const tplSelect = tpl ? tpl.content.querySelector("[data-rel-with]") : null;
      const available = tplSelect
        ? Array.from(tplSelect.options).some((opt) => opt.value && !chosen.has(opt.value))
        : false;
      addBtn.disabled = !available;
    }
  }

  function syncRelationships(editor) {
    const jsonInput = editor.querySelector("[data-rel-json]");
    const emptyHint = editor.querySelector("[data-rel-empty]");
    const rows = Array.from(editor.querySelectorAll("[data-rel-rows] [data-rel-row]"));
    if (editor.hasAttribute("data-game-rel-editor")) {
      syncGamePartnerControls(editor);
      const items = [];
      for (const row of rows) {
        const textEl = row.querySelector("[data-rel-text]");
        const newText = textEl ? textEl.value : "";
        let partnerKind = row.dataset.partnerKind || "";
        let partnerID = row.dataset.partnerId || "";
        if (!partnerKind) {
          const withEl = row.querySelector("[data-rel-with]");
          const withVal = withEl ? withEl.value : "";
          if (withVal === "persona") {
            partnerKind = "persona";
            partnerID = "";
          } else if (withVal.startsWith("character:")) {
            partnerKind = "character";
            partnerID = withVal.slice("character:".length);
          }
        }
        if (!row.hasAttribute("data-existing-rel") && !partnerKind && newText.trim() === "") {
          continue;
        }
        const item = {
          partner_kind: partnerKind,
          partner_id: partnerID,
          starting_text: row.dataset.startingText || "",
          new_text: newText,
        };
        if (row.hasAttribute("data-has-starting-world")) {
          item.starting_world_text = row.dataset.startingWorldText || "";
        }
        items.push(item);
      }
      if (jsonInput) jsonInput.value = JSON.stringify(items);
      if (emptyHint) emptyHint.hidden = rows.length > 0;
      return;
    }
    const items = rows.map(function (row) {
      const withEl = row.querySelector("[data-rel-with]");
      const textEl = row.querySelector("[data-rel-text]");
      const selectedOpt = withEl && withEl.selectedIndex >= 0 ? withEl.options[withEl.selectedIndex] : null;
      if (selectedOpt && selectedOpt.hasAttribute("data-rel-persona")) {
        return {
          with: "",
          with_persona: true,
          static: textEl ? textEl.value : "",
        };
      }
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

  function setColourState(pickerRoot, value, updatePickerValue) {
    const picker = pickerRoot.querySelector("[data-colour-input]");
    const valueInput = pickerRoot.querySelector("[data-colour-value]");
    const noneBtn = pickerRoot.querySelector("[data-colour-none]");
    if (valueInput && valueInput.value !== value) valueInput.value = value;
    const trimmed = value.trim().toLowerCase();
    const isEmpty = trimmed === "";
    if (picker) {
      picker.classList.toggle("is-unset", isEmpty);
      if (isEmpty) {
        picker.value = "#888888";
      } else if (updatePickerValue && /^#[0-9a-f]{6}$/.test(trimmed)) {
        picker.value = trimmed;
      }
    }
    if (noneBtn) noneBtn.setAttribute("aria-disabled", isEmpty ? "true" : "false");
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
      if (row && editor && editor.hasAttribute("data-game-rel-editor") && row.hasAttribute("data-existing-rel")) {
        const textEl = row.querySelector("[data-rel-text]");
        if (textEl) {
          textEl.value = "";
          textEl.focus();
        }
        syncRelationships(editor);
        return;
      }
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
      return;
    }

    const noneColourBtn = target.closest("[data-colour-none]");
    if (noneColourBtn) {
      if (noneColourBtn.getAttribute("aria-disabled") === "true") return;
      const pickerRoot = noneColourBtn.closest("[data-colour-picker]");
      if (pickerRoot) setColourState(pickerRoot, "", false);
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
    if (target.matches("[data-colour-input]")) {
      const pickerRoot = target.closest("[data-colour-picker]");
      if (pickerRoot) setColourState(pickerRoot, target.value.toLowerCase(), false);
      return;
    }
    if (target.matches("[data-colour-value]")) {
      const pickerRoot = target.closest("[data-colour-picker]");
      if (pickerRoot) setColourState(pickerRoot, target.value, true);
      return;
    }
    const relEditor = target.closest("[data-rel-editor]");
    if (relEditor) syncRelationships(relEditor);
  });

  document.addEventListener("change", function (evt) {
    const target = evt.target;
    if (!(target instanceof Element)) return;
    if (target.matches("[data-colour-input]")) {
      const pickerRoot = target.closest("[data-colour-picker]");
      if (pickerRoot) setColourState(pickerRoot, target.value.toLowerCase(), false);
      return;
    }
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
    const form = elt.closest("form[data-card-editor-form], form[data-game-character-form]");
    if (!form) return;
    for (const editor of form.querySelectorAll("[data-rel-editor]")) {
      syncRelationships(editor);
      const jsonInput = editor.querySelector("[data-rel-json]");
      if (jsonInput && jsonInput.name && evt.detail.parameters) {
        evt.detail.parameters[jsonInput.name] = jsonInput.value;
      }
    }
  });

  let pendingGameCardRestore = null;

  function captureGameCardDrafts(form, excludeFieldKey) {
    const targetKind = form.querySelector('input[name="target_kind"]')?.value || "";
    const targetID = form.querySelector('input[name="target_id"]')?.value || "";
    const activeTabBtn = form.querySelector('[role="tablist"] [data-dialog-tab][aria-selected="true"]');
    const activeTab = activeTabBtn ? activeTabBtn.getAttribute("data-dialog-tab") : "card";
    const drafts = new Map();
    for (const textarea of form.querySelectorAll("textarea[data-field-key]")) {
      const key = textarea.getAttribute("data-field-key");
      if (!key || key === excludeFieldKey) continue;
      let startVal = "";
      const row = textarea.closest("[data-rel-row]");
      if (row) {
        startVal = row.dataset.startingText || "";
      } else {
        const startInput = form.querySelector('input[data-starting-text][data-field-key="' + CSS.escape(key) + '"]');
        startVal = startInput ? startInput.value : "";
      }
      if (textarea.value !== startVal) {
        drafts.set(key, textarea.value);
      }
    }
    const addedRows = [];
    for (const row of form.querySelectorAll("[data-game-rel-editor] [data-rel-rows] [data-rel-row]:not([data-existing-rel])")) {
      const withEl = row.querySelector("[data-rel-with]");
      const textEl = row.querySelector("[data-rel-text]");
      addedRows.push({
        withValue: withEl ? withEl.value : "",
        textValue: textEl ? textEl.value : "",
      });
    }
    return { targetKind: targetKind, targetID: targetID, activeTab: activeTab, drafts: drafts, addedRows: addedRows };
  }

  function restoreGameCardDrafts(dialogBody, state) {
    const form = dialogBody.querySelector("form[data-game-character-form]");
    if (!form || !state) return;
    const targetKind = form.querySelector('input[name="target_kind"]')?.value || "";
    const targetID = form.querySelector('input[name="target_id"]')?.value || "";
    if (targetKind !== state.targetKind || targetID !== state.targetID) return;
    if (state.activeTab && state.activeTab !== "card") {
      const tabBtn = form.querySelector('[role="tablist"] [data-dialog-tab="' + CSS.escape(state.activeTab) + '"]');
      const tablist = tabBtn ? tabBtn.closest('[role="tablist"]') : null;
      if (tablist && tabBtn) activateDialogTab(tablist, tabBtn);
    }
    for (const [key, val] of state.drafts.entries()) {
      const textarea = form.querySelector('textarea[data-field-key="' + CSS.escape(key) + '"]');
      if (textarea) textarea.value = val;
    }
    const relEditor = form.querySelector("[data-game-rel-editor]");
    if (relEditor && state.addedRows.length > 0) {
      const tpl = relEditor.querySelector("[data-rel-row-template]");
      const rows = relEditor.querySelector("[data-rel-rows]");
      if (tpl && rows) {
        for (const item of state.addedRows) {
          rows.appendChild(tpl.content.cloneNode(true));
          const added = rows.lastElementChild;
          const withEl = added ? added.querySelector("[data-rel-with]") : null;
          const textEl = added ? added.querySelector("[data-rel-text]") : null;
          if (withEl) withEl.value = item.withValue;
          if (textEl) textEl.value = item.textValue;
        }
      }
    }
    if (relEditor) syncRelationships(relEditor);
  }

  if (typeof editDialog !== "undefined" && editDialog) {
    editDialog.addEventListener("close", function () {
      pendingGameCardRestore = null;
    });
  }

  for (const evtName of ["htmx:responseError", "htmx:sendError", "htmx:swapError"]) {
    document.body.addEventListener(evtName, function (evt) {
      const elt = evt.detail && evt.detail.elt;
      if (elt && elt.id === "game-card-reload") {
        pendingGameCardRestore = null;
      }
    });
  }

  document.body.addEventListener("htmx:afterRequest", function (evt) {
    const elt = evt.detail && evt.detail.elt;
    if (!elt || !elt.hasAttribute || !elt.hasAttribute("data-card-action-reload")) return;
    if (requestAnswer(evt).outcome !== "done") return;
    const form = elt.closest("form[data-game-character-form]");
    if (form) {
      pendingGameCardRestore = captureGameCardDrafts(form, elt.getAttribute("data-action-field-key") || "");
    }
    const reloadBtn = document.getElementById("game-card-reload");
    if (reloadBtn) reloadBtn.click();
  });

  // Loaded after dashboard-dialog.js in index.html so dashboard-dialog.js's htmx:beforeSwap (409 swap/target) and htmx:afterSwap (default focus) handlers run first.
  document.body.addEventListener("htmx:afterSwap", function (evt) {
    if (!evt.detail || evt.detail.target !== editDialogBody) return;
    if (pendingGameCardRestore) {
      const state = pendingGameCardRestore;
      pendingGameCardRestore = null;
      restoreGameCardDrafts(editDialogBody, state);
      if (state.activeTab && state.activeTab !== "card" && typeof focusInto === "function") {
        const panel = editDialogBody.querySelector('[data-dialog-tabpanel="' + CSS.escape(state.activeTab) + '"]');
        if (panel) focusInto(panel);
      }
    }
    const relEditor = editDialogBody.querySelector("[data-game-rel-editor]");
    if (relEditor) syncRelationships(relEditor);
  });

  document.body.addEventListener("htmx:beforeSwap", function (evt) {
    const detail = evt.detail;
    const xhr = detail && detail.xhr;
    if (!detail || !detail.shouldSwap || detail.target !== editDialogBody) return;
    if (!xhr || xhr.status !== 409 || xhr.getResponseHeader("X-Chronicler-Card-Conflict") !== "1") return;
    const elt = detail.requestConfig && detail.requestConfig.elt;
    const form = editDialogBody ? editDialogBody.querySelector("form[data-game-character-form]") : null;
    if (!form) return;
    if (elt && elt.hasAttribute && elt.hasAttribute("data-card-action-reload")) {
      pendingGameCardRestore = captureGameCardDrafts(form, elt.getAttribute("data-action-field-key") || "");
      return;
    }
    const activeTabBtn = form.querySelector('[role="tablist"] [data-dialog-tab][aria-selected="true"]');
    const activeTab = activeTabBtn ? activeTabBtn.getAttribute("data-dialog-tab") : "card";
    pendingGameCardRestore = {
      targetKind: form.querySelector('input[name="target_kind"]')?.value || "",
      targetID: form.querySelector('input[name="target_id"]')?.value || "",
      activeTab: activeTab,
      drafts: new Map(),
      addedRows: [],
    };
  });
})();

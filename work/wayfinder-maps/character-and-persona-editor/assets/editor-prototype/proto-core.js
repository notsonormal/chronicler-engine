// Prototype core: shared in-memory data, URL state, the one dialog, the toast and the variant switcher.
// Throwaway. The variants (variant-a/b/c.js) own every page layout; this file owns no layout.
(function () {
  const P = (window.Proto = {
    variants: {},
    order: ["A", "B", "C"],
    labels: { A: "A \u2014 Stacked sections", B: "B \u2014 Master-detail", C: "C \u2014 Gallery" },
    data: structuredClone(window.PROTO_DATA),
    ctx: { view: "worlds", world: null, sel: null, expanded: {} },
    current: "A",
    handlers: {},
    blobUrls: [],
    spec: null,
  });

  // ---------- small helpers ----------
  P.esc = (s) =>
    String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  P.slug = (s) =>
    String(s).toLowerCase().normalize("NFKD").replace(/[^a-z0-9]+/g, "_").replace(/^_+|_+$/g, "");
  P.icon = (n) => `<svg class="icon" aria-hidden="true"><use href="#i-${n}"></use></svg>`;
  P.badge = () => `<span class="proto-badge" title="Invented for this prototype">prototype data</span>`;
  P.count = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;
  P.times = (n) => (n === 1 ? "1 time" : `${n} times`);
  P.initials = (name) => String(name || "?").split(/\s+/).map((w) => w[0]).slice(0, 2).join("").toUpperCase();

  P.imgUrl = (path) => {
    if (!path) return "";
    if (path.startsWith("blob:") || path.startsWith("data:")) return path;
    if (path.startsWith("images/")) {
      // An uploaded image: the real route is /images/<hash>; the prototype draws a stand-in.
      const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120"><rect width="120" height="120" fill="#3a3550"/><path d="M0 100 40 60l25 25 20-20 35 35v20H0z" fill="#6f648f"/><circle cx="85" cy="35" r="12" fill="#c9bfe8"/></svg>`;
      return "data:image/svg+xml;utf8," + encodeURIComponent(svg);
    }
    return "/" + encodeURI(path);
  };

  // ---------- data access ----------
  P.world = (key) => P.data.worlds.find((w) => w.key === key);
  P.character = (wk, id) => P.world(wk)?.characters.find((c) => c.id === id);
  P.trigger = (wk, key) => P.world(wk)?.triggers.find((t) => t.key === key);
  P.persona = (key) => {
    for (const w of P.data.worlds) {
      const card = w.personas.find((p) => p.key === key);
      if (card) return { card, worldKey: w.key };
    }
    const card = P.data.free_personas.find((p) => p.key === key);
    return card ? { card, worldKey: null } : null;
  };
  P.allPersonas = () => [...P.data.worlds.flatMap((w) => w.personas), ...P.data.free_personas];
  P.firstWorldWith = (kind, id) =>
    P.data.worlds.find((w) => (kind === "character" ? w.characters.some((c) => c.id === id) : w.triggers.some((t) => t.key === id)))?.key;
  P.worldForSpec = (kind, id) => {
    const w = P.ctx.world && P.world(P.ctx.world);
    const here = w && (kind === "character" ? w.characters.some((c) => c.id === id) : w.triggers.some((t) => t.key === id));
    return here ? P.ctx.world : P.firstWorldWith(kind, id) || P.ctx.world || P.data.worlds[0].key;
  };

  P.thumb = (card, size) => {
    const src = card.headshot_image || card.profile_image;
    const cls = `thumb thumb-${size || "s"}`;
    return src
      ? `<span class="${cls}"><img src="${P.esc(P.imgUrl(src))}" alt="" loading="lazy"></span>`
      : `<span class="${cls} thumb-none" aria-hidden="true">${P.esc(P.initials(card.name))}</span>`;
  };

  // ---------- flags (kept, never refused) ----------
  P.charExists = (w, id) => w.characters.some((c) => c.id === id);
  P.triggerFlags = (w, t) => {
    const flags = [];
    if (!P.charExists(w, t.character_id))
      flags.push(`never fires: Character <code>${P.esc(t.character_id)}</code> is not in this World`);
    if (t.room_id && !w.rooms.some((r) => r.id === t.room_id))
      flags.push(`never fires: Room <code>${P.esc(t.room_id)}</code> is not on this World\u2019s map`);
    return flags;
  };
  P.roomName = (w, id) => w.rooms.find((r) => r.id === id)?.name || id;
  P.charName = (w, id) => w.characters.find((c) => c.id === id)?.name || id;
  P.cmpText = (op, n, long) =>
    op === "Lt" ? `fewer than ${P.times(n)}` : op === "Gte" ? `at least ${P.times(n)}` : long ? `exactly ${P.times(n)}` : P.times(n);
  P.triggerSentence = (w, t) => {
    const room = t.room_id ? `is in <b>${P.esc(P.roomName(w, t.room_id))}</b> and ` : "";
    const who = P.charExists(w, t.character_id)
      ? `<b>${P.esc(P.charName(w, t.character_id))}</b>`
      : `<code>${P.esc(t.character_id)}</code>`;
    const cmp = P.cmpText(t.requirement.operator, t.requirement.threshold, false);
    return `When the player ${room}has met ${who} ${cmp} \u2192 <b>${P.esc(t.narration.name)}</b>, ${t.repeat ? "every time" : "once"}`;
  };

  // ---------- facts for the delete and copy dialogs ----------
  P.deleteFacts = (wk, card) => {
    const w = P.world(wk);
    return {
      world: w,
      games: w.games,
      triggers: w.triggers.filter((t) => t.character_id === card.id).map((t) => t.narration.name),
      rels: w.characters.filter((c) => c.id !== card.id && c.relationships.some((r) => r.with === card.id)).map((c) => `${c.name} \u2192 ${card.name}`),
    };
  };
  P.copyTargets = (kind, fromWorldKey) => {
    const worlds = P.data.worlds.filter((w) => w.key !== fromWorldKey).map((w) => ({ value: "world:" + w.key, label: w.name }));
    if (kind === "persona" && fromWorldKey) return [{ value: "free", label: "Free Personas (no World)" }, ...worlds];
    return worlds;
  };

  // ---------- URL state ----------
  P.params = () => new URLSearchParams(location.search);
  P.setParam = (k, v) => {
    const u = new URL(location.href);
    if (v == null || v === "") u.searchParams.delete(k);
    else u.searchParams.set(k, v);
    history.replaceState(null, "", u);
  };
  P.viewString = () => (P.ctx.view === "world" ? "world:" + P.ctx.world : P.ctx.view);
  P.applyView = (s) => {
    const c = P.ctx;
    if (s && s.startsWith("world:") && P.world(s.slice(6))) {
      c.view = "world";
      c.world = s.slice(6);
    } else if (s === "free") {
      c.view = "free";
      c.world = null;
    } else {
      c.view = "worlds";
      c.world = null;
    }
  };
  // Navigate: change the view, drop the selection, redraw.
  P.go = (viewString, sel) => {
    P.applyView(viewString);
    P.ctx.sel = sel || null;
    P.setParam("view", P.viewString());
    P.setParam("sel", P.ctx.sel);
    P.refresh();
    document.getElementById("main-content")?.scrollTo?.(0, 0);
  };
  P.V = () => P.variants[P.current];
  P.refresh = () => P.V().render(document.getElementById("app"));

  // ---------- the one dialog ----------
  const dlg = () => document.getElementById("edit-dialog");
  P.dialog = {
    open(html, spec) {
      const d = dlg();
      P.dialog.revoke();
      d.dataset.variant = P.current;
      document.getElementById("edit-dialog-body").innerHTML = html;
      document.getElementById("edit-dialog-status").textContent = "";
      if (!d.open) d.showModal();
      P.spec = spec || null;
      P.setParam("open", spec || null);
      d.scrollTop = 0;
      const first =
        d.querySelector("[data-focus]") ||
        d.querySelector("input[name=name]") ||
        d.querySelector("input:not([type=hidden]):not([type=file]):not([readonly]), textarea, select");
      if (first) first.focus({ preventScroll: true });
      P.raiseSwitcher();
    },
    close() {
      if (dlg().open) dlg().close();
      P.dialog.cleanup();
    },
    revoke() {
      P.blobUrls.forEach((u) => URL.revokeObjectURL(u));
      P.blobUrls = [];
    },
    cleanup() {
      P.dialog.revoke();
      P.spec = null;
      P.setParam("open", null);
      document.getElementById("edit-dialog-body").innerHTML = "";
    },
    error(msg) {
      const slot = dlg().querySelector("[data-error-slot]");
      if (slot) {
        slot.innerHTML = msg;
        slot.hidden = false;
      }
    },
  };

  P.toast = (msg) => {
    const t = document.getElementById("proto-toast");
    t.textContent = msg;
    t.showPopover?.();
    clearTimeout(P.toastTimer);
    P.toastTimer = setTimeout(() => t.hidePopover?.(), 2600);
  };

  // ---------- opening things by spec ("character:gabriella", "delete:persona:julian", ...) ----------
  P.open = (spec) => {
    const [a, b, c] = spec.split(":");
    const V = P.V();
    const w = P.w;
    if (a === "new") {
      if (b === "world") return w.editWorld(null, spec);
      if (b === "character") return V.editCharacter(P.ctx.world || P.data.worlds[0].key, null, spec);
      if (b === "persona") return V.editPersona(P.ctx.view === "free" ? null : P.ctx.world, null, spec);
      if (b === "free-persona") return V.editPersona(null, null, spec);
      if (b === "trigger") return w.editTrigger(P.ctx.world || P.data.worlds[0].key, null, spec);
    }
    if (a === "world") return w.editWorld(b, spec);
    if (a === "character") return V.editCharacter(P.worldForSpec("character", b), b, spec);
    if (a === "persona") return V.editPersona(P.persona(b)?.worldKey ?? null, b, spec);
    if (a === "trigger") return w.editTrigger(P.worldForSpec("trigger", b), b, spec);
    if (a === "delete") return w.confirmDelete(b, c, spec);
    if (a === "copy") return w.copyDialog(b, c, spec);
    console.warn("unknown open spec", spec);
  };

  // ---------- trigger order (in memory) ----------
  P.moveTrigger = (wk, key, dir) => {
    const list = P.world(wk).triggers;
    const i = list.findIndex((t) => t.key === key);
    const j = i + (dir === "up" ? -1 : 1);
    if (i < 0 || j < 0 || j >= list.length) return;
    [list[i], list[j]] = [list[j], list[i]];
  };

  // ---------- switcher and global events ----------
  P.raiseSwitcher = () => {
    const s = document.getElementById("proto-switcher");
    s.hidePopover?.();
    s.showPopover?.();
  };
  P.setVariant = (id, reopen) => {
    if (!P.variants[id]) id = "A";
    const spec = reopen === undefined ? P.spec : reopen;
    if (dlg().open) dlg().close();
    P.dialog.cleanup();
    P.current = id;
    P.setParam("variant", id);
    document.getElementById("proto-label").textContent = P.labels[id];
    document.getElementById("app").className = "v-" + id;
    P.variants[id].mount?.();
    P.refresh();
    if (spec) P.open(spec);
    P.raiseSwitcher();
  };
  P.step = (d) => {
    const i = P.order.indexOf(P.current);
    P.setVariant(P.order[(i + d + P.order.length) % P.order.length]);
  };

  P.start = () => {
    const q = P.params();
    P.applyView(q.get("view"));
    P.ctx.sel = q.get("sel");
    document.getElementById("proto-prev").addEventListener("click", () => P.step(-1));
    document.getElementById("proto-next").addEventListener("click", () => P.step(1));
    document.addEventListener("keydown", (e) => {
      if (e.altKey || e.ctrlKey || e.metaKey || (e.key !== "ArrowLeft" && e.key !== "ArrowRight")) return;
      const t = e.target;
      if (t && (/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName) || t.isContentEditable)) return;
      P.step(e.key === "ArrowLeft" ? -1 : 1);
    });
    document.addEventListener("click", (e) => {
      const el = e.target.closest("[data-open],[data-view],[data-move],[data-close-dialog],[data-act]");
      if (!el) return;
      if (el.hasAttribute("data-close-dialog")) return P.dialog.close();
      if (el.dataset.move) {
        P.moveTrigger(el.dataset.world || P.ctx.world, el.dataset.key, el.dataset.move);
        return P.refresh();
      }
      if (el.dataset.view !== undefined) return P.go(el.dataset.view, el.dataset.sel);
      if (el.dataset.open) return P.open(el.dataset.open);
      if (el.dataset.act) P.V().onAct?.(el.dataset.act, el, e);
    });
    dlg().addEventListener("submit", (e) => {
      e.preventDefault();
      const h = e.target.dataset.handler;
      if (h && P.handlers[h]) return P.handlers[h](e.target);
      P.dialog.close();
      P.toast("Saved (prototype)");
    });
    // Cancel button, Escape, or a backdrop close: discard the form and any chosen file.
    dlg().addEventListener("close", () => {
      if (!dlg().open && !P.reopening) P.dialog.cleanup();
    });
    P.w.bindDialogEvents(dlg());
    P.setVariant(q.get("variant") || "A", q.get("open"));
  };
})();

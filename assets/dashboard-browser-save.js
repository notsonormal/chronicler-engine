const BROWSER_SAVE_DB_NAME = "chronicler_browser_save_v1";
const BROWSER_SAVE_DB_VERSION = 1;
const BROWSER_SAVE_LOCK_NAME = "chronicler-browser-save";
const BROWSER_SAVE_CHANNEL_NAME = "chronicler-browser-save";
const ACTIVE_TURN_STORAGE_KEY = "chronicle.browserSaveActiveTurn";
const TURN_ROUTES = new Set([
  "/action",
  "/action/check",
  "/retry",
  "/retrigger",
  "/rewrite",
  "/autoplay",
]);

let browserSaveTransport = null;
let browserSaveChannel = null;
let dbHandle = null;
let inTabLockChain = Promise.resolve();

let syncedServerId = "";
let lastSyncedServerId = "";
let lastSyncedRevision = null;
let persistChecked = false;
let storagePersisted = null;
let storageUnavailable = false;
let restoreFailed = false;
let forgetting = false;
const failedRestoreServers = new Set();

let activeTurnInFlight = 0;
let activeTurnObserved = false;
let turnInterruptedByRestart = false;

function readStoredActiveTurnServer() {
  try {
    return sessionStorage.getItem(ACTIVE_TURN_STORAGE_KEY) || "";
  } catch (e) {
    return "";
  }
}

function writeStoredActiveTurnServer(serverId) {
  try {
    if (serverId) sessionStorage.setItem(ACTIVE_TURN_STORAGE_KEY, serverId);
    else sessionStorage.removeItem(ACTIVE_TURN_STORAGE_KEY);
  } catch (e) {
  }
}

function setActiveTurnState(active, serverId) {
  activeTurnObserved = active;
  if (active) {
    const target = serverId || syncedServerId;
    if (target) writeStoredActiveTurnServer(target);
  } else if (activeTurnInFlight === 0) {
    writeStoredActiveTurnServer("");
  }
}

function routePathOf(config) {
  const path = (config && config.path) || "";
  const queryAt = path.indexOf("?");
  return queryAt >= 0 ? path.slice(0, queryAt) : path;
}

function isTurnRequest(config) {
  return !!config && config.verb === "post" && TURN_ROUTES.has(routePathOf(config));
}

function isBusyInDom() {
  if (document.querySelector('#status-display [data-status="thinking"], #status-display [data-status="autoplay"]')) {
    return true;
  }
  if (document.querySelector("#story-log .log-entry[data-pending], .rewrite-pending")) {
    return true;
  }
  return false;
}

function ensureChannel() {
  if (browserSaveChannel || typeof BroadcastChannel !== "function") return browserSaveChannel;
  browserSaveChannel = new BroadcastChannel(BROWSER_SAVE_CHANNEL_NAME);
  browserSaveChannel.onmessage = function (evt) {
    const msg = evt && evt.data;
    if (!msg || typeof msg !== "object") return;
    if (msg.type === "forget") {
      forgetting = true;
      closeBrowserSaveDb();
      try {
        sessionStorage.clear();
      } catch (e) {
      }
      window.location.assign("/");
      return;
    }
    if (msg.type === "restored" && msg.serverId) {
      if (activeTurnObserved && syncedServerId && msg.serverId !== syncedServerId) {
        setActiveTurnState(false, "");
        showBrowserSaveNotice(
          "info",
          "The server restarted during your turn. Your earlier progress was restored, but that turn was not finished. Try sending your action again.",
          null,
          "interrupted",
        );
      }
      syncedServerId = msg.serverId;
      lastSyncedServerId = msg.serverId;
      if (typeof msg.revision === "number") lastSyncedRevision = msg.revision;
      if (typeof forgetScreenStamp === "function") forgetScreenStamp();
      if (typeof askNow === "function") askNow();
      return;
    }
    if (msg.type === "synced" && msg.serverId) {
      lastSyncedServerId = msg.serverId;
      if (typeof msg.revision === "number") lastSyncedRevision = msg.revision;
      refreshBrowserSaveStatus();
    }
  };
  return browserSaveChannel;
}

function broadcastBrowserSave(message) {
  const ch = ensureChannel();
  if (!ch) return;
  try {
    ch.postMessage(message);
  } catch (e) {
  }
}

function withBrowserSaveLock(fn) {
  if (
    typeof navigator !== "undefined" &&
    navigator.locks &&
    typeof navigator.locks.request === "function"
  ) {
    return navigator.locks.request(BROWSER_SAVE_LOCK_NAME, fn);
  }
  const next = inTabLockChain.then(fn, fn);
  inTabLockChain = next.catch(function () {});
  return next;
}

function closeBrowserSaveDb() {
  if (!dbHandle) return;
  try {
    dbHandle.close();
  } catch (e) {
  }
  dbHandle = null;
}

function openBrowserSaveDb() {
  if (storageUnavailable) {
    return Promise.reject(new Error("Browser storage is unavailable"));
  }
  if (dbHandle) return Promise.resolve(dbHandle);
  if (typeof indexedDB === "undefined" || !indexedDB || typeof indexedDB.open !== "function") {
    return Promise.reject(new Error("IndexedDB is unavailable"));
  }
  return new Promise(function (resolve, reject) {
    let req;
    try {
      req = indexedDB.open(BROWSER_SAVE_DB_NAME, BROWSER_SAVE_DB_VERSION);
    } catch (error) {
      reject(error);
      return;
    }
    req.onupgradeneeded = function () {
      const db = req.result;
      if (!db.objectStoreNames.contains("meta")) {
        db.createObjectStore("meta");
      }
      if (!db.objectStoreNames.contains("records")) {
        db.createObjectStore("records", { keyPath: "key" });
      }
      if (!db.objectStoreNames.contains("images")) {
        db.createObjectStore("images", { keyPath: "hash" });
      }
    };
    req.onsuccess = function () {
      const db = req.result;
      db.onversionchange = function () {
        db.close();
        if (dbHandle === db) dbHandle = null;
      };
      db.onclose = function () {
        if (dbHandle === db) dbHandle = null;
      };
      dbHandle = db;
      resolve(db);
    };
    req.onerror = function () {
      reject(req.error || new Error("Could not open browser storage"));
    };
    req.onblocked = function () {
      reject(new Error("Browser storage is blocked"));
    };
  });
}

function idbRequest(req) {
  return new Promise(function (resolve, reject) {
    req.onsuccess = function () {
      resolve(req.result);
    };
    req.onerror = function () {
      reject(req.error || new Error("IndexedDB request failed"));
    };
  });
}

function idbTransactionDone(tx) {
  return new Promise(function (resolve, reject) {
    tx.oncomplete = function () {
      resolve();
    };
    tx.onerror = function () {
      reject(tx.error || new Error("IndexedDB transaction failed"));
    };
    tx.onabort = function () {
      reject(tx.error || new Error("IndexedDB transaction aborted"));
    };
  });
}

function deleteBrowserSaveDb() {
  closeBrowserSaveDb();
  if (typeof indexedDB === "undefined" || !indexedDB || typeof indexedDB.deleteDatabase !== "function") {
    return Promise.resolve();
  }
  return new Promise(function (resolve) {
    let settled = false;
    const finish = function () {
      if (settled) return;
      settled = true;
      resolve();
    };
    const timer = setTimeout(finish, 1500);
    try {
      const req = indexedDB.deleteDatabase(BROWSER_SAVE_DB_NAME);
      req.onsuccess = function () {
        clearTimeout(timer);
        finish();
      };
      req.onerror = function () {
        clearTimeout(timer);
        finish();
      };
      req.onblocked = function () {
        clearTimeout(timer);
        finish();
      };
    } catch (e) {
      clearTimeout(timer);
      finish();
    }
  });
}

function browserSaveNoticeElement() {
  return document.getElementById("browser-save-notice");
}

function showBrowserSaveNotice(kind, summary, detail, source) {
  const place = browserSaveNoticeElement();
  const report = place ? place.querySelector("[data-browser-save-report]") : null;
  if (!place || !report) return;
  if (typeof renderInlineError === "function") {
    renderInlineError(report, summary, detail || null);
  } else {
    report.textContent = summary;
  }
  place.classList.remove(
    "browser-save-notice--info",
    "browser-save-notice--warn",
    "browser-save-notice--error",
  );
  if (kind) place.classList.add("browser-save-notice--" + kind);
  place.dataset.source = source || kind || "browser-save";
  place.setAttribute("role", kind === "info" ? "status" : "alert");
  place.hidden = false;
}

function clearBrowserSaveNotice(onlySource) {
  const place = browserSaveNoticeElement();
  if (!place || place.hidden) return;
  if (onlySource && place.dataset.source !== onlySource) return;
  const report = place.querySelector("[data-browser-save-report]");
  if (report) {
    if (typeof clearInlineError === "function") clearInlineError(report);
    else report.replaceChildren();
  }
  delete place.dataset.source;
  place.hidden = true;
}

function markStorageUnavailable(error) {
  storageUnavailable = true;
  closeBrowserSaveDb();
  refreshBrowserSaveStatus();
  const detail = error && error.message ? String(error.message) : null;
  showBrowserSaveNotice(
    "warn",
    "Browser storage is unavailable in this browser, so your progress cannot be saved here. Use Games -> Export for a Game file backup.",
    detail,
    "unavailable",
  );
}

function refreshBrowserSaveStatus() {
  const el = document.getElementById("browser-save-status");
  if (!el) return;
  el.removeAttribute("data-saved");
  if (storageUnavailable) {
    el.dataset.state = "unavailable";
    el.textContent = "Browser storage unavailable — use Games -> Export for a Game file backup";
    return;
  }
  if (restoreFailed) {
    el.dataset.state = "error";
    el.textContent = "Could not load saved browser data — use Forget everything or import a Game file";
    return;
  }
  if (storagePersisted === true) {
    el.dataset.state = "saved";
    el.textContent = "Saved in this browser (persistent storage)";
    return;
  }
  if (storagePersisted === false) {
    el.dataset.state = "saved";
    el.textContent = "Saved in this browser (best-effort storage)";
    return;
  }
  el.dataset.state = "active";
  el.textContent = "Browser storage active";
}

async function ensurePersistentStorage() {
  if (persistChecked) return;
  persistChecked = true;
  try {
    if (
      typeof navigator !== "undefined" &&
      navigator.storage &&
      typeof navigator.storage.persisted === "function"
    ) {
      const already = await navigator.storage.persisted();
      if (already) {
        storagePersisted = true;
        refreshBrowserSaveStatus();
        return;
      }
    }
    if (
      typeof navigator !== "undefined" &&
      navigator.storage &&
      typeof navigator.storage.persist === "function"
    ) {
      storagePersisted = Boolean(await navigator.storage.persist());
      refreshBrowserSaveStatus();
    }
  } catch (e) {
    storagePersisted = null;
  }
}

async function readHeadMeta(db) {
  const tx = db.transaction(["meta"], "readonly");
  const meta = await idbRequest(tx.objectStore("meta").get("head"));
  await idbTransactionDone(tx);
  return meta || null;
}

async function readRestorePayload(db, meta) {
  const gameIds = Object.keys(meta.games || {});
  const imageHashes = Array.isArray(meta.images) ? meta.images : [];
  const tx = db.transaction(["records", "images"], "readonly");
  const recordsStore = tx.objectStore("records");
  const imagesStore = tx.objectStore("images");

  const statePromise = idbRequest(recordsStore.get("state"));
  const gamePromises = gameIds.map(function (id) {
    return idbRequest(recordsStore.get("game:" + id)).then(function (rec) {
      return [id, rec];
    });
  });
  const imagePromises = imageHashes.map(function (hash) {
    return idbRequest(imagesStore.get(hash)).then(function (rec) {
      return [hash, rec];
    });
  });

  const [stateRec, gameEntries, imageEntries] = await Promise.all([
    statePromise,
    Promise.all(gamePromises),
    Promise.all(imagePromises),
  ]);
  await idbTransactionDone(tx);

  if (!stateRec || !stateRec.payload) {
    return null;
  }
  for (const [, rec] of gameEntries) {
    if (!rec || !rec.payload) return null;
  }
  for (const [, rec] of imageEntries) {
    if (!rec || !rec.payload) return null;
  }
  return {
    state: stateRec.payload,
    games: gameEntries.map(function ([id, rec]) {
      return [id, rec.payload];
    }),
    images: imageEntries.map(function ([hash, rec]) {
      return [hash, rec.payload];
    }),
  };
}

async function existingImageSet(db, hashes) {
  const present = new Set();
  if (!hashes || hashes.length === 0) return present;
  const tx = db.transaction(["images"], "readonly");
  const store = tx.objectStore("images");
  await Promise.all(
    hashes.map(function (hash) {
      return idbRequest(store.getKey(hash)).then(function (found) {
        if (found !== undefined) present.add(hash);
      });
    }),
  );
  await idbTransactionDone(tx);
  return present;
}

async function fetchBinaryPart(send, url, expectedGeneration) {
  const res = await send(url, { method: "GET", cache: "no-store" });
  if (!res.ok) {
    const err = new Error("GET " + url + " answered " + res.status);
    err.status = res.status;
    throw err;
  }
  if (expectedGeneration !== undefined && expectedGeneration !== null) {
    const genHeader = res.headers.get("X-Browser-Save-Generation");
    if (genHeader !== null && Number(genHeader) !== Number(expectedGeneration)) {
      const err = new Error("Manifest generation changed while syncing");
      err.generationChanged = true;
      throw err;
    }
  }
  const buf = await res.arrayBuffer();
  return {
    bytes: new Uint8Array(buf),
    hash: res.headers.get("X-Browser-Save-Hash") || "",
  };
}

async function syncFromManifest(send, db, manifest, currentMeta) {
  if (!manifest || manifest.fresh || !manifest.generation || manifest.generation <= 0) {
    lastSyncedServerId = (manifest && manifest.server) || lastSyncedServerId;
    if (manifest && typeof manifest.revision === "number") {
      lastSyncedRevision = manifest.revision;
    }
    return false;
  }
  if (currentMeta && manifest.generation <= currentMeta.generation) {
    lastSyncedServerId = manifest.server;
    lastSyncedRevision = manifest.revision;
    return false;
  }

  const wantedGames = manifest.games || {};
  const wantedImages = Array.isArray(manifest.images) ? manifest.images : [];
  const needState = !currentMeta || currentMeta.stateHash !== manifest.state_hash;
  const changedGames = Object.entries(wantedGames).filter(function ([id, hash]) {
    return !currentMeta || !currentMeta.games || currentMeta.games[id] !== hash;
  });
  const haveImages = await existingImageSet(db, wantedImages);
  const missingImages = wantedImages.filter(function (hash) {
    return !haveImages.has(hash);
  });

  let statePart = null;
  if (needState) {
    statePart = await fetchBinaryPart(send, "/browser-save/state", manifest.generation);
  }
  const fetchedGames = [];
  for (const [id, hash] of changedGames) {
    const part = await fetchBinaryPart(
      send,
      "/browser-save/games/" + encodeURIComponent(id),
      manifest.generation,
    );
    fetchedGames.push({ id: id, hash: hash, payload: part.bytes });
  }
  const fetchedImages = [];
  for (const hash of missingImages) {
    const part = await fetchBinaryPart(send, "/browser-save/images/" + encodeURIComponent(hash), null);
    fetchedImages.push({ hash: hash, payload: part.bytes });
  }

  let committed = false;
  const tx = db.transaction(["meta", "records", "images"], "readwrite");
  const metaStore = tx.objectStore("meta");
  const recordsStore = tx.objectStore("records");
  const imagesStore = tx.objectStore("images");

  const existing = await idbRequest(metaStore.get("head"));
  if (!existing || manifest.generation > existing.generation) {
    if (statePart) {
      recordsStore.put({
        key: "state",
        hash: manifest.state_hash,
        payload: statePart.bytes,
      });
    }
    for (const game of fetchedGames) {
      recordsStore.put({
        key: "game:" + game.id,
        hash: game.hash,
        payload: game.payload,
      });
    }
    if (existing && existing.games) {
      for (const oldId of Object.keys(existing.games)) {
        if (!Object.prototype.hasOwnProperty.call(wantedGames, oldId)) {
          recordsStore.delete("game:" + oldId);
        }
      }
    }
    for (const img of fetchedImages) {
      imagesStore.put({
        hash: img.hash,
        payload: img.payload,
      });
    }
    if (existing && Array.isArray(existing.images)) {
      const wantedImageSet = new Set(wantedImages);
      for (const oldHash of existing.images) {
        if (!wantedImageSet.has(oldHash)) {
          imagesStore.delete(oldHash);
        }
      }
    }
    metaStore.put(
      {
        schemaVersion: manifest.schema_version || 1,
        generation: manifest.generation,
        serverId: manifest.server,
        serverRev: manifest.revision,
        stateHash: manifest.state_hash,
        games: { ...wantedGames },
        images: wantedImages.slice(),
        updatedAt: Date.now(),
      },
      "head",
    );
    committed = true;
  }
  await idbTransactionDone(tx);

  if (committed) {
    lastSyncedServerId = manifest.server;
    lastSyncedRevision = manifest.revision;
    refreshBrowserSaveStatus();
    broadcastBrowserSave({
      type: "synced",
      serverId: manifest.server,
      revision: manifest.revision,
      generation: manifest.generation,
    });
  }
  return committed;
}

async function updateMetaServerHead(db, generation, serverId, serverRev) {
  const tx = db.transaction(["meta"], "readwrite");
  const store = tx.objectStore("meta");
  const existing = await idbRequest(store.get("head"));
  if (existing && existing.generation === generation) {
    existing.serverId = serverId;
    existing.serverRev = serverRev;
    existing.updatedAt = Date.now();
    store.put(existing, "head");
  }
  await idbTransactionDone(tx);
}

function noteCorruptedBrowserSave(serverId, detail) {
  failedRestoreServers.add(serverId);
  restoreFailed = true;
  syncedServerId = serverId;
  refreshBrowserSaveStatus();
  showBrowserSaveNotice(
    "error",
    "Saved browser data could not be loaded. Use Settings -> Browser Storage -> Forget everything to reset, or restore from a Game file backup.",
    detail || null,
    "corrupt",
  );
}

function buildRestoreFormData(meta, payload) {
  const form = new FormData();
  form.append("generation", String(meta.generation));
  form.append("state", new Blob([payload.state], { type: "application/octet-stream" }));
  for (const [id, bytes] of payload.games) {
    form.append("game:" + id, new Blob([bytes], { type: "application/octet-stream" }));
  }
  for (const [hash, bytes] of payload.images) {
    form.append("image:" + hash, new Blob([bytes], { type: "application/octet-stream" }));
  }
  return form;
}

async function beforeBrowserScreenLoad(stamp, send) {
  if (!stamp || stamp.browser_storage !== true || forgetting) {
    return { restored: false };
  }
  if (send) browserSaveTransport = send;
  ensureChannel();

  const storedTurnServer = readStoredActiveTurnServer();
  if (
    (activeTurnObserved && syncedServerId && stamp.server !== syncedServerId) ||
    (!syncedServerId && storedTurnServer && stamp.server !== storedTurnServer)
  ) {
    turnInterruptedByRestart = true;
    setActiveTurnState(false, "");
  }

  if (stamp.server === syncedServerId) {
    return { restored: false };
  }

  return withBrowserSaveLock(async function () {
    if (forgetting) return { restored: false };
    if (stamp.server === syncedServerId) return { restored: false };

    await ensurePersistentStorage();

    if (storageUnavailable) {
      syncedServerId = stamp.server;
      refreshBrowserSaveStatus();
      return { restored: false };
    }
    if (failedRestoreServers.has(stamp.server)) {
      syncedServerId = stamp.server;
      return { restored: false };
    }

    let manifestRes;
    try {
      manifestRes = await send("/browser-save/manifest", { method: "GET", cache: "no-store" });
    } catch (e) {
      return { restored: false };
    }
    if (!manifestRes.ok) {
      return { restored: false };
    }
    const manifest = await manifestRes.json();

    if (failedRestoreServers.has(manifest.server)) {
      syncedServerId = manifest.server;
      return { restored: false };
    }

    let db;
    let meta;
    try {
      db = await openBrowserSaveDb();
      meta = await readHeadMeta(db);
    } catch (error) {
      markStorageUnavailable(error);
      syncedServerId = manifest.server;
      return { restored: false };
    }

    if (meta && meta.generation > 0 && (manifest.fresh || meta.generation > manifest.generation)) {
      let payload;
      try {
        payload = await readRestorePayload(db, meta);
      } catch (error) {
        markStorageUnavailable(error);
        syncedServerId = manifest.server;
        return { restored: false };
      }
      if (!payload) {
        noteCorruptedBrowserSave(manifest.server, "Local browser save records are incomplete.");
        return { restored: false };
      }

      const form = buildRestoreFormData(meta, payload);
      let restoreRes;
      try {
        restoreRes = await send("/browser-save/restore", {
          method: "POST",
          body: form,
          cache: "no-store",
        });
      } catch (e) {
        return { restored: false };
      }

      if (restoreRes.status === 200) {
        const body = await restoreRes.json();
        try {
          await updateMetaServerHead(db, meta.generation, body.server, body.revision);
        } catch (error) {
          markStorageUnavailable(error);
        }
        syncedServerId = body.server;
        lastSyncedServerId = body.server;
        lastSyncedRevision = body.revision;
        refreshBrowserSaveStatus();
        broadcastBrowserSave({
          type: "restored",
          serverId: body.server,
          revision: body.revision,
          generation: body.generation,
        });
        if (turnInterruptedByRestart) {
          turnInterruptedByRestart = false;
          showBrowserSaveNotice(
            "info",
            "The server restarted during your turn. Your earlier progress was restored, but that turn was not finished. Try sending your action again.",
            null,
            "interrupted",
          );
        }
        return { restored: true, server: body.server, revision: body.revision };
      }

      if (restoreRes.status === 409) {
        const conflict = await restoreRes.json().catch(function () {
          return null;
        });
        let latestManifest = manifest;
        try {
          const freshRes = await send("/browser-save/manifest", { method: "GET", cache: "no-store" });
          if (freshRes.ok) latestManifest = await freshRes.json();
          await syncFromManifest(send, db, latestManifest, meta);
        } catch (error) {
          if (!error || (!error.generationChanged && !error.status)) {
            markStorageUnavailable(error);
          }
        }
        const targetServer =
          (latestManifest && latestManifest.server) || (conflict && conflict.server) || manifest.server;
        const targetRev =
          (latestManifest && typeof latestManifest.revision === "number"
            ? latestManifest.revision
            : conflict && conflict.revision) ?? stamp.revision;
        syncedServerId = targetServer;
        lastSyncedServerId = targetServer;
        lastSyncedRevision = targetRev;
        turnInterruptedByRestart = false;
        showBrowserSaveNotice(
          "warn",
          "Another tab already updated your saved progress. Loaded the newer version from the server instead.",
          null,
          "conflict",
        );
        return { restored: true, server: targetServer, revision: targetRev };
      }

      if (restoreRes.status === 400 || restoreRes.status === 413) {
        const errBody = await restoreRes.json().catch(function () {
          return null;
        });
        turnInterruptedByRestart = false;
        noteCorruptedBrowserSave(manifest.server, errBody && errBody.error ? errBody.error : null);
        return { restored: false };
      }

      return { restored: false };
    }

    if (!manifest.fresh && manifest.generation > (meta ? meta.generation : 0)) {
      try {
        await syncFromManifest(send, db, manifest, meta);
      } catch (error) {
        if (!error || (!error.generationChanged && !error.status)) {
          markStorageUnavailable(error);
        }
      }
      syncedServerId = manifest.server;
      turnInterruptedByRestart = false;
      return {
        restored: manifest.server !== stamp.server,
        server: manifest.server,
        revision: manifest.revision,
      };
    }

    if (manifest.fresh) {
      turnInterruptedByRestart = false;
    }
    syncedServerId = manifest.server;
    lastSyncedServerId = manifest.server;
    lastSyncedRevision = manifest.revision;
    refreshBrowserSaveStatus();
    return {
      restored: manifest.server !== stamp.server,
      server: manifest.server,
      revision: manifest.revision,
    };
  });
}

async function afterBrowserScreenChange(stamp, send) {
  if (
    !stamp ||
    stamp.browser_storage !== true ||
    forgetting ||
    storageUnavailable ||
    restoreFailed
  ) {
    return;
  }
  if (send) browserSaveTransport = send;
  if (stamp.server !== syncedServerId) return;
  if (stamp.server === lastSyncedServerId && stamp.revision === lastSyncedRevision) {
    return;
  }

  await withBrowserSaveLock(async function () {
    if (forgetting || storageUnavailable || restoreFailed) return;
    if (stamp.server !== syncedServerId) return;
    if (stamp.server === lastSyncedServerId && stamp.revision === lastSyncedRevision) {
      return;
    }

    let manifestRes;
    try {
      manifestRes = await send("/browser-save/manifest", { method: "GET", cache: "no-store" });
    } catch (e) {
      return;
    }
    if (!manifestRes.ok) return;
    const manifest = await manifestRes.json();

    if (manifest.fresh || !manifest.generation || manifest.generation <= 0) {
      lastSyncedServerId = manifest.server;
      lastSyncedRevision = manifest.revision;
      return;
    }

    let db;
    let meta;
    try {
      db = await openBrowserSaveDb();
      meta = await readHeadMeta(db);
    } catch (error) {
      markStorageUnavailable(error);
      return;
    }

    if (meta && manifest.generation <= meta.generation) {
      lastSyncedServerId = manifest.server;
      lastSyncedRevision = manifest.revision;
      return;
    }

    try {
      await syncFromManifest(send, db, manifest, meta);
    } catch (error) {
      if (error && (error.generationChanged || error.status)) {
        return;
      }
      markStorageUnavailable(error);
    }
  });
}

async function forgetEverythingNow(confirmBtn) {
  if (forgetting) return;
  forgetting = true;
  if (confirmBtn) confirmBtn.disabled = true;

  await withBrowserSaveLock(async function () {
    if (browserSaveTransport) {
      try {
        await browserSaveTransport("/browser-save/forget", {
          method: "POST",
          cache: "no-store",
        });
      } catch (e) {
      }
    }
    broadcastBrowserSave({ type: "forget" });
    await deleteBrowserSaveDb();
    try {
      sessionStorage.clear();
    } catch (e) {
    }
    window.location.assign("/");
  });
}

document.addEventListener("screen:loaded", function (evt) {
  const parts = (evt && evt.detail && evt.detail.parts) || [];
  if (parts.includes("settings")) {
    refreshBrowserSaveStatus();
  }
  if (parts.includes("status-display") || parts.includes("story-log")) {
    if (isBusyInDom()) {
      setActiveTurnState(true, syncedServerId);
    } else if (activeTurnInFlight === 0 && typeof actionAreaState === "object" && actionAreaState.pending === 0) {
      setActiveTurnState(false, "");
    }
  }
});

document.body.addEventListener("htmx:beforeSend", function (evt) {
  const detail = evt && evt.detail;
  const config = detail && detail.requestConfig;
  const xhr = detail && detail.xhr;
  if (!isTurnRequest(config)) return;

  clearBrowserSaveNotice("interrupted");
  activeTurnInFlight += 1;
  setActiveTurnState(true, syncedServerId);
  if (!xhr) return;

  const path = routePathOf(config);
  xhr.addEventListener("loadend", function () {
    activeTurnInFlight = Math.max(0, activeTurnInFlight - 1);
    if (xhr.status >= 400) {
      if (!isBusyInDom() && activeTurnInFlight === 0) {
        setActiveTurnState(false, "");
      }
      return;
    }
    if (xhr.status === 0) {
      // Server dropped the connection mid-request; keep the active turn flag until /changes settles.
      return;
    }
    if (path === "/action/check") {
      const preview = document.getElementById("action-preview");
      if (preview && preview.firstElementChild !== null && !isBusyInDom() && activeTurnInFlight === 0) {
        setActiveTurnState(false, "");
      }
    }
  });
});

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;

  const closeNotice = target.closest("[data-close-browser-save-notice]");
  if (closeNotice) {
    clearBrowserSaveNotice();
    const main = document.getElementById("main-content");
    if (main) main.focus();
    return;
  }

  const openForget = target.closest("#forget-everything-open");
  if (openForget) {
    const tpl = document.getElementById("forget-everything-dialog-template");
    if (tpl && typeof openEditDialogWithTemplate === "function") {
      openEditDialogWithTemplate(tpl, openForget);
    }
    return;
  }

  const confirmForget = target.closest("#forget-everything-confirm");
  if (confirmForget) {
    forgetEverythingNow(confirmForget);
  }
});

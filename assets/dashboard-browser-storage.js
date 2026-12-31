const BROWSER_STORAGE_DB_NAME = "chronicler_browser_storage_v1";
const BROWSER_STORAGE_DB_VERSION = 1;
const BROWSER_STORAGE_LOCK_NAME = "chronicler-browser-storage";
const BROWSER_STORAGE_CHANNEL_NAME = "chronicler-browser-storage";
const ACTIVE_ACTION_STORAGE_KEY = "chronicle.browserStorageActiveAction";
const ACTION_ROUTES = new Set([
  "/action",
  "/action/check",
  "/retry",
  "/retrigger",
  "/events/trigger",
  "/rewrite",
  "/autoplay",
]);

let browserStorageTransport = null;
let browserStorageChannel = null;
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

let activeActionInFlight = 0;
let activeActionObserved = false;
let actionInterruptedByRestart = false;

function setBrowserStorageTransport(fn) {
  if (typeof fn === "function") {
    browserStorageTransport = fn;
  }
}

function readStoredActiveActionServer() {
  try {
    return sessionStorage.getItem(ACTIVE_ACTION_STORAGE_KEY) || "";
  } catch (e) {
    return "";
  }
}

function writeStoredActiveActionServer(serverId) {
  try {
    if (serverId) sessionStorage.setItem(ACTIVE_ACTION_STORAGE_KEY, serverId);
    else sessionStorage.removeItem(ACTIVE_ACTION_STORAGE_KEY);
  } catch (e) {
  }
}

function setActiveActionState(active, serverId) {
  activeActionObserved = active;
  if (active) {
    const target = serverId || syncedServerId;
    if (target) writeStoredActiveActionServer(target);
  } else if (activeActionInFlight === 0) {
    writeStoredActiveActionServer("");
  }
}

function routePathOf(config) {
  const path = (config && config.path) || "";
  const queryAt = path.indexOf("?");
  return queryAt >= 0 ? path.slice(0, queryAt) : path;
}

function isActionRequest(config) {
  return !!config && config.verb === "post" && ACTION_ROUTES.has(routePathOf(config));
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
  if (browserStorageChannel || typeof BroadcastChannel !== "function") return browserStorageChannel;
  browserStorageChannel = new BroadcastChannel(BROWSER_STORAGE_CHANNEL_NAME);
  browserStorageChannel.onmessage = function (evt) {
    const msg = evt && evt.data;
    if (!msg || typeof msg !== "object") return;
    if (msg.type === "forget") {
      forgetting = true;
      closeBrowserStorageDb();
      try {
        sessionStorage.clear();
      } catch (e) {
      }
      window.location.assign("/");
      return;
    }
    if (msg.type === "restored" && msg.serverId) {
      if (activeActionObserved && syncedServerId && msg.serverId !== syncedServerId) {
        setActiveActionState(false, "");
        showBrowserStorageNotice(
          "info",
          "The server restarted during your Action. Your earlier progress was restored, but that Action did not finish. Try sending your Action again.",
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
      refreshBrowserStorageStatus();
    }
  };
  return browserStorageChannel;
}

function broadcastBrowserStorage(message) {
  const ch = ensureChannel();
  if (!ch) return;
  try {
    ch.postMessage(message);
  } catch (e) {
  }
}

function withBrowserStorageLock(fn) {
  if (
    typeof navigator !== "undefined" &&
    navigator.locks &&
    typeof navigator.locks.request === "function"
  ) {
    return navigator.locks.request(BROWSER_STORAGE_LOCK_NAME, fn);
  }
  const next = inTabLockChain.then(fn, fn);
  inTabLockChain = next.catch(function () {});
  return next;
}

function closeBrowserStorageDb() {
  if (!dbHandle) return;
  try {
    dbHandle.close();
  } catch (e) {
  }
  dbHandle = null;
}

function openBrowserStorageDb() {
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
      req = indexedDB.open(BROWSER_STORAGE_DB_NAME, BROWSER_STORAGE_DB_VERSION);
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

function attemptDeleteBrowserStorageDb(timeoutMs) {
  closeBrowserStorageDb();
  return new Promise(function (resolve) {
    let settled = false;
    let sawBlocked = false;
    const finish = function (result) {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve(result);
    };
    const timer = setTimeout(function () {
      finish({ deleted: false, blocked: sawBlocked, timedOut: true });
    }, timeoutMs);
    try {
      const req = indexedDB.deleteDatabase(BROWSER_STORAGE_DB_NAME);
      req.onsuccess = function () {
        finish({ deleted: true, blocked: sawBlocked });
      };
      req.onerror = function () {
        finish({
          deleted: false,
          blocked: sawBlocked,
          error: req.error || new Error("Could not delete browser storage"),
        });
      };
      req.onblocked = function () {
        sawBlocked = true;
        closeBrowserStorageDb();
        broadcastBrowserStorage({ type: "forget" });
      };
    } catch (e) {
      finish({ deleted: false, blocked: sawBlocked, error: e });
    }
  });
}

async function browserStorageDbHasRecords() {
  if (typeof indexedDB !== "undefined" && indexedDB && typeof indexedDB.databases === "function") {
    try {
      const dbs = await indexedDB.databases();
      if (!dbs.some(function (d) { return d && d.name === BROWSER_STORAGE_DB_NAME; })) {
        return false;
      }
    } catch (e) {
    }
  }
  return new Promise(function (resolve) {
    let settled = false;
    const finish = function (val) {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve(val);
    };
    const timer = setTimeout(function () {
      finish(true);
    }, 1000);
    try {
      const req = indexedDB.open(BROWSER_STORAGE_DB_NAME);
      req.onupgradeneeded = function () {
        if (req.transaction) {
          try {
            req.transaction.abort();
          } catch (e) {
          }
        }
        finish(false);
      };
      req.onsuccess = function () {
        const db = req.result;
        const stores = ["meta", "records", "images"].filter(function (name) {
          return db.objectStoreNames.contains(name);
        });
        if (stores.length === 0) {
          db.close();
          finish(false);
          return;
        }
        try {
          const tx = db.transaction(stores, "readonly");
          Promise.all(
            stores.map(function (name) {
              return idbRequest(tx.objectStore(name).count());
            }),
          )
            .then(function (counts) {
              db.close();
              finish(counts.some(function (n) { return n > 0; }));
            })
            .catch(function () {
              db.close();
              finish(true);
            });
        } catch (e) {
          db.close();
          finish(true);
        }
      };
      req.onerror = function () {
        finish(true);
      };
      req.onblocked = function () {
        finish(true);
      };
    } catch (e) {
      finish(true);
    }
  });
}

async function deleteBrowserStorageDb() {
  closeBrowserStorageDb();
  if (
    storageUnavailable ||
    typeof indexedDB === "undefined" ||
    !indexedDB ||
    typeof indexedDB.deleteDatabase !== "function"
  ) {
    return;
  }
  let res = await attemptDeleteBrowserStorageDb(1200);
  if (!res.deleted) {
    if (res.blocked) {
      broadcastBrowserStorage({ type: "forget" });
      await new Promise(function (r) {
        setTimeout(r, 150);
      });
    }
    res = await attemptDeleteBrowserStorageDb(1500);
  }
  if (res.deleted) return;
  const stillHasRecords = await browserStorageDbHasRecords();
  if (!stillHasRecords) return;
  throw res.error || new Error("Browser blocked deleting saved data; close other tabs and try again.");
}

function browserStorageNoticeElement() {
  return document.getElementById("browser-storage-notice");
}

function showBrowserStorageNotice(kind, summary, detail, source) {
  const place = browserStorageNoticeElement();
  const report = place ? place.querySelector("[data-browser-storage-report]") : null;
  if (!place || !report) return;
  if (typeof renderInlineError === "function") {
    renderInlineError(report, summary, detail || null);
  } else {
    report.textContent = summary;
  }
  place.classList.remove(
    "browser-storage-notice--info",
    "browser-storage-notice--warn",
    "browser-storage-notice--error",
  );
  if (kind) place.classList.add("browser-storage-notice--" + kind);
  place.dataset.source = source || kind || "browser-storage";
  place.setAttribute("role", kind === "info" ? "status" : "alert");
  place.hidden = false;
}

function clearBrowserStorageNotice(onlySource) {
  const place = browserStorageNoticeElement();
  if (!place || place.hidden) return;
  if (onlySource && place.dataset.source !== onlySource) return;
  const report = place.querySelector("[data-browser-storage-report]");
  if (report) {
    if (typeof clearInlineError === "function") clearInlineError(report);
    else report.replaceChildren();
  }
  delete place.dataset.source;
  place.hidden = true;
}

function markStorageUnavailable(error) {
  storageUnavailable = true;
  closeBrowserStorageDb();
  refreshBrowserStorageStatus();
  const detail = error && error.message ? String(error.message) : null;
  showBrowserStorageNotice(
    "warn",
    "Browser storage is unavailable in this browser, so your progress cannot be saved here. Use Games → Export for a Game file backup.",
    detail,
    "unavailable",
  );
}

function refreshBrowserStorageStatus() {
  const el = document.getElementById("browser-storage-status");
  if (!el) return;
  el.removeAttribute("data-saved");
  if (storageUnavailable) {
    el.dataset.state = "unavailable";
    el.textContent = "Browser storage unavailable — use Games → Export for a Game file backup";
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
        refreshBrowserStorageStatus();
        return;
      }
    }
    if (
      typeof navigator !== "undefined" &&
      navigator.storage &&
      typeof navigator.storage.persist === "function"
    ) {
      storagePersisted = Boolean(await navigator.storage.persist());
      refreshBrowserStorageStatus();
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

async function existingImageSet(db, hashes, wantedWireHashes) {
  const present = new Set();
  if (!hashes || hashes.length === 0) return present;
  const tx = db.transaction(["images"], "readonly");
  const store = tx.objectStore("images");
  await Promise.all(
    hashes.map(function (hash) {
      return idbRequest(store.get(hash)).then(function (rec) {
        if (!rec || !rec.payload) return;
        const wantWire = wantedWireHashes && wantedWireHashes[hash];
        if (wantWire && rec.wireHash !== wantWire) return;
        present.add(hash);
      });
    }),
  );
  await idbTransactionDone(tx);
  return present;
}

async function fetchBinaryPart(requestFn, label, expectedGeneration) {
  const res = await requestFn();
  if (!res.ok) {
    const err = new Error("GET " + label + " answered " + res.status);
    err.status = res.status;
    throw err;
  }
  if (expectedGeneration !== undefined && expectedGeneration !== null) {
    const genHeader = res.headers.get("X-Browser-Storage-Generation");
    if (genHeader !== null && Number(genHeader) !== Number(expectedGeneration)) {
      const err = new Error("Manifest generation changed while syncing");
      err.generationChanged = true;
      throw err;
    }
  }
  const buf = await res.arrayBuffer();
  return {
    bytes: new Uint8Array(buf),
    hash: res.headers.get("X-Browser-Storage-Hash") || "",
  };
}

async function syncFromManifest(send, db, manifest, currentMeta, options) {
  const force = !!(options && options.force);
  if (!manifest || manifest.fresh || !manifest.generation || manifest.generation <= 0) {
    lastSyncedServerId = (manifest && manifest.server) || lastSyncedServerId;
    if (manifest && typeof manifest.revision === "number") {
      lastSyncedRevision = manifest.revision;
    }
    return false;
  }
  if (currentMeta && (force ? manifest.generation < currentMeta.generation : manifest.generation <= currentMeta.generation)) {
    lastSyncedServerId = manifest.server;
    lastSyncedRevision = manifest.revision;
    return false;
  }

  const wantedGames = manifest.games || {};
  const wantedImages = Array.isArray(manifest.images) ? manifest.images : [];
  const wantedWireImages = manifest.image_wire_hashes || {};
  const needState = force || !currentMeta || currentMeta.stateHash !== manifest.state_hash;
  const changedGames = Object.entries(wantedGames).filter(function ([id, hash]) {
    return force || !currentMeta || !currentMeta.games || currentMeta.games[id] !== hash;
  });
  const haveImages = await existingImageSet(db, wantedImages, wantedWireImages);
  const missingImages = wantedImages.filter(function (hash) {
    return !haveImages.has(hash);
  });

  let statePart = null;
  if (needState) {
    statePart = await fetchBinaryPart(
      function () {
        return send.state();
      },
      "/browser-storage/state",
      manifest.generation,
    );
  }
  const fetchedGames = [];
  for (const [id, hash] of changedGames) {
    const part = await fetchBinaryPart(
      function () {
        return send.game(id);
      },
      "/browser-storage/game?id=" + encodeURIComponent(id),
      manifest.generation,
    );
    fetchedGames.push({ id: id, hash: hash, payload: part.bytes });
  }
  const fetchedImages = [];
  for (const hash of missingImages) {
    const part = await fetchBinaryPart(
      function () {
        return send.image(hash);
      },
      "/browser-storage/image?hash=" + encodeURIComponent(hash),
      null,
    );
    fetchedImages.push({
      hash: hash,
      wireHash: wantedWireImages[hash] || part.hash,
      payload: part.bytes,
    });
  }

  let committed = false;
  const tx = db.transaction(["meta", "records", "images"], "readwrite");
  const metaStore = tx.objectStore("meta");
  const recordsStore = tx.objectStore("records");
  const imagesStore = tx.objectStore("images");

  const existing = await idbRequest(metaStore.get("head"));
  if (!existing || (force ? manifest.generation >= existing.generation : manifest.generation > existing.generation)) {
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
        wireHash: img.wireHash,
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
    refreshBrowserStorageStatus();
    broadcastBrowserStorage({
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

function noteCorruptedBrowserStorage(serverId, detail) {
  failedRestoreServers.add(serverId);
  restoreFailed = true;
  syncedServerId = serverId;
  refreshBrowserStorageStatus();
  showBrowserStorageNotice(
    "error",
    "Saved browser data could not be loaded. Use Settings → Browser Storage → Forget everything to reset, or restore from a Game file backup.",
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
  if (send) browserStorageTransport = send;
  ensureChannel();

  const storedActionServer = readStoredActiveActionServer();
  if (
    (activeActionObserved && syncedServerId && stamp.server !== syncedServerId) ||
    (!syncedServerId && storedActionServer && stamp.server !== storedActionServer)
  ) {
    actionInterruptedByRestart = true;
    setActiveActionState(false, "");
  }

  if (stamp.server === syncedServerId) {
    return { restored: false };
  }

  return withBrowserStorageLock(async function () {
    if (forgetting) return { restored: false };
    if (stamp.server === syncedServerId) return { restored: false };

    await ensurePersistentStorage();

    if (storageUnavailable) {
      syncedServerId = stamp.server;
      refreshBrowserStorageStatus();
      return { restored: false };
    }
    if (failedRestoreServers.has(stamp.server)) {
      syncedServerId = stamp.server;
      return { restored: false };
    }

    let manifestRes;
    try {
      manifestRes = await send.manifest();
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
      db = await openBrowserStorageDb();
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
        noteCorruptedBrowserStorage(manifest.server, "Local browser storage records are incomplete.");
        return { restored: false };
      }

      const form = buildRestoreFormData(meta, payload);
      let restoreRes;
      try {
        restoreRes = await send.restore(form, {
          "X-Browser-Storage-Generation": String(meta.generation),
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
        refreshBrowserStorageStatus();
        broadcastBrowserStorage({
          type: "restored",
          serverId: body.server,
          revision: body.revision,
          generation: body.generation,
        });
        if (actionInterruptedByRestart) {
          actionInterruptedByRestart = false;
          showBrowserStorageNotice(
            "info",
            "The server restarted during your Action. Your earlier progress was restored, but that Action did not finish. Try sending your Action again.",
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
          const freshRes = await send.manifest();
          if (freshRes.ok) latestManifest = await freshRes.json();
          await syncFromManifest(send, db, latestManifest, meta, { force: true });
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
        actionInterruptedByRestart = false;
        showBrowserStorageNotice(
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
        actionInterruptedByRestart = false;
        noteCorruptedBrowserStorage(manifest.server, errBody && errBody.error ? errBody.error : null);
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
      actionInterruptedByRestart = false;
      return {
        restored: manifest.server !== stamp.server,
        server: manifest.server,
        revision: manifest.revision,
      };
    }

    if (manifest.fresh) {
      actionInterruptedByRestart = false;
    }
    syncedServerId = manifest.server;
    lastSyncedServerId = manifest.server;
    lastSyncedRevision = manifest.revision;
    refreshBrowserStorageStatus();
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
  if (send) browserStorageTransport = send;
  if (stamp.server !== syncedServerId) return;
  if (stamp.server === lastSyncedServerId && stamp.revision === lastSyncedRevision) {
    return;
  }

  await withBrowserStorageLock(async function () {
    if (forgetting || storageUnavailable || restoreFailed) return;
    if (stamp.server !== syncedServerId) return;
    if (stamp.server === lastSyncedServerId && stamp.revision === lastSyncedRevision) {
      return;
    }

    let manifestRes;
    try {
      manifestRes = await send.manifest();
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
      db = await openBrowserStorageDb();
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

  await withBrowserStorageLock(async function () {
    if (browserStorageTransport) {
      try {
        await browserStorageTransport.forget();
      } catch (e) {
      }
    }
    broadcastBrowserStorage({ type: "forget" });
    try {
      await deleteBrowserStorageDb();
    } catch (error) {
      forgetting = false;
      if (confirmBtn) confirmBtn.disabled = false;
      const dlg = document.getElementById("edit-dialog");
      if (dlg && dlg.open && typeof dlg.close === "function") {
        dlg.close();
      }
      showBrowserStorageNotice(
        "error",
        "Could not clear saved browser data because the browser blocked deletion. Close any other tabs using this site and try Forget everything again.",
        error && error.message ? String(error.message) : null,
        "forget-blocked",
      );
      return;
    }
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
    refreshBrowserStorageStatus();
  }
  if (parts.includes("status-display") || parts.includes("story-log")) {
    if (isBusyInDom()) {
      setActiveActionState(true, syncedServerId);
    } else if (activeActionInFlight === 0 && typeof actionAreaState === "object" && actionAreaState.pending === 0) {
      setActiveActionState(false, "");
    }
  }
});

document.body.addEventListener("htmx:beforeSend", function (evt) {
  const detail = evt && evt.detail;
  const config = detail && detail.requestConfig;
  const xhr = detail && detail.xhr;
  if (!isActionRequest(config)) return;

  clearBrowserStorageNotice("interrupted");
  activeActionInFlight += 1;
  setActiveActionState(true, syncedServerId);
  if (!xhr) return;

  const path = routePathOf(config);
  xhr.addEventListener("loadend", function () {
    activeActionInFlight = Math.max(0, activeActionInFlight - 1);
    if (xhr.status >= 400) {
      if (!isBusyInDom() && activeActionInFlight === 0) {
        setActiveActionState(false, "");
      }
      return;
    }
    if (xhr.status === 0) {
      // Server dropped the connection mid-request; keep the active Action flag until /changes settles.
      return;
    }
    if (path === "/action/check") {
      const preview = document.getElementById("action-preview");
      if (preview && preview.firstElementChild !== null && !isBusyInDom() && activeActionInFlight === 0) {
        setActiveActionState(false, "");
      }
    }
  });
});

document.addEventListener("click", function (evt) {
  const target = evt.target;
  if (!(target instanceof Element)) return;

  const closeNotice = target.closest("[data-close-browser-storage-notice]");
  if (closeNotice) {
    clearBrowserStorageNotice();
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

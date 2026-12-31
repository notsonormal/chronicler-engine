import { createServer, type IncomingMessage, type ServerResponse } from "node:http";
import type { AddressInfo } from "node:net";
import type { Page } from "@playwright/test";
import { needsBrowserStorage } from "./support/chromium";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { askNow, holdRoutes, POLL, pollUntilReady } from "./support/screen";

const TINY_PNG = Buffer.from([
  0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
  0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
  0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
  0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xdd, 0x8d, 0xb0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
  0x44, 0xae, 0x42, 0x60, 0x82,
]);

interface RecordedLLMCall {
  auth: string;
  isNarration: boolean;
  body: string;
}

interface FakeLLMServer {
  url: string;
  calls: RecordedLLMCall[];
  holdNext(): void;
  releaseHeld(): void;
  resetCounter(): void;
  waitForCalls(count: number): Promise<void>;
  close(): Promise<void>;
}

async function startFakeLLMServer(): Promise<FakeLLMServer> {
  const calls: RecordedLLMCall[] = [];
  let holdNextFlag = false;
  let heldResolvers: Array<() => void> = [];
  let actionCounter = 0;

  const srv = createServer(async (req: IncomingMessage, res: ServerResponse) => {
    const chunks: Buffer[] = [];
    for await (const chunk of req) {
      chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    const rawBody = Buffer.concat(chunks).toString("utf8");
    const auth = String(req.headers.authorization ?? "");
    const isQuantifier = rawBody.includes("You are a scene quantifier");
    const isObjectiveCheck = rawBody.includes("ObjectiveCheck") || rawBody.includes("<Objectives>");
    const isMemory = rawBody.includes("card_changes");
    const isOptions = rawBody.includes("<Option>");
    const isNarration = !isQuantifier && !isObjectiveCheck && !isMemory && !isOptions;
    calls.push({ auth, isNarration, body: rawBody });

    let content: string;
    if (isNarration) {
      if (holdNextFlag) {
        holdNextFlag = false;
        await new Promise<void>((resolve) => {
          heldResolvers.push(resolve);
          req.on("close", resolve);
        });
        if (res.writableEnded || req.destroyed) return;
      }
      actionCounter += 1;
      content = `A lantern flickers in response ${actionCounter}.`;
    } else if (isQuantifier) {
      content = JSON.stringify({ characters_present: [], movement: { destination: null } });
    } else if (isObjectiveCheck) {
      content = "[]";
    } else if (isMemory) {
      content = JSON.stringify({ entries: [], card_changes: [] });
    } else {
      content = "<Option>Wait and watch.</Option>";
    }
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(
      JSON.stringify({
        choices: [{ message: { content }, finish_reason: "stop" }],
      }),
    );
  });

  await new Promise<void>((resolve) => srv.listen(0, "127.0.0.1", resolve));
  const addr = srv.address() as AddressInfo;

  return {
    url: `http://127.0.0.1:${addr.port}`,
    calls,
    holdNext() {
      holdNextFlag = true;
    },
    releaseHeld() {
      const pending = heldResolvers.splice(0);
      for (const resolve of pending) resolve();
    },
    resetCounter() {
      actionCounter = 0;
    },
    async waitForCalls(count: number) {
      await expect.poll(() => calls.length, POLL).toBeGreaterThanOrEqual(count);
    },
    async close() {
      const pending = heldResolvers.splice(0);
      for (const resolve of pending) resolve();
      await new Promise<void>((resolve) => srv.close(() => resolve()));
    },
  };
}

interface StoredMeta {
  schemaVersion: number;
  generation: number;
  serverId: string;
  serverRev: number;
  stateHash: string;
  games: Record<string, string>;
  images: string[];
}

async function readBrowserStorageMeta(page: Page): Promise<StoredMeta | null> {
  return page.evaluate(async () => {
    const dbs = await indexedDB.databases();
    if (!dbs.some((d) => d.name === "chronicler_browser_storage_v1")) return null;
    return new Promise<StoredMeta | null>((resolve, reject) => {
      const req = indexedDB.open("chronicler_browser_storage_v1", 1);
      req.onerror = () => reject(req.error);
      req.onsuccess = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains("meta")) {
          db.close();
          resolve(null);
          return;
        }
        const tx = db.transaction(["meta"], "readonly");
        const getReq = tx.objectStore("meta").get("head");
        getReq.onerror = () => {
          db.close();
          reject(getReq.error);
        };
        getReq.onsuccess = () => {
          const val = (getReq.result as StoredMeta | undefined) ?? null;
          db.close();
          resolve(val);
        };
      };
    });
  });
}

async function waitForSyncedGeneration(page: Page, minGeneration: number): Promise<StoredMeta> {
  await expect
    .poll(async () => {
      await askNow(page);
      const meta = await readBrowserStorageMeta(page);
      return meta?.generation ?? 0;
    }, POLL)
    .toBeGreaterThanOrEqual(minGeneration);
  return (await readBrowserStorageMeta(page))!;
}

async function openSettings(page: Page): Promise<void> {
  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-connections")).toBeVisible();
}

async function addOpenRouterConnection(
  page: Page,
  opts: { name: string; model: string; apiKey: string; baseUrl: string; assignRoles?: boolean },
): Promise<void> {
  await openSettings(page);
  await page.locator("#connection-add-open").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator(".connection-form")).toBeVisible();
  await expect(dialog.locator("#conn_browser_key_note")).toBeVisible();
  await dialog.locator("#conn_name").fill(opts.name);
  await dialog.locator("#conn_provider").selectOption("openrouter");
  await dialog.locator("#conn_model").fill(opts.model);
  await dialog.locator("#conn_api_key").fill(opts.apiKey);
  await dialog.locator("#conn_base_url").fill(opts.baseUrl);
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const row = page.locator(".connection-row", { has: page.locator(".connection-name", { hasText: opts.name }) });
  await expect(row).toBeVisible();
  if (opts.assignRoles !== false) {
    const editId = (await row.locator("button[id^='connection-edit-open-']").getAttribute("id")) ?? "";
    const connId = editId.replace("connection-edit-open-", "");
    expect(connId).not.toBe("");
    await page.locator("#role-select-narrator").selectOption(connId);
    await expect(page.locator("#role-saved-narrator")).toHaveAttribute("data-saved", "");
    await page.locator("#role-select-quantifier").selectOption(connId);
    await expect(page.locator("#role-saved-quantifier")).toHaveAttribute("data-saved", "");
  }
  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log")).toBeVisible();
}

async function createNewGameViaUI(page: Page, displayName: string): Promise<string> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#game-new-open")).toBeVisible();
  await page.locator("#game-new-open").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator('input[name="display_name"]')).toBeVisible();
  await dialog.locator('input[name="display_name"]').fill(displayName);
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator("#story-log")).toBeVisible();
  await pollUntilReady(page);
  return gameOf(page);
}

// [docs/specs/browser_storage.md] SCENARIO: 1
test("server restart recovers the story and produces a byte-for-byte identical next-Action prompt", needsBrowserStorage, async ({
  browser,
  launch,
}) => {
  const llm = await startFakeLLMServer();
  try {
    const engineA = await launch({}, { storageMode: "browser" });
    const ctxA = await browser.newContext();
    try {
      const pageA = await ctxA.newPage();
      await openDashboard(pageA, engineA);
      await addOpenRouterConnection(pageA, {
        name: "Parity LLM",
        model: "openai/gpt-4o-mini",
        apiKey: "sk-parity-test",
        baseUrl: llm.url,
      });
      await sendAction(pageA, "step onto the stone terrace");
      await expect(pageA.locator("#story-log")).toContainText("A lantern flickers in response 1.");
      await pollUntilReady(pageA);

      const callsBeforeA = llm.calls.length;
      await sendAction(pageA, "inspect the rusted lantern");
      await expect(pageA.locator("#story-log")).toContainText("A lantern flickers in response 2.");
      await pollUntilReady(pageA);
      const baselineNarration = llm.calls.slice(callsBeforeA).find((c) => c.isNarration);
      expect(baselineNarration).toBeDefined();

      llm.resetCounter();
      const engineB1 = await launch({}, { storageMode: "browser" });
      const hostB = new URL(engineB1.url).host;
      const ctxB = await browser.newContext();
      try {
        const pageB = await ctxB.newPage();
        await openDashboard(pageB, engineB1);
        await addOpenRouterConnection(pageB, {
          name: "Parity LLM",
          model: "openai/gpt-4o-mini",
          apiKey: "sk-parity-test",
          baseUrl: llm.url,
        });
        await sendAction(pageB, "step onto the stone terrace");
        await expect(pageB.locator("#story-log")).toContainText("A lantern flickers in response 1.");
        await pollUntilReady(pageB);
        await waitForSyncedGeneration(pageB, 1);

        await engineB1.stop();
        await launch({}, { storageMode: "browser", addr: hostB });

        await pageB.reload();
        await expect(pageB.locator("#story-log")).toContainText("step onto the stone terrace");
        await expect(pageB.locator("#story-log")).toContainText("A lantern flickers in response 1.");
        await pollUntilReady(pageB);

        const callsBeforeB = llm.calls.length;
        await sendAction(pageB, "inspect the rusted lantern");
        await expect(pageB.locator("#story-log")).toContainText("A lantern flickers in response 2.");
        await pollUntilReady(pageB);

        const restoredNarration = llm.calls.slice(callsBeforeB).find((c) => c.isNarration);
        expect(restoredNarration).toBeDefined();
        expect(restoredNarration!.body).toBe(baselineNarration!.body);
      } finally {
        await ctxB.close();
      }
    } finally {
      await ctxA.close();
    }
  } finally {
    await llm.close();
  }
});

// [docs/specs/browser_storage.md] SCENARIO: 2
test("two tabs with two Games survive server restart and stay playable in their tabs", needsBrowserStorage, async ({
  context,
  launch,
}) => {
  const engine1 = await launch({}, { storageMode: "browser" });
  const host = new URL(engine1.url).host;

  const page1 = await context.newPage();
  await openDashboard(page1, engine1);
  const game1 = await gameOf(page1);
  await sendAction(page1, "search the desk in game one");
  await expect(page1.locator("#story-log")).toContainText("[MockNarration] search the desk in game one");
  await pollUntilReady(page1);

  const page2 = await context.newPage();
  await openDashboard(page2, engine1);
  const game2 = await createNewGameViaUI(page2, "Second Adventure");
  expect(game2).not.toBe(game1);
  await sendAction(page2, "open the brass door in game two");
  await expect(page2.locator("#story-log")).toContainText("[MockNarration] open the brass door in game two");
  await pollUntilReady(page2);

  await page1.goto(`${engine1.url}/?game=${game1}`);
  await expect(page1.locator("#story-log")).toContainText("search the desk in game one");
  await pollUntilReady(page1);
  await page2.goto(`${engine1.url}/?game=${game2}`);
  await expect(page2.locator("#story-log")).toContainText("open the brass door in game two");
  await pollUntilReady(page2);

  const meta = await waitForSyncedGeneration(page1, 2);
  expect(Object.keys(meta.games).sort()).toEqual([game1, game2].sort());

  await engine1.stop();
  await launch({}, { storageMode: "browser", addr: host });

  await Promise.all([page1.reload(), page2.reload()]);
  await expect(page1.locator("#story-log")).toContainText("search the desk in game one");
  await expect(page2.locator("#story-log")).toContainText("open the brass door in game two");
  expect(await gameOf(page1)).toBe(game1);
  expect(await gameOf(page2)).toBe(game2);

  await sendAction(page1, "follow-up in game one");
  await expect(page1.locator("#story-log")).toContainText("[MockNarration] follow-up in game one");
  await pollUntilReady(page1);

  await sendAction(page2, "follow-up in game two");
  await expect(page2.locator("#story-log")).toContainText("[MockNarration] follow-up in game two");
  await pollUntilReady(page2);
  expect(await gameOf(page1)).toBe(game1);
  expect(await gameOf(page2)).toBe(game2);
});

// [docs/specs/browser_storage.md] SCENARIO: 3
test("visitor Connection and API key survive server restart without echoing the key in HTML", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const llm = await startFakeLLMServer();
  const secretKey = "sk-visitor-browser-secret";
  try {
    const engine1 = await launch({}, { storageMode: "browser" });
    const host = new URL(engine1.url).host;
    await openDashboard(page, engine1);

    await addOpenRouterConnection(page, {
      name: "Visitor LLM",
      model: "openai/gpt-4o-mini",
      apiKey: secretKey,
      baseUrl: llm.url,
    });

    const settingsHtmlBefore = await page.locator('[data-part="settings"]').innerHTML();
    expect(settingsHtmlBefore).not.toContain(secretKey);

    await waitForSyncedGeneration(page, 1);
    await engine1.stop();
    await launch({}, { storageMode: "browser", addr: host });

    await page.reload();
    await pollUntilReady(page);

    await openSettings(page);
    await expect(page.locator(".connection-name", { hasText: "Visitor LLM" })).toBeVisible();
    expect(await page.locator('[data-part="settings"]').innerHTML()).not.toContain(secretKey);
    await page.locator('.connection-row:has(.connection-name:text-is("Visitor LLM")) button:has-text("Edit")').click();
    await expect(page.locator("#conn_api_key_status")).toHaveText("API key stored");
    await expect(page.locator("#conn_browser_key_note")).toBeVisible();
    expect(await page.locator("#edit-dialog-body").innerHTML()).not.toContain(secretKey);
    await page.locator("#edit-dialog [data-close-dialog]").click();
    await expect(page.locator("#edit-dialog")).toBeHidden();

    await page.locator('[data-tab="game"]').click();
    const callsBefore = llm.calls.length;
    await sendAction(page, "test restored api key");
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 1.");
    await pollUntilReady(page);

    const newCalls = llm.calls.slice(callsBefore);
    expect(newCalls.length).toBeGreaterThanOrEqual(1);
    for (const call of newCalls) {
      expect(call.auth).toBe(`Bearer ${secretKey}`);
    }
  } finally {
    await llm.close();
  }
});

// [docs/specs/browser_storage.md] SCENARIO: 4
test("incremental sync fetches state and only the changed Game without re-fetching unchanged Games or images", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { storageMode: "browser" });
  await openDashboard(page, engine);
  const game1 = await gameOf(page);
  const game2 = await createNewGameViaUI(page, "Unchanged Game");
  expect(game2).not.toBe(game1);

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#character-name").fill("Portrait Keeper");
  await dialog.locator("#char-tab-btn-portrait").click();
  await dialog.locator('[data-slot="headshot_image"] [data-slot-file]').setInputFiles({
    name: "portrait.png",
    mimeType: "image/png",
    buffer: TINY_PNG,
  });
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.locator('[data-tab="games"]').click();
  await page.locator(`#game-row-${game1} button:has-text("Switch")`).click();
  await expect(page.locator("#story-log")).toBeVisible();
  await pollUntilReady(page);
  expect(await gameOf(page)).toBe(game1);

  const syncedBefore = await waitForSyncedGeneration(page, 1);
  expect(Object.keys(syncedBefore.games).sort()).toEqual([game1, game2].sort());
  expect(syncedBefore.images.length).toBe(1);

  const fetchedUrls: string[] = [];
  page.on("request", (req) => {
    const parsed = new URL(req.url());
    if (parsed.pathname.startsWith("/browser-storage/")) {
      fetchedUrls.push(parsed.pathname + parsed.search);
    }
  });

  await sendAction(page, "walk across the gallery");
  await expect(page.locator("#story-log")).toContainText("[MockNarration] walk across the gallery");
  await pollUntilReady(page);

  await waitForSyncedGeneration(page, syncedBefore.generation + 1);

  expect(fetchedUrls).toContain("/browser-storage/state");
  expect(fetchedUrls).toContain(`/browser-storage/game?id=${game1}`);
  expect(fetchedUrls).not.toContain(`/browser-storage/game?id=${game2}`);
  expect(fetchedUrls.some((p) => p.startsWith("/browser-storage/image"))).toBe(false);
});

// [docs/specs/browser_storage.md] SCENARIO: 5
test("stale tab restore receives 409 Conflict and shows a notice instead of overwriting newer state", needsBrowserStorage, async ({
  context,
  launch,
}) => {
  const engine1 = await launch({}, { storageMode: "browser" });
  const host = new URL(engine1.url).host;

  const pageA = await context.newPage();
  await openDashboard(pageA, engine1);
  await sendAction(pageA, "action one before restart");
  await expect(pageA.locator("#story-log")).toContainText("[MockNarration] action one before restart");
  await pollUntilReady(pageA);
  const meta = await waitForSyncedGeneration(pageA, 1);

  const pageB = await context.newPage();
  await openDashboard(pageB, engine1);
  await expect(pageB.locator("#story-log")).toContainText("action one before restart");

  const heldChangesA = holdRoutes(pageA, "**/changes");
  await heldChangesA.start();

  await engine1.stop();
  const engine2 = await launch({}, { storageMode: "browser", addr: host });

  const heldRestore = holdRoutes(pageB, "**/browser-storage/restore");
  await heldRestore.start();
  const restoreStatuses: number[] = [];
  pageB.on("response", (res) => {
    if (new URL(res.url()).pathname === "/browser-storage/restore") {
      restoreStatuses.push(res.status());
    }
  });

  const reloadB = pageB.reload();
  await heldRestore.waitForHeld(1);

  let actionCount = 0;
  let serverManifest: {
    server: string;
    generation: number;
    state_hash: string;
    games: Record<string, string>;
  } | null = null;
  while (!serverManifest || serverManifest.generation < meta.generation) {
    actionCount += 1;
    const res = await pageA.request.post(`${engine2.url}/action`, {
      form: { command: `newer tab action ${actionCount}` },
    });
    expect(res.ok()).toBe(true);
    await expect
      .poll(async () => {
        const html = await (await pageA.request.get(`${engine2.url}/screen?parts=status-display,story-log`)).text();
        return html.includes('data-status="idle"') && html.includes(`newer tab action ${actionCount}`);
      }, POLL)
      .toBe(true);
    const mRes = await pageA.request.get(`${engine2.url}/browser-storage/manifest`);
    expect(mRes.ok()).toBe(true);
    serverManifest = await mRes.json();
  }
  expect(serverManifest!.generation).toBe(meta.generation);

  await heldRestore.release();
  await reloadB;
  await heldChangesA.release();

  await expect.poll(() => restoreStatuses, POLL).toContain(409);
  await expect(pageB.locator("#browser-storage-notice")).toBeVisible();
  await expect(pageB.locator("#browser-storage-notice")).toContainText("Another tab already updated your saved progress");
  await expect(pageB.locator("#story-log")).toContainText(`newer tab action ${actionCount}`);
  await expect(pageB.locator("#story-log")).not.toContainText("action one before restart");

  await expect
    .poll(async () => {
      const metaB = await readBrowserStorageMeta(pageB);
      return metaB
        ? {
            serverId: metaB.serverId,
            generation: metaB.generation,
            stateHash: metaB.stateHash,
            games: metaB.games,
          }
        : null;
    }, POLL)
    .toEqual({
      serverId: serverManifest!.server,
      generation: serverManifest!.generation,
      stateHash: serverManifest!.state_hash,
      games: serverManifest!.games,
    });
  expect(serverManifest!.games).not.toEqual(meta.games);
});

// [docs/specs/browser_storage.md] SCENARIO: 6
test("blocked IndexedDB warns that browser storage is unavailable and points to Games → Export", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { storageMode: "browser" });
  await page.addInitScript(() => {
    Object.defineProperty(window, "indexedDB", {
      configurable: true,
      value: {
        open() {
          throw new DOMException("IndexedDB is blocked in this session", "SecurityError");
        },
        deleteDatabase() {
          throw new DOMException("IndexedDB is blocked in this session", "SecurityError");
        },
      },
    });
  });

  await openDashboard(page, engine);
  await expect(page.locator("#browser-storage-notice")).toBeVisible();
  await expect(page.locator("#browser-storage-notice")).toContainText("Browser storage is unavailable");
  await expect(page.locator("#browser-storage-notice")).toContainText("Games → Export");
  await expect(page.locator("#browser-storage-notice")).toContainText("Game file");

  await sendAction(page, "play while storage is blocked");
  await expect(page.locator("#story-log")).toContainText("[MockNarration] play while storage is blocked");
  await pollUntilReady(page);
  await expect(page.locator("#browser-storage-notice")).toBeVisible();

  await openSettings(page);
  await page.locator("#subtab-browser-storage").click();
  await expect(page.locator("#browser-storage-status")).toContainText("Browser storage unavailable");
  await expect(page.locator("#browser-storage-status")).toContainText("Games → Export");
  await expect(page.locator("#browser-storage-status")).toContainText("Game file");
});

// [docs/specs/browser_storage.md] SCENARIO: 7
test("tampered IndexedDB data triggers a 400 refusal and shows a clear error notice without wiping storage", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine1 = await launch({}, { storageMode: "browser" });
  const host = new URL(engine1.url).host;
  await openDashboard(page, engine1);

  await sendAction(page, "action saved cleanly before tamper");
  await expect(page.locator("#story-log")).toContainText("[MockNarration] action saved cleanly before tamper");
  await pollUntilReady(page);
  const metaBefore = await waitForSyncedGeneration(page, 1);

  await page.evaluate(async () => {
    await new Promise<void>((resolve, reject) => {
      const req = indexedDB.open("chronicler_browser_storage_v1", 1);
      req.onerror = () => reject(req.error);
      req.onsuccess = () => {
        const db = req.result;
        const tx = db.transaction(["records"], "readwrite");
        const store = tx.objectStore("records");
        const getReq = store.get("state");
        getReq.onerror = () => reject(getReq.error);
        getReq.onsuccess = () => {
          const rec = getReq.result as { key: string; hash: string; payload: Uint8Array };
          const corrupted = new Uint8Array(rec.payload);
          corrupted[0] ^= 0xff;
          corrupted[corrupted.length - 1] ^= 0xff;
          store.put({ key: rec.key, hash: rec.hash, payload: corrupted });
        };
        tx.oncomplete = () => {
          db.close();
          resolve();
        };
        tx.onerror = () => {
          db.close();
          reject(tx.error);
        };
      };
    });
  });

  await engine1.stop();
  await launch({}, { storageMode: "browser", addr: host });

  const restoreStatuses: number[] = [];
  page.on("response", (res) => {
    if (new URL(res.url()).pathname === "/browser-storage/restore") {
      restoreStatuses.push(res.status());
    }
  });

  await page.reload();
  await waitForScreen(page);

  await expect.poll(() => restoreStatuses, POLL).toContain(400);
  await expect(page.locator("#browser-storage-notice")).toBeVisible();
  await expect(page.locator("#browser-storage-notice")).toContainText("Saved browser data could not be loaded");
  await expect(page.locator("#browser-storage-notice")).toContainText("Forget everything");

  const metaAfter = await readBrowserStorageMeta(page);
  expect(metaAfter?.generation).toBe(metaBefore.generation);
});

// [docs/specs/browser_storage.md] SCENARIO: 8
test("server restart during an active Job restores earlier state and shows an interrupted-Action notice", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const llm = await startFakeLLMServer();
  try {
    const engine1 = await launch({}, { storageMode: "browser" });
    const host = new URL(engine1.url).host;
    await openDashboard(page, engine1);

    await addOpenRouterConnection(page, {
      name: "Held Action LLM",
      model: "openai/gpt-4o-mini",
      apiKey: "sk-restart-action",
      baseUrl: llm.url,
    });

    await sendAction(page, "saved action before crash");
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 1.");
    await pollUntilReady(page);
    await waitForSyncedGeneration(page, 1);

    const callsBeforeHold = llm.calls.length;
    llm.holdNext();
    await sendAction(page, "interrupted action in flight");
    await llm.waitForCalls(callsBeforeHold + 1);
    await expect(page.locator("#status-display [data-status='thinking']")).toBeVisible();

    await engine1.stop();
    await launch({}, { storageMode: "browser", addr: host });

    await expect(page.locator("#browser-storage-notice")).toBeVisible({ timeout: 10_000 });
    await expect(page.locator("#browser-storage-notice")).toContainText("The server restarted during your Action");
    await expect(page.locator("#browser-storage-notice")).toContainText("did not finish");
    await expect(page.locator("#story-log")).toContainText("saved action before crash");
    await expect(page.locator("#story-log")).not.toContainText("A lantern flickers in response 2.");
    await pollUntilReady(page);

    await sendAction(page, "retry after server restart");
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 2.");
    await pollUntilReady(page);
  } finally {
    await llm.close();
  }
});

// [docs/specs/browser_storage.md] SCENARIO: 9
test("Forget everything wipes IndexedDB, sessionStorage, and server session", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { storageMode: "browser" });
  await openDashboard(page, engine);

  await addOpenRouterConnection(page, {
    name: "Temporary Connection",
    model: "openai/gpt-4o-mini",
    apiKey: "sk-forget-me",
    baseUrl: "http://127.0.0.1:9999",
    assignRoles: false,
  });

  await sendAction(page, "story line to be forgotten");
  await expect(page.locator("#story-log")).toContainText("[MockNarration] story line to be forgotten");
  await pollUntilReady(page);
  await waitForSyncedGeneration(page, 1);

  await openSettings(page);
  await page.locator("#subtab-browser-storage").click();
  await expect(page.locator("#browser-storage-status")).toContainText("Saved in this browser");

  let forgetStatus = 0;
  page.on("response", (res) => {
    if (reqPath(res.url()) === "/browser-storage/forget" && res.request().method() === "POST") {
      forgetStatus = res.status();
    }
  });

  await page.locator("#forget-everything-open").click();
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(page.locator("#edit-dialog h2")).toHaveText("Forget everything?");
  await expect(page.locator("#edit-dialog [data-close-dialog]")).toBeFocused();
  await expect(page.locator("#forget-everything-confirm")).not.toBeFocused();

  await Promise.all([
    page.waitForNavigation({ url: `${engine.url}/` }),
    page.locator("#forget-everything-confirm").click(),
  ]);

  await pollUntilReady(page);
  expect(forgetStatus).toBe(200);
  await expect(page.locator("#story-log")).not.toContainText("story line to be forgotten");

  const metaAfter = await readBrowserStorageMeta(page);
  expect(metaAfter).toBeNull();

  const sessionLen = await page.evaluate(() => sessionStorage.length);
  expect(sessionLen).toBe(0);

  await openSettings(page);
  await expect(page.locator(".connection-name", { hasText: "Temporary Connection" })).toHaveCount(0);
});

// [docs/specs/browser_storage.md] SCENARIO: 10
test("encrypted browser storage hides plaintext in IndexedDB, rotates keys including images, and warns on wrong key", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const llm = await startFakeLLMServer();
  const key1 = Buffer.alloc(32, 0x2a).toString("base64");
  const key2 = Buffer.alloc(32, 0x5c).toString("base64");
  const key3 = Buffer.alloc(32, 0x7e).toString("base64");
  const secretKey = "sk-e2e-indexeddb-encrypted-secret";
  const secretAction = "whisper the secret obsidian phrase";
  const secretChar = "Vault Archivist";
  const secretGameName = "Encrypted Vault Run";

  try {
    const engine1 = await launch({}, { storageMode: "browser", env: { CHRONICLER_ENCRYPTION_KEY: key1 } });
    const host = new URL(engine1.url).host;
    await openDashboard(page, engine1);

    await addOpenRouterConnection(page, {
      name: "Vault LLM",
      model: "openai/gpt-4o-mini",
      apiKey: secretKey,
      baseUrl: llm.url,
    });

    await page.locator('[data-tab="games"]').click();
    await page.locator("#game-new-open").click();
    const gameDialog = page.locator("#edit-dialog");
    await gameDialog.locator('input[name="display_name"]').fill(secretGameName);
    await gameDialog.locator('button[type="submit"]').click();
    await expect(gameDialog).toBeHidden();
    await pollUntilReady(page);

    const openRedmistCharacters = async () => {
      await page.locator('[data-tab="worlds"]').click();
      await expect(page.locator("#world-redmist_estate")).toBeVisible();
      const open = await page
        .locator("#world-redmist_estate details.world-tree-details")
        .evaluate((el: HTMLDetailsElement) => el.open);
      if (!open) {
        await page.locator("#world-redmist_estate summary.world-tree-chev").click();
      }
      await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
    };
    await openRedmistCharacters();
    await page.locator("#character-new-open-redmist_estate").click();
    const charDialog = page.locator("#edit-dialog");
    await charDialog.locator("#character-name").fill(secretChar);
    await charDialog.locator("#char-tab-btn-portrait").click();
    await charDialog.locator('[data-slot="headshot_image"] [data-slot-file]').setInputFiles({
      name: "vault-archivist.png",
      mimeType: "image/png",
      buffer: TINY_PNG,
    });
    await charDialog.locator('button[type="submit"]').click();
    await expect(charDialog).toBeHidden();

    await page.locator('[data-tab="game"]').click();
    await sendAction(page, secretAction);
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 1.");
    await pollUntilReady(page);
    const meta1 = await waitForSyncedGeneration(page, 2);
    expect(meta1.images.length).toBe(1);
    const uploadedImageHash = meta1.images[0];

    const recordTexts = await page.evaluate(async () => {
      return new Promise<string[]>((resolve, reject) => {
        const req = indexedDB.open("chronicler_browser_storage_v1", 1);
        req.onerror = () => reject(req.error);
        req.onsuccess = () => {
          const db = req.result;
          const tx = db.transaction(["records", "images", "meta"], "readonly");
          const out: string[] = [];
          const decoder = new TextDecoder();
          const pushStore = (name: string) =>
            new Promise<void>((res, rej) => {
              const allReq = tx.objectStore(name).getAll();
              allReq.onerror = () => rej(allReq.error);
              allReq.onsuccess = () => {
                for (const item of allReq.result as Array<Record<string, unknown>>) {
                  if (item && item.payload instanceof Uint8Array) {
                    out.push(decoder.decode(item.payload));
                  } else {
                    out.push(JSON.stringify(item));
                  }
                }
                res();
              };
            });
          Promise.all([pushStore("records"), pushStore("images"), pushStore("meta")])
            .then(() => {
              db.close();
              resolve(out);
            })
            .catch((e) => {
              db.close();
              reject(e);
            });
        };
      });
    });

    const combined = recordTexts.join("\n");
    for (const secret of [secretKey, secretAction, secretChar, secretGameName, "A lantern flickers", "CHRIMG", "image/png", "IHDR"]) {
      expect(combined).not.toContain(secret);
    }

    await engine1.stop();
    const engineRot = await launch({}, { storageMode: "browser", addr: host, env: { CHRONICLER_ENCRYPTION_KEY: `${key2},${key1}` } });
    await page.reload();
    await expect(page.locator("#story-log")).toContainText(secretAction);
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 1.");
    await pollUntilReady(page);

    const callsBefore = llm.calls.length;
    await sendAction(page, "continue after key rotation");
    await expect(page.locator("#story-log")).toContainText("A lantern flickers in response 2.");
    await pollUntilReady(page);
    const newCalls = llm.calls.slice(callsBefore);
    expect(newCalls.length).toBeGreaterThanOrEqual(1);
    for (const c of newCalls) {
      expect(c.auth).toBe(`Bearer ${secretKey}`);
    }
    await waitForSyncedGeneration(page, meta1.generation + 1);

    await engineRot.stop();
    const engine2 = await launch({}, { storageMode: "browser", addr: host, env: { CHRONICLER_ENCRYPTION_KEY: key2 } });
    await page.reload();
    await expect(page.locator("#story-log")).toContainText("continue after key rotation");
    await pollUntilReady(page);

    await openRedmistCharacters();
    const uploadedImg = page.locator(`img[src="/images/${uploadedImageHash}"]`).first();
    await expect(uploadedImg).toBeVisible();
    const imgOk = await uploadedImg.evaluate((el: HTMLImageElement) => el.complete && el.naturalWidth > 0);
    expect(imgOk).toBe(true);

    await engine2.stop();
    await launch({}, { storageMode: "browser", addr: host, env: { CHRONICLER_ENCRYPTION_KEY: key3 } });

    const restoreStatuses: number[] = [];
    page.on("response", (res) => {
      if (new URL(res.url()).pathname === "/browser-storage/restore") {
        restoreStatuses.push(res.status());
      }
    });

    await page.reload();
    await waitForScreen(page);
    await expect.poll(() => restoreStatuses, POLL).toContain(400);
    await expect(page.locator("#browser-storage-notice")).toBeVisible();
    await expect(page.locator("#browser-storage-notice")).toContainText("Saved browser data could not be loaded");
    await expect(page.locator("#browser-storage-notice")).toContainText("Forget everything");
  } finally {
    await llm.close();
  }
});

function reqPath(rawUrl: string): string {
  return new URL(rawUrl).pathname;
}

// [docs/specs/browser_storage.md] SCENARIO: 11
test("browser storage mode hides Text Check in Settings and refuses enabling it while /action/check sends cleanly", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { storageMode: "browser" });
  await openDashboard(page, engine);

  await openSettings(page);
  await expect(page.locator("#subtab-connections")).toBeVisible();
  await expect(page.locator("#subtab-prompt-storage")).toBeVisible();
  await expect(page.locator("#subtab-browser-storage")).toBeVisible();
  await expect(page.locator("#subtab-text-check")).toHaveCount(0);
  await expect(page.locator("#settings-text-check")).toHaveCount(0);

  const setTextCheckRes = await page.request.post(`${engine.url}/settings/text-check`, {
    form: { check_mode: "spell" },
  });
  expect(setTextCheckRes.status()).toBe(400);
  expect(await setTextCheckRes.text()).toContain("unavailable");

  await page.locator('[data-tab="game"]').click();
  await sendAction(page, "look at the casle");
  await expect(page.locator("#story-log")).toContainText("[MockNarration] look at the casle");
  await pollUntilReady(page);
});

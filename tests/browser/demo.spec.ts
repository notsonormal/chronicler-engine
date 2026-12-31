import { createServer, type IncomingMessage, type ServerResponse } from "node:http";
import type { AddressInfo } from "node:net";
import type { Page } from "@playwright/test";
import { needsBrowserStorage, needsLayout } from "./support/chromium";
import { expect, openDashboard, sendAction, submitCommand, test } from "./support/fixtures";
import { askNow, POLL } from "./support/screen";

type StubMode = "ok" | "402" | "403-key-limit";

interface RecordedOpenRouterCall {
  path: string;
  auth: string;
  body: string;
}

interface StubOpenRouterServer {
  url: string;
  calls: RecordedOpenRouterCall[];
  setMode(auth: string, mode: StubMode): void;
  close(): Promise<void>;
}

async function startStubOpenRouterServer(defaultMode: StubMode = "ok"): Promise<StubOpenRouterServer> {
  const calls: RecordedOpenRouterCall[] = [];
  const modesByAuth = new Map<string, StubMode>();
  let actionCounter = 0;

  const srv = createServer(async (req: IncomingMessage, res: ServerResponse) => {
    const chunks: Buffer[] = [];
    for await (const chunk of req) {
      chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    const rawBody = Buffer.concat(chunks).toString("utf8");
    const auth = String(req.headers.authorization ?? "");
    calls.push({ path: req.url ?? "", auth, body: rawBody });

    const mode = modesByAuth.get(auth) ?? defaultMode;
    if (mode === "402") {
      res.writeHead(402, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: { message: "Insufficient credits" } }));
      return;
    }
    if (mode === "403-key-limit") {
      res.writeHead(403, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: { message: "Key limit exceeded" } }));
      return;
    }

    const isQuantifier = rawBody.includes("You are a scene quantifier");
    const isObjectiveCheck = rawBody.includes("ObjectiveCheck") || rawBody.includes("<Objectives>");
    const isMemory = rawBody.includes("card_changes");
    const isOptions = rawBody.includes("<Option>");
    let content: string;
    if (isQuantifier) {
      content = JSON.stringify({ characters_present: [], movement: { destination: null } });
    } else if (isObjectiveCheck) {
      content = "[]";
    } else if (isMemory) {
      content = JSON.stringify({ entries: [], card_changes: [] });
    } else if (isOptions) {
      content = "<Option>Wait and listen.</Option>";
    } else {
      actionCounter += 1;
      content = `A distant lantern answers step ${actionCounter}.`;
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
    setMode(auth: string, mode: StubMode) {
      modesByAuth.set(auth, mode);
    },
    async close() {
      await new Promise<void>((resolve) => srv.close(() => resolve()));
    },
  };
}

async function assertNoHorizontalOverflowAndVisible(page: Page, selector: string): Promise<void> {
  const layout = await page.evaluate((sel) => {
    const el = document.querySelector(sel);
    if (!el) return null;
    const rect = el.getBoundingClientRect();
    const root = document.documentElement;
    return {
      overflowX: root.scrollWidth > root.clientWidth || document.body.scrollWidth > root.clientWidth,
      width: rect.width,
      height: rect.height,
      top: rect.top,
      bottom: rect.bottom,
      viewportHeight: window.innerHeight,
    };
  }, selector);
  expect(layout).not.toBeNull();
  expect(layout!.overflowX).toBe(false);
  expect(layout!.width).toBeGreaterThan(0);
  expect(layout!.height).toBeGreaterThan(0);
  expect(layout!.top).toBeGreaterThanOrEqual(0);
  expect(layout!.bottom).toBeLessThanOrEqual(layout!.viewportHeight + 1);
}

async function waitForIndexedDBSync(page: Page): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      return page.evaluate(async () => {
        const dbs = await indexedDB.databases();
        if (!dbs.some((d) => d.name === "chronicler_browser_storage_v1")) return 0;
        return new Promise<number>((resolve, reject) => {
          const req = indexedDB.open("chronicler_browser_storage_v1", 1);
          req.onerror = () => reject(req.error);
          req.onsuccess = () => {
            const db = req.result;
            if (!db.objectStoreNames.contains("meta")) {
              db.close();
              resolve(0);
              return;
            }
            const tx = db.transaction(["meta"], "readonly");
            const getReq = tx.objectStore("meta").get("head");
            getReq.onerror = () => {
              db.close();
              reject(getReq.error);
            };
            getReq.onsuccess = () => {
              const gen = (getReq.result as { generation?: number } | undefined)?.generation ?? 0;
              db.close();
              resolve(gen);
            };
          };
        });
      });
    }, POLL)
    .toBeGreaterThanOrEqual(1);
}

// [docs/specs/browser_demo.md] SCENARIO: 1
test("privacy notice gates the first Action in demo mode, remembers acknowledgement, and skips already-played Games", needsLayout, async ({
  page,
  launch,
}) => {
  const stub = await startStubOpenRouterServer("ok");
  try {
    const engine = await launch({}, { demo: { baseUrlOverride: stub.url } });
    await openDashboard(page, engine);

    const notice = page.locator("#demo-privacy-notice");
    await expect(notice).toBeVisible();
    await expect(notice).toContainText("this browser");
    await expect(notice).toContainText("in memory only");
    await expect(notice).toContainText("OpenRouter");

    const termsLink = notice.locator('a[href="https://openrouter.ai/terms"]');
    await expect(termsLink).toHaveAttribute("target", "_blank");
    await expect(termsLink).toHaveAttribute("rel", /noopener/);
    const privacyLink = notice.locator('a[href="https://openrouter.ai/privacy"]');
    await expect(privacyLink).toHaveAttribute("target", "_blank");
    await expect(privacyLink).toHaveAttribute("rel", /noopener/);

    for (const vp of [
      { width: 1280, height: 720 },
      { width: 768, height: 1024 },
      { width: 375, height: 667 },
    ]) {
      await page.setViewportSize(vp);
      await assertNoHorizontalOverflowAndVisible(page, "#demo-privacy-notice");
    }
    await page.setViewportSize({ width: 1280, height: 720 });

    const blockedPaths: string[] = [];
    page.on("request", (req) => {
      const urlPath = new URL(req.url()).pathname;
      if (["/action/check", "/swipe/new", "/retrigger", "/rewrite", "/autoplay"].includes(urlPath)) {
        blockedPaths.push(urlPath);
      }
    });

    await expect(page.locator("#command-input")).toBeDisabled();
    await expect(page.locator("#submit-btn")).toBeDisabled();
    await expect(page.locator("#more-actions-btn")).toBeDisabled();
    const rewriteBtn = page.locator("#story-log .rewrite-btn").first();
    await expect(rewriteBtn).toBeDisabled();
    const retryBtn = page.locator('#story-log [hx-post="/swipe/new"]').first();
    await expect(retryBtn).toBeVisible();
    await expect(retryBtn).toBeDisabled();

    await submitCommand(page);
    await rewriteBtn.click({ force: true });
    await retryBtn.click({ force: true });
    await expect(page.locator("#rewrite-panel")).toBeHidden();
    expect(blockedPaths).toEqual([]);
    expect(stub.calls).toHaveLength(0);

    const ackBtn = page.locator("#demo-privacy-ack");
    await ackBtn.focus();
    await expect(ackBtn).toBeFocused();
    await page.keyboard.press("Enter");

    await expect(notice).toHaveCount(0);
    await expect(page.locator("#command-input")).toBeEnabled();
    await expect(page.locator("#command-input")).toBeFocused();
    await expect(page.locator("#submit-btn")).toBeEnabled();
    await expect(page.locator("#more-actions-btn")).toBeEnabled();
    await expect(rewriteBtn).toBeEnabled();
    await expect(retryBtn).toBeEnabled();
    expect(await page.evaluate(() => localStorage.getItem("chronicle.demoPrivacyAck"))).toBe("1");

    await page.reload();
    await expect(page.locator("#status-display")).toHaveText("Ready");
    await expect(page.locator("#demo-privacy-notice")).toHaveCount(0);
    await expect(page.locator("#command-input")).toBeEnabled();

    await sendAction(page, "step into the hall");
    await expect(page.locator("#story-log")).toContainText("step into the hall");
    await expect(page.locator("#story-log")).toContainText("A distant lantern answers step 1.");
    await expect(page.locator("#status-display")).toHaveText("Ready");
    expect(stub.calls.some((c) => c.auth === "Bearer demo-test-secret-key")).toBe(true);

    // Wait for IndexedDB sync, clear localStorage only, and reload: an already-played Game skips the privacy notice.
    await waitForIndexedDBSync(page);
    await page.evaluate(() => localStorage.removeItem("chronicle.demoPrivacyAck"));
    await page.reload();
    await expect(page.locator("#status-display")).toHaveText("Ready");
    await expect(page.locator("#story-log")).toContainText("step into the hall");
    await expect(page.locator("#demo-privacy-notice")).toHaveCount(0);
    await expect(page.locator("#command-input")).toBeEnabled();
  } finally {
    await stub.close();
  }
});

// [docs/specs/browser_demo.md] SCENARIO: 2
test("Settings in demo mode shows the locked demo Connection read-only, hides Text Check, and restricts Add Connection", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { demo: {} });
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-connections")).toBeVisible();

  await expect(page.locator("#subtab-text-check")).toHaveCount(0);
  await expect(page.locator("#settings-text-check")).toHaveCount(0);

  const lockedRow = page.locator("#connection-demo");
  await expect(lockedRow).toBeVisible();
  await expect(lockedRow.locator(".connection-name")).toHaveText("Demo OpenRouter");
  await expect(lockedRow.locator(".connection-provider")).toHaveText("OpenRouter - deepseek/deepseek-v4.1-flash");
  await expect(lockedRow.locator(".badge.demo-locked")).toContainText("Demo");
  await expect(lockedRow.locator(".badge.demo-locked")).toContainText("Locked");
  await expect(lockedRow.locator('button:has-text("Edit")')).toHaveCount(0);
  await expect(lockedRow.locator('button:has-text("Delete")')).toHaveCount(0);
  await expect(lockedRow.locator('button:has-text("Test")')).toBeVisible();

  await page.locator("#connection-add-open").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator(".connection-form")).toBeVisible();

  const providers = await dialog.locator("#conn_provider option").evaluateAll((opts) =>
    opts.map((opt) => (opt as HTMLOptionElement).value),
  );
  expect(providers).toEqual(["openrouter", "opencode-go"]);

  await expect(dialog.locator("#conn_api_key")).toHaveAttribute("required", "");
  await expect(dialog.locator("#conn_browser_key_note")).toContainText("this browser");
  await expect(dialog.locator("#conn_base_url")).toHaveCount(0);
  await expect(dialog.locator("#conn_demo_base_url_note")).toContainText("OpenRouter");
  await expect(dialog.locator("#conn_demo_base_url_note")).toContainText("OpenCode Go");

  await dialog.locator("#conn_name").fill("Keyless Attempt");
  await dialog.locator("#conn_model").fill("openai/gpt-4o-mini");
  await dialog.locator('button[type="submit"]').click();
  expect(await dialog.locator("#conn_api_key").evaluate((el) => (el as HTMLInputElement).validity.valueMissing)).toBe(true);
  await expect(dialog).toBeVisible();
});

// [docs/specs/browser_demo.md] SCENARIO: 3
test("daily demo budget exhaustion shows the budget notice only for the locked demo Connection", needsLayout, async ({
  page,
  launch,
}) => {
  const stub = await startStubOpenRouterServer("ok");
  const demoAuth = "Bearer demo-test-secret-key";
  const visitorKey = "visitor-own-secret-key";
  const visitorAuth = `Bearer ${visitorKey}`;
  try {
    const engine = await launch(
      {},
      {
        demo: {
          baseUrlOverride: stub.url,
          visitorBaseUrlOverride: stub.url,
        },
      },
    );
    await openDashboard(page, engine);
    await page.locator("#demo-privacy-ack").click();
    await expect(page.locator("#command-input")).toBeEnabled();

    stub.setMode(demoAuth, "402");
    await sendAction(page, "knock on the door");
    await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();

    const banner = page.locator("#demo-budget-banner");
    await expect(banner).toBeVisible();
    await expect(banner).toContainText("budget has been used up");
    await expect(banner).toContainText("come back tomorrow");
    await expect(banner.locator("#demo-budget-add-key")).toHaveText("Add your own key");

    for (const vp of [
      { width: 1280, height: 720 },
      { width: 768, height: 1024 },
      { width: 375, height: 667 },
    ]) {
      await page.setViewportSize(vp);
      await assertNoHorizontalOverflowAndVisible(page, "#demo-budget-banner");
    }
    await page.setViewportSize({ width: 1280, height: 720 });

    stub.setMode(demoAuth, "403-key-limit");
    await sendAction(page, "listen closely");
    await expect(page.locator('#status-display [data-status="failed"]')).toContainText("Today's demo budget has been used up");
    await expect(banner).toBeVisible();

    await banner.locator("#demo-budget-add-key").click();
    await expect(page.locator("#subtab-connections")).toHaveAttribute("aria-selected", "true");
    await expect(page.locator("#settings-connections")).toBeVisible();

    await page.locator("#connection-add-open").click();
    const dialog = page.locator("#edit-dialog");
    await expect(dialog.locator(".connection-form")).toBeVisible();
    await dialog.locator("#conn_name").fill("My OpenRouter");
    await dialog.locator("#conn_provider").selectOption("openrouter");
    await dialog.locator("#conn_model").fill("openai/gpt-4o-mini");
    await dialog.locator("#conn_api_key").fill(visitorKey);
    await dialog.locator('button[type="submit"]').click();
    await expect(dialog).toBeHidden();

    await expect(page.locator('.connection-row:has(.connection-name:text-is("My OpenRouter"))')).toBeVisible();
    await page.locator("#role-select-narrator").selectOption({ label: "My OpenRouter" });
    await expect(page.locator("#role-saved-narrator")).toHaveAttribute("data-saved", "");
    await page.locator("#role-select-quantifier").selectOption({ label: "My OpenRouter" });
    await expect(page.locator("#role-saved-quantifier")).toHaveAttribute("data-saved", "");

    await page.locator('[data-tab="game"]').click();
    await expect(page.locator("#story-log")).toBeVisible();

    stub.setMode(visitorAuth, "402");
    await sendAction(page, "open the door");
    await expect(page.locator('#status-display [data-status="failed"]')).toContainText(
      "The provider reports no credit left.",
    );
    await expect(page.locator("#demo-budget-banner")).toHaveCount(0);

    stub.setMode(visitorAuth, "403-key-limit");
    await sendAction(page, "check the lock");
    await expect(page.locator('#status-display [data-status="failed"]')).toContainText(
      "The API key was refused. Check it in Settings.",
    );
    await expect(page.locator("#demo-budget-banner")).toHaveCount(0);
    expect(stub.calls.some((c) => c.auth === visitorAuth)).toBe(true);
  } finally {
    await stub.close();
  }
});

// [docs/specs/browser_demo.md] SCENARIO: 4
test("non-demo mode omits demo privacy notice, locked badge, and demo budget banner while keeping Text Check", needsBrowserStorage, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { storageMode: "browser" });
  await openDashboard(page, engine);

  await expect(page.locator("#demo-state")).toHaveCount(0);
  await expect(page.locator("#demo-privacy-notice")).toHaveCount(0);
  await expect(page.locator("#demo-budget-banner")).toHaveCount(0);
  await expect(page.locator("#command-input")).toBeEnabled();

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-text-check")).toBeVisible();
  await expect(page.locator(".connection-row .badge.demo-locked")).toHaveCount(0);
  await expect(page.locator('.connection-row:has(.connection-name:text-is("Mock")) button:has-text("Edit")')).toBeVisible();
});
